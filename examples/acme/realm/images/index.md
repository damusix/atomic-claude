---
title: images
type: Bucket
description: Product photos and brand images, sorted from a camera inbox into type folders with a described group folder per subject.
---

# images

Images are the product photos, lifestyle shots and brand artwork Acme uses on the site, in emails and in the blog. Files arrive straight from a camera with names like `IMG_2291.jpg`, which say nothing. The process below turns each one into a named, described, findable image.

## Conventions

New images go through four steps, in order:

1. **Drop.** New files land in `01_inbox/` with their camera names. Nothing else goes in the inbox.
2. **Look.** The agent opens each file in the inbox and writes down what it shows: the subject, the angle, the background and anything readable.
3. **Name and move.** It renames each file to a short slug that says what it shows (`front.jpg`, `side.jpg`) and moves it into a type folder: `products/`, `lifestyle/` or `brand/`. Shots of the same subject go into one group folder, for example `products/ethiopia-bag/front.jpg` and `back.jpg`. Create a group folder if there is none.
4. **Describe.** Each group folder's `index.md` records a description, tags, and where the images are used, with a relative link to the page that uses them. A group is not finished until its `index.md` exists.

Rules that follow from the steps:

- The inbox is a before state. A file still named `IMG_*.jpg` has not been processed.
- Type folders also have an `index.md` that lists their groups, and every folder in the bucket has frontmatter: `title`, `type`, `description`, `tags`.
- Use JPEG for photos and PNG for artwork with flat colour or text.
- Never overwrite an image. If a better shot arrives, add it next to the old one with a new slug.
- The local skill `images-management` carries these steps for the agent.
