# ADR 0002: who in the family should use it

Status: proposal [P]. Date: 2026-12-27. State checked in the code that day; each move is a separate decision in the
user's repository.

| Module | What it has today | Assessment |
|---|---|---|
| goslogicgo | `run.Decimal`, `big.Int`, 174 lines | **yes**, prepared on the local branch `godecimalgo`; tests pass |
| gosformgo | `sform.Decimal`, `int64`, 167 lines, public API | **yes**, together with goslogicgo; this removes the bug where the two meet. Trial on a copy: only the tests of the former limit and of the ban on dependencies fail |
| goeinvoicego | `en16931.Decimal`, `int64`, 127 lines | **yes**, before the first release: `Units`, `Equal`, `Scale` have counterparts here; the limit of 18 digits must stay when reading |
| gonbpratesgo | `nbprates.Decimal`, `int64`, 114 lines | **yes**, before the first release; the decimal comma and the limit of 8 places stay when reading |
| goksefgo (`controls/`) | currency conversion in `toPLN` on `big.Int` | **yes, alongside** other work: `Mul` and `Round` |
| goxsdgo | `internal/datatypes`, 275 lines, the same design | **maybe**: the type is internal and tuned; only if a measurement of validation shows no loss |
| goxpath3go | `xpath3.dec`, 271 lines, limit of 4096 digits | **maybe**, after goxsdgo; rounding half up (`fn:round`) has to be added |
| gopasgo | `Currency` | **no**: it is the Delphi type with 4 places and its own overflow |
| goxsltgo | `format-number` | **no**: XSLT 1.0 computes on `double` |
| xml2duckgo | mantissa for DuckDB | **not now**: it needs one conversion, not arithmetic |
