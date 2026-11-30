# Restore drill report

Started 2026-11-29T10:05:24.501214472Z, finished 2026-11-29T10:05:24.501675983Z.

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
| size | pass | 40960 bytes (min 4096) |
| checksum | fail | sha256 differs from manifest (manifest 6cbd60838466..., file c03f4bac61e0...) |
| header | pass | magic ok, page size 4096 |
| readable | pass | 10 pages, size matches header (full integrity_check runs after restore) |
| restore | unverified | not attempted because an artifact check failed |

## Trend

There is no previous drill to compare with.

## Gate

Gate: not_restorable (exit 2)

- sqlite-notes: not restorable, a check failed
