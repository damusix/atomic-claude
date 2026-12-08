# Commands


Atomic adds these slash commands to Claude Code, OMP, and Codex. None runs on its own; pick one by the moment you are in. For how they fit together, see [Plan, build, ship](/reference/workflow). The `atomic` CLI has its own table [at the bottom](#the-atomic-binary).


## I want to... type this


### Start a project


| I want to... | Type |
|--------------|------|
| Check the steering file, wiki, and state folders, and add what is missing | `/setup-wiki` |
| Know what to do next | `/atomic-help` (add `tour` for a walkthrough) |


### Plan


| I want to... | Type |
|--------------|------|
| Turn a task into a spec I approve before anything is built | `/atomic-plan add a discount code to checkout` |
| Check a claim against primary sources (`SUPPORTED`, `UNSUPPORTED`, `MIXED`, or `INCONCLUSIVE`, with citations) | `/gather-evidence does the cart keep totals in integer cents?` |
| Have a decision questioned before I commit to it | `/pressure-test apply SPRING10 after rounding each line` |
| Have several independent expert reviewers attack a written plan | `/challenge-swarm @docs/design/discount-codes.md` |


### Build


| I want to... | Type |
|--------------|------|
| Build a task or an approved spec, with each checkpoint reviewed independently (small fixes with a known cause too) | `/implement` |
| Plan, build, and ship a task or issue without routine prompts. Opens a PR by default and merges only on request | `/autopilot 12` |
| Hand a request to subagents, for example `/with-subagents write the tests for shop/discounts.py and update the docs` | `/with-subagents [model] [instructions]` |


### Ship


To commit, push, open a PR, squash, or merge, just ask in plain words.

| I want to... | Type |
|--------------|------|
| Review the current branch against its base in one pass | `/review-branch` |
| Find the docs a change affects and update them | `/documentation` |
| Audit code for needless complexity and dead code (safe fixes only when asked) | `/deslop` |
| Remove temporary files, artifacts, or worktrees (defaults to this session) | `/cleanup` |


### Look back


| I want to... | Type |
|--------------|------|
| Review this session and get proposed improvements. See [Retros](/reference/retro) | `/retro [focus]` |
| Record work I am deferring, or triage old entries | `/follow-up cap SPRING10 at one use per customer` (`/follow-up review` for old ones) |
| File a bug or idea in my issue tracker | `/report-issue refund email shows the order total` |
| File an issue against Atomic itself on GitHub | `/report-issue-with-atomic` |


### Wikis


| I want to... | Type |
|--------------|------|
| Regenerate the repo's `docs/wiki/` pages from its source | `/refresh-wiki` |


### Get help


| I want to... | Type |
|--------------|------|
| One recommended next action | `/atomic-help` |
| A walkthrough of Atomic | `/atomic-help tour` |


## The atomic binary


The `atomic` CLI installs Atomic, builds indexes, and serves the browser view. Run `atomic <family> --help` to list a family's verbs, and `atomic <family> <verb> --help` for one verb. Run `atomic --help` for every family.

| Family | Use it to | Read more |
|--------|-----------|-----------|
| `install`, `harness` | Install Atomic into a harness and manage that install | [Install](/guides/install) |
| `config` | Read and write `~/.atomic/config.toml`. `atomic config agents` sets per-agent model and effort | [Agents](/reference/agents#model-and-effort) |
| `state` | Choose or migrate where repo state lives | [Concepts](/reference/concepts#state-root-resolution-order) |
| `workflow` | Show or set source-control, issue-tracker, and worktree preferences | [Concepts](/reference/concepts#workflow-preferences) |
| `code` | Search the code graph: definitions, callers, blast radius. Also serves it over MCP | [Code intel](/reference/code-intel) |
| `wiki`, `realm` | Scan the realm, register buckets, and share selected paths with teammates | [Wiki realm](/reference/realm-wiki) · [Sharing guide](/guides/realm-sharing) |
| `bus` | Message between agent sessions running at the same time | [Message bus](/reference/bus) |
| `repl` | Keep a Python or Node interpreter alive across calls | [REPL](/reference/repl) |
| `retro` | Export session history for `/retro` | [Retros](/reference/retro) |
| `docs` | Rebuild `index.md` listings from file frontmatter. `--check` fails CI when stale | [Index a docs folder](/reference/docs-index) |
| `serve` | Browse the wiki and code graph in your browser | [Server](/reference/serve) |
| `scratchpad` | Create, list, and archive task scratchpads | [Conventions](/reference/conventions) |
| `doctor`, `validate`, `update`, `migrate` | Check the install (25 checks), lint artifacts, update the binary, apply migrations | [Install](/guides/install) |
