# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first one on.

## v0.1.0 (2026-12-27)

- Package `decimal`: exact decimal numbers with a scale, three ways of rounding, text and JSON.
- Comparing two decimals with `==` does not compile; use `Cmp`.
