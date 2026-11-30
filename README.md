# restore-drill

Restore backups into throwaway sandboxes, verify them in layers (artifact, structure, content, application checks), measure restore time and the age of the newest real data from canary rows, and gate on the result with exit codes. Written in Go. Runs locally and in CI, no cloud services.

A backup that was never restored is a hope, not a backup. This tool restores every backup into a sandbox and says, with evidence, whether it is **verified**, **unverified** or **failed**.

## What it does

- Reads backup targets from YAML (pg_dump, SQLite, tar.gz). A new backup type is one adapter block plus one artifact reader.
- Restores each backup only into a sandbox it can prove is a sandbox (marker file for directories, marker comment plus generated name for PostgreSQL databases). Anything else is refused.
- Runs layers from cheap to expensive: artifact (exists, size, SHA-256 manifest, readable), structure (tables, columns, paths), content (row-count ranges, sample hash), application checks (queries or allow-listed commands).
- Measures RTO (restore start to last check passed) and RPO (age of the newest canary inside the backup, not the file timestamp).
- Checks the whole chain: gaps in the schedule, newest backup older than the RPO, retention too few or too many.
- Three honest states. A check that cannot run is `unverified`, never `verified`.
- Gate exit codes: 0 ok, 1 degraded, 2 not restorable, 3 tool error. An override needs a reason, only turns a degraded gate (1) into 0, never a failure, and the reason is recorded in the result and the report.
- Records every drill as JSON and renders a Markdown report from it. The same JSON always gives the same report.

## Architecture

```mermaid
flowchart LR
  Y[targets.yaml] --> D[drill]
  B[(backup files + SHA256SUMS)] --> C[chain: gaps, stale, retention]
  B --> A[artifact: exists, size, checksum, readable]
  A -->|fail| F[failed, restore not attempted]
  A --> S[sandbox: dir with marker / PG database with marker]
  S --> R[restore, RTO timer]
  R --> V[verify: structure, content, canary, app checks]
  V --> RP[RPO from canary]
  C --> G[gate + override]
  RP --> G
  R --> G
  G --> J[(result JSON)]
  J --> M[report.md, replay identical]
  I[inject.sh: expected.json first, then fault on a copy] --> B
```

Code layout: `internal/config` (strict YAML, secret scan), `artifact`, `sandbox`, `pgbox`, `restore`, `verify`, `chain`, `drill` (Decide, Finalize), `adapters` (registry), `report`, `clock` (only place allowed to call `time.Now`), `measure` (RTO/RPO maths).

## Why Go

One static binary for local and CI. Pure-Go SQLite driver (`modernc.org/sqlite v1.29.10`, builds on Go 1.22.5 in CI, no cgo). `time.Duration` and an injectable `Clock` make the worked examples exact. Interfaces fit the adapter pattern. `pg_dump` and `pg_restore` run inside the demo container, nothing is installed on the host.

## Quick start

```bash
./demo/up.sh                 # rdr-pg on 127.0.0.1:19432, synthetic data, generated password in gitignored .env
./demo/backup.sh             # real pg_dump, SQLite and tar.gz backups with SHA256SUMS
go build -o bin/restore-drill ./cmd/restore-drill
./bin/restore-drill drill --config configs/targets.yaml --out out
./bin/restore-drill report --result out/drill-<time>.json
./scripts/inject.sh bitflip /tmp/sc && ./scripts/replay.sh   # fault injector and replay of recorded scenarios
```

Only `rdr-` named containers, network, volume and port 19432 are used.

## Build log: what, why, result

Work went in as small branches and PRs (#1 to #16), tests first, with real-data checks (real Postgres, real files) gating commits. Where a test did not fail the right way first (Step 5), a mutation proof was used instead.

| Step | What | Why | Result (from the recorded runs) |
|---|---|---|---|
| 0 | Skeleton, ruleset on main | No direct pushes | Direct push to main rejected: `GH013: Changes must be made through a pull request` |
| 1 | `clock`, RTO/RPO maths | Exact worked examples, replayable time | 02:00:00 to 02:47:30 gives 47m30s, 10:00:00 to 10:06:40 gives 400s. A guard test bans `time.Now()` outside `internal/clock` (proved by planting a violation) |
| 2 | CI, `ci` required | Merge only on green | Deliberately failing PR #4: `ci` failed, `gh pr merge` refused (`mergeStateStatus: BLOCKED`) |
| 3 | Strict YAML config, secret scan | No secrets in config, no typos ignored | Real config with a `password` line fails the gate (`gate exit=1`), error text never contains the value |
| 4 | Docker Compose demo (`rdr-pg`) | Real database | Bound to 127.0.0.1:19432. Image `postgres:16-alpine` was already on the machine (recorded as `PREEXISTING`) |
| 5 | Artifact layer | Cheapest checks first | 24 real-data cases passed (see findings) |
| 6 | Sandbox | Never restore outside a sandbox | Check refused `/`, `$HOME`, `/tmp`, project root and the real backup dirs. Decoy removals refused, files kept |
| 7 | tar.gz and SQLite restore | Restore only through the sandbox handle | Real tar restore `restored 22 files, 16271 bytes`. Escape tars (`../`, absolute, symlink, hardlink) all refused, nothing written outside |
| 8 | PostgreSQL restore into a throwaway database | Same safety for PG | Real dump restored in 157 ms, fingerprint `120/600/f5dcc05f...` equal to source. `rdrdb`, `postgres`, `template1` refused |
| 9 | Verify layer (SQLite, tar) | Structure, content, canary | Worked example on a real canary: `RPO 47m30s, within target`. Empty-but-valid, missing table, missing column all exit 2 |
| 10 | PostgreSQL verify source | Same checks for PG | `PGVERIFY: PASS`, real `pg_dump --schema-only` fails as empty-but-valid |
| 11 | `drill`, adapters, gate, JSON | One command | `DRILL: PASS`. Gate `degraded` (1) because `sqlite-nocanary` is unverified |
| 12 | Chain checks, override | Whole chain, human override with reason | Real gaps found: 23h45m49s and 21h46m23s. Override: exit 1 to 0 with reason, empty reason exit 3 |
| 13 | Report, replay, injector, 7 scenarios | Reproducible analysis | Report sha256 identical on two runs (`96c15f99...`). 7 scenarios match ground truth |

## Results

### Seven scenarios (expected written before the fault, then drilled)

| Scenario | Expected | Actual |
|---|---|---|
| healthy | verified, gate 0 | exit 0, verified |
| bitflip (manifest present) | failed, gate 2 | exit 2, failed |
| truncated | failed, gate 2 | exit 2, failed |
| empty but valid (schema only, checksum matches) | failed, gate 2 | exit 2, failed |
| stale | verified, gate 1 | exit 1, verified (**simulated**, see limitations) |
| slow restore | verified, gate 1 | exit 1, verified (**simulated**, see limitations) |
| no canary | unverified, gate 1 | exit 1, unverified, report says RPO cannot be measured |

Recorded under `testdata/scenarios/*` (expected.json, result.json, report.md). `scripts/replay.sh` runs in `scripts/check.sh`, which CI runs: report must be byte-identical and status and gate must equal the expected ones.

### Real-data drill of the demo backups

```text
pg-orders        verified    rto 1.044s (target 1m0s: within)
sqlite-notes     verified    rto 1ms    (target 1m0s: within)
files-tar        verified    rto 3ms    (target 1m0s: within)
sqlite-nocanary  unverified  rpo unknown

unverified canary: no canary configured, RPO cannot be measured
gate: degraded (exit 1)
```

These are times for a tiny demo database, not a prediction for a large one.

### Damaged copies of the real backups (manifest present)

Truncate, bit flip and 0-byte file on every type: exit 2, status `failed`. Bit flip is caught by `checksum`, 0-byte by `size`. Truncate: pg is caught by `checksum`, SQLite and tar by `checksum` and `readable`.

## Findings (including the ones that went against my guess)

- **A bit flip inside a pg_dump is not caught by restore or verify.** Restore exit 0, verify exit 0, `overall: pass`. Only the manifest checksum catches it. Without a manifest the drill reports pg as `unverified`, never `verified`. One file, one bit position: not a general claim.
- **SQLite bit flip and truncate were caught by `integrity_check`** (`*** in database main ***`, `database disk image is malformed`). I had guessed the bit flip might slip through. Also one file and one position.
- **Without a manifest, a bit flip** gave: pg `unverified`, SQLite `failed`, tar `failed`, sqlite-nocanary `unverified`. None became `verified`.
- **`pg_restore --list` does catch a truncated dump** (exit 1). I had guessed it might not. Restore caught it first anyway.
- **Real RPO of the demo backups was hours** (22h33m, 23h5m, 6h43m, depending on when I drilled), so they were `over` the 2h target. The tool was right; the backups were old.
- **Expected `too_few` for the chain, got gaps.** The demo had 4 backups taken on different days.

## Problems and fixes

- **Step 3:** `gh pr checks --watch` exited before the check registered; merge was correctly blocked by the ruleset. Fix: wait, then check by PR number.
- **Step 4:** password-leak check used `grep -- pattern . --exclude=...`, so options became file names and it found its own `.env`. Fix: options first, `-e`. Proved with a planted leak. Also a commit landed on the wrong branch and a `;` chain pushed after a failed gate; fixed with `&&` chains and a branch guard.
- **Step 5:** artifact test RED was only a compile error. Fix: a mutation proof (ignoring the gzip trailer error makes two tests fail).
- **Step 8:** the fake runner's `DROP DATABASE` regex missed `IF EXISTS`, so a cleanup test failed falsely and the gate blocked the commit. Then a mutation on an untracked file was not reverted by `git checkout`; the gate caught the mutated code. Rule since then: copy the file first and `cmp` after.
- **Step 9:** a duplicate test name meant the verify unit tests never ran while the real-data script passed. `go vet` in the gate blocked it.
- **Step 11 to 12:** wiring the chain into `drill` broke four older tests. They were my fixtures (file names without a full timestamp, zero retention, a hard-coded 2026-11-27 name), not tool bugs; the chain was right.
- **Step 13:** the first injector run showed `failed` everywhere because the config copy listed all four targets but only the scenario's targets had backups. Drill was right, the injector was wrong. Fix: drill only the scenario's targets.

## Known limitations (nothing here is hidden)

- **Stale and slow-restore scenarios are simulated by lowering the target** (`rpo: 1ms`, `rto: 1ms`), not by a truly old backup or a truly slow restore. Real demo restores take milliseconds to about a second.
- **CI proof:** CI blocking a merge was proved once on GitHub (PR #4). The replay check failing on a changed expectation was proved **locally** (`FAIL healthy: recorded '0 verified', expected '2 verified'`), not through a failing CI run.
- The real-data scripts (`demo/check-*.sh`) need Docker and real backups and are **not** in CI. CI runs unit tests, the config check, and the recorded-scenario replay.
- Thresholds that came from design and were never tuned: RTO/RPO tolerance 1s, gap tolerance = frequency/2, sandbox limits 256 MiB and 100000 entries, demo row ranges and targets.
- The gap check only catches gaps that are too large, not backups that are too close together.
- Chain times come from UTC timestamps in file names; a file without one is a finding, not a guess.
- Secret detection and pg error redaction are heuristics. An unquoted value can slip through.
- tar symlinks and hardlinks are refused, not supported. The planned "incomplete restore" state was not built; a failed restore is `failed`.
- The sample hash is evidence only, not compared with a known value. App check `grep -c schema_version` counts lines, it does not read the value.
- Postgres `readable` is upgraded to `pass` by a successful restore, which does not prove the data inside is uncorrupted.
- The `trend` is computed only when `report --prev FILE` is given; there is no automatic lookup of the previous drill.
- Whether an admin could bypass the ruleset was not tested.
- Not built (stretch goals): WAL point-in-time recovery, what-if command, Prometheus metrics, scheduler, size-based RTO prediction, chat notifications.
- Cleanup of `max_copies` excess is only reported, never done.

## Key takeaways

- Why "exit 0" is not a restore: an empty database restores perfectly; the canary and row-count checks are what fail it.
- Why RPO comes from a canary row inside the data and not from the file mtime, and why only counts and hashes ever leave the database.
- Why unverified exists as a third state: no canary means RPO is unknown, and unknown must never look green.
- How the sandbox is enforced by type (no marker, no restore) and re-verified before every write or drop, and how I tested it with real escape tars.
- How I caught my own mistakes: mutation proofs, real-data gates tied to commits, a failed gate that blocked a wrong commit three times.
- What I would not claim: pg bit flips slip past restore, simulated breaches, tiny-data RTO.

## License

MIT
