# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first one on.

## v0.1.1 (2026-12-29)

- `Quo` and `Round` panic on a `Rounding` that is not one of the constants; before, they rounded it
  inconsistently.
- `Mul`, `Quo` and `Round` panic when the scale does not fit an `int`; before, `Mul` could give a negative scale.

## v0.1.0 (2026-12-27)

- Package `decimal`: exact decimal numbers with a scale, three ways of rounding, text and JSON.
- Comparing two decimals with `==` does not compile; use `Cmp`.
