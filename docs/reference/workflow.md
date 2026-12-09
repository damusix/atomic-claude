<script setup>
import SessionPlayer from '../../.vitepress/theme/SessionPlayer.vue'
import { FLOW } from '../../.vitepress/theme/flow-script'
</script>

# Plan, build, ship


Every coding agent can plan and build. Atomic makes the plan and the build readable by a person. We evolved to recognize fruit and predators, not to read text, so Atomic shows you the work as shapes: the result you get, the options side by side, the logic as a diagram. You approve that instead of a wall of prose. Then it builds the least code that does the job, and a second agent reviews every piece.

<SessionPlayer :session="FLOW" />


## Plan


```
/atomic-plan add a discount code to checkout
```

The examples on this page follow one task in `shop-api`, the example repo of the fictional Acme Coffee shop: adding a discount code (`SPRING10`) to checkout.

`/atomic-plan` sizes the task first:

```mermaid
flowchart TD
    T["Your task"] --> Z{"How big?"}
    Z -->|small| In["Short spec in the conversation"]
    Z -->|larger| D["Design in docs/design/<br/>+ SPEC.md in the scratchpad"]
    D --> Rv["Independent reviewer checks the spec"]
    Rv -->|changes requested| D
    Rv -->|PASS| Ap{"You approve?"}
    In --> Ap
    Ap -->|yes| Go["Hand off to /implement"]
    Ap -->|no| D
```

Nothing is built until you approve. What you approve is the design, written to be looked at:

| You need to judge | The design shows |
|---|---|
| What you get | The result itself: the call and its output, the request and response, the same input before and after |
| How the logic works | A diagram for branches, handoffs, and failures. An entity diagram for data. A decision table for combinations |
| Which approach | The viable approaches in one table, with benefits, costs, and the one it recommends |
| How it looks | 2 to 4 labeled variants per choice, in an HTML page you open and pick from |
| What was guessed | An `## Assumptions` list: what the agent took as true without you saying it |

The design has no function bodies or migration code. You judge behavior and tradeoffs; the agent owns the implementation.

The spec is the builder's checklist: the files the work touches, the pieces inside them, and the end-to-end check that proves it works. It is thrown away after the task. Lasting decisions stay in the design. The [scratchpad](/reference/concepts#scratchpad) is the task's private working folder.

Business rules go in `docs/business/<domain>.md`, and only when a person stated them. The design links the rules that apply.

If you are unsure about something before approving, pick the check that fits:

| You are unsure whether... | Run |
|---------------------------|-----|
| A claim is true (does the cart keep totals in integer cents?) | `/gather-evidence` |
| A decision holds up (apply `SPRING10` after rounding each line) | `/pressure-test` |
| A written plan has holes | `/challenge-swarm` |

`/atomic-plan` recommends one when it sees the need.


## Build


```
/implement <task>
/implement @<scratchpad-path>/SPEC.md
```

Use the path `/atomic-plan` printed. `/implement` splits the work into checkpoints, each a cohesive chunk. It writes a checkpoint itself when it has the context, and hands it to a fresh-context agent otherwise. Every checkpoint goes through the same loop:

```mermaid
flowchart TD
    W["Write or fix the checkpoint"] --> C{"Tests and checks pass?"}
    C -->|no| W
    C -->|yes| R{"Fresh reviewer's verdict"}
    R -->|CHANGES_REQUESTED| W
    R -->|PASS| K["Commit the checkpoint"]
    K --> N{"More checkpoints?"}
    N -->|yes| W
```

If the same problem survives two review rounds, `/implement` offers `/pressure-test`, the strategist agent, or another round.

### Less code, on purpose


Code you have to read is code you have to maintain. Before the builder writes anything, it walks these questions and stops at the first exit:

```mermaid
flowchart TD
    Q1(["Does it need to exist?"]) -->|no| S1["Skip it"]
    Q1 -->|yes| Q2(["Already in the codebase?"])
    Q2 -->|yes| S2["Reuse it"]
    Q2 -->|no| Q3(["Does an installed dependency do it?"])
    Q3 -->|yes| S3["Use the dependency"]
    Q3 -->|no| Q4(["Standard library or platform feature?"])
    Q4 -->|yes| S4["Use that"]
    Q4 -->|no| Q5(["Can it be one line?"])
    Q5 -->|yes| S5["Write the one line"]
    Q5 -->|no| S6["Write the minimum,<br/>in the repo's existing patterns"]
```

Validation, error handling, and security are never what gets cut.

The reviewer walks the same questions, and reads every comment the change adds:

| The reviewer flags | Example |
|---|---|
| Code that did not need writing | A duplicate helper, a new dependency for a few lines, an abstraction with one caller |
| Behavior that is wrong or unproven | A hidden failure, a missing test, a check result the evidence contradicts |
| Comments that mislead or say nothing | A comment that restates the next line, or describes what the code no longer does |

Findings come back one per line, each with its fix. Illustrative, from reviewing the `discount-codes` change:

```
shop/discounts.py:14: 🟡 risk: subtotal_cents * 10 / 100 returns a float, and totals are integer cents. Use //.
shop/discounts.py:9: 🔵 nit: comment restates the next line. Delete it.
```

When every checkpoint is committed, `/implement` finishes the task once:

```mermaid
flowchart TD
    E{"End-to-end check from the spec passes?"} -->|no| Fx["Fix and rerun"] --> E
    E -->|yes| Docs["Update the docs the change affects"]
    Docs --> Au{"One final audit of the whole change"}
    Au -->|fixes needed| F2["Fix, then review again"] --> Done
    Au -->|PASS| Done["Report what changed and how it was proved"]
```

The audit runs once. Its fixes go back through review, not through a second audit.

For significant work on a clean tree, `/implement` offers a [worktree](#worktrees).

### Fix a bug with a known cause


Run `/implement` with the fix, for example `/implement fix ticket 1043: the refund email shows the order total instead of the refunded amount`. It runs one checkpoint, with review, and verifies against the original failure. If the cause is unknown, ask Claude to debug it; the `atomic-debug` skill leads. If the design is open, use `/atomic-plan`.

### Hands-off


```
/autopilot <task or issue number>
```

For example, `/autopilot 12` takes GitHub issue #12, "Add a discount code to checkout", from plan to PR.

`/autopilot` plans, implements, and ships without routine approval prompts. It asks a read-only strategist for help when stuck, and stops if the blocker remains. It fixes every review finding at the step that reports it. It follows your shipping instructions, or opens a PR by default. Without a remote it keeps the verified commits locally.

### Editing by hand


Edits made outside `/implement` skip the checkpoint loop. Before you call the work done, `atomic-verify` checks the claim against fresh evidence. Before a commit, the agent's instructions tell it to get an independent review of the exact change, unless it already has one.

### Cost


Review and verification add work to every checkpoint. You can set the model and effort of each agent: see [Agents](/reference/agents#model-and-effort).


## Ship


Ask for each Git action by name. A commit request is not a push; a PR is not a merge.

```mermaid
flowchart TD
    A["You ask: commit / PR / merge"] --> I["Inspect branch, base, and uncommitted work"]
    I --> Rv{"Exact change already reviewed?"}
    Rv -->|no| Rr["Independent reviewer passes it first"] --> St
    Rv -->|yes| St["Stage only this task's changes"]
    St --> Do["Commit / push / open PR<br/>(only what you asked for)"]
    Do --> Ck["Read back the result:<br/>SHA, PR URL and state, merge result"]
```

"Pushed" comes with the remote commit; "merged" with the PR's URL and state.

### Commit and PR messages


| | Bad | Good |
|---|---|---|
| Subject | `added discount code support to the checkout route` | `feat(checkout): add discount codes` |
| PR title | `Discount codes` | `feat(checkout): add discount codes` |
| Body | File list, test plan, how it was built | Why it was needed; anything a reviewer would flag |
| Trailer | `Co-Authored-By: Claude` | none |

The PR title needs the `type:` prefix: a squash merge makes it the commit on your base branch, and release tools read only that line.

### Proof of work


Every PR shows its result:

| The change… | The PR shows |
|---|---|
| Has a visible surface (UI, docs page, terminal output) | A screenshot. A video when the change is an interaction, animation, or multi-step flow |
| Fixes something visible | **Before** and **After**, captured from the base branch and from the branch |
| Has no visible surface | The command that exercises it and its output, in a code block |

Proof goes below the PR text, one labeled line per state:

```markdown
**Before**

![POST /checkout with SPRING10 ignores the code and charges 4400](tmp/shots/checkout-before.png)

**After**

![POST /checkout with SPRING10 returns discount 440 and total 3960](tmp/shots/checkout-after.png)
```

Paths are local files. Captions say what the reader sees.

### Upload screenshots and videos


Atomic uploads the files when it opens the PR. By [host](/reference/concepts#workflow-preferences):

| Host | How media is attached |
|---|---|
| GitHub | `gh pr create --attach '<path>#<caption>'`, or `gh pr edit <number> --attach …` on an open PR. Needs a `gh` whose `gh pr create --help` lists `--attach`, and push access to the base repository. Images up to 10 MB; videos (`.mp4`, `.mov`, `.webm`) up to 10 MB on a free plan or 100 MB on a paid one |
| GitLab | `glab` cannot attach. Atomic uploads through the project uploads API and pastes the returned Markdown into the description |
| Codeberg | `tea` cannot attach. Atomic uploads to the PR's issue assets and links the returned URL |
| Bitbucket | Not supported. The image is described in text, or linked from somewhere else |

Failed upload after the PR exists → attached to that PR, not a new one. No upload available → image links left out, and you're told.


## Track what you defer


```
/follow-up <text>
/follow-up review
```

`/follow-up` records work you are postponing in your issue tracker, or in a local ledger when the tracker cannot take it. `/follow-up review` walks the stale entries so you can extend, close, or promote each one. Where items go is set by [workflow preferences](/reference/concepts#workflow-preferences).


## Learn from the session


```
/retro
/retro <focus>
```

`/retro` reviews the current session for friction and proposes changes. It applies only the ones you approve. Reviewing past sessions is opt-in. See [Retro](/reference/retro).


## Worktrees


A worktree is a second checkout on its own branch in another folder, so parallel work does not collide. Under Claude Code it defaults to `.claude/worktrees/<branch>/`. Under OMP and Codex it defaults to `<state-root>/worktrees/<branch>/`. Set the `worktrees` [preference](/reference/concepts#workflow-preferences) to another path or `off`; `atomic where --json` prints the folder in use. `/autopilot` uses a worktree, and `/cleanup` retires it after protecting uncommitted or unpushed changes.


## The scratchpad


Each task gets a scratchpad bundle that carries notes between subagents. You rarely touch it, and `atomic scratchpad` manages it (`new`, `path`, `list`, `archive`). Unresolved review findings are triaged at the end; anything deferred becomes a follow-up. File layout: [conventions](/reference/conventions).
