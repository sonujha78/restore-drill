# Restore drill report

Started 2026-11-29T10:05:22.461162101Z, finished 2026-11-29T10:05:24.323163813Z.

## Status

| Target | Type | Status | RTO | RPO | Backups in chain |
|---|---|---|---|---|---|
| pg-orders | postgres_dump | verified | 1.439s (target 1m0s: within) | 0s (target 2h0m0s: within) | 1 |
| sqlite-notes | sqlite | verified | 2ms (target 1m0s: within) | 0s (target 2h0m0s: within) | 1 |
| files-tar | tar_gz | verified | 4ms (target 1m0s: within) | 0s (target 2h0m0s: within) | 1 |

## Evidence

### pg-orders (verified)

File: `orders-20261129T100521Z.dump`

| Check | Result | Detail |
|---|---|---|
| exists | pass | regular file |
| size | pass | 12757 bytes (min 2048) |
| checksum | pass | sha256 matches manifest (6bf57df018fb...) |
| header | pass | custom-format archive, version 1.15 |
| readable | pass | the restore completed successfully, so the backup was read end to end (this does not prove the data inside is uncorrupted) |
| restore | pass | restored into a throwaway sandbox |
| structure:table:customers | pass | table present with all 3 expected columns |
| structure:table:orders | pass | table present with all 4 expected columns |
| structure:table:rdr_canary | pass | table present with all 2 expected columns |
| content:rows:customers | pass | 120 rows (allowed 50..5000) |
| content:hash:customers | pass | sha256 of the first 20 rows = 959643d4e406... (recorded as evidence, not compared with a known value) |
| content:rows:orders | pass | 600 rows (allowed 200..50000) |
| content:hash:orders | pass | sha256 of the first 20 rows = 71529d07a2bf... (recorded as evidence, not compared with a known value) |
| canary | pass | newest canary 2026-11-29T10:05:22Z, age 429.438101ms |
| app:no-negative-amounts | pass | returned the expected result 0 |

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
| canary | pass | newest canary 2026-11-29T10:05:22Z, age 229.533101ms |
| app:no-empty-titles | pass | returned the expected result 0 |

### files-tar (verified)

File: `files-20261129T100521Z.tar.gz`

| Check | Result | Detail |
|---|---|---|
| exists | pass | regular file |
| size | pass | 12963 bytes (min 1024) |
| checksum | pass | sha256 matches manifest (38b6a3dc26bf...) |
| readable | pass | gzip and tar read end to end: 25 entries, 16271 bytes |
| restore | pass | restored into a throwaway sandbox |
| structure:path:data/canary.txt | pass | path exists |
| structure:path:data/docs | pass | path exists |
| structure:path:config/app.conf | pass | path exists |
| canary | pass | newest canary 2026-11-29T10:05:22Z, age 461.162101ms |
| app:app-conf-has-schema-version | pass | returned the expected result 1 |

## Trend

There is no previous drill to compare with.

## Gate

Gate: ok (exit 0)

