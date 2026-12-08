# Where Atomic keeps things


Atomic writes files in two places: a hidden folder inside each repository (the state root, `.atomic/` by default) and a per-user folder in your home directory (`~/.atomic/`). Knowing which is which tells you what to commit, what is already gitignored, and where to look when something is missing. `atomic where --json` prints every path for the project you are in, so you never have to build one by hand.

Here is `shop-api`, the example repo of the fictional Acme Coffee shop, at `/Users/you/acme/shop-api`, after running `atomic repo init`, `atomic wiki init --scope repo`, `atomic workflow set`, `atomic code index`, `atomic scratchpad new`, `atomic scratchpad archive`, and `atomic harness enroll claude`. The tree is real: it comes from a throwaway home directory, with the git column read from the `.gitignore` files Atomic wrote.

```
shop-api/                              the repository
├── .atomic/                           the state root
│   ├── .gitignore                     committed    ignore rules Atomic manages
│   ├── atomic.toml                    committed    project settings
│   ├── workflow-preferences.md        committed    source control, issue tracker, worktrees
│   ├── project/                       committed    follow-ups land in project/followups/
│   ├── .scratchpad/                   gitignored   working notes for tasks in progress
│   │   └── fix-refund-email/                       BRIEF.md FOLLOWUPS.md STATE.md meta.toml
│   └── .atomic-index/                 gitignored   the code graph database
│       └── atomic.db
├── .claude/
│   ├── .gitignore                     committed    ignores worktrees/
│   ├── rules/atomic                   committed    a link to .atomic/rules, where wiki pointer cards go
│   └── worktrees/                     gitignored   Claude Code's linked worktrees
├── tmp/                               gitignored   scratch space
├── docs/
│   ├── design/discount-codes.md       committed    a design, seeded by scratchpad new --purpose plan
│   └── wiki/
│       ├── AGENTS.md                  committed    steering for the wiki generator
│       └── CLAUDE.md                  committed    loads AGENTS.md with @AGENTS.md
├── .gitignore                         committed    holds the tmp/ entry
└── shop/ tests/ db/ data/             your code

~/.atomic/                             per-user, never in a repository
├── config.toml                        per-user     your preferences
├── profile.md                         per-user     facts about you that apply to every project
├── state.json                         per-user     update-check bookkeeping
├── install/ledger.json                per-user     which files Atomic wrote into each harness
├── pre-install/manifest.json          per-user     snapshot taken before the first install
└── Users-you-acme-shop-api/           per-user     the project key, built from the clone's path
    └── archive/discount-codes/2026-12-08/          a retired scratchpad: BRIEF.md SPEC.md STATE.md ...
```

`atomic repo init` printed this when it created the folder:

```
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

`ignored` lines are entries Atomic added to `.atomic/.gitignore` or the repo's `.gitignore`, so you do not write them yourself. `ok` means the entry was already there: `shop-api`'s `.gitignore` already held `.atomic/.atomic-index/`. `tmp/` and `.claude/worktrees/` are in the tree because they are ignored; the folders themselves appear when something uses them. `git status` in the finished project shows only `.atomic/`, `.claude/`, `.gitignore`, and `docs/` as new or changed.

`atomic where --json` resolved the paths in this project like so:

```json
{
  "archive": "/Users/you/.atomic/Users-you-acme-shop-api/archive",
  "branch": "main",
  "repo_root": { "path": "/Users/you/acme/shop-api", "source": "marker" },
  "reports": "/Users/you/.atomic/Users-you-acme-shop-api/reports/main",
  "reports_root": "/Users/you/.atomic/Users-you-acme-shop-api/reports",
  "state_root": "/Users/you/acme/shop-api/.atomic",
  "worktrees": ".atomic/worktrees"
}
```

Some keys are trimmed. `worktrees` is `.atomic/worktrees` from a terminal, and under OMP and Codex. Run inside a Claude Code session, the same command prints `.claude/worktrees`.


## In your repository


Atomic keeps repository state in the [state root](/reference/concepts#state-root), `.atomic/` by default.

| Path | What it is | Git |
|------|------------|-----|
| `.atomic/atomic.toml` | Project config. See [atomic.toml](/reference/atomic-toml) | Commit |
| `.atomic/workflow-preferences.md` | Project-level workflow preferences (source control, issue tracker, worktrees) | Commit |
| `.atomic/.scratchpad/<slug>/` | [Scratchpad](/reference/concepts#scratchpad): working notes for one task. Temporary and not for review | Ignored |
| `.atomic/project/followups/` | Follow-up findings from the filesystem issue tracker | Commit |
| `.atomic/worktrees/` | Linked worktrees under OMP and Codex. Claude Code uses `.claude/worktrees/` | Ignored |
| `AGENTS.md`, `CLAUDE.md` | [Steering](/reference/concepts#steering): standing instructions the agent reads. `[steering] claude` picks which files Atomic writes | Commit |
| `docs/wiki/` | The [repo wiki](/reference/concepts#repo-wiki) | Commit |

A custom state root (`ATOMIC_STATE_DIR`, `atomic state adopt`, or `state.dir` in your config) replaces `.atomic` in every path on this page. How Atomic picks one: [state root resolution order](/reference/concepts#state-root-resolution-order). `atomic state migrate` moves state out of an older `.claude` layout, and `atomic repo init` and `atomic update` run it once on their own.


## In your home directory


| Path | What it is |
|------|------------|
| `~/.atomic/config.toml` | Your personal config. Manage it with `atomic config` |
| `~/.atomic/profile.md` | Facts about you that apply across projects |
| `~/.atomic/install/ledger.json` | Which [harnesses](/reference/concepts#harness) you [enrolled](/reference/concepts#enroll). `atomic harness status` reads it |
| `~/.atomic/backups/` | Copies Atomic keeps before it replaces or discards a file |
| `~/.atomic/<project-key>/reports/<branch>/` | Session reports for a branch |
| `~/.atomic/<project-key>/archive/` | Archived scratchpad bundles |

Each clone has one `<project-key>` folder, shared by all its worktrees. Reports and archives live there so they never reach the repository.


## Scratchpad commands


| Command | Does |
|---------|------|
| `atomic scratchpad new <slug> --purpose <plan\|implement\|fix\|diagnose\|review>` | Create the bundle, or add what a new purpose needs |
| `atomic scratchpad path <slug>` | Print its location |
| `atomic scratchpad list [--archived]` | List bundles |
| `atomic scratchpad archive <slug>` | Retire a bundle |

One slug holds a whole task across phases, so later phases add to the same folder.


## Steering files


`AGENTS.md` is the steering source Atomic writes. Global steering is rendered into each harness's own global file: Claude reads `CLAUDE.md` in its config root, and OMP reads `AGENTS.md` in its profile root. Atomic rewrites only its own marked block in those files, and your text around it is kept byte for byte.

A bare `atomic install` installs into every harness it detects and prints what it found. `--harness <claude|omp|codex>` narrows it. `atomic update` only refreshes harnesses you already enrolled.


## Style


Atomic's terse reply style applies to the agent's replies in the harness. It does not change your source files, comments, or documentation, which follow your codebase's own conventions.

To see how earlier releases changed these layouts, run `atomic migrate --show-log`.
