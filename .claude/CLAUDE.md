# godecimalgo

Wspólny typ dziesiętny rodziny go*go. Obowiązują reguły wspólne z `~/.claude/CLAUDE.md` (nie powtarzamy ich tutaj).

- Założony 2026-12-27 przez sesję SLOGIC za zgodą właściciela („jeżeli to pomoże w spełnieniu DRY oraz zmniejszy
  podatność na błędy to tak, wprowadź”).
- Moduł leży na samym dole rodziny: nie ma i nie dostanie zależności.
- Reguły jednego odbiorcy (limit cyfr, przecinek, liczba miejsc po dzieleniu) zostają u odbiorcy (ADR 0001).
- W katalogu nadrzędnym leży `go.work`, który nie zna tego modułu: polecenia uruchamiamy z `GOWORK=off`.

## Odstępstwa od reguł wspólnych

- Bez tabeli porównania z konkurencją i bez `docs/methodology.md` (ADR 0001 pkt 7, propozycja).
