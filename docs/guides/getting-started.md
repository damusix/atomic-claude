# Run your first task


This page walks one task through Atomic from start to finish: prepare a repo once, plan the task, approve the plan, let the agent build it in reviewed pieces, then open a pull request. After each step you see what the agent should print, so you can tell whether it is working. The example is `shop-api`, the Python backend of a fictional online coffee shop, Acme Coffee, and the task is "add a discount code to checkout".

You need [Atomic installed](./install.md) and a Git repo open in your coding tool (Claude Code, OMP, or Codex). The commands are the same in every tool. The examples run in `shop-api` (`cd ~/acme/shop-api`, which is `/Users/you/acme/shop-api` in the output); your own repo takes its place.

Outputs marked *Illustrative* show the structure the command asks the agent for; the wording from your agent will differ. Outputs marked *Real* were captured from the `atomic` program.

Stuck at any point? Ask `/atomic-help`. It reads your git state and answers with one next step:

```text
/atomic-help I have a plan approved and don't know what to run.
```

```text
recommend: /implement @.atomic/.scratchpad/discount-codes/SPEC.md
why: the spec passed review and no commits exist on this branch yet
```

*Illustrative.* The reply is these two lines, or one clarifying question when your intent is unclear.


## Step 1: Set up the repo


Run this once per repo:

```text
/setup-wiki
/refresh-wiki
```

`/setup-wiki` checks the repo for what Atomic expects and proposes only what is missing. Its instructions tell the agent not to overwrite a file and not to commit. You see a numbered list and choose which to apply:

```text
setup: fresh repo (no conventions found)

1. Run `atomic repo init`: create .atomic/ and the ignore rules for scratch files, worktrees, tmp/
2. Draft AGENTS.md from the README and manifests
3. Create docs/design/ and docs/business/
4. Run `atomic wiki init --scope repo`: create the steering file for the wiki

Apply which? (indices, ranges, all, none, all except N)
> all
```

*Illustrative.* Item 1 runs a real command. Its output:

```text
$ atomic repo init
created  .atomic/.scratchpad/
created  .atomic/project/
created  .atomic/.scratchpad/ ignored
ok       .atomic/.atomic-index/ ignored
created  .atomic/project/doc-surfaces.md ignored
created  tmp/ ignored
created  .atomic/worktrees/ ignored
created  .claude/worktrees/ ignored
created  .atomic/atomic.toml scope="repo"
card link: created /Users/you/acme/shop-api/.claude/rules/atomic
```

*Real.* `ok` marks an ignore entry that was already in `.gitignore`. The last line links `.claude/rules/atomic` to `.atomic/rules`, where the wiki writes its pointer cards for Claude Code. `.atomic/` is the [state root](/reference/concepts#state-root): the folder where Atomic keeps this repo's index, settings, and task scratch space. The agent also drafts a project [steering](/reference/concepts#steering) file (`AGENTS.md`, plus a `CLAUDE.md` loader for Claude Code): the instructions your tool reads at the start of each session.

`/refresh-wiki` then writes the [repo wiki](/reference/concepts#repo-wiki): a small set of Markdown pages under `docs/wiki/` that map the repo, so later sessions answer from the map instead of guessing. It first runs a scan with no model involved, then an agent writes the pages from those facts:

```text
docs/wiki/
├── index.md        what shop-api is, plus a table of its domains
├── checkout.md     one page per domain: what it does, where the code lives
├── payments.md
├── data-model.md
├── scan.md         the raw scan: file tree, languages, manifests
├── AGENTS.md       hints you can edit to steer the wiki writer
└── CLAUDE.md

.atomic/rules/wiki/
├── checkout.md     pointer cards: "touching these files? read docs/wiki/checkout.md"
├── payments.md
└── data-model.md
```

*Illustrative for `index.md`, the domain pages, and the cards, which a model writes. Real for `scan.md`, `AGENTS.md`, and `CLAUDE.md`.* This is the real `scan.md` for `shop-api`:

```text
# Deterministic signals

## Tree

├── .atomic/ (2)
│   ├── .gitignore (97d198a, 4L, 113ch, 113B)
│   └── atomic.toml (23bc3bf, 1L, 15ch, 15B)
├── .claude/ (2)
│   ├── rules/ (1)
│   │   └── atomic
│   └── .gitignore (9ebf88f, 2L, 74ch, 74B)
├── data/ (1)
│   └── stock.csv (978d38f, 7L, 207ch, 207B)
├── db/ (1)
│   └── schema.sql (f1d7d18, 44L, 1530ch, 1530B)
├── shop/ (10)
│   ├── __init__.py (e0ea7e6, 1L, 64ch, 64B)
│   ├── app.py (28f5b82, 31L, 851ch, 851B)
│   ├── catalog.py (b2f3528, 17L, 367ch, 367B)
│   ├── cli.py (7dd9e93, 22L, 741ch, 741B)
│   ├── db.py (8f9b7e9, 66L, 2473ch, 2473B)
│   ├── money.py (979fb3c, 7L, 226ch, 226B)
│   ├── orders.py (880d597, 36L, 1060ch, 1060B)
│   ├── payments.py (389b65a, 17L, 634ch, 634B)
│   ├── refunds.py (0e4ba73, 31L, 1163ch, 1163B)
│   └── stock.py (02ac644, 20L, 524ch, 524B)
├── tests/ (3)
│   ├── __init__.py (e3b0c44, 0L, 0ch, 0B)
│   ├── test_orders.py (aaf5369, 31L, 1178ch, 1178B)
│   └── test_refunds.py (c16fa73, 26L, 984ch, 984B)
├── .gitignore (9df84ad, 3L, 41ch, 41B)
├── README.md (a94fb49, 43L, 1241ch, 1241B)
└── pyproject.toml (b764c24, 12L, 267ch, 267B)

## Manifests

- pyproject.toml: name=shop-api, version=0.1.0

## Languages

- Python: 305 LOC (84%), 13 files (81%)
- Markdown: 43 LOC (11%), 1 file (6%)
- TOML: 13 LOC (3%), 2 files (12%)
```

Commit the wiki files. In Claude Code, touching a file in a domain loads its card; in other tools, open the index and the page yourself. [Repo wiki](/reference/repo-wiki) shows a full generated page and how to steer it.


## Step 2: Plan the task


```text
/atomic-plan add a discount code to checkout
```

`/atomic-plan` sizes the task, researches the code, and writes a design. Nothing is built yet. You should see a summary like this:

```text
Size: non-trivial (touches the order total and the POST /checkout response) → full plan

Design: docs/design/discount-codes.md
Spec:   .atomic/.scratchpad/discount-codes/SPEC.md   (working copy, not committed)

What you get
  POST /checkout {"customer_id": 7, "card_token": "tok_visa", "code": "SPRING10"}
  → 201 {"order_id": 5522, "subtotal": 4400, "discount": 440, "total": 3960}
  → 422 {"error": "unknown_code"}

How it works
  place_order in shop/orders.py gets a discount_cents step between cart_total and
  charge_card, so the card is charged the discounted total.

Approaches
| Approach                       | Benefit               | Cost                | Pick |
|--------------------------------|-----------------------|---------------------|------|
| A. Codes in shop/discounts.py  | no migration          | redeploy per change | yes  |
| B. Codes in a table            | change without deploy | one migration       |      |

Assumptions
- Codes are case-insensitive (you did not say; I guessed)
- One code per order, taken off the cart total

Spec review: VERDICT: PASS
```

*Illustrative.* This is what you approve: the result you get, the approaches side by side, and the guesses it made. Read the `Assumptions` list first; it is where a wrong guess hides. [Plan, build, ship](/reference/workflow#plan) lists what a design contains.

The command ends by asking for your approval:

```text
Plan ready. Approve, or tell me what to change.
Next: /implement @.atomic/.scratchpad/discount-codes/SPEC.md
```

*Illustrative.* If something is wrong, say so in plain words and the agent revises the design and spec. If you are unsure a claim is true, run `/gather-evidence`; to test a decision, run `/pressure-test`.


## Step 3: Build it


Give `/implement` the spec path that `/atomic-plan` printed:

```text
/implement @.atomic/.scratchpad/discount-codes/SPEC.md
```

`/implement` splits the work into checkpoints. For each one it writes a failing test, makes it pass, and has a separate reviewer agent check the change before it is committed:

```mermaid
flowchart TD
    W["Write the failing test,<br/>then the code"] --> C{"Checks pass?"}
    C -->|no| W
    C -->|yes| R{"Reviewer verdict"}
    R -->|CHANGES_REQUESTED| W
    R -->|PASS| K["Commit the checkpoint"]
```

You should see progress like this, one block per checkpoint:

```text
Checkpoints
  1. Code lookup and discount_cents     shop/discounts.py
  2. Apply a code in place_order        shop/orders.py, shop/app.py
  3. Reject unknown codes with 422      shop/app.py
End-to-end check: POST /checkout with SPRING10 on a 4400-cent cart returns total 3960

Checkpoint 1
  red:      test_spring10_takes_ten_percent_off fails (no discounts module yet)
  green:    python3 -m unittest tests.test_discounts passes
  reviewer: CHANGES_REQUESTED
            shop/discounts.py:14: 🟡 risk: subtotal_cents * 10 / 100 returns a float, and totals are integer cents. Use //.
  fix:      use integer division; python3 -m unittest tests.test_discounts passes
  reviewer: VERDICT: PASS
  commit:   a1b2c3d add discount code lookup
```

*Illustrative.* The line to look for is `VERDICT: PASS` before every commit. A finding reads `path:line: marker severity: problem. fix.` with 🔴 for a bug, 🟡 for a risk, 🔵 for a nit, and ❓ for a question. When all checkpoints pass, the agent runs the end-to-end check from the spec, updates affected docs, runs one final audit, and reports:

```text
Done: 3 checkpoints, 3 commits on discount-codes
End-to-end: POST /checkout with SPRING10 → total 3960 ✔
Docs updated: docs/wiki/checkout.md
Final audit: VERDICT: PASS
Spec discarded; design kept at docs/design/discount-codes.md
```

*Illustrative.* To have a reviewer check the whole branch before it ships, run `/review-branch`. It reads the committed diff once and ends with the reviewer's verdict, plus `suggested next step: Ask to open a PR or merge into main.` on `PASS`.


## Step 4: Open a pull request


Ask the agent in plain words:

```text
Open a pull request.
```

Pull requests and issues go to the host of your `origin` remote. See what this repo resolved to:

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

*Real*, from a terminal. Inside a Claude Code session the `worktrees` line reads `.claude/worktrees`. To change a value, set it at the level it belongs to:

```bash
atomic workflow set issue-tracker linear --level repo
```

The [workflow preferences](/reference/concepts#workflow-preferences) list the keys and levels.

To skip the approval gates, give `/autopilot` a task or an issue number, for example `/autopilot 12` for `shop-api` issue #12, "Add a discount code to checkout". It plans, builds, and opens a pull request without routine prompts. [Plan, build, ship](/reference/workflow) covers both paths.


## Claude Code: output style


Under Claude Code, `atomic install` also turns on the Atomic output style: short replies that lead with the answer. Ask any question to see it. The style loads at session start, so run `/clear` or open a new session if you installed mid-session. `atomic doctor` also reports it.

| Goal | How |
|---|---|
| Use another style in one project | `/config`, then **Output style**. This writes `.claude/settings.local.json`, which Atomic never overwrites. |
| Stop Atomic from setting the style | `atomic config set output_style.seed false` |

Deleting the key does not work; the session-start hook writes it back. A project-level install (`atomic claude install --target ./.claude`) does not set it.


## Keeping Atomic current


Run `atomic update`, or see the [upgrade guide](./upgrades/) for your version.


## Where to go next


- [How Atomic fits together](/reference/concepts): the map and the glossary.
- [Plan, build, ship](/reference/workflow): plan, implement, diagnose, and ship in detail.
- [Commands](/reference/commands), [skills](/reference/skills), [agents](/reference/agents): the full tables.
- [Build a knowledgebase](/guides/knowledge-base): extend a folder of repos into a wiki that also holds tickets, research, and notes.
