# Pytania otwarte

| # | Pytanie | Przyjęto tymczasowo |
|---|---|---|
| 1 | Czy README ma dostać tabelę porównania z innymi bibliotekami dziesiętnymi? | nie (ADR 0001 pkt 7) |
| 2 | Czy goxsdgo i goxpath3go mają przejść na ten typ? | rozstrzyga pomiar (ADR 0002) |
| 3 | Czy dać `UnmarshalJSON`, które dla liczby JSON bez cudzysłowu (`19.90`) zwraca `ErrSyntax` zamiast ogólnego błędu `encoding/json`? Przyjmowanie takich liczb to zmiana kontraktu (wykładnik `1e2` jest poprawnym JSON-em, a nie `xs:decimal`). Przegląd 2026-12-28. | nie, przed 1.0 do decyzji; kontrakt „JSON jako tekst” zostaje |
| 4 | Czy dodać benchmarki ścieżki `int64` i `staticcheck` w CI? Przegląd 2026-12-28. | nie; DEC-011 pilnuje przydziałów, README nie podaje liczb |
