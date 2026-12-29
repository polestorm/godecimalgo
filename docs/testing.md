# Tests and measurements

| Date | Commit | What | Command | Result |
|---|---|---|---|---|
| 2026-12-27 | first commit | package tests, statement coverage | `GOWORK=off go test -cover ./decimal` (Go 1.26.6, darwin/arm64) | pass, 100% |
| 2026-12-27 | first commit | short check of the fuzzers, 45 s each, 2 processes | `go test -fuzz` locally | `FuzzParse` 1,384,466, `FuzzArithmetic` 4,016,639 executions, no findings |
| 2026-12-27 | first commit | user goslogicgo (branch `godecimalgo`, `ae9751a`): main module, `tools/slrun` on SQLite, MySQL and PostgreSQL, gostudiogo | `go test -tags sform ./...` with a local `replace` | pass |
| 2026-12-27 | first commit | trial on a copy of gosformgo `00ab9bb` | `go test ./...` | three tests fail, as expected: two guard the former limit of 18 digits, one the ban on dependencies |
| 2026-12-27 | `1d383e5` | user goslogicgo `ae9751a`: main module with and without the `sform` tag, `tools/slrun` on SQLite | `go test ./...` with a local `replace` | pass |
| 2026-12-27 | `1d383e5` | trial on a copy of gosformgo `00ab9bb` | `go vet ./...`, `go test ./...` | first it did not compile: the `==` block pointed at a comparison in `sform/number.go`; after switching to `Cmp` only the same three tests as above fail |
