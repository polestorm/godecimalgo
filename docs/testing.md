# Testy i pomiary

| Data | Commit | Co | Polecenie | Wynik |
|---|---|---|---|---|
| 2026-12-27 | pierwszy commit | testy pakietu, pokrycie instrukcji | `GOWORK=off go test -cover ./decimal` (Go 1.26.6, darwin/arm64) | przechodzą, 100% |
| 2026-12-27 | pierwszy commit | krótkie sprawdzenie fuzzerów, po 45 s, 2 procesy | `go test -fuzz` lokalnie | `FuzzParse` 1 384 466, `FuzzArithmetic` 4 016 639 wykonań, bez znalezisk |
| 2026-12-27 | pierwszy commit | odbiorca goslogicgo (gałąź `godecimalgo`, `ae9751a`): moduł główny, `tools/slrun` na SQLite, MySQL i PostgreSQL, gostudiogo | `go test -tags sform ./...` z lokalnym `replace` | przechodzą |
| 2026-12-27 | pierwszy commit | próba na kopii gosformgo `00ab9bb` | `go test ./...` | zawodzą trzy testy, zgodnie z oczekiwaniem: dwa pilnują dawnego limitu 18 cyfr, jeden zakazu zależności |
| 2026-12-27 | `1d383e5` | odbiorca goslogicgo `ae9751a`: moduł główny z tagiem `sform` i bez niego, `tools/slrun` na SQLite | `go test ./...` z lokalnym `replace` | przechodzą |
| 2026-12-27 | `1d383e5` | próba na kopii gosformgo `00ab9bb` | `go vet ./...`, `go test ./...` | najpierw się nie kompilowała: blokada `==` wskazała porównanie w `sform/number.go`; po zamianie na `Cmp` zawodzą tylko te same trzy testy co wyżej |
