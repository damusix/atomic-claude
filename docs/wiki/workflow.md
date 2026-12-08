---
type: Domain
description: How Atomic plans, verifies, reviews, ships, and retires work.
tags: [agents, artifacts, lifecycle]
---

# Workflow


## What it does


Atomic's commands describe the work an agent does and where it needs independent review or user authorization. They ship as Markdown. The runtime does not enforce how an agent follows them.

## How it works


The final audit checks the delivered result after independent checkpoint reviews.

```mermaid
flowchart LR
    P["Plan the outcome"] --> I["Implement and review checkpoints"]
    I --> V["Verify, scan, and update docs"]
    V --> S["Audit and accept baseline"]
    S --> G["Ship if authorized"]
```

- `/atomic-plan` records the visible outcome, what is out of scope, and the proof for the whole task. It chooses evidence gathering for a factual claim, a pressure test for a decision, or a challenge swarm for a written plan. Separate challenger and respondent agents can run a challenge when requested.
- Full plans keep decisions in `docs/design/` and the working spec in the task scratchpad. The spec links to design flows and is discarded only after the end result and review are accepted.
- `/implement` can write directly or delegate. A checkpoint commits only on a fresh reviewer's `PASS`. Unknown causes go to `atomic-debug`; a known, small fix can proceed as one checkpoint.
- `/autopilot` uses the same gates, fixes every finding, and consults a strategist when stuck. It defaults to a PR when a remote is configured; merging or rewriting published history needs explicit authorization.
- `/cleanup` defaults to the work done in the session or its current worktree. It archives scratchpads before removing a selected worktree and preserves dirty or unpushed work. `/retro` examines the current session; historical drift checks are opt-in.

## Start here


| Source | Responsibility |
|---|---|
| [`context/commands/atomic-plan.md`](../../context/commands/atomic-plan.md) | Planning routes, end-result proof, and spec review. |
| [`context/commands/implement.md`](../../context/commands/implement.md) | Checkpoint review, final audit, and source scan. |
| [`context/skills/atomic-planning/SKILL.md`](../../context/skills/atomic-planning/SKILL.md) | Planning method selection and references. |
| [`context/skills/atomic-git-discipline/references/shipping.md`](../../context/skills/atomic-git-discipline/references/shipping.md) | On-demand actions for commit, push, PR, merge, and squash. |
| [`context/commands/retro.md`](../../context/commands/retro.md) | Session retrospectives and optional historical evidence. |
| [`context/skills/atomic-retro/SKILL.md`](../../context/skills/atomic-retro/SKILL.md) | Retrospective scope and findings. |
| [`context/commands/cleanup.md`](../../context/commands/cleanup.md) | Scope and guards for artifact and worktree removal. |
| [`atomic/cmd/atomic/cmd_scratchpad.go`](../../atomic/cmd/atomic/cmd_scratchpad.go) | Scratchpad creation, listing, and archive. |
| [`atomic/cmd/atomic/cmd_retro.go`](../../atomic/cmd/atomic/cmd_retro.go) | Extraction when the user asks for cross-session retro evidence. |

## Coupling


The docs step uses a scratch scan and the task diff to find affected pages and rules. Accept the baseline only after review. `/refresh-wiki` also supports an on-demand repo refresh. Edit bundled prompts in `context/`.

## Contracts moved from the public pages


Public pages state the user-facing behavior. These are the mechanics behind it.

| Contract | Detail | Source |
|---|---|---|
| Scratchpad writes | Only the orchestrator writes the bundle. Subagents read `BRIEF.md` and the spec and report back. `BRIEF.md` is overwritten each iteration, `STATE.md` is append-only (one entry per iteration plus the loop's base SHA, which scopes the finalize wiki refresh to this task), and `FOLLOWUPS.md` takes `F-1`, `F-2`, … entries after any reviewer pass with findings. Closed entries stay, marked with the iteration and commit. There is no `GOAL.md` or `PLAN.md`; the spec serves. | [`cmd_scratchpad.go`](../../atomic/cmd/atomic/cmd_scratchpad.go), [`context/commands/implement.md`](../../context/commands/implement.md) |
| Deferred findings | At the end the ledger is triaged. A deferred finding becomes `<state-root>/project/followups/<id>.md`, committed and loaded into later sessions. | `implement.md` |
| Review gates | The reviewer gets the task-only checkpoint patch. A checkpoint commits only on `PASS`; `CHANGES_REQUESTED` starts another round with blocking findings as focus. The same signal for two rounds offers `/pressure-test`, the strategist, or continue. Outside Autopilot only explicitly advisory polish may wait; Autopilot fixes every finding at the gate that reports it. | `implement.md`, `autopilot.md` |
| Audit and baseline | Scan and diff before the docs update, so the final audit sees the doc changes. The audit runs once. If audit fixes change scope, rescan against the original baseline, checkpoint-review the fixes without rerunning the audit, and accept the new scan only after the required docs pass review. Ad-hoc source and prompt commits follow the same documentation and baseline rules. | `implement.md` |
| Direct edits | Outside an implementation command, `atomic-verify` gates a completion claim and an independent `atomic-reviewer` must pass the exact task-only patch before commit unless it already has. | `context/skills/atomic-verify` |
| Spec sections | Full specs carry `## Change tree`, `## Outline`, `## Flows` (links to design flows plus uncovered ones), and `## End-to-end proof`; the reviewer walks the delivered work against the outline. | `atomic-plan.md` |
| Business rules | `docs/business/<domain>.md` gains a rule only when a human stated it; the design records agent assumptions under `## Assumptions`. | `atomic-plan.md` |
| Worktree default | `config.WorktreeDir`: `off` verbatim; absolute as-is; relative joined to the repo root; else `.claude/worktrees` under Claude and `<state-root>/worktrees` elsewhere. `/implement` offers isolation for significant work on a clean tree. | [`docs/wiki/config.md`](config.md) |
| Agent overrides | `atomic config agents` writes `[<harness>.agents.<name>]`, then converges each enrolled edited harness through the `atomic harness repair` lifecycle (lifecycle lock, journal, ledger digest of the written bytes). A manually edited managed agent is backed up under `~/.atomic/backups/<operation>/`. A legacy unadopted Claude install is re-patched in place. Doctor category 9 (`config`) warns on unenrolled, `unsupported`, or malformed overrides. Delivery evidence: [`docs/research/harness-capability-matrix.md`](../research/harness-capability-matrix.md#agent-delivery). | [`docs/wiki/config.md`](config.md), [`docs/wiki/harness.md`](harness.md) |
| Output style | The shipped style is [`context/output-styles/atomic.md`](../../context/output-styles/atomic.md): a short voice paragraph, the answer pattern, and a ten-route format table. `keep-coding-instructions: true`. Seeding: `SeedOutputStyleInDir`, user-level `~/.claude` only, gated by `output_style.seed`, no seeded-once marker. | [`docs/wiki/config.md`](config.md), [`docs/wiki/bundle.md`](bundle.md) |
