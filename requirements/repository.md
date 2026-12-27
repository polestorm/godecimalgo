# Repozytorium

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie ma test, a każde odwołanie `REQ:` wskazuje istniejące wymaganie. |
| API-002 | W katalogu głównym leżą tylko `LICENSE`, `NOTICE`, `README.md`, `go.mod`; `go.mod` ma `go 1.26` i żadnej zależności. |
| API-003 | Pakiet importuje tylko bibliotekę standardową, bez `os`, `net`, `syscall`, `unsafe`, `plugin` i cgo. |
| API-004 | Każdy kod błędu z kodu jest w `docs/errors.md`. |
