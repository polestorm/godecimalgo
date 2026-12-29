# Open questions

| # | Question | Assumed for now |
|---|---|---|
| 1 | Should the README get a comparison table with other decimal libraries? | no (ADR 0001 item 7) |
| 2 | Should goxsdgo and goxpath3go move to this type? | a measurement decides (ADR 0002) |
| 3 | Should there be an `UnmarshalJSON` that returns `ErrSyntax` for a JSON number without quotes (`19.90`) instead of the generic `encoding/json` error? Accepting such numbers changes the contract (the exponent `1e2` is valid JSON but not `xs:decimal`). Code review 2026-12-28. | no, to decide before 1.0; the contract "JSON as text" stays |
| 4 | Should there be benchmarks of the `int64` path and `staticcheck` in CI? Code review 2026-12-28. | no; DEC-011 guards allocations, and the README gives no numbers |
