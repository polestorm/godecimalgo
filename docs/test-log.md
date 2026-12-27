# Test log

Releases, fuzzing campaigns and corpus runs, one entry each. Entries are added, never corrected.

## Releases

| Version | Date | Library code | Depends on |
|---|---|---|---|
| v0.1.0 | 2026-12-27 | commit `1d383e5`; the tagged commit only adds documents | no modules |

## Fuzzing campaigns

Station "M5 Pro" is a Mac mini (darwin/arm64, Apple M5 Pro), Go 1.26.6. Times are local (CET). The test binaries were
built with coverage instrumentation. The short local checks are in [testing.md](testing.md).

| Commit | Fuzzer | Station | From | To | Wall time | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|---|---|
| `1d383e5` | `decimal:FuzzParse` | M5 Pro | 2026-12-27 13:24 | 2026-12-27 17:24 | 4 h | 6 | 24 | 1,845,077,154 | 372 | none |
| `1d383e5` | `decimal:FuzzArithmetic` | M5 Pro | 2026-12-27 13:24 | 2026-12-27 17:24 | 4 h | 6 | 24 | 3,110,970,941 | 469 | none |
