# ADR 0002: kto w rodzinie ma z tego korzystać

Status: propozycja [P]. Data: 2026-12-27. Stan sprawdzony w kodzie tego dnia; każde przejście to osobna decyzja
w repozytorium odbiorcy.

| Moduł | Co ma dziś | Ocena |
|---|---|---|
| goslogicgo | `run.Decimal`, `big.Int`, 174 wiersze | **tak**, przygotowane na lokalnej gałęzi `godecimalgo`; testy przechodzą |
| gosformgo | `sform.Decimal`, `int64`, 167 wierszy, publiczne API | **tak**, razem z goslogicgo; to usuwa błąd na styku. Próba na kopii: zawodzą tylko testy dawnego limitu i zakazu zależności |
| goeinvoicego | `en16931.Decimal`, `int64`, 127 wierszy | **tak**, przed pierwszym wydaniem: `Units`, `Equal`, `Scale` mają tu odpowiedniki; limit 18 cyfr trzeba zostawić przy czytaniu |
| gonbpratesgo | `nbprates.Decimal`, `int64`, 114 wierszy | **tak**, przed pierwszym wydaniem; przecinek i limit 8 miejsc zostają przy czytaniu |
| goksefgo (`controls/`) | przeliczenie waluty w `toPLN` na `big.Int` | **tak, przy okazji** innej pracy: `Mul` i `Round` |
| goxsdgo | `internal/datatypes`, 275 wierszy, ta sama budowa | **może**: typ jest wewnętrzny i strojony; tylko gdy pomiar walidacji nie pokaże straty |
| goxpath3go | `xpath3.dec`, 271 wierszy, limit 4096 cyfr | **może**, po goxsdgo; trzeba dodać zaokrąglenie połówki w górę (`fn:round`) |
| gopasgo | `Currency` | **nie**: to typ Delphi o 4 miejscach i własnym przepełnieniu |
| goxsltgo | `format-number` | **nie**: XSLT 1.0 liczy na `double` |
| xml2duckgo | mantysa dla DuckDB | **nie teraz**: potrzebuje jednej konwersji, nie rachunku |
