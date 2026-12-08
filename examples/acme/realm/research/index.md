---
title: research
type: Bucket
description: Questions being investigated to back a decision, worked in three stages from raw sources to a one-page recommendation.
---

# research

Research holds the questions Acme Coffee is looking into before it decides something: which payment provider to use, how to price a subscription. Each question is one folder, so everything behind a decision stays together and the person deciding can read the last stage on its own.

## Conventions

- One folder per question, named with a short kebab-case slug: `research/<slug>/`. Its `index.md` states the question, who decides, and a `status:` of `active` or `done`.
- A question moves through numbered stage folders, in order. Add a stage only when the one before it is complete:
  1. `01_raw/`: sources saved as found, such as pricing pages, documentation notes and call notes. One note per source, naming its origin and the date it was saved. Nothing is judged or summarized here.
  2. `02_synthesis/`: what the sources say. Compare them in tables, separate what they agree on from where they conflict, and end with open questions. Every claim names the raw note it comes from.
  3. `03_presentation/`: the recommendation, written for the person who decides. One page: the choice first, then the reasons, the cost of being wrong, and the next step.
- Every folder, stage folders included, has an `index.md` with frontmatter: `title`, `type`, `description`, `tags`, `status`.
- A raw note is never edited to add a judgment. Judgments go in `02_synthesis/`.
- `status: active` means a stage is still open. `status: done` means `03_presentation/` is written and the decision is made.
- Link to the notes a page rests on with relative Markdown links.
- The local skill `research-management` carries these steps for the agent.
