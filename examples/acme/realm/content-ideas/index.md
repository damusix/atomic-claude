---
title: content-ideas
type: Bucket
description: Ideas for the Acme blog and newsletter, one file per idea, each linking to the facts, research and images it needs.
---

# content-ideas

Content ideas are the posts and emails Acme might write. An idea is useful when everything needed to write it is one click away, so each idea links to its sources instead of copying them.

## Conventions

- One file per idea, named with a short kebab-case slug.
- Frontmatter: `title`, `type` (always `Idea`), `description`, `tags`, and `status`, which is `idea`, `drafted` or `published`.
- Body sections: **Angle** (what it says and who it is for), **Needs** (a list of relative links to the facts, research and images it uses), and **Draft** (the text, once it exists).
- Facts quoted in a draft come from `facts/`, never from memory. If a fact is missing, add it to `facts/` first.
- Writing follows [brand voice](../facts/company/brand-voice.md).
- Move `status` forward as the idea moves: `idea`, then `drafted`, then `published` with the date.
