# Errors

| Code | Variable | Meaning |
|---|---|---|
| `decimal.syntax` | `decimal.ErrSyntax` | the text is not an optional sign, digits and an optional point |

A division by zero, a negative scale, a negative number of places in `Quo` and `Units`, a `Rounding` that is not
one of the constants, and a scale that does not fit an `int` (in `Mul`, `Quo` and `Round`) are mistakes of the
program and panic. A very large number of places is not checked: the result needs as many digits, and the program
that passes it checks it first.
