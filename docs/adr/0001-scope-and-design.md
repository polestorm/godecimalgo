# ADR 0001: scope and design

Status: accepted as to founding the module [D, decided by the owner]; the items below are proposals [P], on which
version 0.1 was built. Date: 2026-12-27.

**[D] A shared module of decimal numbers is founded** (Michał, 2026-12-27, translated from Polish: "if it helps
meet DRY and makes errors less likely, then yes, introduce it").

## Why

The family had six decimal types of its own (listed in ADR 0002). Two of them meet in one program: slogic computed
with up to 200 digits, while a sform field held an `int64` coefficient, so the result of `10000000000 / 7`
(`1428571428.5714285714`) stopped an event. Such a bug does not come from either type alone, only from there being
two.

## Decisions

1. **[P] A number is a coefficient and a scale.** The coefficient is an `int64`, and a `big.Int` when it does not
   fit. At a given scale a value has one representation. Rejected: `int64` alone (too short for slogic, XSD and
   XPath) and `big.Int` alone (an allocation for every amount).
2. **[P] The scale stays as written.** An invoice and an NBP exchange rate need `1.50`; whoever wants the shortest
   form calls `Normalize`. That is why numbers are compared with `Equal` and `Cmp`. `==` does not compile (the field
   `[0]func()`), because for numbers outside `int64` it would compare pointers; the SFORM session reported this on
   2026-12-27. The cost: a number cannot be a map key.
3. **[P] Only `Quo` and `Round` lose digits**, and the caller gives the number of places and the way of rounding:
   half away from zero, half to even, truncation. There is no default. The next way is added when a user needs it.
4. **[P] `Parse` reads the `xs:decimal` notation**: sign, digits, point; `5.` and `.5` are valid. The decimal comma,
   spaces and grouping are read by the user, because they depend on the language and the place.
5. **[P] The library has no limit of digits**; the limit belongs to the user (slogic 200, XPath 4096). The README and
   the package doc say what to check on untrusted input.
6. **[P] A programming mistake panics**: division by zero, a negative scale. A bad text is `ErrSyntax`. Since
   2026-12-28 also a rounding outside the constants (before, `Round` treated it as truncation, and `Quo` sometimes as
   truncation, sometimes as half away from zero) and a scale that does not fit an `int` (before, `Mul` gave a
   negative scale); a code review on 2026-12-28 pointed out both defects. A very large number of places is not
   limited (item 5).
7. **[P] No comparison with competitors.** The module is small and was made for the family; the README lists
   features without medals and without numbers.
8. **[D] All documents and comments are in English** (Michał, 2026-12-29), including internal comments, decision
   records, requirements and `.claude/CLAUDE.md`. This departs from the family rule, which keeps those in Polish.
   Translating the comments did not change the code: a program using the whole package, built with
   `-trimpath -ldflags="-s -w"`, had the same SHA-256 before and after.

## Release criteria for 0.1

| # | Criterion | ROADIE |
|---|---|---|
| K1 | every accepted requirement has a test (`TestRequirementsCovered`) | R |
| K2 | every operation agrees with `math/big.Rat` (test and fuzzer) | R, D |
| K3 | no dependencies, `os`, `net`, `unsafe`, cgo (`TestImports`) | I |
| K4 | operations on numbers up to `int64` do not allocate | E |
| K5 | 24 core hours of fuzzing per fuzzer on the release code | R |
| K6 | two users pass their tests: goslogicgo and gosformgo | R |
