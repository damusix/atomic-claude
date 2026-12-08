---
name: research-management
description: >
  Fires when creating or editing docs under research/: new items, new
  stages, or edits to existing entries. Use when the user asks to add a
  note, doc, or item to research, or references a file inside it.
---

## Purpose

Questions being investigated to back a decision, worked in three stages from raw sources to a one-page recommendation.

## Doc shape

Each item is a folder: `<slug>/index.md` describes it, and its work lives in
numbered stage folders, starting with `01_raw/` for collected source
material. Later stages (`02_synthesis/`, `03_presentation/`) build on the one
before and list in numeric order. Scaffold a new item with:

    atomic wiki bucket doc research <slug>

Every folder carries an `index.md`. Atomic rebuilds the `<bucket-docs>`
listing in each one; write only outside that region.

## Stages

Each question moves through three numbered stages, in order. Do not start a
stage until the one before it is complete.

| Stage | Folder | What it holds |
|-------|--------|---------------|
| 1 | `01_raw/` | Sources saved as found: pricing pages, documentation notes, call notes, exports. One note per source, naming its origin and the date saved. Nothing is judged or summarized. |
| 2 | `02_synthesis/` | What the sources say. Comparison tables, where the sources agree and conflict, a cost or scoring model if one is needed, and a closing list of open questions. Every claim names the raw note it comes from. |
| 3 | `03_presentation/` | The recommendation for the person who decides, on one page: the choice first, then the reasons, the cost of being wrong, and the next step. |

The item's own `index.md` states the question and who decides, and carries
`status: active` until stage 3 is written, then `status: done`.

## Frontmatter contract

Six recognized keys. `created` is stamped by the scaffold; the rest are
written by whoever authors the doc.

| Key | Writer |
|-----|--------|
| `title` | author |
| `type` | author |
| `description` | author |
| `tags` | author |
| `status` | author |
| `created` | code (scaffold) |

## research-specific rules

- Never edit a raw note to add a judgment. Put it in `02_synthesis/`.
- Never skip a stage. A recommendation with no synthesis behind it is not accepted.
- Link every claim in a later stage to the note it rests on, with a relative link.
- Numbers in a synthesis are computed from the assumptions stated just above them, and the assumptions come from a raw note.
- Keep `03_presentation/` to one page. If it needs more, the synthesis is unfinished.
- Give every stage folder an `index.md` with `title`, `type`, `description`, `tags` and `status`.
- When a stage is added, update the item's `status` and its stage list in its `index.md`.
