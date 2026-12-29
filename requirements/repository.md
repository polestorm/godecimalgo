# Repository

Status: accepted

| Id | Requirement |
|---|---|
| API-001 | Every accepted requirement has a test, and every `REQ:` reference names an existing requirement. |
| API-002 | The root directory holds only `LICENSE`, `NOTICE`, `README.md`, `go.mod`; `go.mod` has `go 1.26` and no dependency. |
| API-003 | The package imports only the standard library, without `os`, `net`, `syscall`, `unsafe`, `plugin` and cgo. |
| API-004 | Every error code in the code is in `docs/errors.md`. |
