# Restore drill report

Started 2026-11-29T10:05:25.044239572Z, finished 2026-11-29T10:05:25.047779505Z.

## Status

| Target | Type | Status | RTO | RPO | Backups in chain |
|---|---|---|---|---|---|
| sqlite-notes | sqlite | verified | 3ms (target 1ms: over) | 3s (target 2h0m0s: within) | 1 |

## Evidence

### sqlite-notes (verified)

File: `notes-20261129T100521Z.db`

| Check | Result | Detail |
|---|---|---|
| exists | pass | regular file |
| size | pass | 40960 bytes (min 4096) |
| checksum | pass | sha256 matches manifest (6cbd60838466...) |
| header | pass | magic ok, page size 4096 |
| readable | pass | 10 pages, size matches header (full integrity_check runs after restore) |
| restore | pass | restored into a throwaway sandbox |
| integrity | pass | integrity_check returned ok |
| structure:table:notes | pass | table present with all 4 expected columns |
| structure:table:rdr_canary | pass | table present with all 2 expected columns |
| content:rows:notes | pass | 150 rows (allowed 100..100000) |
| content:hash:notes | pass | sha256 of the first 20 rows = eb8d98815ec1... (recorded as evidence, not compared with a known value) |
| canary | pass | newest canary 2026-11-29T10:05:22Z, age 2.812610572s |
| app:no-empty-titles | pass | returned the expected result 0 |

## Trend

There is no previous drill to compare with.

## Gate

Gate: degraded (exit 1)

- sqlite-notes: RTO is over its target
