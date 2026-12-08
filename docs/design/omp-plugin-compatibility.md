# Multi-harness Atomic distribution


## Problem


Atomic authors one configuration corpus under `context/`, but the current bundle and lifecycle target Claude Code directly. `bundlemirror` recognizes one exact `CLAUDE.md` source, `claudeinstall` owns every install decision, repository state follows harness fingerprints, and the wiki registry lives inside the Claude global file. An OMP or Codex installation therefore inherits Claude paths and behavior or receives only part of Atomic.

The feature must preserve one authored policy and workflow corpus while delivering each harness through its native steering, artifact, configuration, and lifecycle surfaces. Existing user guidance, profile data, wiki registrations, model choices, disabled integrations, and repository state remain authoritative throughout migration and uninstall.

Three more places treat Claude's conventions as the common case. Repository and realm state lives under `.claude/`. Agents carry Claude-shaped model and tool policy, and only Claude can apply a user's model choice. Nothing tells Atomic which harness is running, so verbs that must act on the active harness hard-code `~/.claude`. This design moves state to a harness-neutral `.atomic/`, lets a user override each agent's model and effort on every harness, and orients from the environment each harness sets. The workflow choices that vary by user (source control, issue tracker, follow-ups, worktree placement) are in `docs/design/workflow-preferences.md`.

One steering source produces native files without turning instructions into rules:

```mermaid
flowchart LR
    accTitle: Atomic artifact projection across harnesses
    accDescr: Canonical steering, profile, wiki, and output-style sources flow through one renderer into native Claude, OMP, and Codex steering files.
    %% Source: Architecture defined by this design.
    SRC["context/AGENTS.md"] --> R["Atomic renderer"]
    PROFILE["~/.atomic/profile.md"] --> R
    WIKIS["~/.atomic/wikis.md"] --> R
    STYLE["output-styles/atomic.md body"] --> R
    R --> CG["Claude ~/.claude/CLAUDE.md direct"]
    R --> RA["Repository and realm AGENTS.md"]
    RA --> RCL["Repository and realm CLAUDE.md @ reference"]
    R --> OA["OMP AGENTS.md plus style"]
    R --> CX["Codex AGENTS.md"]
```

The existing system already supplies reusable mechanics. `artifacts.Load` enumerates the canonical corpus and hashes rendered artifacts (`atomic/internal/artifacts/catalog.go`), `claudeinstall` separates planning from application and compares exact bytes (`atomic/internal/claudeinstall/install.go:116-240`), the wiki package rejects malformed managed regions (`atomic/internal/wiki/registry.go:17-42`), and config path helpers keep user state under `~/.atomic` (`atomic/internal/config/paths.go:8-52`). The design extends those invariants rather than preserving Claude as the common denominator.


## Goals / Non-goals


- Goals:
  - Make `context/AGENTS.md` the sole authored global steering source, remove the global-source `context/CLAUDE.md`, render directly into Claude's `~/.claude/CLAUDE.md`, and use thin `CLAUDE.md` references only beside repository and realm `AGENTS.md` files.
  - Deliver the OMP artifacts the capability record proved discovery for — the generated extension module, commands, and skills under the profile agent root — plus a profile `AGENTS.md` composed from Atomic steering, with its `@` imports, followed by the output-style body. The generated package is Atomic's corpus store; package install, registration, agent discovery, and output-style selection are unsupported on the tested version and reported as such.
  - Keep commands, agents, skills, actual path-scoped rules, session behavior, and model preferences native to each supported harness.
  - Track explicit target enrollment, physical resource ownership, shared visibility, desired generations, interruption recovery, and safe target uninstall.
  - Keep repository and realm state in one harness-neutral tree, `.atomic/` by default, at a location the user can change, and migrate existing `.claude/` state into it.
  - Orient from the environment each harness sets, with an explicit `--harness` flag where a verb takes one. No Atomic-defined variable selects a harness.
  - Let the user override every Atomic agent's model and effort on every harness, with no tool restriction in any agent.
  - Deliver Atomic's agents to the native agent location of each harness that reads one.
  - Deliver session context (orientation and resolved workflow preferences) on every harness.
  - Preserve unowned prose and authoritative profile/wiki data through migration and target removal.
  - Prove the adapter boundary with an offline Codex agent projection before OMP release, then add Codex runtime support as a separate milestone.
- Non-goals:
  - A universal workflow interpreter or a common runtime tool API.
  - Separate authored Claude, OMP, and Codex prompt trees.
  - Treating global steering or output style as a rule.
  - Choosing a provider or model for the user. Atomic stores and relays the user's choice.
  - Restricting an agent's tools. Write scope is stated as instruction, not enforced by a tool allowlist.
  - Publishing the generated OMP package to a registry in the first milestone.
  - Windows support.


## Approaches


| # | Approach | Pros | Cons |
|---|----------|------|------|
| A | Use each harness's Claude compatibility behavior | Small installer change; current files remain in place | OMP does not import the complete Claude agent and lifecycle surface; keeps Claude directories authoritative |
| B | Maintain one authored tree per harness | Native files are easy to inspect | Workflow prose, rules, and fixes drift across trees; every change requires synchronized edits |
| C | Build a universal semantic workflow model | Can target structurally different runtimes | Introduces a second language for existing prompts; overstates what tool calls, hooks, permissions, and rules share |
| D | Canonical instruction bodies with narrow native adapters | One authored corpus; native delivery; direct reuse of current planning, hashing, block, and settings primitives | Requires explicit capability evidence and per-adapter lifecycle code |


## Recommendation


Use approach D. Keep authored instruction bodies in `context/`, render them once, and let each adapter own only native envelopes, discovery, configuration, and lifecycle operations. The exact `CLAUDE.md` bundle predicate (`bundlespec.MatchesRule`) and the harness-dependent state resolver (`config.stateRoot` and its fingerprint ladder) were the first boundaries to replace.

### Steering composition


`context/AGENTS.md` contains the current Atomic contract, and the global-source `context/CLAUDE.md` is removed. The Claude adapter renders the contract directly into `~/.claude/CLAUDE.md`; it does not create or reference a global `~/.claude/AGENTS.md`. Repository roots and nested realm scopes use shared `AGENTS.md` files with adjacent thin `CLAUDE.md` references.

The renderer captures canonical steering, `~/.atomic/profile.md`, and the byte-preserving `<wikis>` registry at `~/.atomic/wikis.md` under one generation. Claude receives direct global steering plus repository and realm loaders. OMP receives an `AGENTS.md` containing that rendered steering with its `@` imports, one blank line, and the output-style body after parsed YAML frontmatter is removed. Codex receives a native materialization within its documented instruction surface.

Global steering and output style are never rules. Only actual scoped rule bodies enter the rule pipeline.

### Native vocabulary

Canonical commands name behaviors: "dispatch `atomic-reviewer` in a fresh context", "ask the user", "enter the worktree", "listen in the background". Each adapter appends a short paragraph to the steering it renders that names the native tool for every behavior it has proven. For Claude Code that is the Agent tool with `subagent_type` set to the agent's name (an omitted one falls to a general-purpose agent without the agent's skills), the question tool, the worktree-entry tool, and the background-listener tool with its timeout (capped at 30 minutes, re-armed on each expiry notice) and stop tool. OMP and Codex add a name only when a capability row proves it. The paragraph is adapter output with a golden file, sits inside the Atomic-owned block, and carries tool names only, never policy. The canonical corpus stays harness-neutral and expands once.

### Rule model and scope semantics


Atomic keeps the existing Markdown rule files as authored source, but parses each one into a harness-neutral `RuleRecord` before projection. This is a narrow data model for scope and identity, not a second prompt language.

| Field | Contract |
|---|---|
| `id` | Stable producer-qualified ID: `shipped:<source-relative-path>` or `wiki:<project-key>:<domain>` |
| `class` | `shipped` for `context/rules/**`; `wiki-pointer` for repository-refresh-generated domain cards |
| `source` | Source path, producer, and source digest; no checkout-specific absolute path |
| `base_kind` | Scope anchor such as `repository-root`; never an absolute runtime path |
| `include` | Ordered positive globs from `paths:`; empty is invalid for a scoped rule |
| `body` | Frontmatter-free Markdown bytes |
| `projection` | Target, enforcement tier, projection digest, and native resource identity |

`context/rules/**` remains Claude-compatible source syntax. The parser accepts only the documented `paths:` key for these rules; unknown scope metadata fails validation instead of being silently dropped. It normalizes separators to `/` and rejects absolute and parent-escaping patterns without needing a checkout.

At projection or match time, Atomic creates a `RuleInstance` that binds one immutable `RuleRecord` to a project key and an absolute, symlink-resolved base selected by `base_kind`. Candidate paths resolve through that instance. The `RuleRecord` ID and source digest stay identical when the same shipped rule is used in two repositories or worktrees; only instance identity and runtime base differ. Matching supplies every overlapping rule in stable `RuleRecord.id` order. Filesystem case behavior is recorded by CP0 and cannot change canonical matching silently.

Repository wiki refresh is the second canonical rule producer. It writes domain pointer rules under `<state-root>/rules/wiki/`, where `<state-root>` is the selected harness-neutral repository-state directory, `.atomic` by default. Existing `.claude/rules/wiki/**` checkouts move there through the state migration. These pipeline-owned cards use `wiki:<project-key>:<domain>` identity and bind to their producing repository through `RuleInstance`. Realm refresh does not produce scoped pointer rules because one realm spans multiple repository bases.

### Rule projection and enforcement


Rule delivery has four explicit tiers:

1. `native-scope`: the harness selects and supplies the rule through a proven native scoped-rule surface.
2. `hook-required`: Atomic deterministically matches the operation path and injects the rule before the operation, but the prose remains model guidance.
3. `deny-enforced`: an Atomic hook denies an operation because a machine-checkable predicate failed.
4. `unsupported`: the harness cannot reproduce the behavior safely.

No adapter may label `hook-required` or `unsupported` behavior as native parity. `atomic harness rules status` and doctor report the tier, source digest, projection digest, disabled state, collision state, and last verified runtime behavior for every enrolled target.

Each adapter consumes four CP0 capability roles rather than assuming a product API name: a static scoped-rule surface, a session-baseline event, a pre-operation event exposing structured target paths, and context-return or deny results. The capability matrix maps those roles to tested native names and payloads. A missing or failed role produces `unsupported`; it does not strand installation or become an implementation error.

| Harness | Native materialization | Scoped activation | Deterministic enforcement | Explicit limits |
|---|---|---|---|---|
| Claude | Shipped rules under `~/.claude/rules/atomic/`; repository wiki cards stay at `<state-root>/rules/wiki/` and load through the committed relative symlink `.claude/rules/atomic -> ../../<state-root>/rules`, because Claude loads path-scoped rules only from `.claude/rules/` and follows symlinks there | Native scoped-rule behavior after CP0 proves matching, precedence, lifetime, resume, and child delivery | Only separate validators and hooks with machine predicates | Rule prose is guidance, not a sandbox boundary |
| OMP | Shipped rules in the Atomic extension package and repository-generated cards under the CP0-proven project rule surface | Adapter translates canonical `paths:` into the CP0-selected native scope fields. If static scope is only advisory, the CP0-selected pre-operation event must inject every matched body before supported read/edit/write operations | A proven deny result may block only an exact machine predicate on an event it mediates | Missing target paths, unsupported tools, sticky lifetime, and child behavior remain explicit gaps until runtime proof |
| Codex | Atomic plugin contains the matcher, rule index, and CP0-selected hook registration; project cards remain in the selected state root | CP0-selected session-baseline events provide bounded baseline context; a synchronous pre-operation event with structured target paths supplies matched bodies through the proven context-return field | A proven deny result may block only machine-checkable predicates with exact target paths | Hosted or local tools without a mediated event and recoverable path are `unsupported`; semantic prose compliance cannot be hard-enforced |

Current product documentation supplies candidates for each Codex role, but CP0 owns their concrete names, payloads, trust behavior, limits, disablement, reload, and child-session evidence before Milestone B claims support. The adapter builds a portable Atomic plugin and deterministic matcher using only the proven registration and event surfaces. Atomic does not replace the Codex binary, poll the filesystem, or claim coverage for tools that bypass the selected event.

The matcher extracts exact paths from CP0-proven structured edit, patch, and MCP inputs. Shell commands are not treated as safely parseable path expressions. An operation without exact target paths is recorded as uncovered, receives no matched rule body for that operation, and remains `unsupported` even if session-baseline context listed rule IDs or digests. Post-operation validation may report semantic violations, but it cannot retroactively turn a completed operation into enforcement.

### Write authority and storage layout


One path has one authority. Native harness files are projections unless the row says otherwise.

| State or resource | Authority and writer | Conflict, commit, and removal contract |
|---|---|---|
| `context/**` embedded in the selected binary | Immutable release authority; written only by the Atomic build | Rendered once per operation; source digest enters every projection |
| `~/.atomic/config.toml` | User configuration, including per-harness agent overrides `[claude\|omp\|codex.agents.<name>]`; written by explicit `atomic config` and lifecycle settings operations | Preserve unknown/user keys; preserve on target and full uninstall |
| `~/.atomic/profile.md` | Mutable user authority; written by profile refresh and explicit edits. Its `## Workflow preferences` block is machine-filled only on lines marked `# detected` | Legacy native import occurs once during adoption; later divergent native copies are conflicts |
| `<state-root>/**` in a repository or realm | Repository state: scratchpad, code index, follow-ups, wiki pointer cards, `atomic.toml`, `workflow-preferences.md`; written by the owning verb | Preserved by every uninstall; moved only by `atomic state migrate`; `workflow-preferences.md` is never written except by `atomic workflow set` or a hand edit |
| `~/.atomic/wikis.md` | Mutable registry authority; written first by wiki registration/removal operations | Projection failure marks targets stale; it never rolls registry authority back |
| `~/.atomic/install/ledger.json` | Enrollment, physical-resource, consumer, generation, and last-applied authority | Commit only after native verification; full uninstall retains rows referenced by unresolved journals until recovery completes |
| `~/.atomic/install/operation.lock` | Ephemeral lifecycle serialization; real mutating operations hold a platform advisory lock and record operation ID plus writer version | Dry-run never opens it; closing releases the lock; the inert path may persist and has no ownership meaning |
| `~/.atomic/install/journals/<operation-id>.json` | In-flight operation authority | Written and fsynced before mutation; completed journals are cleaned, unresolved journals survive uninstall |
| `~/.atomic/install/transactions/<operation-id>/{stage,backup}/` | Staging and transaction backups | Staging validates before publication; backups referenced by unresolved journals survive |
| `~/.atomic/backups/**` | User recovery history | Preserved by full uninstall |
| `~/.atomic/<project-key>/state-location.json` | Project-state selection shared across worktrees | Persisted before resolution switches; retained while an unresolved journal references the selection |
| `~/.atomic/packages/omp/atomic/` | Atomic-owned generated OMP corpus store | Published as a generated directory; no OMP discovery surface reads it, so package install, registration, and artifact discovery stay `unsupported`; shared visibility and consumers recorded separately |
| `~/.atomic/packages/codex/atomic/` | Atomic-owned generated Codex plugin | CP0-proven native registration and hook trust verified per enrolled `CODEX_HOME`; trust is never fabricated |
| Claude, OMP, and Codex native roots | Derived target state written only by the owning adapter | Managed artifacts are backed up and replaced on convergence; unrelated files, steering text, settings, and trust retain their ownership checks |
| OMP `<profile>/agents/*.md` and Codex `$CODEX_HOME/agents/*.toml` | Derived agent files with the user's overrides applied; written only by the owning adapter | One ledger resource per file; changed overrides and hand edits converge to the selected generation after a recovery backup; removed artifacts are backed up before retirement |
| Codex `$CODEX_HOME/hooks.json` owned members | Written only when the Codex adapter converges a target: the `SessionStart` entry | Same member-wise ownership as Claude `settings.json`; trust is never fabricated |
| Claude `settings.json` owned members | Written only when the Claude adapter converges a target (converge or legacy adopt): the inline `SessionStart` registration and the `outputStyle` seed | One ledger resource whose digest covers only the owned members, so unrelated user keys never conflict and a user edit to an owned member conflicts; target and full uninstall strip exactly those members |
| Repository/realm steering and repository rule projections | Shared `AGENTS.md` managed blocks, thin Claude loaders, and target-native generated directories | Canonical writes precede projection; one failed target becomes stale without rolling back other targets |

The repository-state record lives at `~/.atomic/<project-key>/state-location.json`, not under a new `projects/` hierarchy. This reuses the current worktree-sharing convention and avoids a second project-key namespace.

After one-time legacy adoption, mutable data is one-way: authority first, then projections. Profile refresh writes `~/.atomic/profile.md`; wiki registration writes `~/.atomic/wikis.md`; repository refresh writes canonical pages and rule cards; realm refresh writes canonical pages and steering only. A changed derived copy is never imported automatically. Malformed managed blocks or changed derived bytes block only that target and preserve its last valid generation.

### Global install and target lifecycle


```mermaid
flowchart LR
    accTitle: Recoverable multi-harness installation
    accDescr: Explicit target selection is rendered, observed, journaled, staged, committed, verified, and only then recorded in the central ledger.
    %% Source: Architecture defined by this design.
    BIN["Selected Atomic binary"] --> DISC["Discover instances"]
    DISC --> SELECT["Explicit enrollment selection"]
    SELECT --> RENDER["Render one canonical generation"]
    RENDER --> OBSERVE["Observe native and shared resources"]
    OBSERVE --> JOURNAL["Persist journal and backups"]
    JOURNAL --> STAGE["Stage and validate projections"]
    STAGE --> APPLY["Apply one native commit unit"]
    APPLY --> VERIFY["Verify effective content"]
    VERIFY --> LEDGER["Commit ledger state"]
```

Discovery never enrolls. `atomic install` or `atomic harness enroll` selects concrete Claude homes, OMP profiles, or Codex homes, then reports every physical resource and every unenrolled instance that can see a shared resource before writing.

A bare `atomic install` uses installed-harness discovery: it selects Claude when its root exists, OMP when the agent root of the `OMP_PROFILE` profile (else the default profile) exists, and Codex when its resolved root (`CODEX_HOME`, else `~/.codex`) exists, falls back to Claude when none is found, and prints a `detected:` line before any plan. Installed-harness discovery checks native roots, not environment markers. An absent Codex root can still be selected explicitly.

Existing users upgrade without a manual step. When the Claude root (`CLAUDE_CONFIG_DIR`, else `~/.claude`) is not enrolled and carries legacy install evidence, `atomic update` adopts it once, as does `atomic install` when it selects that root. The adoption replaces older-version unowned Atomic artifacts (an explicit `--leave-unowned` outranks that), keeps a recovery copy of each under `~/.atomic/backups/<operation>/`, and accepts an absent or corrupt legacy snapshot. It stops only on a blocker involving user content: a pending steering proposal, an ambiguous managed block, unjournaled v2 remnants, overlapping legacy and v2 evidence, or a journal recovery cannot complete.

Per-target convergence writes:

| Target | Global writes |
|---|---|
| Claude | Atomic block in `~/.claude/CLAUDE.md`, commands, agents, skills, output style, shipped rules, narrow `settings.json` hook/style mutations, and ledger records |
| OMP | Shared Atomic package (corpus store), profile-owned `AGENTS.md` block and profile-owned extension module at the agent root, ledger-owned agent files under `agents/`, session hook state, and consumer records |
| Codex | Atomic plugin package, CP0-proven native registration state, global `AGENTS.md` managed block, proven event configuration, skills/agents, trust-pending status, and target records |

An OMP package may be visible to unenrolled profiles when OMP's native package surface is shared. That visibility is reported separately from enrollment and consumer ownership. One physical package holds one generation, so the plan that moves it converges every enrolled consumer of that resource in the same operation — a consumer's older recorded generation is stale, not a requirement — and refuses before mutation only when a recorded claim belongs to a target the operation cannot enroll.

Update re-executes the replacement binary before convergence so only the replacement's embedded generation can publish. Repair reuses the same planner and transaction protocol. A target uninstall removes only unchanged target-owned resources and consumer links. Full uninstall after the final target preserves `config.toml`, `profile.md`, `wikis.md`, and backups. It removes completed operational and project-adoption state, but retains unresolved journals, referenced transaction backups, referenced ledger rows, and referenced state-location records until recovery completes.

### Repository and realm wiki lifecycle


Repo and realm flows share authority rules but not content-generation code.

| Flow | Canonical writes | Derived writes |
|---|---|---|
| Repo initialize | Root `AGENTS.md` managed block, root thin `CLAUDE.md`, `docs/wiki/AGENTS.md`, `docs/wiki/CLAUDE.md`, scope marker in the selected state root | Harness-native project steering after enrollment |
| Repo refresh | `docs/wiki/scan.md`, `docs/wiki/index.md`, domain pages, `<state-root>/rules/wiki/**` | The `.claude/rules/atomic` link when missing, the OMP card links at `.omp/rules/atomic-wiki-<domain>.md`, and the Codex matcher generation |
| Realm initialize | `<realm>/AGENTS.md`, `<realm>/CLAUDE.md`, `<realm>/wiki/AGENTS.md`, `<realm>/wiki/CLAUDE.md`, realm scope marker, authoritative registry entry in `~/.atomic/wikis.md` | Enrolled target registry and steering views |
| Realm refresh | Managed scan/member/bucket regions and generated pages under `<realm>/wiki/**`; capture-surface block in `<realm>/AGENTS.md` | Enrolled target steering projections; no realm-scoped pointer rules |

Initialization creates each absent pair in the shape the `[steering] claude` mode selects: `loader` (default) writes `AGENTS.md` plus a thin Claude loader, `agents-md` writes `AGENTS.md` only for Claude Code 2.1.277 and later, and `claude-md` writes `CLAUDE.md` only with the block inline. The repository or realm `<state-root>/atomic.toml` overrides `~/.atomic/config.toml`; `atomic repo init` and `atomic update` convert the pairs at the working directory on a mode change, and the global `~/.claude/CLAUDE.md` never changes shape. The table above shows the `loader` shape. Repository scope owns the repository root pair and `docs/wiki/` pair. Realm scope owns the `<realm>/` pair for capture and member guidance plus the nested `<realm>/wiki/` pair for the wiki repository. It never overwrites any of these files wholesale. Existing Claude prose moves into the adjacent shared file only through the journaled migration, with byte preservation and effective-load verification. A malformed or conflicting loader stops that scope.

Repo refresh requires a Git repository. It writes into the invoked worktree, while project-keyed selection and operational state remain shared across worktrees. Realm refresh may start from a non-Git realm root, but `<realm>/wiki/` remains its own initialized Git repository and is committed automatically after a successful refresh.

Refresh applies this order:

1. Resolve scope and any persisted repository-state root.
2. For repository scope, write scan, synthesis, stamping, linkification, steering, and canonical rule cards. For realm scope, write realm and nested-wiki steering plus scan, member, bucket, and domain pages without scoped rule cards.
3. Update `~/.atomic/wikis.md` first for registry changes and verify the authority bytes.
4. Auto-converge wiki steering and repository rule projections for already-enrolled targets only.
5. Record per-target success, stale, disabled, unsupported, or conflict state without rolling back canonical wiki output.
6. Clear wiki content dirtiness after canonical refresh succeeds; projection drift remains visible through the ledger and doctor.

Ship hooks may mark a registered realm dirty, but never run synthesis. Session-start hooks read staleness and report only. `/refresh-wiki` is the sole model-driven refresh entry point; deterministic `atomic wiki` and adapter commands own filesystem mutations around it.

### Enrollment and recoverable convergence


Availability does not enroll a harness. Physical resources have one ownership record even when several targets can discover them. The record separates native identity, visibility, consumers, desired generation, last-applied digest, prior state, and convergence status.

Each operation observes current state, persists its journal and backups, stages and validates every projection, applies one native commit unit, verifies effective content, and then updates the ledger. Recovery tests interrupt between every adjacent boundary. Initial generated-directory publication uses one same-filesystem rename; replacement moves current to transaction backup and staging to current before recording the rename.

### Migration and compatibility state machine


The current Claude-only installer is a supported source state, not an unstructured legacy directory. Migration consumes its existing evidence: the `[install]` version and artifact paths in `~/.atomic/config.toml`, write-once `~/.atomic/pre-install/manifest.json` and copies, timestamped backups, the parseable `<atomic>` block, `~/.atomic/proposed/CLAUDE.md` and any `.atomic-merged` file, current hook/style settings, mutable profile/wiki data, and existing project-state roots. The legacy pre-install snapshot becomes preserved recovery history; migration never rewrites or repurposes it.

Discovery is read-only and classifies the observed installation before enrollment:

| State | Meaning | Allowed next step |
|---|---|---|
| `absent` | No proven Atomic ownership | Fresh explicit enrollment |
| `legacy-complete` | Every legacy-declared resource is present and no proposal is pending; `complete` describes structure, not verified ownership | Review batched per-resource ownership decisions, then adopt |
| `legacy-partial` | Missing listed files, pending proposal/merge, malformed snapshot, or interrupted legacy mutation | Resolve each conflict, then adopt |
| `v2-clean` | Ledger and native verified generation agree; no unresolved journal | No-op or normal convergence |
| `v2-in-flight` | An unresolved journal owns staged or applied work | Recover oldest-first before any new plan |
| `v2-orphaned` | Generated package, registration, loader, or projection has no ledger/journal owner | Treat as unowned conflict; never auto-delete |
| `mixed` | Legacy and v2 ownership evidence overlap or disagree | Recover v2 work, then explicitly resolve legacy evidence |

Artifact names and a legacy version string do not prove content ownership. The selected binary recognizes its own embedded generation, ledger-applied bytes, and uniquely parseable Atomic blocks; no historical-generation digest catalog is required. Installed skills, agents, and commands identified by the ledger or legacy manifest are managed update inputs. Convergence backs up their current bytes before replacement or retirement, including hand edits, while unrelated files and user steering, settings, and trust remain protected. Unowned collisions still require a replace-or-leave-unowned decision. Pending Claude merges and ambiguous blocks must be resolved before adoption. A missing or corrupt pre-install snapshot requires acknowledgment for explicit adoption; automatic update adoption accepts it and still captures current bytes before mutation.

Every real install, update, repair, adoption, uninstall, or ledger-managed `atomic doctor --fix` follows this preamble:

1. Acquire the advisory lock at `~/.atomic/install/operation.lock`.
2. Read schema versions and refuse a newer unreadable schema before mutation.
3. Recover unresolved journals oldest-first, then re-observe all native and shared resources.
4. Compute and present the complete classified plan.
5. After explicit consent, write and fsync the journal, backups, and parent directories before the first native commit.
6. Apply, verify, and ledger-commit each unit; release the lock after final status is durable.

Dry-run performs the same pre-recovery discovery, classification, capability checks, and conflict detection but is bit-for-bit read-only: no lock file, directory, journal, backup, profile refresh, trust prompt, stage, registry/adoption write, or cleanup. For `v2-in-flight`, it simulates journal-described writes in memory. When current journal, ledger, and digest observations determine one safe result—including committing already-applied verified bytes to the ledger or discarding proven-unused staging—it shows an advisory hypothetical post-recovery plan. It reports `blocked_on_recovery` only when the safe result depends on an unavailable observation, an external/native side effect needed to decide, a later edit or conflict, or user choice. An empty or already-converged real plan creates no journal or backup, so repeated adoption or convergence of the same verified generation is a no-op.

Partial v2 recovery is digest-driven. Uncommitted staging is discarded only when a journal proves ownership and no native unit used it. Applied-but-unrecorded bytes equal to the intended digest are verified and ledger-committed. Automatic rollback restores a transaction backup only when current bytes still equal the journal's applied digest; a later edit turns rollback into conflict. Completed ledger generations are never implicitly rolled back. Post-commit restoration is a separate explicit removal or restore decision.

Explicit state-location adoption (`atomic state adopt`) records a choice in place and moves no files; moving files is `atomic state migrate`, described under Repository-state selection below. Candidate discovery requires actual Atomic state signatures and ignores empty candidate directories. `harness.dir` feeds nothing: a stored copy loads silently and is dropped on the next config write. The selected `state-location.json` is written and fsynced before resolution changes. `ATOMIC_STATE_DIR` affects only the current process and never rewrites the persisted choice. A failed adoption removes or restores the selection record only if no later state write used it; otherwise recovery reports conflict.

Ledger and journal formats carry schema version, `writer_version`, and minimum reader version. A new binary refuses state written by a newer incompatible schema. Update re-executes the replacement before convergence. An old Claude-only binary cannot participate in the v2 lock or journal protocol after cutover; invoking it is unsupported. Its later native writes are detected as drift or conflict by doctor/repair, and users are warned not to run the old `atomic claude uninstall` after migration.

### Repository-state selection


Repository-state selection uses this order:

```text
ATOMIC_STATE_DIR
  -> ~/.atomic/<project-key>/state-location.json
  -> the candidate rung
  -> user state.dir default
  -> .atomic
```

The selected path never depends on Claude, OMP, or Codex process fingerprints. Candidate names are `.atomic`, the configured `state.dir` path, and `.claude`; no Pi directory, stored `harness.dir` key, or Pi agent table is a candidate or an input. A directory is populated when it holds an Atomic signature: `atomic.toml`, `.atomic-index`, `.scratchpad`, `project`, or `rules/wiki`. Harness-native entries such as `worktrees`, settings, and agents are not signatures, so a repository that only ever used Claude Code's worktrees does not read as holding Atomic state. A populated destination (`state.dir`, else `.atomic`) answers, and each other populated candidate draws one warning naming its leftover entries, because checking out a pre-migration branch restores tracked `.claude/project/`. With the destination unpopulated, exactly one populated other candidate answers in place, and two refuse with the `atomic state adopt` instruction.

`.atomic/` is the recommendation, not a requirement. `state.dir` accepts a repository-relative path of one or more safe segments (`.config/atomic`), set once for the user. A single repository can name any location, absolute or relative, with `atomic state adopt --dir <path>`, which persists the choice for every worktree of that clone. `ATOMIC_STATE_DIR` overrides both for one process. Every helper that builds a state path receives the repository root, so the persisted choice and the candidate rung apply to `atomic repo init`, the `.gitignore` writer, and the signals scan, none of which may resolve a path from an empty root.

Realm roots follow the same ladder. The realm code-intel federation files (`code.toml` and the per-member databases) live in the resolved realm state root, and its `.gitignore` ignores `/*.db`. Until the migration runs, a federation reader also accepts the legacy `<realm>/.atomic/` location, which is where those files sit today. When the destination is `.atomic` they are already in place; a custom destination moves them with the rest. A realm root that is not a Git repository migrates with plain renames.

Wiki pointer cards stay canonical at `<state-root>/rules/wiki/<domain>.md` and are committed. Claude reads them through one committed, ledger-owned relative directory symlink `<repo>/.claude/rules/atomic -> ../../<state-root>/rules`, so one source serves every clone. A link with the expected target is Atomic's even without a ledger row, because a teammate's clone carries it with no row; anything else at that path is a conflict. No link is written when the state root is `.claude`, and a state root outside the repository gets a generated copy instead. Claude treats a link whose target lies outside the session's working directory as an external import, so a session started in a repository subdirectory loads the cards only after the user approves. OMP lists only described `.md` files directly under `.omp/rules/`, reads only `description` and `globs`, follows per-file symlinks, and skips any file a Git ignore source covers, judged on the link path. The canonical card therefore carries `description` and `globs` itself, and OMP reads it through one committed, ledger-owned relative per-file symlink `.omp/rules/atomic-wiki-<domain>.md -> ../../<state-root>/rules/wiki/<domain>.md`, staged with the cards. A link with the expected target is adopted without a ledger row, as the Claude link is; install, update, migrate, and refresh create missing links and prune stale ones, and session start writes nothing. A state root outside the repository gets a generated, untracked flat copy instead. Codex has no rule surface, so a trusted `PreToolUse` hook on `apply_patch` returns the cards matching each edited path once per session, failing open; Codex cards are `hook-required` and reach the model on edits only.

Worktrees are not state. Claude Code creates `.claude/worktrees/` itself and keeps doing so. Where other harnesses place them is a recommendation in the git skill and a `worktrees` workflow preference, never a state-root decision. `atomic repo init` still ignores a `worktrees/` directory inside the state root, because the recommended location for OMP and Codex is `<state-root>/worktrees/`, and ignores `.claude/worktrees/` in `.claude/.gitignore` only when `.claude/` exists or a Claude target is enrolled, so an OMP-only or Codex-only repository never gains a `.claude/` directory; a linked worktree must never appear as an untracked nested repository.

### Repository-state migration

`atomic state migrate` moves Atomic's state from the legacy `.claude` root into the destination root. The destination is the selection record, else `state.dir`, else `.atomic`; `ATOMIC_STATE_DIR` is process-only and never a destination. When the selection record or `state.dir` names the legacy root itself, the user chose it and nothing moves. It moves `atomic.toml`, `workflow-preferences.md`, `project/`, `rules/wiki/`, and `.scratchpad/`. It leaves `worktrees/` and every harness-native entry where they are. It does not move the code index: the SQLite index, its write-ahead files, and the MCP socket and lock sit in one directory, and a running daemon holds the database open. The migration removes the legacy index directory only when it can take the daemon lock; while the lock is held it leaves the directory, reports it, and `atomic code index` builds a fresh index at the destination.

Tracked files move with `git mv` so history follows; ignored files move with a plain rename, and the command falls back to copy-and-remove across devices. `git mv` stages each tracked rename, and the destination `.gitignore` is staged with them. It never commits and prints the staged renames. It writes no `state-location.json`: a record is shared by every worktree of a clone, and a linked worktree whose branch still holds `.claude/project/**` would otherwise resolve to an empty `.atomic/`. Presence decides until the user adopts a location explicitly.

Only `atomic state migrate`, `atomic repo init`, and `atomic update` run inside a repository start the migration, each with a notice, when the legacy root holds an Atomic signature and the destination holds none. Every other verb, including `code index`, `scratchpad new`, `followups add`, the wiki verbs, and `workflow set`, reads and writes the populated legacy root in place and never moves files. With both roots populated, the migration moves nothing and names the leftover `.claude` entries; resolution keeps answering the destination. The migration reports, but does not rewrite, references the user wired by hand, such as an `@.claude/project/followups/INDEX.md` import in a steering file.

### Harness orientation

Atomic reads the environment each harness sets for the processes it spawns and uses it to add or remove behavior. The state ladder deliberately ignores this; it decides only what must follow the harness.

Detection is one pure function over an environment map. It returns the harness, a confidence, the evidence names (never values), and the candidates when ambiguous.

```text
detect(env):
    strong = kinds with a strong marker in env
    if len(strong) == 1:  return strong(kind)
    if len(strong) > 1:   return ambiguous(strong)             # callers refuse to guess
    if a weak marker matches:  return weak(kind)
    return none                                                # plain terminal
```

| Harness | Strong markers | Weak markers | Never a marker |
|---------|----------------|--------------|----------------|
| Claude Code | `CLAUDECODE=1`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_CODE_SESSION_ID`, `AI_AGENT` starting `claude-code` | | `CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_DATA`, `CLAUDE_CONFIG_DIR` |
| Codex | `CODEX_THREAD_ID`, `CODEX_CI=1` | `CODEX_SANDBOX` | `CODEX_HOME` |
| OMP | | `AGENT=1` with `CI=true` | `PI_CODING_AGENT`, `PI_CODING_AGENT_DIR`, `OMP_PROFILE` |

Environment markers inherit into child processes, and a Codex process started under Claude Code keeps every Claude marker, so nesting is undecidable from the environment. Detection reports `ambiguous` and never guesses. Registration sites know their harness and pass `--harness` explicitly, so a hook entrypoint or the OMP extension never depends on detection. Verbs a model runs from a shell use detection; when it is ambiguous or `none`, a verb that writes into a harness root refuses and asks for `--harness`, and a verb that only adds context adds nothing.

Verbs that consult detection: `atomic config agents` (default harness), `atomic retro extract` (which session history to read), `atomic where --json` (worktree recommendation), `atomic bus` (session identity from `CLAUDE_CODE_SESSION_ID` or `CODEX_THREAD_ID`), and `atomic doctor` (the active-harness leg). `atomic wiki` does not consult detection: it writes the registry authority first and projects the `<wikis>` block into the steering of every enrolled target. The session-start verb refreshes `~/.atomic/profile.md` on every harness, because the profile and the workflow-preference autodetect are harness-neutral; only the output-style seed, which writes Claude's `settings.json`, is Claude-only. An install on any harness creates the profile stub when it is absent.

One rule governs a detection result. A `--harness` flag outranks detection, and `strong` acts. `weak` acts only for a verb that reads or adds context, never for one that writes into a harness root. `weak`, `ambiguous`, and `none` make a verb that writes into a harness root refuse and ask for `--harness`, with one exception: `atomic config agents` uses the single enrolled harness when exactly one is enrolled, because it writes into a harness root only through lifecycle convergence of targets that are already enrolled. `atomic install` never consults detection; without `--harness` it uses installed-harness discovery (below).

### Agent model policy

Canonical agents declare no model, effort, or tools. Each states intent, required capabilities, write scope, and execution preference, and the write scope is an instruction. A user override is configuration, applied after projection.

```toml
[claude.agents.atomic-reviewer]
model  = "opus"
effort = "xhigh"

[omp.agents.atomic-reviewer]
model  = "anthropic/claude-sonnet-5"
effort = "high"

[codex.agents.atomic-reviewer]
model  = "gpt-6.1-sol"
effort = "high"
```

| Harness | Agent file | Model key | Effort key | Model value format |
|---------|-----------|-----------|------------|--------------------|
| Claude Code | `<root>/agents/NAME.md` | `model` | `effort` | alias, full id, or `inherit` |
| OMP | `<profile>/agents/NAME.md` | `model` | `thinking` | `provider/model[:level]`, `@role`, or a comma list |
| Codex | `$CODEX_HOME/agents/NAME.toml` | `model` | `model_reasoning_effort` | plain model slug |

The user writes `model` and `effort` in every table; the adapter owns the native key. One cross-harness table is rejected because the values are not portable. An empty field writes no key, so the harness inherits the session's model.

A pure overlay function takes the projected bytes and the override and returns the bytes written and the bytes the ledger digests, so drift detection and doctor agree by construction. The overlay runs after the offline projection and its gates, so canonical agents still never declare policy and the projection goldens do not change. A user's own harness setting outranks Atomic's frontmatter on OMP (`task.agentModelOverrides`), which matches the rule that user settings stay authoritative.

Delivery is part of the feature. Today OMP and Codex receive Atomic's agents only inside the generated package and plugin tree, where neither harness reads them. Codex discovers role files in its user, project, and system layers and its plugin manifest carries no agents component; OMP documents `<profile>/agents/` as the native location. The adapters write ledger-owned agent files at those locations, and a probe proves each harness lists the agent and uses the configured model before a delivery claim is made.

`atomic config agents` takes `--harness claude|omp|codex|all`. With one harness enrolled it uses that one; with several it asks, or refuses in a non-interactive run. A change converges through the lifecycle lock, journal, and ledger. The review gate dispatches `atomic-reviewer` by name with no model argument, because precedence differs by harness (a per-call model beats the file on Claude and loses to it on Codex) and an explicit model would defeat the user's override. `atomic config list` shows the active overrides.

### Session context delivery

The session-start builder emits two sections: orientation and the resolved workflow preferences (`docs/design/workflow-preferences.md`).

| Harness | Registration | Status before this design |
|---------|--------------|---------------------------|
| Claude | `SessionStart` member of `settings.json`, ledger-owned | works |
| OMP | A handler in the generated extension runs the verb at `session_start` and appends the text to the `before_agent_start` system prompt | missing |
| Codex | A `SessionStart` member of `$CODEX_HOME/hooks.json`, ledger-owned, trust never fabricated | missing |

The verb takes `--harness` and `--cwd`, because it must not read the repository from the process directory on OMP, and resolves the repository, realm, and profile levels from that directory. Stdin is optional. A hook that fails or times out adds nothing and never blocks the session.

### Delivery milestones


Milestone A establishes capability evidence, ownership, state selection, the canonical rule model, safe instruction migration, live Claude and OMP adapters, global and wiki lifecycle flows, doctor coverage, and runtime proof. An offline Codex TOML agent and hook payload golden prove the artifact and rule models are not tied to Markdown or one runtime.

Milestone B adds Codex enrollment, the Atomic plugin and hooks, shared skills, TOML agents, native instruction materialization, rule activation and deterministic deny behavior supported by runtime evidence, lifecycle integration, and isolated runtime proof.

The harness-neutral state root, state migration, harness orientation, per-harness agent overrides and native agent delivery, and session context delivery ship with their Claude and OMP halves in Milestone A and extend to Codex in Milestone B. A Codex half that depends on an unproven capability (agent discovery, hook trust) reports `unsupported` until its probe passes.


## Resolved strategy and CP0 evidence


The strategist closed the product choices below. CP0 still records exact runtime facts per version; evidence can reduce a capability to `unsupported` but does not reopen the architecture. The local planning baseline is Claude Code `2.1.273`, OMP `18.1.18`, and Codex CLI `0.147.0`. Version output proves availability only, not behavior.

### Claude instruction loading


**Decision:** Support only capability-matrix-listed versions. Global delivery remains direct `~/.claude/CLAUDE.md` with no global `AGENTS.md` fallback. Repository and realm scopes use adjacent `CLAUDE.md` imports of `AGENTS.md`. A failed or unproven version is unsupported and preserves the last valid projection.

**Evidence boundary:** CP0 proves global/root/nested discovery and precedence, relative import resolution, delivery count, primary/resumed/child behavior, and size limits in isolated homes. Current official documentation identifies `~/.claude/CLAUDE.md` as user instructions, root-to-working-directory `CLAUDE.md` loading, on-demand nested loading, relative `@` imports with four-hop depth, and `AGENTS.md` through a Claude loader: [Claude Code memory](https://code.claude.com/docs/en/memory). Those documented semantics are candidates until the runtime scenarios pass.

### OMP native surfaces


**Decision:** Package/profile registration, steering, artifact discovery, static rule scope, matched-body delivery, and deterministic deny are independent capability rows. Static scope is optional. Scoped-rule support requires either proven native matched-body delivery or a proven pre-operation event for every claimed read/edit/write operation. Missing rows degrade only that surface; user configuration and disablement win.

**Evidence boundary:** CP0 owns concrete roots, package/profile identity, event names and payloads, path extraction, ordering, sticky lifetime, resume/child delivery, deduplication, reload, concurrency, failure, cleanup, and visibility for OMP `18.1.18` and every later claimed version.

### Codex plugin, trust, and bypasses


**Decision:** Codex rules ship through the Atomic plugin and its lifecycle hooks. Atomic never fabricates trust or replaces the Codex binary. Supported rule delivery requires proven plugin registration/trust observation plus a context-return path for matched bodies. Every bypass is reported as uncovered and `unsupported`.

**Evidence boundary:** CP0 owns default/custom `CODEX_HOME` discovery, registration, trust and disablement precedence, mediated tool inventory, and local/hosted bypasses. Current official documentation says plugin hooks are not automatically trusted, changed definitions require review again, local shell/patch/MCP/function tools are mediated, and hosted tools are not: [Codex hooks](https://learn.chatgpt.com/docs/hooks) and [plugin packaging](https://developers.openai.com/plugins/build/plugins).

### Codex event payload and limits


**Decision:** Match only exact structured paths; never parse shell commands for path scope. Never silently truncate a matched rule set. A spill mechanism counts only if CP0 proves the consumer resolves the full body before execution; otherwise the operation is uncovered and receives no matched-body claim. Deny only exact machine predicates on a proven synchronous event.

**Evidence boundary:** CP0 records fields, rewrites, encoding, ordering, timeout/exit semantics, reload, concurrency, child behavior, cleanup, and whether spilled context is available before execution. Current docs specify a default 2,500-token additional-context threshold, concurrent matching hooks, structured local-tool input, pre-operation deny/rewrite/context results, and hosted-tool gaps; runtime proof determines what Atomic claims.

### Codex command semantics


**Decision:** Skills are not commands. Atomic does not claim command parity through skill discovery. A workflow may ship as an explicit-only skill, reported as a skill, by disabling implicit invocation. Commands remain unsupported until CP0 proves a non-deprecated native explicit invocation surface with argument delivery and no ambient trigger.

**Evidence boundary:** Current Codex skill documentation supports explicit `$skill` or `/skills` selection, implicit selection by description, and `allow_implicit_invocation: false`. Custom prompt slash commands exist but are deprecated, so Atomic does not build a new command surface on them: [Codex skills](https://learn.chatgpt.com/docs/build-skills) and [custom prompts](https://learn.chatgpt.com/docs/custom-prompts).

### Agent discovery and session hooks

**Decision:** Agent delivery to a native path, and a session-start hook on OMP and Codex, are capability rows like every other: each reports `unsupported` until its probe passes. A user's stored override for a harness whose agent files are not yet delivered is reported by doctor as a no-op, never silently ignored.

**Evidence boundary:** Codex discovers role files only in its system, user (`$CODEX_HOME/agents/**/*.toml`), and project layers, and its plugin manifest has no agents component (source at `rust-v0.147.0`). OMP documents `<profile>/agents/*.md` and reads `model` and `thinking` frontmatter (source at `v18.1.18`). Neither was probed at runtime; CP0 holds no agent row. Codex `SessionStart` hooks need per-hash user trust, and delivery of their context is documented but unobserved in `0.147.0`. OMP's `before_agent_start` `systemPrompt` carrier is runtime-proven.

### Projection limits, overrides, and registration


**Decision:** Preflight every projection against proven limits before mutation. Refuse only the over-limit resource and preserve its last valid generation; never truncate silently. User overrides and deliberate disablement win. Shadowing is degraded or disabled state, not something repair overwrites.

**Evidence boundary:** CP0 records numeric instruction and payload limits, precedence, path and identity constraints, registration cardinality, and failure behavior per tested version. Current documented planning bounds include Claude's recommended sub-200-line instruction files, Codex's default 32 KiB combined project-instruction limit, its skill-list budget of 2% of context or 8,000 characters when unknown, and the hook context threshold above. Adapter claims use observed runtime limits, not documentation alone.


## Change log

### 2026-11-14 — Back up and replace managed artifacts


**What changed:** Managed skills, agents, and commands converge to the selected generation even after manual edits. Current bytes are backed up before replacement or retirement; unrelated files and user steering, settings, and trust remain protected.

**Why:** The user confirmed that installed Atomic artifacts are updateable distribution files, not extension points.

**Superseded:** A manual edit to a ledger-owned agent or other installed artifact blocked convergence until an explicit decision.



### 2026-11-12 — Claude steering modes, OMP card links, Codex edit-time cards

**What changed:** a `[steering] claude` key (`loader`, `agents-md`, `claude-md`) selects the shape of every repository and realm steering pair. OMP reads each wiki card through a committed per-file symlink staged with the cards, with a generated untracked copy only for a state root outside the repository. Codex receives matching cards at edit time through a `PreToolUse` `apply_patch` hook, tier `hook-required`.

**Why:** the user approved the contract on 2026-11-12. Claude Code 2.1.277 reads `AGENTS.md` when no `CLAUDE.md` is present; OMP 18.18.3 follows per-file rule symlinks and reads only `description` and `globs`; Codex 0.147.0 delivers `PreToolUse` `additionalContext` to the model and has no plugin rules component.

**Superseded:** per-machine flat OMP card copies, untracked and republished at session start; Codex cards `unsupported`; the thin loader as the only pair shape.


### 2026-11-12 — OMP wiki cards as flat described files

**What changed:** the OMP card copy is one flat file per card at `.omp/rules/atomic-wiki-<domain>.md`, untracked and never staged, republished per machine.

**Why:** OMP lists only described `.md` files directly under `.omp/rules/`, and its rule scan skips files a Git ignore source covers.

**Superseded:** a generated, ignored nested copy at `.omp/rules/atomic/`.


### 2026-11-10 — Retire `ATOMIC_HARNESS` and Pi; automatic adoption and install; card link

**What changed:** orientation reads environment markers and `--harness` only, and the `explicit` confidence is gone. Candidates are `.atomic`, `state.dir`, and `.claude`; a populated destination answers beside a populated `.claude` with a warning. Only `atomic state migrate`, `atomic repo init`, and `atomic update` migrate, `git mv` stages the renames, and `ATOMIC_STATE_DIR` is never a destination. Claude reads wiki cards through the committed `.claude/rules/atomic` symlink; OMP keeps a generated copy at `.omp/rules/atomic/`. The lifecycle section gains installed-harness discovery for a bare `atomic install` and the one-time Claude adoption in `atomic update`.

**Why:** existing users must upgrade without manual steps, there are no Pi users, and a pre-migration checkout must not block resolution.

**Superseded:** `ATOMIC_HARNESS` was an explicit override and invalid values made verbs exit 2; `.pi` and a stored `harness.dir` were candidates, and multiple populated candidates always required explicit selection; `.pi` was a migration source, `ATOMIC_STATE_DIR` could be the destination, mutating verbs triggered the migration, and renames were left unstaged; Claude and OMP read cards from generated `rules/atomic-wiki/` projections.


### 2026-11-10 — Public docs carry the detected install and one-time adoption

**What changed:** the install guide, getting-started guide, README, concepts and conventions references, the agents reference, `/atomic-help`, `install.sh`, and the specs that named the retired keys now state the same decisions. A bare `atomic install` is the default command and `--harness` narrows it; one consent covers a legacy Claude adoption (`--yes` covers it), and a blocked adoption stops the whole install with exit 1, naming the file. `atomic update` adopts a legacy Claude root once, replaces older-version artifacts with recovery copies under `~/.atomic/backups/<operation>/`, and stops, exit 1, on a pending proposed `CLAUDE.md`, a pending `CLAUDE.md.atomic-merged`, an ambiguous managed block, an unjournaled v2 remnant, overlapping legacy and v2 evidence, or an unrecoverable journal. An uninstalled root is not adopted again, and a fresh `atomic claude install` clears the mark.

**Why:** the behavior shipped in CP17A, CP17B, CP17C, and CP17E, and every page that told users to name a harness, or described a refusal on update, contradicted it.

**Superseded:** public pages that said nothing enrolls implicitly and that `atomic update` refuses an un-adopted Claude install with an `atomic harness adopt claude` instruction.
