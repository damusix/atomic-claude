# Agents and models


Atomic ships eight subagents. Commands start them; you rarely call one yourself. The builder and the reviewer are separate agents so the reviewer has not seen the builder's reasoning: it judges the code, not the story behind it.


## Who starts whom


This is what `/implement` does with them:

```mermaid
flowchart TD
    M["Your main session<br/>(/implement)"] --> I["atomic-implementer<br/>builds one checkpoint"]
    I --> R["atomic-reviewer<br/>reviews that checkpoint"]
    R -->|"changes needed: fix"| I
    R -->|"every checkpoint passes"| A["atomic-auditor<br/>checks the whole delivery once"]
    A --> D(["Done"])
```

After repeated failures on a checkpoint, `/implement` asks `atomic-strategist` for advice.


## The agents


Each agent runs in your [harness](/reference/concepts#harness), the AI coding tool Atomic is installed into.

| Agent | Job | Started by | Edits files? |
|-------|-----|------------|--------------|
| `atomic-implementer` | Writes one checkpoint or a small surgical edit, test first | `/implement` | Yes |
| `atomic-reviewer` | Reviews one diff, spec, or wiki page. Flags duplicate helpers, library drift, and premature abstractions | `/implement`, `/atomic-plan`, `/review-branch`, `atomic-verify` skill, commits | No |
| `atomic-auditor` | Checks the whole delivery once: end-to-end proof, coherence, remaining polish, commit messages, docs | `/implement` | No. Writes only an audit report when given a scratch path |
| `atomic-strategist` | Reasons through hard problems and tradeoffs | `/atomic-plan`, `/autopilot` when stuck, `/implement` after repeated failures | No |
| `atomic-investigator` | Finds where things are in the source. Optional | Any workflow that wants a cheap scout | No |
| `atomic-deslopper` | Checks one slice of code for needless complexity and dead code | `/deslop` | No. Writes only a report |
| `atomic-wiki-inferrer` | Plans a repo wiki refresh and publishes reviewed pages | `/refresh-wiki` | Yes (wiki pages) |
| `atomic-wiki-writer` | Writes one source-backed wiki page draft | `atomic-wiki-inferrer` | Only its draft |

The reviewer is told to review independently of the agent that wrote the code.


## Model and effort


Atomic's agents declare no model or effort, so each one uses your session's settings. To pick them per agent, run:

```
atomic config agents [--harness claude|omp|codex|all]
```

The command opens a form for each harness and saves your choice to `~/.atomic/config.toml`, then updates that harness's installed agent files. Leave both fields blank to remove an override. A running session keeps the old values until you restart it.

Without `--harness`, Atomic uses the harness it detects, then the only enrolled one, then asks. A non-interactive run with several candidates stops and lists them.

| Harness | Config table | Model key | Effort key | Effort levels |
|---------|--------------|-----------|------------|---------------|
| Claude Code | `[claude.agents.<name>]` | `model` | `effort` | `low`, `medium`, `high`, `xhigh`, `max` |
| OMP | `[omp.agents.<name>]` | `model` | `thinking` | `auto`, `inherit`, `off`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max` |
| Codex | `[codex.agents.<name>]` | `model` | `model_reasoning_effort` | `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`, `ultra` |

```toml
[claude.agents.atomic-implementer]
model = "claude-opus-4-8"
effort = "high"

[claude.agents.atomic-reviewer]
effort = "medium"
```

`atomic config list` then shows (captured, other keys omitted):

```
claude.agents.atomic-implementer.effort=high
claude.agents.atomic-implementer.model=claude-opus-4-8
claude.agents.atomic-reviewer.effort=medium
```

- Model is passed through to the harness, which resolves it when the session runs.
- Claude rejects an effort outside its five levels. For OMP and Codex, an unknown level warns in `atomic doctor` and is still passed through.
- Use nested tables as shown. A scalar such as `atomic-implementer = "opus"` is a config error.
- A harness you have not enrolled changes in config only; `atomic install --harness <kind>` applies it.
- Agents you add yourself are never touched, and a hand-edited Atomic agent is backed up before it is replaced.

`atomic config list` shows the active overrides. `atomic doctor` warns about an override whose harness is not enrolled or whose value looks wrong. Whether each harness honors the override at runtime is tracked in the [capability evidence](https://github.com/damusix/atomic-claude/blob/main/docs/research/harness-capability-matrix.md#agent-delivery).
