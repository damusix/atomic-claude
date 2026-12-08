---
title: tickets
type: Bucket
description: Support tickets exported from the support desk, one file per ticket or one folder when a ticket has attachments.
---

# tickets

Tickets are what customers and the team report: a failure, a question, a missing feature. The support desk exports them as files, and the agent reads them to understand a problem before touching code.

## Conventions

- A ticket is one file, named `<number>-<short-slug>.md`, for example `1042-checkout-timeout.md`.
- A ticket with attachments is a folder with the same name. Its `index.md` is the ticket; the other files in the folder are the assets, such as screenshots and order exports. Reference an asset from the ticket with a relative link.
- Frontmatter: `title`, `type` (always `Ticket`), `description`, `tags`, and `status`, which is `open` or `closed`.
- The body has three parts: **Report** (what the customer said, in their words), **Details** (order number, steps, what was expected), and **Outcome** (what was decided or done; empty while the ticket is open).
- Link to the person with a relative link into [people](../people/index.md), and to code or wiki pages when a fix is known.
- Exports are never edited to change what the customer said. Add to Outcome instead.
