# godecimalgo

The shared decimal type of the go*go family. The shared rules in `~/.claude/CLAUDE.md` apply (not repeated here).

- Founded on 2026-12-27 by the SLOGIC session with the owner's consent ("if it helps meet DRY and makes errors less
  likely, then yes, introduce it", translated from Polish).
- The module sits at the very bottom of the family: it has no dependencies and will get none.
- Rules of a single user (limit of digits, decimal comma, number of places after division) stay with that user
  (ADR 0001).

## Departures from the shared rules

- No comparison table with competitors and no `docs/methodology.md` (ADR 0001 item 7, proposal).
- Everything is in English: documents, decision records, requirements, internal comments and this file (owner's
  decision of 2026-12-29, ADR 0001 item 8). New text is written in English from the start.
