# Business rules docs


## Problem


A design doc holds two kinds of statement under one heading. Some lines are rules a human decided, and some are choices the agent made while planning. Once an agent writes the design without the human present, as an unattended run does when it turns a ticket into a pull request, the reviewer cannot tell which is which. A guessed rule reads exactly like a stated one.

The design also had no place for what the agent assumed. A reviewer who was absent during planning sees the alternatives the agent weighed, and nothing about what it took as true.


## Goals / Non-goals


- Goals:
    - Give human-stated business rules their own committed home, separate from the design.
    - Make the design readable by a reviewer who was not present when it was written.
    - Let reviewers and pointer cards find the rules for a domain without a search.
- Non-goals:
    - No new CLI verb, template, or validator for business pages.
    - No migration of rules already written in existing design docs.
    - No change to the disposable spec or to how the wiki is generated from source.


## Proposed behavior


A repo keeps one page per wiki domain at `docs/business/<domain>.md`. Each line on it is a rule or invariant a human stated. The page is plain markdown that starts with a one-line `description` in YAML frontmatter.

    docs/
      business/
        billing.md     rules a human stated for the billing domain
      design/
        refund-flow.md decisions, alternatives, and assumptions for one change
      wiki/
        billing.md     current architecture, generated from source

During planning the agent reads the page for each affected domain and links the rules that apply from the design's `## Business rules` section. A rule the user states is written to the business page. A rule the agent had to guess goes under `## Assumptions` in the design, with its source and what changes if it is wrong.

A statement reaches the business page only through a human, either stated outright or confirmed from an assumption:

```mermaid
flowchart TD
    accTitle: Where a rule or decision is recorded
    accDescr: A statement goes to the business page when a human stated it, to the design's assumptions when the agent guessed it, and to the design's alternatives when the agent chose it.
    S["Statement that<br/>shapes the change"] --> H{"Did a human<br/>state it?"}
    H -->|yes| B["Business page<br/>for the domain"]
    H -->|no| G{"Is it a guess about<br/>what the business wants?"}
    G -->|yes| A["Design: Assumptions"]
    G -->|no| D["Design: Alternatives<br/>and tradeoffs"]
    A -->|human confirms| B
```


## Business rules


- None. This repo has no `docs/business/` page yet.


## Assumptions


- The `Business` category comes first on a pointer card, because a rule constrains every change in the domain. Source: the author's judgment. If wrong, only the category order in `repo-output.md` changes.
- The wiki writer does not read business pages. Source: the wiki describes what the source does, and rules are not derivable from source. If wrong, `repo.md` gains a dispatch input.


## Design


The change is prompt and template text. No Go behavior changes.

| Surface | Change |
|---------|--------|
| `context/rules/business/stated-rules.md` | New path-scoped rule on `docs/business/**`: record only what a human stated, report conflicts, keep one page per domain. |
| `context/AGENTS.md` | Names `docs/business/<domain>.md` under "Where things live". |
| `atomic template design-doc` | `## Business rules` links to the business page. A new `## Assumptions` section follows it. |
| `/atomic-plan` | Reads the affected business pages and routes stated rules and guesses to their homes. |
| `atomic-reviewer` | Checks a diff against the domain's business page, and treats an added rule without a human source as an inferred rule. Spec review checks the same pages and the design's assumptions. |
| Pointer cards | A `Business` category links `docs/business/<domain>.md` when the file exists. An incremental refresh re-emits the card of a domain whose business page was added or removed, without re-dispatching its writer. |
| `/setup-wiki` | Proposes `docs/business/` next to `docs/design/`. |

The path-scoped rule carries the authorship constraint on harnesses that deliver path-scoped rules, where it loads in any session or subagent that touches a business page, including ones that never ran `/atomic-plan`. On a harness without that delivery, such as Codex, the `context/AGENTS.md` row carries the constraint.


## Alternatives and tradeoffs


| Approach | Benefits | Costs or risks |
|----------|----------|----------------|
| Keep rules in the design's `## Business rules` section | No new folder | A stated rule and a guessed one look the same, and rules scatter across one design per change |
| Delete the design after the build and keep only wiki and business pages | Fewer committed files | An unattended run's decisions survive only in the diff, so the reviewer has nothing to read at the design level |
| Separate business pages, durable design with assumptions (chosen) | Each file has one meaning: stated by a human, chosen by the agent, or generated from source | One more folder to keep current |

The chosen design costs a folder and buys a reliable reading of each line. The reviewer reads the design diff to judge intent and treats any change under `docs/business/` as a claim that a human said something.


## Open decisions


- None.
