# How Atomic fits together


An AI coding tool (Claude Code, Oh My Pi, or Codex; this site calls it a *harness*) does the coding. Atomic is an add-on to it: slash commands that run a plan, build, review, and ship workflow; skills and agents the tool uses along the way; and a program, `atomic`, that gathers facts about your code, such as a wiki and a code graph, so the tool looks things up instead of guessing. This page is the map of the pieces, then a glossary of every word Atomic invents.

```mermaid
flowchart TD
    You(["You"]) -->|"requests, slash commands"| Tool["AI coding tool<br/>(harness)"]
    Tool -->|"loads"| Kit["Atomic commands,<br/>skills, agents"]
    Kit -->|"runs"| Bin["atomic program"]
    Bin -->|"writes"| Repo["Repo wiki<br/>docs/wiki/"]
    Bin -->|"builds"| Graph["Code graph"]
    Bin -->|"writes"| Realm["Realm index<br/>index.md"]
    Realm -->|"lists"| Repo
    Realm -->|"lists"| Bucket["Buckets<br/>research/"]
```

The tool reads the repo wiki and the realm index at the start of a session and queries the code graph while it works. `atomic serve` shows you the same wiki, graph, and search in a browser, and `atomic bus` lets two sessions pass messages. The [glossary](#glossary) defines each box.


## Commands, skills, and agents


These are the three kinds of file Atomic copies into your coding tool.

| | You start it by | Role | Example |
|---|-----------------|------|---------|
| [Command](/reference/commands) | Typing a slash | A workflow you choose to run | `/atomic-plan`, `/implement` |
| [Skill](/reference/skills) | Nothing; it loads when your request matches | A habit that applies on its own | "Fix this bug" loads `atomic-debug` |
| [Agent](/reference/agents) | A command or skill dispatches it | A worker with its own fresh context and one job | `atomic-reviewer` |

Commands load skills and dispatch agents. You rarely call agents yourself.


## Glossary


### harness


The AI coding tool Atomic adds to: Claude Code, Oh My Pi (OMP), or Codex. Each gets the same commands, skills, and agents in its own native format.

```text
Claude Code   ~/.claude
OMP           ~/.omp/agent
Codex         ~/.codex
```

These are the default folders where each tool keeps its files. See [harness lifecycle](/reference/harness-lifecycle).

### enroll


To tell Atomic to manage one harness. `atomic install` or `atomic harness enroll` records every file Atomic wrote there, so updates and removal touch only Atomic's files. Looking at a harness never enrolls it.

```text
$ atomic harness list
claude  /Users/you/.claude     enrolled
codex   /Users/you/.codex      discovered
omp     /Users/you/.omp/agent  discovered
```

`discovered` means a known harness location that is not enrolled yet; the folder may not exist. The paths here are Sam's home folder in the Acme Coffee example, where only Claude Code is enrolled.

### realm


A folder that holds your repositories and loose notes, so the agent can search them as one body of knowledge. Use one when your work spans several repos or you keep research next to the code. A repository inside a realm is a *member*. `atomic wiki scan` turns a folder into a realm. The examples on this page come from Acme Coffee, a fictional online coffee shop. Its realm is `~/acme`, with two member repos (`shop-api`, the backend, and `shop-web`, the storefront) and six buckets:

```text
~/acme/                the realm
├── index.md           its homepage and member list, written by atomic wiki scan
├── shop-api/          member repo, with its own .git
├── shop-web/          member repo
├── research/          bucket: questions being investigated, worked in stages
├── facts/             bucket: what is true about the business
├── tickets/           bucket: support tickets exported from the support desk
├── people/            bucket: customers, suppliers and teammates
├── images/            bucket: product photos and brand images
└── content-ideas/     bucket: ideas for the blog and newsletter
```

The tree leaves out `AGENTS.md`, `CLAUDE.md`, `.atomic/` and `.claude/`. Scanning the realm:

```text
$ atomic wiki scan
2 repos · 1 indexed · 1 pending

indexed shop-api → /Users/you/acme/shop-api/docs/wiki/index.md
pending shop-web
```

`pending` means that repo has no [repo wiki](#repo-wiki) yet: `shop-web` has none. The command also prints next steps, left out here. See [realm wiki](/reference/realm-wiki) and [Share a realm](/guides/realm-sharing).

### bucket


A folder inside a realm for loose material that is not code: research, support tickets, product photos. Atomic keeps an `index.md` in each bucket that lists what is inside, so the agent can find an item (one file or folder in the bucket) without opening every file. `atomic wiki bucket add <name>` registers a folder as a bucket and creates its `index.md`. This is the `research/` bucket of the example realm:

```text
research/
├── index.md                 purpose, conventions, and a generated list of items
├── payment-providers/       one question being investigated
└── subscription-pricing/    another
```

The lines Atomic generated in `research/index.md` for those two items:

```text
- [Payment providers](payment-providers/index.md) - Which card payment provider Acme Coffee should use for shop-api, out of Northpay, Cardwise and Paymint. · tags: payments, fees, decision
- [Subscription pricing](subscription-pricing/index.md) - Whether Acme should sell a monthly coffee subscription, and at what price. Still collecting sources. · tags: pricing, subscription
```

The text after the dash comes from the item's `description` frontmatter. [Build a knowledgebase](/guides/knowledge-base) walks through buckets.

### repo wiki


The `docs/wiki/` folder inside one repository: an index plus one page per area of the code, so a session reads a short map first instead of exploring. `/refresh-wiki` writes it.

```text
shop-api/docs/wiki/
├── index.md       read first, every session
├── checkout.md    one page per area of the code
├── payments.md
├── data-model.md
└── scan.md        raw file tree and languages
```

See [repo wiki](/reference/repo-wiki) for the generated pages of `shop-api`.

### realm wiki


The realm itself. Its root `index.md` is the homepage: it links the member repositories and the buckets. There is no separate `wiki/` folder in a realm; each member repository keeps its own [repo wiki](#repo-wiki) under `docs/wiki/`. This is the generated part of the example realm's `~/acme/index.md`:

```text
## Members

- [shop-api](shop-api/docs/wiki/index.md)
- [shop-web](shop-web/)

## Buckets

- [content-ideas](content-ideas/index.md) - Ideas for the Acme blog and newsletter, one file per idea, each linking to the facts, research and images it needs.
- [facts](facts/index.md) - Things that are true about Acme Coffee that the agent must look up rather than guess, covering shipping, returns,…
- [images](images/index.md) - Product photos and brand images, sorted from a camera inbox into type folders with a described group folder per subject.
- [people](people/index.md) - The people Acme Coffee deals with, one file per person, whether customer, supplier or team.
- [research](research/index.md) - Questions being investigated to back a decision, worked in three stages from raw sources to a one-page recommendation.
- [tickets](tickets/index.md) - Support tickets exported from the support desk, one file per ticket or one folder when a ticket has attachments.
```

Text you write in `index.md` survives a rescan. See [realm wiki](/reference/realm-wiki).

### scratchpad


A short-lived, gitignored working folder for one task, where commands leave notes for the next subagent. It lives at `<state-root>/.scratchpad/<slug>/`. Here Sam starts the discount-codes task in `shop-api`:

```text
$ atomic scratchpad new discount-codes --purpose plan
/Users/you/acme/shop-api/.atomic/.scratchpad/discount-codes
```

```text
discount-codes/
├── BRIEF.md       the short brief handed to each helper agent
├── SPEC.md        the builder's checklist, thrown away after the task
├── STATE.md       a log of each build-and-review round
├── FOLLOWUPS.md   non-blocking review findings to handle later
└── meta.toml
```

See [conventions](/reference/conventions).

### steering


The instruction file a harness loads at the start of every session: `CLAUDE.md` for Claude Code, `AGENTS.md` for OMP and Codex. Atomic writes its own marked block into the global one and never touches your text outside the block.

```text
~/.claude/CLAUDE.md
# Atomic

<atomic>

## User profile

@~/.atomic/profile.md

Personal facts (name, role, employer, projects, people) live in `~/.atomic/profile.md`; …
…
</atomic>
```

### code graph


An index of your source code: which symbols exist, what calls what, and what imports what. It is optional, and the agent queries it instead of searching text. Build it with `atomic code index`. In `shop-api`:

```text
$ atomic code index
indexing /Users/you/acme/shop-api…
indexed: 14 files, 105 nodes, 127 edges

$ atomic code callers charge_card --depth 1
function  place_order  shop/orders.py:27
function  charge_card  shop/payments.py:8
function  test_charge_card_declines_a_declined_token  tests/test_orders.py:25
function  refund_order  shop/refunds.py:21
```

`place_order`, `refund_order` and a test call `charge_card`; the `charge_card` line is the symbol you asked about. See [code intelligence](/reference/code-intel).

### signals


The facts Atomic collects about a repo without a model: file tree, languages, manifests, and lockfiles. `atomic signals scan` writes them to `docs/wiki/scan.md`, and the model then writes the repo wiki from those facts. The languages section of `shop-api`'s `scan.md`:

```text
## Languages

- Python: 305 LOC (84%), 13 files (86%)
- Markdown: 43 LOC (11%), 1 file (6%)
- TOML: 12 LOC (3%), 1 file (6%)
```

### state root


The folder where Atomic keeps repo-local state: the code index, settings, scratchpads, and follow-ups. It is `.atomic/` unless you choose otherwise. In `shop-api`, `atomic where --json` prints the resolved path:

```text
$ atomic where --json
{
  …
  "state_root": "/Users/you/acme/shop-api/.atomic",
  …
}
```

```text
shop-api/.atomic/
├── .atomic-index/     the code graph database
├── .scratchpad/       task folders
└── rules/wiki/        pointer cards for the repo wiki
```

The repo's settings file, `atomic.toml`, lives in the same folder once the repo has settings.

See [resolution order](#state-root-resolution-order).


## State root resolution order


Atomic keeps repo-local state (the code index, `atomic.toml`, scratchpads, follow-ups, wiki cards) in one folder called the [state root](#state-root). It is `.atomic/` unless you choose otherwise. The first row that answers wins:

| Order | Source | Notes |
|-------|--------|-------|
| 1 | `ATOMIC_STATE_DIR` environment variable | One process only, never saved |
| 2 | A saved choice from `atomic state adopt --dir <path>` | Shared by every worktree of the clone; `--clear` removes it |
| 3 | A folder that already holds Atomic state | A lone legacy `.claude` state folder is used in place. Two candidates stop with an error that asks you to run `atomic state adopt`. |
| 4 | `state.dir` in `~/.atomic/config.toml` | A repo-relative path such as `.config/atomic` |
| 5 | `.atomic` | The default |

Run `atomic where --json` to see the resolved path as `state_root`. To move state out of the legacy `.claude` folder, run `atomic state migrate`; `atomic repo init` and `atomic update` do this once on their own.


## Workflow preferences


Workflow preferences tell Atomic where change requests, issues, follow-ups, and worktrees go. For example, `shop-api`, whose `origin` is on GitHub, resolves like this:

```text
$ atomic workflow resolve
<workflow-preferences level='resolved'>
- source-control: github (origin)
- source-control-host: github.com (origin)
- issue-tracker: github (derived)
- worktrees: .atomic/worktrees (default)
warning: none
Read: references/source-control/github.md, references/issue-tracking/github.md, references/worktrees.md
</workflow-preferences>
```

The word in parentheses says where each value came from: `origin` (read from the `origin` remote), `default`, `derived` from another value, or the level that set it, such as `profile`. This is the output from a terminal; inside a Claude Code session the `worktrees` default is `.claude/worktrees`.

| Key | Values |
|-----|--------|
| `source-control` | `github`, `gitlab`, `bitbucket`, `codeberg`, `none` |
| `source-control-host` | The instance host, such as a GitHub Enterprise or self-hosted GitLab domain |
| `issue-tracker` | `github`, `gitlab`, `codeberg`, `linear`, `jira`, `trello`, `filesystem` |
| `issue-tracker-project` | The team, project, or board to file in |
| `worktrees` | A repo-relative path, `auto`, or `off` |

Each key is read from three levels, repo first, then realm, then profile:

| Level | Where it lives |
|-------|----------------|
| repo | `<state-root>/workflow-preferences.md` in the repository |
| realm | `<state-root>/workflow-preferences.md` at the realm root |
| profile | The `## Workflow preferences` block in `~/.atomic/profile.md` |

The first explicit line wins. Without one, Atomic infers `source-control` from the `origin` remote and `issue-tracker` from a signed-in Linear, Jira, or Trello login, else from the source-control host.

```
atomic workflow resolve [--json]
atomic workflow set <key> <value> [--level profile|realm|repo]
```

`resolve` shows each value and where it came from. `set` writes one line.


## Your work profile


`~/.atomic/profile.md` holds facts that stay true across repositories, such as your role and active projects. Install creates it with blanks like these:

```text
## Work
<volatile>
- Employer: ...
- Role: ...
- Team: ...
</volatile>
```

`/retro` may propose corrections, and you approve each one. Facts that are only true in one repository belong in that repository's wiki instead.
