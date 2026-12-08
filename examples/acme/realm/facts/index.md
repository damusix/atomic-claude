---
title: facts
type: Bucket
description: Things that are true about Acme Coffee that the agent must look up rather than guess, covering shipping, returns, products and company details.
---

# facts

Facts are the statements about the business that must be right: what a bag costs, when an order ships, what the return policy says. The agent looks them up here instead of guessing, and quotes the page it used.

## Conventions

- `facts/` is a router. This page lists single pages (`shipping.md`, `returns.md`) and folders that are routers themselves (`products/`, `company/`). Start here, then open only the page that answers the question.
- A single page covers one topic and states facts, not opinions or plans.
- A folder is a router when a topic has several parts. Its `index.md` lists its pages; open the one you need.
- Prices are written in dollars on pages and match the integer cents in `shop-api` (`shop/catalog.py`).
- Each page has frontmatter: `title`, `type` (always `Fact`), `description`, `tags`.
- When a fact changes, edit the page in place. Do not keep old versions; the realm's Git history has them.
- If two pages disagree, the more specific page wins and the other one is a bug to fix.
