---
title: people
type: Bucket
description: The people Acme Coffee deals with, one file per person, whether customer, supplier or team.
---

# people

People are the customers, suppliers and teammates the business deals with. A page says who the person is, how to reach them, what has happened with them, and links to their tickets, so the agent can answer a question about a person without asking.

## Conventions

- One file per person, named `<first>-<last>.md`.
- Frontmatter: `title` (the full name), `type` (always `Person`), `description` (role in one line), and `tags` with exactly one of `customer`, `supplier` or `team`.
- The body has **Who**, **How to reach**, **History** (dated, newest last) and **Tickets** or **Related** with relative links.
- Contact details are the ones the person gave Acme. Do not add personal details the person did not share.
- Keep opinions out. Write what happened, not what someone thinks of the person.
