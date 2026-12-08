# Wiki realm


A *realm* is one folder on your machine that holds several Git repositories (its *members*) plus your own notes. `atomic wiki scan` writes an `index.md` at the top of that folder that lists everything in it, so an agent working in any one repo can find the other repos and your notes. A *bucket* is a named folder in the realm for one kind of note, such as `research/` or `tickets/`, and it gets its own generated `index.md`. Use a realm when the context you need, like tickets or research, belongs to no single repo. Every example on this page uses Acme Coffee, a fictional online coffee shop: its realm is `~/acme`.


## What a realm looks like


`acme/` is the realm. It holds two members, `shop-api` (the backend) and `shop-web` (the storefront), and six buckets. The `.git` folders inside the members are left out, and each bucket is collapsed to its name; [Build a knowledgebase](/guides/knowledge-base) shows what is inside them.

```
acme/
├── .atomic/
│   └── atomic.toml              scope = "realm"
├── .claude/
│   └── skills/                  local skills, from `atomic wiki bucket skill`
├── AGENTS.md                    tells the agent where the buckets are
├── CLAUDE.md                    loads AGENTS.md
├── index.md                     the realm's homepage
├── research/                    bucket
├── facts/                       bucket
├── tickets/                     bucket
├── people/                      bucket
├── images/                      bucket
├── content-ideas/               bucket
├── shop-api/                    member (a Git repo)
│   └── docs/wiki/index.md       the member's own repo wiki
└── shop-web/                    member (a Git repo)
```

The realm itself is the wiki. There is no `acme/wiki/` folder, and Atomic never creates one. The homepage is `acme/index.md`, and each member keeps its own [repo wiki](/reference/repo-wiki) under `docs/wiki/`.

The homepage, as `atomic wiki scan` and `atomic wiki bucket add` wrote it. Atomic rewrites the tagged regions on each scan and keeps any text you add outside them:

```
## Realm overview

Use this index to find member repos and capture buckets. Keep repository-specific documentation in the member repos.

<wiki-scan root="/Users/you/acme" generated="2026-12-08">
<repo path="shop-api" status="indexed" signals="/Users/you/acme/shop-api/docs/wiki/index.md"/>
<repo path="shop-web" status="pending"/>
</wiki-scan>

<wiki-member-list>

## Members

- [shop-api](shop-api/docs/wiki/index.md)
- [shop-web](shop-web/)

</wiki-member-list>

<wiki-buckets>
<bucket name="research" path="/Users/you/acme/research"/>
<bucket name="facts" path="/Users/you/acme/facts"/>
<bucket name="tickets" path="/Users/you/acme/tickets"/>
<bucket name="people" path="/Users/you/acme/people"/>
<bucket name="images" path="/Users/you/acme/images"/>
<bucket name="content-ideas" path="/Users/you/acme/content-ideas"/>
</wiki-buckets>

<wiki-bucket-list>

## Buckets

- [content-ideas](content-ideas/index.md) - Ideas for the Acme blog and newsletter, one file per idea, each linking to the facts, research and images it needs.
- [facts](facts/index.md) - Things that are true about Acme Coffee that the agent must look up rather than guess, covering shipping, returns,…
- [images](images/index.md) - Product photos and brand images, sorted from a camera inbox into type folders with a described group folder per subject.
- [people](people/index.md) - The people Acme Coffee deals with, one file per person, whether customer, supplier or team.
- [research](research/index.md) - Questions being investigated to back a decision, worked in three stages from raw sources to a one-page recommendation.
- [tickets](tickets/index.md) - Support tickets exported from the support desk, one file per ticket or one folder when a ticket has attachments.

</wiki-bucket-list>
```

`indexed` means the member has a repo wiki. `pending` means it does not yet; run `/refresh-wiki` inside that repo to write one.

One bucket's `index.md`, here `people/index.md`. You write the purpose and conventions; Atomic fills the list between the `<bucket-docs>` tags from each file's frontmatter:

```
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

<bucket-docs>

## Docs

- [Lena Ortiz](lena-ortiz.md) - Contact at Highland Roasters, the supplier that roasts Acme's beans. · tags: supplier
- [Maria Chen](maria-chen.md) - Frontend developer who owns shop-web, the storefront. · tags: team
- [Priya Nair](priya-nair.md) - Customer who reported the refund email bug and the missing discount code field. · tags: customer

</bucket-docs>
```


## How an agent finds a note


The agent's wiki skill tells it to read the homepage, pick a bucket, and follow one `index.md` at a time, instead of scanning every file. This is the path for ticket 1044 when the agent starts in `shop-web`.

```mermaid
flowchart TD
    Start(["Agent starts in shop-web"]) -->|"atomic where finds the realm"| Root["acme/index.md"]
    Root -->|"Members"| Wiki["shop-api/docs/wiki/index.md"]
    Root -->|"Buckets"| Bucket["tickets/index.md"]
    Bucket --> Item["1044-discount-code-field/index.md"]
    Item --> Note["order-5521.json"]
```

`atomic where` reports whether the current folder is the realm root, a member, or outside any realm. The path of each registered realm's index is also listed in the `<wikis>` block of your global steering file, a projection of `~/.atomic/wikis.md`. [Steering](/reference/concepts#steering) is the instruction file the agent reads at the start of a session.


## How this differs from a repo wiki


| | Repo wiki | Realm |
|---|-----------|-------|
| Describes | One repository | A folder of repositories and notes |
| Lives in | `<repo>/docs/wiki/` | The realm folder itself: `<realm>/index.md` |
| Written by | `/refresh-wiki`, a model pass over the code | `atomic wiki scan`, with no model pass |
| Contents | Pages about the code | Links to members and buckets, plus your notes |

The realm index links to member repos instead of copying what they document, and Atomic writes nothing into member repositories. To query symbols across members, see [Code intelligence](/reference/code-intel#realm-repositories).

To share part of a realm with a team, see [Share a realm](/guides/realm-sharing). For a walkthrough of buckets, see [Build a knowledgebase](/guides/knowledge-base).


## Scan a realm


Run the scan from inside the realm folder, or point it at one:

```sh
atomic wiki scan                      # update ./index.md (or the realm you are inside)
atomic wiki scan --root ~/acme        # update <path>/index.md
```

On the `acme` realm it prints:

```
2 repos · 1 indexed · 1 pending

indexed shop-api → /Users/you/acme/shop-api/docs/wiki/index.md
pending shop-web

NEXT STEPS
  Optional: run /refresh-wiki from inside the member repo shop-web
```

The scan:

- Finds git repositories under the root and lists them as members.
- Rebuilds the index of every bucket.
- Declares `scope = "realm"` in `<state-root>/atomic.toml`. A [state root](/reference/concepts#state-root) is where Atomic keeps per-repo or per-realm state, `.atomic/` by default.
- Registers the index in `~/.atomic/wikis.md`, so `atomic where` and [code intelligence](/reference/code-intel) can find the realm. That file now contains:

  ```
  <wikis>
  - /Users/you/acme/index.md
  </wikis>
  ```

It rewrites only its generated regions and keeps text you wrote in `index.md`. It never creates `wiki/` or runs `git init`. No model pass is involved. To write wiki pages for a member repo, run `/refresh-wiki` inside that repo.

| Command | Does |
|---------|------|
| `atomic wiki scan [--root <path>]` | Updates the index, as above. |
| `atomic wiki stale [--root <path>]` | Reports [membership drift](#membership-drift). Read-only. |
| `atomic wiki init --scope repo\|realm [--root <path>]` | Declares the scope only. Repo scope also sets up the `docs/wiki/` [steering](/reference/concepts#steering) file. A scope marker that names a different scope is reported as a conflict and left alone. |
| `atomic wiki linkify [--root <path>]` | Turns path citations in the root index, and in any existing local legacy wiki pages, into Markdown links. |
| `atomic wiki bucket add\|list\|doc\|skill\|index` | Manages [capture buckets](#capture-buckets). |

Without `--root`, a command uses the realm you are inside, otherwise the current directory.


### Choose which repos are members


By default every git repository under the root is a member. To leave out a repo that sits in a notes folder, list the repos, or the folders that hold them, under `[realm] repos` in `.atomic/atomic.toml`. This file keeps only `shop-api` as a member:

```toml
scope = "realm"

[realm]
repos = ["shop-api"]
```

The scan and `atomic wiki stale` then walk only those paths, so `atomic wiki scan` prints `1 repos · 1 indexed · 0 pending`. Entries accept globs. A bad entry prints a warning to stderr and does not stop the scan. With `repos = ["missing", "shop-api"]`, the scan prints this warning, and `atomic wiki stale` prints the same one starting `atomic wiki stale: warning:`:

```
atomic wiki scan: warning: [realm] repos entry "missing" matches nothing (realm root /Users/you/acme); fix or remove it in /Users/you/acme/.atomic/atomic.toml
```

See [`[realm] repos`](/reference/atomic-toml#realm-repos) for the matching rules.


## Membership drift


`atomic wiki stale` compares the members recorded in the index with a live walk of the realm and prints one `DRIFT` line per difference. After a scan of `acme`, it prints nothing and exits `0`. Each change below, made on its own, prints:

| Change since the last scan | `atomic wiki stale` prints |
|----------------------------|----------------------------|
| `shop-web` gets a repo wiki (`docs/wiki/index.md`) | `DRIFT status shop-web pending→indexed` |
| `[realm] repos` is narrowed to `["shop-api"]` | `DRIFT removed shop-web` |
| That setting is lifted again after a scan with it in place | `DRIFT added shop-web` |
| No scan has run yet | `DRIFT no realm index baseline` |

Paths are relative to the realm root. A repo that `[realm] repos` now excludes shows as `removed`. A member is `indexed` when it has a repo wiki and `pending` when it does not.

| Exit | Meaning |
|------|---------|
| `0` | Membership matches the index. |
| `1` | Drift, or no baseline yet: stale prints `DRIFT no realm index baseline`. |
| `2` | Error. |

The command never writes the index. Only an explicit `atomic wiki scan` does. It says nothing about whether your summaries are current: Atomic does not refresh or flag realm prose.


## Capture buckets


A bucket (also called a capture bucket) is a folder at the realm root for one kind of loose material: research, meeting notes, ticket exports, PDFs. Register it and Atomic indexes it. The only files Atomic writes inside a bucket are `index.md` files.

```sh
atomic wiki bucket add tickets     # create tickets/ with an index.md stub and register it
atomic wiki bucket list            # one line per bucket: name, a tab, then its path
```

`bucket add` prints nothing. `bucket list` on the `acme` realm prints:

```
research	/Users/you/acme/research
facts	/Users/you/acme/facts
tickets	/Users/you/acme/tickets
people	/Users/you/acme/people
images	/Users/you/acme/images
content-ideas	/Users/you/acme/content-ideas
```

`bucket add` rejects duplicate names. A name must be one directory name: no path separators, not `.` or `..`, not starting with `-`, and not `wiki` or `index.md` in any case. Where the registration goes depends on the realm:

| Realm | Registration | `bucket list` shows |
|-------|--------------|---------------------|
| Not shared | A `<bucket>` entry in the root `index.md`, and a bullet under `## Capture surfaces` in your local steering file. | Buckets in the root index. |
| Bound to a shared checkout | A private entry in `<state-root>/realm-share.toml`. Nothing shared changes. | Your private buckets and verified linked shared buckets. Received but unlinked buckets are omitted. |

In a bound realm, a new bucket stays private until you review and share it with `atomic realm share <bucket>/`. In a realm that is not shared, the bullet goes into the first of these that fits: an `AGENTS.md` or `CLAUDE.md` that already has a `## Capture surfaces` heading; a `CLAUDE.md` that does not import `@AGENTS.md`; then the file your [`[steering] claude` setting](/reference/atomic-toml) selects.

A fresh bucket's `index.md` is a stub with placeholders. This is what `atomic wiki bucket add tickets` writes:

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

Replace the placeholders with the bucket's purpose and file-naming conventions. Do not edit the `<bucket-docs>` section between the tags; the next rebuild replaces it. In a realm that is not shared, `bucket add` also adds a bullet for the bucket to the `## Capture surfaces` list in `AGENTS.md`. Each bullet starts with the placeholder `<!-- describe what this bucket is for -->`. This is the file for `acme` once each placeholder has been replaced with the bucket's description:

```
## Capture surfaces

- `/Users/you/acme/research/index.md` Questions being investigated to back a decision, worked in three stages from raw sources to a one-page recommendation.
- `/Users/you/acme/facts/index.md` Things that are true about Acme Coffee that the agent must look up rather than guess, covering shipping, returns, products and company details.
- `/Users/you/acme/tickets/index.md` Support tickets exported from the support desk, one file per ticket or one folder when a ticket has attachments.
- `/Users/you/acme/people/index.md` The people Acme Coffee deals with, one file per person, whether customer, supplier or team.
- `/Users/you/acme/images/index.md` Product photos and brand images, sorted from a camera inbox into type folders with a described group folder per subject.
- `/Users/you/acme/content-ideas/index.md` Ideas for the Acme blog and newsletter, one file per idea, each linking to the facts, research and images it needs.
```

Every verb accepts `-h`, `-help` and `--help`, prints usage, exits 0, and changes nothing.


### Items and indexes


An item is a folder: `<bucket>/<slug>/index.md` describes it, and its files live in numbered stage folders. `01_raw/` holds source material; add later stages such as `02_synthesis/` and `03_presentation/` by hand, as the `research` bucket in [Build a knowledgebase](/guides/knowledge-base#research) does.

```sh
atomic wiki bucket doc research subscription-pricing   # research/subscription-pricing/index.md + 01_raw/index.md
atomic wiki bucket index [research]                    # rebuild one bucket's indexes, or all
atomic wiki bucket skill research                      # scaffold .claude/skills/research-management/SKILL.md
```

`bucket doc` prints the path of the new `index.md`:

```
/Users/you/acme/research/subscription-pricing/index.md
```

It writes the item page and its first stage:

```
research/subscription-pricing/
├── 01_raw/
│   └── index.md
└── index.md
```

This is the item page:

```
---
title: subscription-pricing
type: <type, e.g. Research, Experiment>
description: <one-line description of this item>
tags: []
status: <e.g. active, done>
created: 2026-12-08
---

# subscription-pricing

<!-- One-paragraph lede: what this item is and why it exists. -->

<!--
  Each stage of this item is a numbered folder: 01_raw/ collects source
  material, and later stages such as 02_findings/ or 10_publish/ build on
  the one before. Every folder has an index.md whose listing atomic
  rebuilds. Delete this comment once the item is filled in.
-->

<bucket-docs>

## Docs

- [Raw](01_raw/index.md) - Source material collected for subscription-pricing

</bucket-docs>
```

- `doc` takes a slug of lowercase letters, digits and hyphens. It refuses a slug that already exists, or one that names a skipped folder (below).
- `index` also runs during every scan. It prints one `<name>: N indexed, M unindexed` line per bucket.
- `skill` writes a local skill for sessions started at the realm root. It does not share it, and leaves an existing file alone. It prints the path and a note, and on a second run `already exists: <path>`:

  ```
  /Users/you/acme/.claude/skills/research-management/SKILL.md
  note: this skill loads for Claude Code sessions started at the realm root
  ```

  The skill's `## Purpose` line is copied from the bucket's `description`, so run it after you write one.

Every folder in a bucket gets an `index.md` with a generated `<bucket-docs>` listing. Each listed file or folder reads these optional frontmatter keys:

| Key | Fallback if absent |
|-----|--------------------|
| `title` | First H1, then the file name. |
| `type` | None. |
| `description` | First line of body text. |
| `tags` | None. |
| `status` | None. |
| `created` | Stamped by `bucket doc`. |

A file with none of these keys still appears, under `### Unindexed`. After adding `call-notes.md` to `tickets/`, a plain note with no frontmatter, `atomic wiki bucket index tickets` prints `tickets: 3 indexed, 1 unindexed` and the bucket's list becomes:

```
- [1042: Checkout times out on a slow connection](1042-checkout-timeout.md) - The storefront showed an error while the payment was still going through, so the customer paid twice. · tags: checkout, storefront, bug
- [1043: Refund email shows the order total, not the amount refunded](1043-refund-email.md) - A partial refund of one damaged bag produced an email that says the whole order was refunded. · tags: refunds, email, bug
- [1044: No place to enter a discount code at checkout](1044-discount-code-field/index.md) - A customer saw the code SPRING10 in the newsletter and found no field for it at checkout, order 5521. · tags: checkout, discount, feature

### Unindexed

- [call-notes](call-notes.md) - Call Priya back about the discount code.
```

| Listing rule | Behavior |
|--------------|----------|
| Listed | Each `.md` file except `index.md`, and each subfolder. A ticket folder such as `1044-discount-code-field/` is listed as one entry, and its screenshot and export are not. |
| Order | By name. A leading number sorts by value, so `9_x` comes before `10_x`. |
| Not listed | Non-markdown files, dot-prefixed files, and OS junk such as `.DS_Store`. |
| Skipped folders | `node_modules`, `dist`, `build`, `target`, `vendor`, `tmp`, `.worktrees`, `.git`, and dot-prefixed folders: neither listed nor indexed. |
| Your text | Everything outside the `<bucket-docs>` region survives a rebuild byte for byte. |


## Realm sharing CLI


`atomic realm` publishes selected folders and files through Git. For the task walkthrough, see [Share a realm](/guides/realm-sharing). Run from the realm directory, or pass `atomic --repo <realm-root> realm <verb>`. Use realm-relative paths, and `--` before a path that starts with `-`.

| Command | Effect |
|---------|--------|
| `share [<path>...] [--remote <url>] [--branch <name>]` | Publish a reviewed snapshot, then replace your originals with symlinks. The first share needs an existing empty remote and defaults to branch `main`. Later shares reuse the bound remote and branch. |
| `join <git-url>` | Download and validate a shared realm and preview its paths. Installs no links and grants no trust. It uses the remote's default branch if that has `realm.toml`; otherwise it needs exactly one branch that does. |
| `link [<path>...]` | Review and trust the selected paths, then install their symlinks. Refuses a destination that already holds your own files. |
| `sync` | Commit declared content, then exchange commits with the remote. It never installs links. |
| `status [--json]` | Show the binding, checkout, path states and cached remote information. Does not fetch or write. |
| `unlink` | Remove Atomic's links and restore your retained originals. The binding, checkout and unpublished edits remain. |

`share` and `link` ask for confirmation in a terminal. In scripts, preview explicit paths, then approve the exact plan:

```sh
atomic realm link --dry-run research/ facts/
# Review the plan and copy the "Review digest: sha256:<hex>" line.
atomic realm link --yes --review "$digest" research/ facts/
```

| Flag | Rule |
|------|------|
| `--dry-run` | Changes nothing and prints one `Review digest: sha256:<hex>` line. |
| `--yes --review <digest>` | Applies the plan the digest covers. Use the same paths, and for a first `share` the same `--remote` and `--branch`. `--review` requires `--yes`; neither works with `--dry-run`. |

If the plan changed since the preview, Atomic refuses the digest. Preview again.

Where files live: the managed checkout, normally `~/.atomic/realms/<name>/`, holds the portable `realm.toml` and the selected content. `<state-root>/realm-share.toml` is local to your realm and records the binding, your trust, your private buckets and recovery state. A selected directory shares its new files too, subject to exclusions and Git ignore rules. A selected file shares only itself.

### Status fields


`atomic realm status --json` reports:

| Field | Meaning |
|-------|---------|
| `realm_root`, `realm_id`, `state_root` | Your realm directory, its shared identity, and its local state directory. |
| `clone_path`, `remote`, `branch`, `head` | The managed checkout, bound remote and branch, and local HEAD. |
| `paths` | Per path: `path`, `source`, `kind`, `state` and a `drift` flag. State is `linked`, `available` (received, not linked), `conflicting`, or `pending`. |
| `changes` | Checkout paths with Git `index` and `worktree` codes. `?` means untracked. |
| `conflicts` | Unmerged `source` paths and their realm `path` where mapped. |
| `cached_remote` | Last observed `head`, `ahead`, `behind`, `divergence_known` and `last_success`. Treat ahead and behind as unknown unless `divergence_known` is true. Absent before the first observation. |

### Exit codes and recovery


| Condition | Result and next step |
|-----------|----------------------|
| Success, help, or a preview | Exit `0`. A `status` report with drift or conflicts still exits `0`. |
| Interactive `share` declined | Exit `0`. `Publication cancelled.` means nothing was published. `Local cutover cancelled.` means the snapshot is published but your local originals are not yet replaced: check `status`, then rerun `share` with the same paths. |
| `link` declined, bad arguments, stale review, or failure | Exit `1`. Read the message. To approve a changed plan, run a new `--dry-run`. |
| `sync` reports a conflict | Resolve and finish the merge with `git -C <checkout>`, then run `sync` again. A network or authentication failure keeps your local commits. |
| `share` published but local replacement is pending | Rerun `share` with the same paths and flags. `sync` does not finish it. |
| The checkout has unrelated edits or unpublished commits | A new selection cannot be added until they are published. |

### Native activation and write access


Linking a team skill, command or agent is a separate approval from reading it. Trust covers updates to the units you selected from the same remote. It does not accept new units, install remote hooks, connect MCP servers or grant tool permissions. Whether a harness picks linked files up at startup depends on the harness; see [Share a realm](/guides/realm-sharing#start-a-session).

A harness can refuse to write through a link because the real file lives in the managed checkout. Preview `atomic realm link <path> --dry-run` to see the checkout path, then add it to your local settings and start a fresh session. Atomic does not change these permissions.

| Harness | Setting |
|---------|---------|
| Claude Code | `.claude/settings.local.json`: [`permissions.additionalDirectories`](https://code.claude.com/docs/en/permissions#working-directories) |
| Codex | `.codex/config.toml`: `sandbox_mode = "workspace-write"` and [`sandbox_workspace_write.writable_roots`](https://developers.openai.com/codex/config-reference) |

```json
{ "permissions": { "additionalDirectories": ["/Users/you/.atomic/realms/acme"] } }
```

```toml
sandbox_mode = "workspace-write"

[sandbox_workspace_write]
writable_roots = ["/Users/you/.atomic/realms/acme"]
```

Claude's Edit and Write tools [refuse a symlink at the final file path](https://code.claude.com/docs/en/permissions#writes-through-a-symlink) even with this setting. For a single linked file, edit the resolved target and leave the symlink.


## Older realms


If your realm has a `wiki/` folder from an earlier version, keep it or archive it like any other content folder. Atomic leaves it and its Git history alone. The first explicit `atomic wiki scan` carries your local bucket registrations over to the root `index.md`. Sharing a `wiki/` folder publishes a snapshot without its `.git`; Atomic keeps the original repository and history in a local backup, and `atomic realm unlink` can restore it.

The first scan after upgrading also adds an `index.md` to every folder of each registered bucket.
