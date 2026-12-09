# Build a knowledgebase


A knowledgebase is a folder of notes that an agent can search without reading every file. You make a *realm* (one folder that holds your repos and your notes) and add *buckets* (one folder per kind of note). Every example on this page uses Acme Coffee, a fictional online coffee shop: one realm, `~/acme`, holds its two repos (`shop-api`, the backend, and `shop-web`, the storefront) and six buckets of notes. An agent working in either repo can look things up there instead of guessing. The steps below build it from an empty folder.


## What you end up with


The realm as it looks when it is finished. The repos are collapsed, the `.git` folders are left out, and each bucket is shown one or two levels deep.

```
acme/
├── index.md                       homepage: lists the repos and the six buckets
├── AGENTS.md                      tells the agent where the buckets are
├── CLAUDE.md                      loads AGENTS.md
├── .atomic/atomic.toml            scope = "realm"
├── .claude/skills/                research-management/, images-management/
├── shop-api/                      repo: the backend
├── shop-web/                      repo: the storefront
├── research/
│   ├── index.md
│   ├── payment-providers/         done: 01_raw/, 02_synthesis/, 03_presentation/
│   └── subscription-pricing/      active: 01_raw/ only
├── facts/
│   ├── index.md                   a router
│   ├── shipping.md
│   ├── returns.md
│   ├── products/                  a router: beans.md, grinders.md, brewers.md
│   └── company/                   a router: hours-and-contacts.md, brand-voice.md
├── tickets/
│   ├── index.md
│   ├── 1042-checkout-timeout.md
│   ├── 1043-refund-email.md
│   └── 1044-discount-code-field/  index.md, screenshot.png, order-5521.json
├── people/
│   ├── index.md
│   ├── priya-nair.md
│   ├── lena-ortiz.md
│   └── maria-chen.md
├── images/
│   ├── index.md
│   ├── 01_inbox/                  IMG_2291.jpg, IMG_2305.jpg: not sorted yet
│   ├── products/                  ethiopia-bag/, hand-grinder/
│   ├── lifestyle/                 pour-over-morning/
│   └── brand/                     logo/
└── content-ideas/
    ├── index.md
    ├── ethiopia-launch-email.md
    ├── grinder-dial-in-guide.md
    └── brew-ratio-cheatsheet.md
```

Each bucket has a different shape on purpose. The shape is written in the bucket's own `index.md`, and that file is what tells the agent how to use the bucket.

| Bucket | Holds | Shape | You say |
|--------|-------|-------|---------|
| `research/` | Questions being investigated to back a decision | One folder per question, worked in three numbered stages | "Save this call as a source for payment-providers" |
| `facts/` | What is true about the business | A router: an index that points to pages and to more routers | "What does the Ethiopia bag cost?" |
| `tickets/` | Support tickets from the support desk | One file per ticket, or a folder when it has attachments | "Add ticket 1044 from Priya, with her screenshot" |
| `people/` | Customers, suppliers and teammates | One file per person | "Who is our contact at Highland Roasters?" |
| `images/` | Product photos and brand images | A four-step process from camera inbox to described groups | "Sort the new photos in the inbox" |
| `content-ideas/` | Ideas for the blog and newsletter | One file per idea, with a status | "Draft the Ethiopia launch email" |


## Why it is useful


Sam is in `shop-web` and asks the agent to draft the Ethiopia launch email. No single repo holds what the email needs: the price, the tasting notes, the tone and the photo live in four buckets. The agent's wiki skill (the instructions it loads for requests about the realm) tells it to start at the homepage and open one index at a time. These are the real files it reads:

```mermaid
flowchart TD
    Home["acme/index.md"] --> Bucket["content-ideas/index.md"]
    Bucket --> Idea["content-ideas/ethiopia-launch-email.md"]
    Idea --> Beans["facts/products/beans.md<br/>price, tasting notes"]
    Idea --> Voice["facts/company/brand-voice.md<br/>tone, sign-off"]
    Idea --> Photo["images/products/ethiopia-bag/index.md<br/>front.jpg, back.jpg"]
```

The idea file also links `facts/shipping.md` and `research/subscription-pricing/index.md`. The agent finds `acme/index.md` because `atomic where` reports the realm of the folder it is in, and your global steering file (the instruction file the agent reads at the start of a session) lists the realm's index.


## 1. Scan the folder


Start with a folder that holds your repos and nothing else (`acme/` with `shop-api/` and `shop-web/` in it). Run the scan from inside it. `atomic where` tells you which realm you are in if you are unsure.

```sh
cd ~/acme
atomic wiki scan
```

```
2 repos · 1 indexed · 1 pending

indexed shop-api → /Users/you/acme/shop-api/docs/wiki/index.md
pending shop-web

NEXT STEPS
  Optional: run /refresh-wiki from inside the member repo shop-web
```

The scan found the two repos (the realm's *members*) and wrote the homepage. `indexed` means a repo already has a [repo wiki](/reference/repo-wiki); `pending` means it does not. It also registered the homepage in `~/.atomic/wikis.md`, the list of realms on your machine. Nothing else in the folder changed:

```
acme/
├── .atomic/
│   └── atomic.toml              scope = "realm"
├── index.md                     new
├── shop-api/
└── shop-web/
```

In an older realm, the first scan carries your existing bucket registrations over and leaves any old `wiki/` folder alone.


## 2. Add a bucket


```sh
atomic wiki bucket add tickets
```

The command prints nothing. It creates a folder with a stub `index.md`, and it lists the bucket in the homepage and in `AGENTS.md`, the file the agent reads at the start of a session:

```
acme/
├── AGENTS.md                    new
├── CLAUDE.md                    new
├── index.md                     now lists the bucket
├── tickets/
│   └── index.md                 new
├── shop-api/
└── shop-web/
```

This is the stub. The text in angle brackets is a placeholder for you to replace:

```
---
title: tickets
type: Bucket
description: <Describe what this bucket is for>
---

# tickets

<!-- Describe what this bucket is for -->

## Conventions

<!-- Add conventions for files in this bucket -->

<!-- Stages: list each numbered stage folder this bucket's items use, starting with 01_raw/, and what that stage's output looks like -->

<bucket-docs>

## Docs

</bucket-docs>
```

The homepage and `AGENTS.md` each got a line for the bucket, with the same placeholder:

```
- [tickets](tickets/index.md) - <Describe what this bucket is for>
- `/Users/you/acme/tickets/index.md` <!-- describe what this bucket is for -->
```

If the folder already exists, Atomic adds an `index.md` to each of its subfolders and leaves your files alone.


## 3. Say what the bucket is for


Open `tickets/index.md` and replace the placeholders: the `description` line, the purpose, and the conventions. The conventions are the part that matters most, because the agent reads them before it writes anything into the bucket. Leave the `<bucket-docs>` section alone: the next rebuild replaces it.

```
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
```

Two earlier tickets, `1042-checkout-timeout.md` and `1043-refund-email.md`, are already in the folder. Rebuild the bucket's list (a scan does it too):

```sh
atomic wiki bucket index tickets
```

```
tickets: 2 indexed, 0 unindexed
```

The homepage line for the bucket now reads from your `description`, and `tickets/index.md` lists both tickets:

```
- [tickets](tickets/index.md) - Support tickets exported from the support desk, one file per ticket or one folder when a ticket has attachments.
```


## 4. Capture a note


Tell the agent what to save, in plain words:

> Add ticket 1044 from Priya. She saw SPRING10 in the newsletter and found no field for it at checkout, order 5521. Her screenshot (`screenshot.png`) and the order export (`order-5521.json`) are attached.

The wiki skill tells the agent to find the bucket with `atomic wiki bucket list`, read the bucket's `index.md` for its conventions, and write the note there. These conventions say that a ticket with attachments is a folder, so the ticket arrives as one:

```
tickets/
├── 1044-discount-code-field/
│   ├── index.md                 the ticket
│   ├── order-5521.json          asset
│   └── screenshot.png           asset
├── 1042-checkout-timeout.md
├── 1043-refund-email.md
└── index.md
```

The ticket's `index.md` follows the conventions (it also has a **Report** section, left out here):

```
---
title: "1044: No place to enter a discount code at checkout"
type: Ticket
description: A customer saw the code SPRING10 in the newsletter and found no field for it at checkout, order 5521.
tags: [checkout, discount, feature]
status: open
---

# 1044: No place to enter a discount code at checkout

Reported by [Priya](../../people/priya-nair.md), 28 October 2026.

## Details

- Order 5521: 2 x Ethiopia Guji 250 g and 1 x paper filters. Total $44.00, paid in full. See [order-5521.json](order-5521.json).
- What the customer saw: [screenshot.png](screenshot.png), the checkout page with no code field.
```

Rebuild the list, or let the next scan do it:

```sh
atomic wiki bucket index tickets
```

```
tickets: 3 indexed, 0 unindexed
```

The new ticket is now a line in `tickets/index.md`, with its description and tags. The listing includes Markdown files and subfolders only, so the screenshot and the export are not listed: they are reached through the links in the ticket:

```
- [1044: No place to enter a discount code at checkout](1044-discount-code-field/index.md) - A customer saw the code SPRING10 in the newsletter and found no field for it at checkout, order 5521. · tags: checkout, discount, feature
```

A note with no frontmatter is still listed, under `### Unindexed`, so nothing is lost. Add a `description` to it later.


## 5. Find it again


Later, Sam is in `shop-api`, starting on the discount code. `atomic where` shows that the folder is a member of the realm:

```sh
cd ~/acme/shop-api
atomic where
```

```
repo root:        /Users/you/acme/shop-api — git
repo-scope wiki:  found — /Users/you/acme/shop-api/docs/wiki/index.md
realm-scope:      member — realm root /Users/you/acme (marker)
code-index scope: NoIndex
```

Sam asks:

> What did Priya report in ticket 1044, and what was in her order?

The wiki skill tells the agent to go one index at a time, not to search every file:

1. `acme/index.md` lists the `tickets` bucket.
2. `tickets/index.md` lists `1044-discount-code-field/index.md`.
3. That ticket links `order-5521.json`, where the order items and a `discount_code` of `null` are.

If nothing matches, the skill tells the agent to say so.


## The six buckets


Each section below has the same four parts: what the bucket is for, its real tree, the part of its `index.md` that defines the shape, and one example of what you say.


### research


Questions being investigated to back a decision. Each question is an *item*: a folder with its own `index.md`, worked in numbered stages.

```
research/
├── payment-providers/             done
│   ├── 01_raw/
│   │   ├── cardwise-docs-notes.md
│   │   ├── index.md
│   │   ├── northpay-pricing-page.md
│   │   ├── order-volume-q3.md
│   │   └── paymint-support-call.md
│   ├── 02_synthesis/
│   │   ├── comparison.md
│   │   └── index.md
│   ├── 03_presentation/
│   │   ├── index.md
│   │   └── recommendation.md
│   └── index.md
├── subscription-pricing/          active: only stage 1 so far
│   ├── 01_raw/
│   │   ├── competitor-subscriptions.md
│   │   ├── index.md
│   │   └── newsletter-poll.md
│   └── index.md
└── index.md
```

```mermaid
flowchart TD
    Raw["01_raw/<br/>sources saved as found"] -->|"each claim cites its raw note"| Syn["02_synthesis/<br/>comparison tables, open questions"]
    Syn -->|"the reasons behind the choice"| Pres["03_presentation/<br/>one-page recommendation"]
```

From `research/index.md`:

```
## Conventions

- One folder per question, named with a short kebab-case slug: `research/<slug>/`. Its `index.md` states the question, who decides, and a `status:` of `active` or `done`.
- A question moves through numbered stage folders, in order. Add a stage only when the one before it is complete:
  1. `01_raw/`: sources saved as found, such as pricing pages, documentation notes and call notes. One note per source, naming its origin and the date it was saved. Nothing is judged or summarized here.
  2. `02_synthesis/`: what the sources say. Compare them in tables, separate what they agree on from where they conflict, and end with open questions. Every claim names the raw note it comes from.
  3. `03_presentation/`: the recommendation, written for the person who decides. One page: the choice first, then the reasons, the cost of being wrong, and the next step.
- A raw note is never edited to add a judgment. Judgments go in `02_synthesis/`.
```

`payment-providers` is the finished item: the four sources in `01_raw/`, the cost comparison in `02_synthesis/`, and a one-page recommendation to use Cardwise in `03_presentation/`. `subscription-pricing` is still in stage 1, so its `index.md` says `status: active` and nothing has been compared yet.

You say:

> Save this call with Paymint's support desk as a source for payment-providers.

The conventions tell the agent to write one note in `payment-providers/01_raw/`, naming where it came from and the date, and not to put any judgment in it. Weighing Paymint against the others goes in `02_synthesis/`.

To start a new question, scaffold the item:

```sh
atomic wiki bucket doc research subscription-pricing
```

```
/Users/you/acme/research/subscription-pricing/index.md
```

It creates the item page and the first stage, and rebuilds the bucket's list:

```
research/subscription-pricing/
├── 01_raw/
│   └── index.md                 source material goes here
└── index.md                     the question; fill in type, description, tags, status
```

The item page is a stub with placeholders for `type`, `description`, `tags` and `status`, plus a `created` date. Add `02_synthesis/` and `03_presentation/` as numbered folders when the earlier stage is complete.

The bucket's rules can also become a local skill:

```sh
atomic wiki bucket skill research
```

```
/Users/you/acme/.claude/skills/research-management/SKILL.md
note: this skill loads for Claude Code sessions started at the realm root
```

`research-management` is an instruction file for sessions started at the realm root. It carries the stage rules, so the agent has them in front of it when it works on `research/`. Run `bucket skill` after you write the bucket's description, because the skill's purpose line is copied from it. Fill in its `## Stages` section from the conventions. An existing skill file is left alone.


### facts


What is true about the business: what a bag costs, when an order ships, what the return policy says. The agent looks these up instead of guessing.

```
facts/
├── company/
│   ├── brand-voice.md
│   ├── hours-and-contacts.md
│   └── index.md
├── products/
│   ├── beans.md
│   ├── brewers.md
│   ├── grinders.md
│   └── index.md
├── index.md
├── returns.md
└── shipping.md
```

`facts/` is a router that points to routers. The first level, from `facts/index.md`, lists two single pages and two folders:

```
- [Company](company/index.md) - Router for facts about Acme Coffee itself, covering support hours and contacts, and brand voice. · tags: company, router
- [Products](products/index.md) - Router for what Acme sells, split into beans, grinders and brewers. · tags: products, router
- [Returns and refunds](returns.md) - What can be returned, the time limits, and how refunds are paid and communicated. · tags: returns, refunds, policy
- [Shipping](shipping.md) - Where Acme ships, what it costs, when orders leave, and how long delivery takes. · tags: shipping, orders
```

The second level, from `facts/products/index.md`, lists the pages for each kind of product:

```
- [Beans](beans.md) - The three coffees Acme sells, with SKU, price, tasting notes, roast and supplier. · tags: products, beans, prices
- [Brewers](brewers.md) - The ceramic V60 dripper and paper filters, with SKU, price and sizes. · tags: products, brewers, prices
- [Grinders](grinders.md) - The hand grinder, with SKU, price, grind range and care. · tags: products, grinders, prices
```

From `facts/index.md`:

```
## Conventions

- `facts/` is a router. This page lists single pages (`shipping.md`, `returns.md`) and folders that are routers themselves (`products/`, `company/`). Start here, then open only the page that answers the question.
- A folder is a router when a topic has several parts. Its `index.md` lists its pages; open the one you need.
```

You say:

> What does the Ethiopia bag cost?

The conventions tell the agent to start at `facts/index.md`, open `products/index.md` because the question is about a product, then open `beans.md` only. It answers $18.50 for `ETH-250`, the 250 g bag, and names the page it used.


### tickets


Support tickets, exported from the support desk. A ticket is a single file, or a folder when it comes with attachments.

```
tickets/
├── 1044-discount-code-field/
│   ├── index.md                 the ticket
│   ├── order-5521.json          asset
│   └── screenshot.png           asset
├── 1042-checkout-timeout.md     a one-file ticket
├── 1043-refund-email.md         a one-file ticket
└── index.md
```

The shape comes from two lines of `tickets/index.md` (the whole file is in step 3):

```
- A ticket is one file, named `<number>-<short-slug>.md`, for example `1042-checkout-timeout.md`.
- A ticket with attachments is a folder with the same name. Its `index.md` is the ticket; the other files in the folder are the assets, such as screenshots and order exports. Reference an asset from the ticket with a relative link.
```

Atomic's listing includes only Markdown files and subfolders, so `screenshot.png` and `order-5521.json` do not appear in any list. The agent reaches them through the links in the ticket's `index.md`, which is why the conventions tell it to reference every asset with a relative link.

You say:

> Close ticket 1043. The fix is in `fix-refund-email`.

The conventions tell the agent to change `status` to `closed` and write the fix under **Outcome**, and not to edit what Priya said in **Report**.


### people


The customers, suppliers and teammates the business deals with. One file per person.

```
people/
├── index.md
├── lena-ortiz.md
├── maria-chen.md
└── priya-nair.md
```

From `people/index.md`:

```
## Conventions

- One file per person, named `<first>-<last>.md`.
- The body has **Who**, **How to reach**, **History** (dated, newest last) and **Tickets** or **Related** with relative links.
```

People and tickets link to each other with relative links. Ticket 1044 opens with `Reported by [Priya](../../people/priya-nair.md)`, and the end of `people/priya-nair.md` links back:

```
## Tickets

- [1043: refund email shows the order total](../tickets/1043-refund-email.md), open
- [1044: no place to enter a discount code](../tickets/1044-discount-code-field/index.md), open
```

You say:

> Who is our contact at Highland Roasters?

The agent reads `people/index.md`, finds the description of `lena-ortiz.md` ("Contact at Highland Roasters, the supplier that roasts Acme's beans"), and opens that page for how to reach her.


### images


Product photos and brand images. Files arrive from a camera with names that say nothing, so the bucket has a process that turns each one into a named, described image.

From `images/index.md`:

```
## Conventions

New images go through four steps, in order:

1. **Drop.** New files land in `01_inbox/` with their camera names. Nothing else goes in the inbox.
2. **Look.** The agent opens each file in the inbox and writes down what it shows: the subject, the angle, the background and anything readable.
3. **Name and move.** It renames each file to a short slug that says what it shows (`front.jpg`, `side.jpg`) and moves it into a type folder: `products/`, `lifestyle/` or `brand/`. Shots of the same subject go into one group folder, for example `products/ethiopia-bag/front.jpg` and `back.jpg`. Create a group folder if there is none.
4. **Describe.** Each group folder's `index.md` records a description, tags, and where the images are used, with a relative link to the page that uses them. A group is not finished until its `index.md` exists.
```

You say:

> Sort the new photos in the inbox.

The conventions tell the agent to open each file, name it, move it into a group folder and describe the group. What it finds decides where each file goes:

| File | What the agent sees | Where it goes |
|------|---------------------|---------------|
| `IMG_2291.jpg` | A close-up of the Ethiopia bag's label | `products/ethiopia-bag/label.jpg`: the same subject as an existing group, so it joins that group |
| `IMG_2305.jpg` | The front of the Colombia Huila bag | `products/colombia-bag/front.jpg`: a product photo with no group yet, so it gets a new one |

Before:

```
images/
├── 01_inbox/
│   ├── IMG_2291.jpg
│   ├── IMG_2305.jpg
│   └── index.md
└── products/
    ├── ethiopia-bag/
    │   ├── back.jpg
    │   ├── front.jpg
    │   └── index.md
    └── hand-grinder/
```

After:

```
images/
├── 01_inbox/
│   └── index.md
└── products/
    ├── colombia-bag/            new group
    │   ├── front.jpg            was 01_inbox/IMG_2305.jpg
    │   └── index.md             new, describes front.jpg
    ├── ethiopia-bag/
    │   ├── back.jpg
    │   ├── front.jpg
    │   ├── index.md             gains a row for label.jpg
    │   └── label.jpg            was 01_inbox/IMG_2291.jpg
    └── hand-grinder/
```

The group's `index.md` is step 4. This is the one for `products/ethiopia-bag/` before the new row:

```
| File | Shows |
|---|---|
| `front.jpg` | Front of the bag: "ACME COFFEE", "ETHIOPIA", "Guji, natural", "250 g" on the label |
| `back.jpg` | Back of the bag: tasting notes (blueberry jam, jasmine, lemon tea), roasted for filter, best within 6 weeks |

## Used in

- The Ethiopia product page, header image: `front.jpg`
- [Ethiopia launch email](../../../content-ideas/ethiopia-launch-email.md), header image: `front.jpg`
- Product facts: [beans](../../../facts/products/beans.md)
```

The agent reads these tables to know what each file shows and where it is used. The local skill `images-management`, made with `atomic wiki bucket skill images`, carries the four steps.


### content-ideas


Ideas for the blog and newsletter. An idea is one file with a status, and it links to everything needed to write it instead of copying it.

```
content-ideas/
├── brew-ratio-cheatsheet.md     status: published
├── ethiopia-launch-email.md     status: idea
├── grinder-dial-in-guide.md     status: drafted
└── index.md
```

From `content-ideas/index.md`:

```
## Conventions

- One file per idea, named with a short kebab-case slug.
- Frontmatter: `title`, `type` (always `Idea`), `description`, `tags`, and `status`, which is `idea`, `drafted` or `published`.
- Body sections: **Angle** (what it says and who it is for), **Needs** (a list of relative links to the facts, research and images it uses), and **Draft** (the text, once it exists).
- Facts quoted in a draft come from `facts/`, never from memory. If a fact is missing, add it to `facts/` first.
- Writing follows [brand voice](../facts/company/brand-voice.md).
```

The `Needs` list of `ethiopia-launch-email.md` is the path [the diagram above](#why-it-is-useful) follows:

```
## Needs

- Price, size and tasting notes: [beans](../facts/products/beans.md)
- Tone and sign-off: [brand voice](../facts/company/brand-voice.md)
- Photo for the header: [Ethiopia bag](../images/products/ethiopia-bag/index.md)
- Shipping line: [shipping](../facts/shipping.md)
- Maybe a mention of a future subscription: [subscription pricing](../research/subscription-pricing/index.md), still collecting sources, so do not promise one
```

You say:

> Draft the Ethiopia launch email.

The conventions tell the agent to read the idea, follow each link in **Needs**, quote prices and tasting notes from `facts/products/beans.md` instead of memory, write in the brand voice, and put the text under **Draft**. The idea's `status` then moves from `idea` to `drafted`.


## Keep it current


| You did this | Run |
|--------------|-----|
| Added a note | `atomic wiki bucket index <bucket>`, or any scan |
| Added or removed a repo in the realm | `atomic wiki scan` |
| Want to know whether the repo list is out of date | `atomic wiki stale` (changes nothing) |
| Want a new kind of note | `atomic wiki bucket add <name>` |

`atomic wiki stale` checks the repo list only. It does not check whether your notes are current.


## Keep private material private


In a realm shared with a team, new buckets are private until you share them. `atomic realm status` lists the folders that are shared, or received but not linked, and `atomic wiki bucket list` lists your buckets, private ones included. Sharing and linking are separate steps, and each shows a preview first. Keep private bucket names and purposes out of shared instructions.

See the [capture buckets reference](/reference/realm-wiki#capture-buckets) for every command, and [Share a realm](/guides/realm-sharing) to publish a bucket. For what a realm is and how it differs from a repo wiki, see [Wiki realm](/reference/realm-wiki).
