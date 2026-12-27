# Provenance

## Sources we write from

- our own earlier decimal types (same owner, Apache 2.0): goslogicgo `run/decimal.go` and gosformgo
  `sform/decimal.go` for the operations and the rounding, goxsdgo `internal/datatypes/decimal.go` for the
  coefficient kept in an `int64` with `big.Int` for longer ones, goeinvoicego `en16931/decimal.go` for `Units`;
- W3C XML Schema Part 2, `decimal`: the form of the text;
- the documentation of the Go standard library.

The tests of the repository (`internal/project`) come from gosqldiffgo.

## Implementations we do not read

The source code of other decimal libraries is not consulted: shopspring/decimal, cockroachdb/apd,
ericlagergren/decimal, govalues/decimal, the decimal modules of Python and Java. None was run either.
