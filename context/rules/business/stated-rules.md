---
paths:
  - "docs/business/**/*.md"
---

# Record only business rules a human stated


A line in `docs/business/` claims that a human decided it. A line in a design records what the agent chose. Keep the two apart.

- **Stated rules only:** Write a rule here when a human stated it in conversation, a ticket, or a review. Keep their meaning; do not widen it.
- **No inferred rules:** Never derive a rule from code, tests, or what a ticket implies and record it here. Put the guess under `## Assumptions` in `docs/design/<topic>.md` and ask the human who owns the decision.
- **Conflicts:** When code contradicts a rule on this page, report the conflict. Leave the rule unchanged until a human decides.
- **Confirmed assumptions:** An assumption moves here once the human who owns it confirms it.

## Page shape


Keep one page per domain at `docs/business/<domain>.md`, named like its wiki domain. Start with a one-line `description` in YAML frontmatter. State each rule as what is allowed, required, or rejected, with its reason when the human gave one. Describe current rules only, and remove a rule when a human retires it.
