# Decimal number

Status: accepted

| Id | Requirement |
|---|---|
| DEC-001 | `Parse` accepts exactly: an optional sign, ASCII digits, an optional point, at least one digit; any other text gives `ErrSyntax`. |
| DEC-002 | `String` writes all the digits of the scale; `Parse` reads that text back as the same number with the same scale. |
| DEC-003 | Addition, subtraction, multiplication and negation are exact for numbers of any length. |
| DEC-004 | `Quo` and `Round` give exactly the given number of places, rounded the given way. |
| DEC-005 | `Normalize` does not change the value and gives the smallest scale. |
| DEC-006 | `Cmp`, `Equal` and `Sign` depend on the value, not on the scale. |
| DEC-007 | `Units`, `Int64` and `Unscaled` say when the result is not exact or does not fit. |
| DEC-008 | A number does not change once created, also through a `big.Int` it took or gave away. |
| DEC-009 | In JSON a number is a text and comes back without loss; a bad text leaves the variable unchanged. |
| DEC-010 | A division by zero, a negative scale, a rounding outside the `Rounding` constants and a scale that does not fit an `int` panic. |
| DEC-011 | Operations on numbers that fit an `int64` do not allocate. |
| DEC-012 | The operator `==` on decimals does not compile; the same value with the same scale has one representation, also for `reflect.DeepEqual`. |
