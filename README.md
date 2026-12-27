# godecimalgo

Exact decimal numbers for Go: amounts of money, quantities, rates. A number is a whole coefficient and a scale,
so 19.90 is 19.90 and not the nearest binary fraction. Pure Go, no cgo, no dependencies.

| | godecimalgo |
|---|---|
| Add, subtract, multiply, compare | exact, any number of digits |
| Divide, round | to the number of places the caller gives; half away from zero, half to even, or truncated |
| Scale as written (`1.50` stays `1.50`) | yes; `Normalize` drops the zeros |
| Numbers that fit an `int64` coefficient | computed without allocation in add, multiply, round and compare |
| Text and JSON (as a string) | yes |
| Exponents, `NaN`, infinities, square roots, logarithms | no |
| Decimal comma, grouping, currency | no: formatting for people belongs to the caller |

## Why godecimalgo

The go*go family had six decimal types of its own, written for the needs of one library each, and two of them
that met in one program disagreed on how long a number may be. This module is the one they can share.

- **Nothing is rounded in silence.** Only `Quo` and `Round` drop digits, and both are told how.
- **One value, one representation at a given scale.** The result does not depend on the way it was computed.
- **Immutable values**, safe for concurrent use.

There is no comparison with other decimal libraries: the module is small and exists to be shared by the family,
and no speed was measured. Where it is weaker: it has no scientific functions, no contexts with a precision, and
a long number is a `math/big` value, with an allocation for each operation.

## Contents

One package, `decimal`.

## Usage

```go
price := decimal.MustParse("19.90")
net := price.Mul(decimal.New(3, 0))                                         // 59.70
tax := net.Mul(decimal.MustParse("0.23")).Round(2, decimal.HalfAway)        // 13.73
third := decimal.New(10, 0).Quo(decimal.New(3, 0), 4, decimal.HalfAway)     // 3.3333
cents, ok := net.Units(2)                                                   // 5970, true
```

Compare with `Equal` or `Cmp`: 1.5 and 1.50 are equal numbers with different scales. `==` does not compile, and a
`Decimal` cannot be the key of a map.

The package sets no limit on the length of a number. Check the length of untrusted text before `Parse`, and the
number of places a user can choose before `Round` and `Quo`.

## Status

The latest version is v0.1.0, with a signed tag. In 0.x the API may change. Each of the two fuzzers ran for 24 core
hours on the released code (4 hours of wall time on 6 processes) without a finding. The tests cover every statement and check each operation against
`math/big.Rat`; see [docs/testing.md](docs/testing.md) and [docs/test-log.md](docs/test-log.md).

## The test corpus

There is no corpus of files: the tests compare the results with exact fractions, on 50 000 pairs from a fixed
seed gathered around the limits of `int64`, and in two fuzzers.

## How the comparison was measured

Nothing is compared or measured; the reason is under "Why godecimalgo".

## Documentation

- decisions: [docs/adr/0001-scope-and-design.md](docs/adr/0001-scope-and-design.md),
  [docs/adr/0002-adoption.md](docs/adr/0002-adoption.md) (in Polish)
- requirements: [requirements/](requirements/README.md) (in Polish)
- errors: [docs/errors.md](docs/errors.md); changes: [docs/CHANGELOG.md](docs/CHANGELOG.md)
- what we read and what we do not: [docs/provenance.md](docs/provenance.md)

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
