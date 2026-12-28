# ADR 0001: zakres i budowa

Status: przyjęty co do założenia modułu [U]; punkty niżej to propozycje [P], na których zbudowano wersję 0.1.
Data: 2026-12-27.

**[U] Powstaje wspólny moduł liczb dziesiętnych** (Michał, 2026-12-27: „jeżeli to pomoże w spełnieniu DRY oraz
zmniejszy podatność na błędy to tak, wprowadź”).

## Dlaczego

Rodzina miała sześć własnych typów dziesiętnych (lista w ADR 0002). Dwa z nich spotykają się w jednym programie:
slogic liczył do 200 cyfr, a pole sform mieściło współczynnik `int64`, więc wynik `10000000000 / 7`
(`1428571428.5714285714`) zatrzymywał zdarzenie. Taki błąd nie wynika z żadnego z typów osobno, tylko z tego, że są dwa.

## Decyzje

1. **[P] Liczba to współczynnik i skala.** Współczynnik jest w `int64`, a gdy się nie mieści, w `big.Int`. Przy
   danej skali wartość ma jedną reprezentację. Odrzucone: samo `int64` (za krótkie dla slogic, XSD i XPath) i samo
   `big.Int` (przydział pamięci przy każdej kwocie).
2. **[P] Skala zostaje, jak ją zapisano.** Faktura i kurs NBP potrzebują `1.50`; kto chce najkrótszego zapisu, woła
   `Normalize`. Dlatego porównuje się przez `Equal` i `Cmp`. `==` nie kompiluje się (pole `[0]func()`),
   bo dla liczb spoza `int64` porównywałoby wskaźniki; zgłosiła to sesja SFORM 2026-12-27. Koszt: liczba nie może
   być kluczem mapy.
3. **[P] Cyfry gubi tylko `Quo` i `Round`**, a wywołujący podaje liczbę miejsc i sposób zaokrąglenia: połówka od
   zera, połówka do parzystej, obcięcie. Domyślnego sposobu nie ma. Następny dochodzi, gdy pojawi się odbiorca.
4. **[P] `Parse` czyta zapis `xs:decimal`**: znak, cyfry, kropka; `5.` i `.5` są poprawne. Przecinek, odstępy
   i grupowanie czyta odbiorca, bo zależą od języka i miejsca.
5. **[P] Biblioteka nie ma limitu cyfr**; limit należy do odbiorcy (slogic 200, XPath 4096). README i opis pakietu
   mówią, co sprawdzić przy obcym wejściu.
6. **[P] Błąd programisty to panika**: dzielenie przez zero, ujemna skala. Zły tekst to `ErrSyntax`. Od
   2026-12-28 także sposób zaokrąglenia spoza stałych (wcześniej `Round` działał dla niego jak obcięcie, a `Quo`
   raz jak obcięcie, raz jak połówka od zera) i skala, która nie mieści się w `int` (wcześniej `Mul` dawał skalę
   ujemną); obie usterki wskazał przegląd kodu 2026-12-28. Bardzo dużej liczby miejsc nie ograniczamy (pkt 5).
7. **[P] Bez porównania z konkurencją.** Moduł jest mały i powstał dla rodziny; README podaje cechy bez medali
   i bez liczb.

## Kryteria wydania 0.1

| # | Kryterium | ROADIE |
|---|---|---|
| K1 | każde przyjęte wymaganie ma test (`TestRequirementsCovered`) | R |
| K2 | każde działanie zgodne z `math/big.Rat` (test i fuzzer) | R, D |
| K3 | bez zależności, `os`, `net`, `unsafe`, cgo (`TestImports`) | I |
| K4 | działania na liczbach do `int64` bez przydziału pamięci | E |
| K5 | 24 h rdzenia fuzzingu na każdy fuzzer na kodzie wydania | R |
| K6 | dwaj odbiorcy przechodzą swoje testy: goslogicgo i gosformgo | R |
