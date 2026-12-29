# Test log

Releases, fuzzing campaigns and corpus runs, one entry each. Entries are added, never corrected.

## Releases

| Version | Date | Library code | Depends on |
|---|---|---|---|
| v0.1.0 | 2026-12-27 | commit `1d383e5`; the tagged commit only adds documents | no modules |
| v0.1.1 | 2026-12-29 | commit `4e819ad`; `593a8db` only translates comments (same binary) and the tagged commit only adds documents | no modules |

## Fuzzing campaigns

Station "M5 Pro" is a Mac mini (darwin/arm64, Apple M5 Pro), Go 1.26.6. Times are local (CET). The test binaries were
built with coverage instrumentation. The short local checks are in [testing.md](testing.md).

| Commit | Fuzzer | Station | From | To | Wall time | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|---|---|
| `1d383e5` | `decimal:FuzzParse` | M5 Pro | 2026-12-27 13:24 | 2026-12-27 17:24 | 4 h | 6 | 24 | 1,845,077,154 | 372 | none |
| `1d383e5` | `decimal:FuzzArithmetic` | M5 Pro | 2026-12-27 13:24 | 2026-12-27 17:24 | 4 h | 6 | 24 | 3,110,970,941 | 469 | none |
| `496a23e` | `decimal:FuzzArithmetic` | P16 | 2026-12-27 13:15 | 2026-12-27 19:15 | 6 h | 8 | 24 | 2,602,347,490 | 437 | none |
| `496a23e` | `decimal:FuzzParse` | P16 | 2026-12-27 13:15 | 2026-12-27 19:15 | 6 h | 8 | 24 | 1,519,597,287 | 370 | none |
| `4e819ad` | `decimal:FuzzArithmetic` | M5 Pro | 2026-12-29 02:26 | 2026-12-29 06:26 | 4 h | 6 | 24 | 3,098,010,775 | 446 | none |
| `4e819ad` | `decimal:FuzzParse` | M5 Pro | 2026-12-29 02:26 | 2026-12-29 06:26 | 4 h | 6 | 24 | 1,860,422,442 | 356 | none |

Station "P16" is a Lenovo ThinkPad P16 Gen 2 (linux/amd64, i9-13980HX), Go 1.26.6. Only its 8 fast cores count:
the campaign ran 16 processes, so the core hours are wall time × processes × 8/16. Commit `496a23e` precedes the
release; `1d383e5` adds the field that makes `==` fail to compile.
