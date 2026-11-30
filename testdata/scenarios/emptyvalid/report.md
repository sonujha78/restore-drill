# Restore drill report

Started 2026-11-29T10:05:24.797726819Z, finished 2026-11-29T10:05:24.799936171Z.

## Status

| Target | Type | Status | RTO | RPO | Backups in chain |
|---|---|---|---|---|---|
| sqlite-notes | sqlite | failed | unknown (target 1m0s: unknown) | unknown (target 2h0m0s: unknown) | 1 |

## Evidence

### sqlite-notes (failed)

File: `notes-20261129T100521Z.db`

| Check | Result | Detail |
|---|---|---|
| exists | pass | regular file |
| size | pass | 12288 bytes (min 4096) |
| checksum | pass | sha256 matches manifest (c2fbe4ce2fe2...) |
| header | pass | magic ok, page size 4096 |
| readable | pass | 3 pages, size matches header (full integrity_check runs after restore) |
| restore | pass | restored into a throwaway sandbox |
| integrity | pass | integrity_check returned ok |
| structure:table:notes | pass | table present with all 4 expected columns |
| structure:table:rdr_canary | pass | table present with all 2 expected columns |
| content:rows:notes | fail | 0 rows, allowed 100..100000 |
| content:hash:notes | unverified | no rows to sample |
| canary | fail | no canary row found in the backup (empty or wrong data) |
| app:no-empty-titles | pass | returned the expected result 0 |

RPO could not be measured: the canary could not be read

## Trend

There is no previous drill to compare with.

## Gate

Gate: not_restorable (exit 2)

- sqlite-notes: not restorable, a check failed
