# Restore drill report

Started 2026-11-29T10:05:25.183273086Z, finished 2026-11-29T10:05:25.185506205Z.

## Status

| Target | Type | Status | RTO | RPO | Backups in chain |
|---|---|---|---|---|---|
| sqlite-nocanary | sqlite | unverified | 2ms (target 1m0s: within) | unknown (target 2h0m0s: unknown) | 1 |

## Evidence

### sqlite-nocanary (unverified)

File: `nocanary-20261129T100521Z.db`

| Check | Result | Detail |
|---|---|---|
| exists | pass | regular file |
| size | pass | 36864 bytes (min 4096) |
| checksum | pass | sha256 matches manifest (e929f451216e...) |
| header | pass | magic ok, page size 4096 |
| readable | pass | 9 pages, size matches header (full integrity_check runs after restore) |
| restore | pass | restored into a throwaway sandbox |
| integrity | pass | integrity_check returned ok |
| structure:table:notes | pass | table present with all 4 expected columns |
| content:rows:notes | pass | 150 rows (allowed 100..100000) |
| content:hash:notes | pass | sha256 of the first 20 rows = 3a067e92e04a... (recorded as evidence, not compared with a known value) |
| canary | unverified | no canary configured, RPO cannot be measured |
| app:no-empty-titles | pass | returned the expected result 0 |

RPO could not be measured: no canary configured, age of newest data cannot be measured

## Trend

There is no previous drill to compare with.

## Gate

Gate: degraded (exit 1)

- sqlite-nocanary: could not be fully verified
