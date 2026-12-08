---
name: images-management
description: >
  Fires when creating or editing docs under images/: new items, new
  stages, or edits to existing entries. Use when the user asks to add a
  note, doc, or item to images, or references a file inside it.
---

## Purpose

Product photos and brand images, sorted from a camera inbox into type folders with a described group folder per subject.

## Doc shape

Each item is a group folder: `<type>/<slug>/` holds the image files of one
subject, and its `index.md` describes them. Do not scaffold items with
`atomic wiki bucket doc`; it creates a `01_raw/` stage that images do not use.

Every folder carries an `index.md`. Atomic rebuilds the `<bucket-docs>`
listing in each one; write only outside that region.

## Stages

Images are not stage-numbered like research. They move through a four-step
process, and only the first step has a numbered folder.

| Step | Where | What happens |
|------|-------|--------------|
| 1 | `01_inbox/` | New files land with camera names such as `IMG_2291.jpg`. Nothing else goes in the inbox. |
| 2 | still in the inbox | Open each file and write down what it shows: subject, angle, background, readable text. |
| 3 | `products/`, `lifestyle/` or `brand/` | Rename to a short slug that says what it shows (`front.jpg`, `side.jpg`). Move it into a type folder, and put shots of the same subject in one group folder, for example `products/ethiopia-bag/front.jpg` and `back.jpg`. |
| 4 | the group folder's `index.md` | Record the description, tags and where the images are used, with relative links to the pages that use them. |

A file still named `IMG_*.jpg` has not been processed.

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

## images-specific rules

- Process every file in `01_inbox/` before reporting the inbox clear; leave none half-done.
- Slugs are lowercase, short and say what the image shows. Never keep a camera name after step 3.
- Never overwrite an image. A better shot goes next to the old one under a new slug.
- Every group folder has an `index.md` with `title`, `type: Image group`, `description`, `tags`, a table of files and what each shows, and a `## Used in` list.
- Each type folder (`products/`, `lifestyle/`, `brand/`) has an `index.md` that links its groups.
- Use JPEG for photos and PNG for flat artwork and text.
- Describe only what is visible in the image. Do not guess at details you cannot see.
