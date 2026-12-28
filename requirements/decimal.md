# Liczba dziesiętna

Status: przyjęte

| Id | Wymaganie |
|---|---|
| DEC-001 | `Parse` przyjmuje dokładnie: opcjonalny znak, cyfry ASCII, opcjonalną kropkę, co najmniej jedną cyfrę; każdy inny tekst daje `ErrSyntax`. |
| DEC-002 | `String` pisze wszystkie cyfry skali; `Parse` czyta ten zapis z powrotem jako tę samą liczbę z tą samą skalą. |
| DEC-003 | Dodawanie, odejmowanie, mnożenie i zmiana znaku są dokładne dla każdej długości liczby. |
| DEC-004 | `Quo` i `Round` dają dokładnie podaną liczbę miejsc, zaokrągloną podanym sposobem. |
| DEC-005 | `Normalize` nie zmienia wartości i daje najmniejszą skalę. |
| DEC-006 | `Cmp`, `Equal` i `Sign` zależą od wartości, nie od skali. |
| DEC-007 | `Units`, `Int64` i `Unscaled` mówią, kiedy wynik nie jest dokładny albo się nie mieści. |
| DEC-008 | Liczba nie zmienia się po utworzeniu, także przez `big.Int`, który przyjęła albo oddała. |
| DEC-009 | W JSON liczba jest tekstem i wraca bez straty; zły tekst nie zmienia zmiennej. |
| DEC-010 | Dzielenie przez zero, ujemna skala, sposób zaokrąglenia spoza stałych `Rounding` i skala, która nie mieści się w `int`, to panika. |
| DEC-011 | Działania na liczbach mieszczących się w `int64` nie przydzielają pamięci. |
| DEC-012 | Operator `==` na liczbach się nie kompiluje; ta sama wartość z tą samą skalą ma jedną reprezentację, także dla `reflect.DeepEqual`. |
