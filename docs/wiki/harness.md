---
type: Domain
description: Project the canonical corpus into Claude, OMP, and Codex native files; enroll targets; own bytes through a ledger.
tags: [artifacts, lifecycle, cli]
---

# harness

## What it does

Atomic authors one corpus under [`context/`](../../context), but a user runs it inside Claude Code, OMP, or Codex, and each reads a different file layout. This domain writes that corpus into each harness's native files and records which bytes Atomic wrote. Without that record, an update could not tell Atomic's stale file from a user's edit: it would either overwrite user bytes or refuse forever. The ledger at `~/.atomic/install/ledger.json` keeps the digest Atomic last applied to each resource. Managed artifacts are backed up before refresh; protected resources retain named conflicts instead of silent loss.

An interrupted install must be recoverable and a refused one must leave native files untouched, so every mutating verb plans before it writes and records ownership only for bytes it has verified. Each adapter owns its native envelope; `installstate` owns the durable ordering.

The domain name matches no single directory. The adapter contract is [`atomic/internal/harness/`](../../atomic/internal/harness), with one adapter package per harness under it. Command-level ordering is [`atomic/internal/install/`](../../atomic/internal/install), durable state is [`atomic/internal/installstate/`](../../atomic/internal/installstate), write and ownership primitives are [`atomic/internal/managedfile/`](../../atomic/internal/managedfile), the rule model is [`atomic/internal/rules/`](../../atomic/internal/rules), and the corpus model is [`atomic/internal/artifacts/`](../../atomic/internal/artifacts). The user-facing verbs are `atomic install`, `atomic harness list|status|enroll|adopt|repair|diff|uninstall|recover|rules`, `atomic state adopt|migrate`, and the legacy `atomic claude install|update|list|diff|uninstall`. `atomic repo init` and `atomic update` also reshape the working directory's repository or realm steering pair to the `[steering] claude` mode.

## How it works

### Convergence pipeline

Discovery never enrolls, and the ledger records a resource only after its native bytes verify, so an interrupted operation leaves a journal to recover from rather than a half-recorded install.

```mermaid
flowchart TD
    %% source: docs/design/omp-plugin-compatibility.md (Global install and target lifecycle); atomic/internal/harness/registry.go, atomic/internal/install/install.go, atomic/internal/harness/omp/enroll.go, atomic/internal/harness/codex/enroll.go, atomic/internal/installstate/transaction.go
    D["Registry.Discover"] --> S["harness.Select"]
    S --> P["Lifecycle.Project<br/>read-only plan"]
    P --> L["AcquireLock,<br/>RecoverJournals"]
    L --> J["NewTransaction<br/>journal fsynced"]
    J --> ST["StageFile or<br/>StageTree"]
    ST --> PB["PublishFile or<br/>PublishTree"]
    PB --> V["verify against<br/>Mutation.Intended"]
    V --> C["Transaction.Complete<br/>ledger commit"]
```

`Registry.Discover` skips a kind whose adapter answers `ErrUnsupported`; `Registry.Select` probes only the requested kind and reports a refusal. Codex resolves its root from `CODEX_HOME`, else `~/.codex`. An absent root is not an installed target for automatic installation, but explicit selection can target it. `harness.Select` returns `ErrNoInstance` on an empty match and `AmbiguousSelectionError` on more than one, rather than picking a native root. The adapter takes the lifecycle lock at `~/.atomic/install/operation.lock`, recovers unresolved journals oldest-first, and refuses on a recovery `conflict`. It then re-observes every resource under the lock, so a file that changed after projection refuses instead of being written around.

A resource whose observed digest already equals the intended digest skips the transaction: the observation is the verification, and its row rides along in the one ledger write. The OMP and Codex adapters run this sequence in their own `Enroll`. The Claude adapter runs it through `claude.Migrate`, which delegates to `installstate.Adopt`, then applies its owned `settings.json` members in `ApplyOwnedSettings` in a second acquisition of the lifecycle lock.

### One target through `install.Steps.Converge`

A blocker on any target becomes the `conflicted` status before consent is asked, and an already-converged target still converges without a prompt, because the adapter's no-op path is where the enrollment record is written.

```mermaid
flowchart TD
    %% source: atomic/internal/install/install.go
    B{"legacy Claude<br/>adoption blocked?"} -->|yes| C["blocked roots conflicted;<br/>nothing converges"]
    B -->|no| D["Lifecycle.Project"]
    D --> E{"plan.Blockers?"}
    E -->|yes| F["status conflicted"]
    E -->|no| G{"plan.Converged?"}
    G -->|yes| H["Lifecycle.Converge"]
    G -->|no| I{"approve<br/>Converge key?"}
    I -->|declined| J["status stale"]
    I -->|yes| H
```

- **legacy Claude adoption blocked?**: `atomic install` sets `AdoptLegacy` unless `--all`. `adoptionPlans` plans adoption for each selected, unenrolled Claude root carrying legacy evidence. A `blocked` or `blocked_on_recovery` plan stops the whole install before any consent, and `atomic install` exits 1.
- **per-adoption consent**: each adoptable root gets its own `Adopt <key>?` prompt through `Steps.Adopt` before its convergence, skipped when the adoption plan is already converged. `atomic update` adopts with `AssumeYes`. A declined adoption reports `stale` with blocker `declined`. Install-time adoption defaults the batch decision to `replace` and keeps recovery copies under `~/.atomic/backups/`.
- **approve**: a non-interactive caller without `--yes` is refused with `refusing to mutate without explicit consent; re-run with --yes`. The prompt shows `planSummary`: the claim count, the short generation, and every `Plan.Notices` line, such as the Codex `codex plugin` commands that edit `config.toml`.
- **dry run**: `--dry-run` reports `converged` or `enrolled` per target and opens no lock.
- **status vocabulary**: `harness.Status` is `enrolled`, `converged`, `stale`, or `conflicted`. `printConvergeReports` treats any blocker or `conflicted` status as a failure, so a refused install exits 1 even under `--json`.

`ConvergeEnrolled` (run by `atomic update`) and `RulesSync` (run by `atomic harness rules sync`) resolve targets from the ledger with `Selection.EnrolledOnly`, so they never enroll a newly discovered instance. `atomic claude install|update` routes an enrolled Claude root through the same engine with `AssumeYes` set, and otherwise uses the legacy `claudeinstall` writer. A non-dry-run `atomic claude update` without explicit `--target` instead runs post-swap adoption and convergence when a present legacy install record is not yet adopted.

### Commit unit lifecycle

Progress in the journal is append-only, so an interruption between two states is observable afterwards and recovery decides each unit from its last recorded state and the bytes on disk.

```mermaid
stateDiagram-v2
    %% source: atomic/internal/installstate/journal.go, atomic/internal/installstate/transaction.go
    [*] --> planned: NewTransaction
    planned --> staged: StageFile or StageTree
    staged --> applied: PublishFile or PublishTree
    applied --> verified: verify
    verified --> committed: Complete
    committed --> [*]
```

`Complete` journals each verified unit as `committed` before the ledger write, so a rollback never restores bytes a ledger row records. `PublishFile` splices a block into freshly observed bytes, so user prose changed since the plan survives, and an ambiguous or lost block fails loud. `installstate.Recovery` maps each unresolved unit to one decision:

| Decision | When |
|---|---|
| `skip-committed` | the unit already committed; a completed generation is never rolled back implicitly |
| `commit-applied` | applied bytes verify against the intended digest; the row is written without re-applying |
| `discard-staging` | the unit was never published, so its staging is provably unused |
| `complete-publication` | a tree rename was interrupted and the staged tree still digests to the intended value |
| `restore-backup` | applied bytes are unchanged since publication, and a transaction backup restores them |
| `noop` | the operation never reached the unit |
| `conflict` | native bytes no longer match what the journal describes; recovery never overwrites them |

`atomic harness recover` rolls every unresolved journal forward; `--rollback` restores the digest-verified backups instead, and `--dry-run` simulates either in memory. A journal written with `LeftSnapshot` also carries the target's whole left-unowned set, and recovery replaces the ledger's left set for each committed target with that snapshot. An older journal without the flag leaves the ledger's left set alone.

If the first `StageFile` or `StageTree` fails before recording `staged`, recovery discards partial staging when the journal proves publication never began. Untouched units do not block the next install.

### Ledger model

A shared package carries one row per consumer target; unenrolled visibility is computed at status time, never stored.

```mermaid
erDiagram
    %% source: atomic/internal/installstate/ledger.go, atomic/internal/installstate/target.go, atomic/internal/installstate/journal.go
    LEDGER ||--o{ TARGET_RECORD : enrolls
    LEDGER ||--o{ ROW : owns
    LEDGER ||--o{ LEFT_RESOURCE : leaves
    TARGET_RECORD ||--o{ ROW : "keyed by Key"
    ROW ||--|| APPLIED_VALUE : records
    JOURNAL ||--o{ MUTATION : intends
    MUTATION ||--|| ROW : "commits as"
    TARGET_RECORD {
        string harness
        string instance
        string native_root
        string status
    }
    ROW {
        string target
        string resource
        string consumer
        string generation
        string tier
    }
    APPLIED_VALUE {
        string path
        string kind
        string digest
    }
    LEFT_RESOURCE {
        string target
        string path
    }
    JOURNAL {
        string operation_id
        bool completed
        bool left_snapshot
    }
```

A target's key is `harness:instance`, spelled once in `installstate.TargetRecord.Key` and delegated to by `harness.Target.Key`. `APPLIED_VALUE.kind` is a `managedfile.Kind`: `file`, `block` (only the `<atomic>...</atomic>` block is owned), `tree`, `settings` (only Atomic's named members are owned), or `symlink`. A `LEFT_RESOURCE` records a file the user chose to keep with `--leave-unowned`, so a later run with no decision does not refuse it again.

The ledger and every journal carry a `Header` with `SchemaVersion` 1 and `MinimumReader` 1. A binary refuses state written by a newer schema before it mutates anything. The state tree is:

```text
~/.atomic/
├── backups/                            recovery copies from adoption and --discard-changed
├── install/
│   ├── operation.lock                  advisory flock; the file alone means nothing
│   ├── ledger.json                     targets, rows, left-unowned set
│   ├── journals/<operation-id>.json    one per in-flight operation
│   └── transactions/<operation-id>/    stage/ and backup/
└── packages/<harness>/atomic/          generated OMP package or Codex plugin tree
```

`installstate.Classify` reads an observed Claude installation into one of `absent`, `legacy-complete`, `legacy-partial`, `v2-clean`, `v2-in-flight`, `v2-orphaned`, or `mixed`, which the adoption planner uses to decide between adopting, recreating, replacing, leaving unowned, and conflicting.

### Ownership evidence

Atomic owns a resource only on evidence it can verify now; a file name, a legacy config path, or a version string proves nothing.

| `managedfile.Evidence` | Meaning | Owned |
|---|---|---|
| `selection-bytes` | bytes equal the selected generation's | yes |
| `managed-block` | exactly one parseable `<atomic>` block | yes |
| `ledger-applied` | bytes equal the digest the ledger recorded Atomic writing | yes |
| `no-managed-block` | a block file holding user bytes that never carried Atomic tags; Atomic appends a block | no |
| `missing` | listed but absent; recreated after accepted convergence | no |
| `unowned` | nothing verifiable; needs `--replace` or `--leave-unowned` | no |
| `conflict` | ambiguous or malformed; blocks automatic adoption | no |

`harness.PlanAgents` applies this per directory for managed whole-file artifacts (agent files and OMP native kinds). An unowned file follows the batch decision. A ledger-recorded artifact edited since Atomic wrote it is backed up and refreshed, and a retired artifact is backed up before removal, including edited bytes. Under `--leave-unowned`, edited ledger-recorded artifacts still block. `PlanProtectedAgents` keeps the stricter policy for non-artifact resources such as the OMP extension: an edited owned file blocks under every decision with `<path> was edited outside Atomic; restore or remove it to converge`.

### Global steering: one source, a native shape per harness

The authored contract [`context/AGENTS.md`](../../context/AGENTS.md) reaches each harness in the shape its capability record proves: Claude gets it with a tool-vocabulary paragraph, OMP keeps its `@` imports because OMP expands them, and Codex has them stripped because Codex leaves them literal.

```mermaid
flowchart TD
    %% source: docs/design/omp-plugin-compatibility.md (Problem); atomic/internal/artifacts/renderer.go, atomic/internal/harness/claude/artifacts.go, atomic/internal/harness/omp/steering.go, atomic/internal/harness/codex/steering.go
    SRC["context/AGENTS.md"] -->|"make bundle"| EMB["embedded bundle"]
    STYLE["output-styles/atomic.md"] -->|"make bundle"| EMB
    EMB --> CS["artifacts.ClaudeSteering<br/>adds Native tools"]
    CS --> CG["native root CLAUDE.md"]
    EMB --> OS["Renderer.OMPSteering<br/>block body plus style"]
    OS --> OA["profile AGENTS.md<br/>imports kept"]
    OS --> CX["Renderer.CodexSteering<br/>stripImportLines"]
    CX --> CA["CODEX_HOME/AGENTS.md"]
```

- **Claude**: `claude.GlobalArtifacts` reads the steering artifact from the embedded manifest and passes it through `artifacts.ClaudeSteering`, which inserts the `## Native tools` paragraph inside the `<atomic>` block so it is owned and replaced with it. The file is a `block` resource; every byte outside the block stays the user's. `GlobalArtifacts` refuses a manifest that maps anything to `GlobalLoaderPath`, the user-level `AGENTS.md` a Claude install never creates.
- **OMP**: `OMPSteering` takes the content inside the contract's `<atomic>` block, appends one newline, then the `output-styles/atomic.md` body with its frontmatter excluded. Whole-line `@` imports such as `@~/.atomic/profile.md` stay, because the `steering-imports` row is supported for OMP. `omp.SteeringBlock` wraps the result in one managed block for `<profile agent root>/AGENTS.md`, and `SteeringDigest` covers the block alone.
- **Codex**: `CodexSteering` is the OMP composition with `stripImportLines` applied, which drops whole-line `@` imports outside code fences. The Codex adapter writes it as one managed block in `$CODEX_HOME/AGENTS.md`, the `global-steering` surface the capability record proves.

The global [`CLAUDE.md`](../../CLAUDE.md) never changes shape; only repository and realm pairs follow a steering mode.

### Scope steering modes

The `[steering] claude` key picks which of `AGENTS.md` and [`CLAUDE.md`](../../CLAUDE.md) holds a scope's Atomic block, so a repository can drop the thin loader once its Claude Code reads `AGENTS.md` directly, without hand-moving the block.

```mermaid
flowchart TD
    %% source: atomic/internal/bundlespec/bundlespec.go, atomic/internal/harness/claude/steering.go, atomic/internal/config/repo.go
    R["config.ResolveSteeringMode"] --> M{"bundlespec.SteeringMode"}
    M -->|"loader (default)"| L["AGENTS.md guidance block<br/>CLAUDE.md LoaderDocument"]
    M -->|"agents-md"| A["AGENTS.md guidance block<br/>CLAUDE.md block removed"]
    M -->|"claude-md"| C["CLAUDE.md guidance block<br/>AGENTS.md block removed"]
```

- **resolution**: `config.ResolveSteeringMode` picks the mode; its lookup order, its errors, and the Claude Code version `agents-md` needs belong to [`docs/wiki/config.md`](config.md).
- **planning**: `planPair` classifies each file as absent, one parseable block, or plain; tags that do not parse as one block refuse with `carries an ambiguous <atomic> block`. `settleFile` writes the wanted block through `ReplaceBlock` or `AppendBlock`, or strips a retired one with `managedfile.RemoveBlock`, keeping every byte outside it.
- **emptied files**: a file left empty by stripping is removed only when a ledger row owns it; otherwise it keeps its block and the result carries the note `keeps its Atomic block: stripping it would leave an empty file Atomic cannot prove it wrote`.
- **writes**: block writes for a scope with a Claude target in the ledger go through `installstate.NewTransaction` as `block` rows under the lifecycle lock. Block-less writes and removals are direct, and `Ledger.RemoveRows` drops the rows of files that no longer carry a block. `pairPlan.verify` re-reads both files and fails when a wanted block is missing or a retired one remains.
- **refusals**: `runScope` refuses a scope that resolves to the configured Claude root or an enrolled Claude native root.

### Converting a scope on a mode change

A mode change reaches existing files through `convergeSteeringMode`, which moves the block already on disk rather than rendering fresh guidance, and through `atomic wiki init`, whose `initScopePair` converts the wiki pair alone through `initSteeringPair`.

```mermaid
flowchart TD
    %% source: atomic/cmd/atomic/cmd_steering.go, atomic/cmd/atomic/cmd_repo.go, atomic/cmd/atomic/cmd_update.go
    E["atomic repo init<br/>atomic update"] --> S["convergeSteeringMode"]
    S --> N{"claude.IsNativeRoot?"}
    N -->|yes| K["skipped, the<br/>Claude native root"]
    N -->|no| RL{"scope realm?"}
    RL -->|yes| MV["realm.MoveCodeIndexBlock"]
    RL -->|no| CS["claude.ConvertScope"]
    MV --> CS
    CS --> W["wiki.ConvertSteeringPair"]
```

- **callers**: `atomic repo init` converts the repository root. `atomic update` converts `cwdSteeringRoot`, the repository holding the working directory or else the realm root above it, and reports `skipped steering conversion` on failure.
- **code-index block**: in a realm, `MoveCodeIndexBlock` moves the code-index block to the mode's realm file first, so the pair converters see the root files without it.
- **pairs converted**: `ConvertScope` reshapes the root pair through `runScope` with the on-disk block reused. `wiki.ConvertSteeringPair` visits [`docs/wiki/`](.) and the root for a repo, and only the root for a realm. It skips empty pairs and does not create a loader beside a bare root `AGENTS.md`.
- **reported lines**: each changed path prints `steering (<mode>): updated <path>`, and each kept file prints its note.

`Renderer.LoaderPair` and `MigrationRequest.Scopes` have no production caller. `claude.Migrate` resolves each requested scope's mode before `MigrateScope`, and `wiki.InitRepoScope` and `wiki.InitRealmScope` write a new scope pair.

### What each harness receives

For global installation, each adapter publishes only the artifact kinds its capability row proves, and reports every other kind as an unproven surface on the plan, the convergence report, and doctor.

| Surface | Claude | OMP | Codex |
|---|---|---|---|
| Native root | `CLAUDE_CONFIG_DIR`, else `~/.claude`; a distinct existing `~/.claude` is a second instance | `omp config path --json` per profile (`OMP_PROFILE` selects a named one); `~/.omp/agent` only when the `omp` binary is absent | `CODEX_HOME`, else `~/.codex` |
| Steering | `<atomic>` block in [`CLAUDE.md`](../../CLAUDE.md) | `<atomic>` block in profile `AGENTS.md`, style always on | `<atomic>` block in `$CODEX_HOME/AGENTS.md`, imports stripped, style always on |
| Shared package | none | `~/.atomic/packages/omp/atomic`: commands, skills, shipped rules, `extensions/atomic.ts` | `~/.atomic/packages/codex/atomic`: marketplace, plugin manifest, skills, rules, `rules/index.json`, `matcher.mjs` |
| Commands | `commands/` from the manifest | copied to `<profile>/commands/` | unproven; reported |
| Skills | `skills/` from the manifest | copied to `<profile>/skills/` | in the registered plugin, listed as `atomic:<name>` |
| Agents | `agents/<file>.md`, ledger-owned | `<profile>/agents/<file>.md`, ledger-owned | `$CODEX_HOME/agents/<name>.toml`, ledger-owned |
| Session context | `settings.json` `SessionStart` member | extension module calls `atomic hooks session-start` | `hooks.json` `SessionStart` member, trust left to the user |
| Repository wiki cards | [`.claude/rules/atomic`](../../.claude/rules/atomic) link to `<state-root>/rules` | `.omp/rules/atomic-wiki-<domain>.md` per-file links | `hooks.json` `PreToolUse` member on `apply_patch`, trust left to the user |
| Shipped rules | `rules/` | package tree only, indexed by the extension baseline | plugin tree only, indexed for the matcher |
| Native registration | none | none | `codex plugin marketplace add` and `codex plugin add` |

OMP's `nativeFiles` copies a package subtree into the profile root only when its role is supported (`commands` needs `command-delivery`, `skills` needs `skill-discovery`). Each copied file is its own ledger-owned `file` row, planned through `planNative` so a nested skill reference gets the same conflict, leave, and retire handling as an agent file.

### Agent projection and user overrides

A canonical agent reaches each harness with only the metadata that harness carries, then the user's model and effort override is written under that harness's native keys. The overlaid bytes are what the ledger claims, so a changed override converges; a hand edit is backed up before refresh unless `--leave-unowned` blocks it.

| | Claude | OMP | Codex |
|---|---|---|---|
| Projection | `ClaudeAgent`: bytes unchanged | `OMPAgent`: `name`, `description` re-emitted | `CodexAgent`: TOML `name`, `description`, `developer_instructions` |
| `skills:` | carried | dropped, reported in `Unsupported` | dropped, reported in `Unsupported` |
| Override keys from `config.toml` | `model`, `effort` | `model`, `thinking` | `model`, `model_reasoning_effort` |
| Written by | `claude.GlobalArtifacts` | `harness.AgentFiles` in `omp.Enroll` | `harness.AgentFiles` in `codex.Enroll` |

`checkedAgent` refuses an agent that declares any of `UserPolicyKeys` (`model`, `effort`, `tools`, `disallowedTools`, `mcpServers`), lacks a name, or names a skill the catalog cannot resolve. `harness.Overlay` writes no key for an empty override field, so no default is ever supplied. The agent-delivery row is unsupported for both OMP and Codex, so each plan reports `agent delivery` as unproven even though the files are written.

The configured Codex override observation in [`docs/research/harness-capability-matrix.md`](../research/harness-capability-matrix.md) completed a named fresh child with its configured model and effort on 2026-11-15. The static `RoleAgentDelivery` row still cites the older no-override run and remains `unsupported`; that observation does not change the status reported by enrollment, status, or doctor.

### OMP session runtime

OMP has no session-start hook file, so the generated extension module `extensions/atomic.ts` under the profile agent root delivers both the rule baseline and the session context, and re-supplies both on every `before_agent_start` turn.

```mermaid
sequenceDiagram
    %% source: atomic/internal/harness/omp/extension.go, atomic/internal/harness/omp/session.go
    participant O as OMP runtime
    participant X as atomic.ts
    participant A as atomic binary
    O->>X: session_start with ctx.cwd
    X->>A: hooks session-start, with --realm-primary for eligible startup
    A-->>X: session context text, 5000 ms timeout
    O->>X: before_agent_start
    X->>X: restart on cwd change or when leaving the primary transcript
    X-->>O: systemPrompt with atomic-rules and atomic-session-context
    O->>X: session_switch with ctx.cwd
    X->>A: reload ordinary context without --realm-primary
    O->>X: tool_call
    X-->>O: block on exact bash predicate, else record read path
```

- **session context**: `loadSessionContext` runs `atomic hooks session-start --format text --harness omp --cwd <cwd>`. It adds `--realm-primary` only when `primarySessionFile` identifies a fresh persisted primary session. A missing binary, a non-zero exit, or the timeout yields empty text without blocking startup.
- **reload**: `session_switch` calls `restart` even when the directory is unchanged. `/move` fires no event, so `before_agent_start` compares resolved directories and also checks whether the session left its original primary transcript. `restart` reloads ordinary context without realm guidance.
- **dedupe**: each turn removes prompt parts whose first line carries Atomic's tag and marker (`atomic-omp-runtime` for rules, `atomic-omp-session-context` for context), then appends fresh copies, so blocks are replaced, never stacked.
- **baseline bound**: `BuildSessionDelivery` measures the static rule index in UTF-16 code units. An index over `BaselineByteBound` (8192) is suppressed whole, never truncated.
- **wired events**: `before_agent_start`, `session_switch`, and `tool_call` are wired only when their role is supported; the other three are always wired and marked observation-only in the plan, though `session_start` also starts the context load. `RegisteredEvents` reads the rendered bytes, so an audit catches a template registering an unplanned event.
- **observation log**: with `ATOMIC_OMP_RUNTIME_LOG` set, the module appends JSON lines that `ReadRuntimeLog` parses; unset disables observation, not delivery.

The extension is a ledger-owned `file` row per profile. An unowned extension follows the replace-or-leave-unowned decision, but `PlanProtectedAgents` refuses an edited owned extension under either decision.

### Codex `hooks.json` members and trust

Atomic owns the `SessionStart` member (matcher `startup|resume`, command `atomic hooks session-start --harness codex`) and the `PreToolUse` member (matcher `apply_patch`, command `atomic hooks pre-tool-use`) in `$CODEX_HOME/hooks.json`. Codex runs each only after the user trusts it, and Atomic never writes trust.

`planSessionHook` digests both owned members as one `settings` resource and decides their fate before any write:

| Observed members | Decision | Result |
|---|---|---|
| `hooks.json` does not parse | any | blocker naming the file |
| absent | any | write the members |
| `CodexLegacyDigest`: `SessionStart` alone, as written before `PreToolUse` existed | any | write, which adds `PreToolUse` |
| recorded row, same digest | any | converged |
| recorded row, digest changed, row is canonical or legacy | `--replace` | rewrite |
| recorded row, digest changed | otherwise | blocker: changed after Atomic wrote it |
| unrecorded, canonical form | any | write and record |
| unrecorded, other form | `--replace` | rewrite |
| unrecorded, other form | `--leave-unowned`, or recorded as left | leave it, record left |
| unrecorded, other form | none | blocker |

`applySessionHook` saves the member's `settings` row to the ledger before the write, so a crash leaves a claim that repair, status, and uninstall can reach. A first enrollment saves the target record with it. A skipped or failed write undoes the row.

`ObserveSessionHookTrust` and `ObservePreToolUseHookTrust` read `config.toml` `[hooks.state]` under the key `<hooks.json path>:<event>:<group>:<handler>` (`session_start` or `pre_tool_use`) and compare `trusted_hash` with `trustedMember.identityHash`, which mirrors Codex's own hook hash with the 600-second default timeout. The result is `trusted`, `untrusted`, `modified` (a stale trusted hash that Codex will not run), or `unknown` (including a member left unowned). `InspectSessionHookActivation` also checks enrollment, whether the hook feature or member is disabled, and whether the owned definition matches the canonical or legacy digest. A trust hash alone does not make realm startup active. The general `session-context` row remains `partial`: the runtime evidence covers primary startup, not resume or child delivery. Codex plans still report `session-context delivery` as unproven.

### Realm instructions at native startup

Realm startup can deliver `.agents/realm.md` and the user's local `AGENTS.local.md` without making the private file shared.

Claude returns only team text from its startup hook and imports private text separately; OMP and Codex return both through the startup context.

```mermaid
sequenceDiagram
    %% source: atomic/cmd/atomic/cmd_hooks.go, atomic/internal/realmshare/instructions_context.go
    accTitle: Reviewed realm instructions at startup
    accDescr: A native startup callback resolves an eligible local realm and reads its current team source. Claude imports private text through its loader instead of the hook.
    participant N as Native harness
    participant H as cmd_hooks.go
    participant R as SessionInstructions
    participant C as Managed checkout
    N->>H: Eligible startup callback
    H->>H: sessionInstructionRealm
    H->>R: Read guidance for the resolved realm
    R->>R: Check enrollment and link receipt
    R->>C: Check clone ownership and trusted mapping
    C-->>R: Current .agents/realm.md
    alt Claude local hook
        R->>R: checkClaudeRealmContext
        R-->>H: Team text only
    else OMP or Codex
        R->>R: Read local AGENTS.local.md
        R-->>H: Team text followed by private text
    end
    H-->>N: Return context in native format
```

| Harness | Startup gate and delivery | Runtime observation (macOS) |
|---|---|---|
| Claude | An optional `SessionStart` member with matcher `startup` in [`.claude/settings.local.json`](../../.claude/settings.local.json) returns only team text. The realm's [`CLAUDE.md`](../../CLAUDE.md) imports `AGENTS.local.md` separately. | `TestClaudeRealmSharingStartupRequest` checks independent fresh publisher and joiner launches. Each tools-disabled Messages request contains the team text and only that developer's private text. |
| Codex | The owned user hook must be active. The CLI adds realm text only for native stdin with `hook_event_name: "SessionStart"` and `source: "startup"`, without a cwd or repo override. | `TestCodexRealmSharingStartupRequest` compares fresh untrusted and trusted requests. Installed steering remains in both; only exact native trust adds ordinary hook context and the team and joiner-private text. |
| OMP | `primarySessionFile` requires a fresh persisted session identity, a matching cwd, and no inherited transcript. The extension loads the team and private text into the ordinary session-context block. | `TestOMPRealmSharingStartupRequest` checks a tools-disabled persisted launch and confirms that `--no-session` and `--resume` retain the Atomic baseline without realm guidance. |

The scope check rejects a nested repository and a linked path that escapes its verified target or crosses another alias. The reader requires a matching link receipt, clone owner, and trusted definition with the exact instruction mapping. Pending local operations suppress delivery. The team source must be valid UTF-8 text within 10,000 bytes; Claude's serialized hook output has the same byte limit. The startup fixtures capture requests without a model reply. They do not establish delivery in interactive, resumed, or child sessions.

### Optional Claude realm setup

`previewInstructions` requires the configured Claude target to be enrolled, `claude` to be on `PATH`, and the private file and native edits to pass its checks. `applyInstructions` rechecks the reviewed team source before recording activation.

The reviewed instruction link can succeed while leaving Claude's native files untouched.

```mermaid
flowchart TD
    %% source: atomic/internal/realmshare/instructions.go, atomic/internal/harness/claude/realm.go
    accTitle: Optional Claude startup setup
    accDescr: An instruction link may be recorded without changing Claude files. Only an eligible reviewed setup writes the local hook and private import.
    P["previewInstructions"] --> A["applyInstructions"]
    A --> V{"Reviewed source<br/>still matches?"}
    V -->|no| E["Refuse activation"]
    V -->|yes| T{"ClaudeTarget set?"}
    T -->|no| L["Leave Claude files<br/>unchanged"]
    T -->|yes| W["writeInstructionChange<br/>for reviewed edits"]
```

The setup creates a missing `AGENTS.local.md` without replacing an existing entry. It reuses an effective private import already in [`CLAUDE.md`](../../CLAUDE.md), or appends a managed block. The local member runs `atomic hooks session-start --harness claude --realm-instructions`; the hook and managed import carry separate ownership receipts. A conflicting hook or an unsafe loader leaves Claude setup unchanged, and unlink removes only the recorded native entries.

### Realm artifact discovery and selection

Native support is per artifact, not per harness. `RoleRealmSkill`, `RoleRealmCommand`, and `RoleRealmAgent` govern fresh launches from the realm root. They do not change the capability rows for globally installed artifacts. The discovery and invocation observations below are from macOS.

| Harness | Skill | Slash workflow | Agent |
|---|---|---|---|
| Claude Code 2.1.328 | `.claude/skills/<name>`: listed and body delivered on named slash invocation | `.claude/commands/<name>.md`: listed and body delivered on named slash invocation | `.claude/agents/<name>.md`: listed and body delivered with `--agent` for the primary agent, not proof of delegation |
| Codex CLI 0.147.0 | `.agents/skills/<name>`: app-server lists the skill; only explicit selection delivers its body in the fixture | Unsupported | Unsupported |
| OMP 18.22.2 | `StatusPartial`: the canonical `.agents/skills/<name>` link was discoverable with `Read` available, but `/skill:` stayed literal in print mode. Invocation is unverified; native activation is unsupported and never attested as `active`. | `.agents/commands/<name>.md`: print-mode slash input expands the body and arguments | Unsupported |

`TestClaudeRealmArtifactsReviewedLink`, `TestCodexRealmArtifactSkillReviewedLink`, and `TestOMPRealmArtifactCandidates` also probe a separate nested Git member. The tested realm-root artifacts are absent from the member's native listing or request, as applicable. The fixtures establish discovery or request content, not a model reply, tool permission, or support in an existing session. Realm activation checks only the effective default OMP profile, not named profiles or alternate agent directories.

### Native artifact attestation

An approved logical link exposes the source; Atomic attests native activation only when a supported capability matches the enrolled executable and the approved links still verify.

```mermaid
flowchart TD
    %% source: atomic/internal/realmshare/artifact_policy.go, atomic/internal/realmshare/artifact_activation.go, atomic/internal/realmshare/artifact_version.go, atomic/internal/realmshare/links.go
    accTitle: Native artifact attestation
    accDescr: Review checks source and capability, then verifies the effective enrolled executable. Approved links and executable evidence must still match before status reports activation.
    R["reviewArtifact"] --> S{"Supported role<br/>and native identity?"}
    S -->|no| L["No native attestation"]
    S -->|yes| P{"probeArtifactVersion<br/>matches tested row?"}
    P -->|no| L
    P -->|yes| E{"Approved, witnessed<br/>links?"}
    E -->|no| L
    E -->|yes| V["recordArtifactVersions"]
    V --> A["reportOwnedArtifact"]
```

Claude uses a separate symlink under [`.claude/`](../../.claude); the supported Codex skill and OMP workflow use their canonical `.agents/` links without another projection. Artifacts in global profile paths or separate Git repositories are out of scope. Review runs `--version` on an independently installed executable outside the realm and managed checkouts. Status compares the saved link, profile, executable identity, and capability row version without running the executable. If the attestation drifts, status retains the link and calls for review again.

### Shared wiki write permissions

Link approval trusts future content updates to selected units from the bound remote. It neither grants native tool permissions nor changes sandbox settings. A directive in a reviewed artifact can still cause a harness to use its existing tools or run supporting scripts when invoked.

| Saved permission fixture | Native setting | Observed boundary (macOS) |
|---|---|---|
| `TestClaudeRealmWikiSavedWrite` | `permissions.additionalDirectories` in [`.claude/settings.local.json`](../../.claude/settings.local.json) | A fresh realm-root launch in `acceptEdits` mode denies `Write` without the managed checkout in the list. With the grant, both the logical wiki path and its target show the written file. |
| `TestCodexRealmWikiSavedWrite` | `sandbox_workspace_write.writable_roots` in a trusted project `.codex/config.toml` | A fresh realm-root `workspace-write` launch with approval set to `never` denies the shell write without the checkout in the list. With the grant, the bytes change through the wiki symlink. |

These fixtures run without a realm instruction hook. Link review prints the physical checkout path so the user can grant access through native settings and start a new session.

### Codex edit-time cards

Codex has no rule surface, so wiki cards reach a Codex session only through the `PreToolUse` member on `apply_patch`. The hook's payload handling, patch-path matching, once-per-session sent list, and fail-open exit belong to [`docs/wiki/config.md`](config.md).

- **trust**: the member runs only after the user trusts it in `/hooks`; `ObservePreToolUseHookTrust` reports its state as described under the `hooks.json` members above.
- **capability**: the `wiki-card-delivery` row is `partial` on `$CODEX_HOME/hooks.json PreToolUse apply_patch`: a primary model turn received the matching card before its first `apply_patch`, not its second. Reads, shell edits, resume, and child delivery remain unproven, and the member needs `/hooks` trust review. Every Codex plan therefore still reports `repository wiki pointer cards` as unproven. `RulesStatus` reports a Codex target with no recorded tier as `harness.WikiCardTier`, which is `hook-required` for any row status other than `unsupported`.

### Codex plugin registration

Codex owns its registry format, so `Enroll` writes files only and `DefaultRegister` drives the Codex CLI, verifying the result through `plugin list` and the filesystem rather than exit status.

```mermaid
sequenceDiagram
    %% source: atomic/internal/harness/codex/register.go, atomic/internal/harness/codex/lifecycle.go
    participant R as DefaultRegister
    participant C as codex CLI
    participant F as CODEX_HOME
    R->>C: plugin list --json
    C-->>R: installed and enabled flags
    Note over R: installed but disabled refuses
    R->>C: plugin marketplace add package root --json
    R->>C: plugin add atomic@atomic-claude --json
    R->>C: plugin list --json
    R->>F: stat plugins/cache/atomic-claude/atomic/1.0.0
    R->>R: recordCacheOwnership as tree row
    Note over R,C: a failure removes only entries this call added
```

`codex.converge` skips registration when `registrationCurrent` finds the marketplace, the plugin, and a cache whose tree digest matches the published plugin, and only refreshes the cache row's digest. A plugin the user removed after Atomic registered it (cache row present, plugin entry and cache gone) is reported as unproven and re-registered only under `--replace`. `config.toml` is never a ledger resource, because uninstall would then delete user configuration. At target uninstall, `RemovedFn` unregisters when the cache row was removed or discarded; a failure becomes a `Removal.Notices` line naming the `codex plugin remove` commands. `CODEX_BIN` overrides the executable.

Before refreshing an existing cache, `DefaultRegister` backs it up. An unowned cache requires `--replace`; `--leave-unowned` refuses to refresh it.

### Repository wiki pointer cards

Canonical cards live once at `<state-root>/rules/wiki/<domain>.md` and are committed. Claude reads them through one directory link and OMP through one committed link per card, so every clone carries the same cards and no harness needs a second authored copy.

```mermaid
flowchart TD
    %% source: atomic/cmd/atomic/cmd_cards.go, atomic/internal/harness/claude/cards.go, atomic/internal/harness/omp/rules.go
    CR["convergeRepoCards"] --> CL{"Claude enrolled<br/>or link forced?"}
    CL -->|yes| EL["claude.EnsureCardLink"]
    CR --> OE{"OMP enrolled?"}
    OE -->|yes| RR["wiki.RenderRepoCards<br/>unless rendered"]
    RR --> PP["PublishProjectCards"]
    PP --> W{"state root<br/>inside repo?"}
    W -->|yes| LK["atomic-wiki-domain.md<br/>relative symlink"]
    W -->|no| CP["atomic-wiki-domain.md<br/>generated copy"]
```

- **Claude link**: `EnsureCardLink` writes `.claude/rules/atomic -> ../../<state-root>/rules` as a `symlink` row. A link with the expected target and no row is `adopted` (a teammate's clone); anything else at that path is `ErrCardLinkConflict`. No link is written when the state root is [`.claude`](../../.claude). When a repository ignore rule hides the link, `exposeLink` appends a negation; an ignore file outside the repository is only reported.
- **Claude copy**: a state root outside the repository gets a `tree` copy at [`.claude/rules/atomic/wiki/`](../../.claude/rules/atomic/wiki), staged outside [`.claude/rules/`](../../.claude/rules) and renamed in, with `/rules/atomic/` appended to [`.claude/.gitignore`](../../.claude/.gitignore).
- **canonical frontmatter**: OMP lists a card only by `description` and `globs`, so `wiki.renderPointerCard` writes `description`, `globs`, and `paths` into the canonical card. `rules.CardDescription` supplies the description: the first non-blank body line with heading marks stripped, else `Atomic wiki card for <domain>`. `rules.parse` skips `description` and `globs` on a wiki card, and `paths` stays the scope Atomic reads. `convergeRepoCards` re-renders older cards through `wiki.RenderRepoCards` before publishing, unless the caller has already refreshed them.
- **OMP links**: when the resolved state root is inside the repository, `LoadProjectCards` gives each card the `LinkTarget` `../../<state-root>/rules/wiki/<domain>.md`. `PublishProjectCards` writes `.omp/rules/atomic-wiki-<domain>.md` as a relative symlink, created under a fresh random temporary name beside the entry (`symlinkTemp`, never reusing an existing entry) and renamed over it, recorded as a `symlink` row whose digest covers the link text. A link with the expected target and no row is adopted, as the Claude link is.
- **OMP copy**: a state root outside the repository gets a generated flat file instead, with frontmatter `# generated by atomic; do not hand-edit` plus `description` and `globs`, published through the journaled transaction as a `file` row. Moving the state root outside the repository can replace an owned symlink with this copy. Publication verifies and replaces the link entry, not its canonical target; rollback restores the link.
- **staging and ignore rules**: inside a Git repository, `exposeLinks` asks `config.GitIgnoreSource` about each link path and reports an ignored one as `<path> is ignored by <source>, so Git will not track it and OMP will skip it`. With `Stage` set, each visible link is added to the Git index together with the canonical card it points to.
- **OMP conflicts**: an existing entry that is neither the projection, a ledger-recorded write, nor the previously generated copy (`CopyDigest`) fails with `hold bytes Atomic did not record writing` and status `conflicted`. A generated copy from an earlier version is replaced by the link without a conflict.
- **pruning**: a dropped card's entry is removed when its row matches. An unrecorded link is removed only when it dangles and holds exactly the target Atomic would write for its name (`linkTarget`, `../../<state-root>/rules/wiki/<domain>.md`); anything else is kept and reported.
- **legacy trees**: `.omp/rules/atomic/wiki`, `.omp/rules/atomic-wiki`, and `.claude/rules/atomic-wiki` are removed through `harness.RetireTree` only when a ledger row matches their bytes.
- **callers**: `atomic install` and `atomic update` (working-directory repository only), `atomic repo init`, `wiki.ProjectRepoCards` after a wiki refresh, and `config.AfterRepoStateMigration`, which also forces the Claude link and stages the links and cards. Session start writes no card. `ProjectRuleStatus` reports the card surface without writing.

### Rule enforcement tiers

A rule's tier comes from the target's capability evidence, not from intent, and a partial row counts as unproven.

```mermaid
flowchart TD
    %% source: atomic/internal/rules/project.go, atomic/internal/harness/rule.go
    R["rules.Select<br/>RuleRecord, Evidence"] --> S{"StaticScope<br/>supported?"}
    S -->|yes| NS["native-scope"]
    S -->|no| P{"PreOperation and<br/>ContextReturn?"}
    P -->|yes| HR["hook-required"]
    P -->|no| UN["unsupported"]
```

`harness.RuleEvidence` sets each `rules.Evidence` field from `CapabilityMatrix.Supports`, so a `partial` row is false. `deny-enforced` exists in `artifacts.EnforcementTier` but `Select` never returns it, because a prose record carries no machine predicate. The rule corpus parses into checkout-independent `RuleRecord`s with a producer-qualified identity (`shipped` or `wiki`), and `rules.CompileGlob` translates each glob into a regex that Go and JavaScript read alike, refusing anything it cannot translate exactly. A rule whose glob does not translate is listed as undeliverable rather than approximated. A Codex wiki card's tier comes from `harness.WikiCardTier`, not `Select`, because its delivery is the `PreToolUse` hook rather than a rule surface.

### Removal

A target uninstall deletes only resources whose bytes still verify, so one changed file skips itself and the rest of the target still uninstalls.

```mermaid
flowchart TD
    %% source: atomic/internal/harness/uninstall.go
    R["planTargetRemoval<br/>per owned row"] --> S{"KindSymlink?"}
    S -->|yes| L["Left: claim released,<br/>file kept"]
    S -->|no| SH{"another target's row<br/>at the same path?"}
    SH -->|yes| RT["Retained"]
    SH -->|no| V{"verifyOwned"}
    V -->|"bytes changed"| SK["Skipped, row kept"]
    V -->|ok| RM["Removed"]
    SK -.->|"--discard-changed,<br/>confirmed per id"| DC["Discarded,<br/>backup kept"]
```

`--discard-changed` asks once per skipped resource and refuses the whole removal when a resource changed after the printed plan. Discarded bytes are backed up under `~/.atomic/backups/discard-<stamp>/`. `settings` rows go last, because the `outputStyle` member is dropped only after the style file it names is gone. A target keeps its enrollment record while any resource stays skipped. `atomic harness uninstall --all` recovers journals, removes every target, then runs `installstate.Cleanup`, preserving `config.toml`, `profile.md`, `wikis.md`, backups, and anything an unresolved journal still references.

## Where it lives

### Adapter contract and shared projection

| Path | Role |
|---|---|
| [`atomic/internal/harness/harness.go`](../../atomic/internal/harness/harness.go) | `Instance`, the `Adapter` interface (`Kind`, `Discover`, `Capabilities`, `Lifecycle`), and the shared errors `ErrUnsupported`, `ErrPlanNotApproved`, `ErrEvidenceConflict`, `ErrSharedResource`, `ErrNoInstance`, `ErrAmbiguousSelection`, `ErrNotInstalled`. |
| [`atomic/internal/harness/kind/kind.go`](../../atomic/internal/harness/kind/kind.go) | `Kind` leaf package (`claude`, `omp`, `codex`) so packages harness imports can name a kind. |
| [`atomic/internal/harness/registry.go`](../../atomic/internal/harness/registry.go), `selection.go`, `target.go` | `Registry`, `Selector`/`Select`, `Target` with `ParseKey` and the `Status` vocabulary. |
| [`atomic/internal/harness/lifecycle.go`](../../atomic/internal/harness/lifecycle.go) | `Lifecycle` hooks (`ProjectFn`, `ConvergeFn`, `VerifyFn`, `RemoveFn`, `RemovedFn`) and `Plan`, `Convergence`, `Removal`. A nil hook returns `ErrUnsupported`. |
| [`atomic/internal/harness/capability.go`](../../atomic/internal/harness/capability.go) | `CapabilityMatrix`, the `Role` vocabulary, and `ClaudeCapabilities` (2.1.273), `OMPCapabilities` (18.1.18, some rows 18.18.3), `CodexCapabilities` (0.147.0). |
| [`atomic/internal/harness/agent.go`](../../atomic/internal/harness/agent.go), `overlay.go` | Agent projections, `UserPolicyKeys`, `AgentFiles`, `AgentClaims`, `PlanAgents`, `RetireAgents`, and `Overlay`. |
| [`atomic/internal/harness/skill.go`](../../atomic/internal/harness/skill.go), `rule.go` | `ProjectSkills` with collision and reference checks; `ShippedRuleSources`, `ProjectClaudeRules`, `RuleGaps`, `RuleEvidence`, `WikiCardTier`. |
| [`atomic/internal/harness/generation.go`](../../atomic/internal/harness/generation.go), `resource.go` | `EnsureSharedGeneration`, `AssertSharedConsumers`; `Resource` with `Consumers` (enrolled) kept apart from `VisibleTo` (unenrolled). |
| [`atomic/internal/harness/enrollment.go`](../../atomic/internal/harness/enrollment.go), `evidence.go` | `Enroll` for an approved target, `EnrolledKinds`; re-exported ownership evidence. |
| [`atomic/internal/harness/status.go`](../../atomic/internal/harness/status.go), `uninstall.go`, `retire.go` | `RowStatus` (`applied`, `stale`, `missing`, `conflict`, `unverifiable`); removal planning and application; `RetireTree` and the legacy card paths. |
| [`atomic/internal/harness/detect.go`](../../atomic/internal/harness/detect.go), `provider.go` | `Detect` (environment markers, graded `strong`/`weak`), `SelectAgentsHarness`; `ProviderID` rejects concrete provider or model tokens in generated bytes. |

### Adapters

| Path | Role |
|---|---|
| [`atomic/internal/harness/claude/claude.go`](../../atomic/internal/harness/claude/claude.go), `lifecycle.go` | Discovery of `CLAUDE_CONFIG_DIR` plus a distinct `~/.claude`; `Generation` digest over the embedded manifest; `ApplyOwnedSettings`. |
| [`atomic/internal/harness/claude/artifacts.go`](../../atomic/internal/harness/claude/artifacts.go), `evidence.go` | `GlobalArtifacts` (manifest, steering block, agent overlays) and the claims that mirror it. |
| [`atomic/internal/harness/claude/migration.go`](../../atomic/internal/harness/claude/migration.go), `steering.go` | `PlanMigration`, `Migrate`, `ImportMutable`, `Verify`; `MigrateScope`, `ConvertScope`, `IsNativeRoot`, and the mode-shaped `planPair`. |
| [`atomic/internal/harness/claude/cards.go`](../../atomic/internal/harness/claude/cards.go) | `EnsureCardLink`: link, copy, adoption, ignore-rule negation. |
| [`atomic/internal/harness/omp/omp.go`](../../atomic/internal/harness/omp/omp.go), `lifecycle.go`, `enroll.go` | Profile discovery through `omp config path --json`; plan, `Enroll`, `Claims`, `Resources`. |
| [`atomic/internal/harness/omp/package.go`](../../atomic/internal/harness/omp/package.go), `kinds.go`, `gaps.go`, `models.go` | `BuildPackage`, native-kind copies, unproven kinds, semantic model roles with no provider IDs. |
| [`atomic/internal/harness/omp/steering.go`](../../atomic/internal/harness/omp/steering.go) | `SteeringBlock` and `SteeringDigest`. |
| [`atomic/internal/harness/omp/session.go`](../../atomic/internal/harness/omp/session.go), `extension.go` | `BuildSessionDelivery`, deny predicates, runtime log parsing; `RenderExtension` and the module template. |
| [`atomic/internal/harness/omp/rules.go`](../../atomic/internal/harness/omp/rules.go) | Shipped-rule projection, `BuildProjectCards`, `LoadProjectCards` (link targets), `PublishProjectCards`, `exposeLinks`, `ProjectRuleStatus`. |
| [`atomic/internal/harness/codex/codex.go`](../../atomic/internal/harness/codex/codex.go), `lifecycle.go`, `enroll.go` | `CODEX_HOME` discovery; plan, converge with registration, `Enroll`, `Claims`, unregister at removal. |
| [`atomic/internal/harness/codex/plugin.go`](../../atomic/internal/harness/codex/plugin.go), `matcher.go`, `steering.go` | `BuildPlugin` (marketplace, manifest without hooks, skills, rules, index, matcher), `CodexSteering` block. |
| [`atomic/internal/harness/codex/hooks.go`](../../atomic/internal/harness/codex/hooks.go), `register.go`, `status.go` | Owned `hooks.json` member plan and write, `ObserveSessionHookTrust`, `ObservePreToolUseHookTrust`; `DefaultRegister`, `DefaultUnregister`, `ObserveRegistration`; doctor surface rows. |
| [`atomic/internal/harness/claude/realm.go`](../../atomic/internal/harness/claude/realm.go) | Projects and verifies the realm-local `SessionStart` member without taking ownership of the settings file. |

### Realm startup and artifact activation

| Path | Role |
|---|---|
| [`atomic/cmd/atomic/cmd_hooks.go`](../../atomic/cmd/atomic/cmd_hooks.go) | Dispatches native startup, checks its event and local realm boundary, and formats returned context. |
| [`atomic/internal/realmshare/instructions.go`](../../atomic/internal/realmshare/instructions.go), [`atomic/internal/realmshare/instructions_context.go`](../../atomic/internal/realmshare/instructions_context.go) | Reviews and records local instruction setup, then revalidates the trusted mapping and separates team from private delivery at startup. |
| [`atomic/internal/realmshare/artifact_policy.go`](../../atomic/internal/realmshare/artifact_policy.go), [`atomic/internal/realmshare/artifact_activation.go`](../../atomic/internal/realmshare/artifact_activation.go), [`atomic/internal/realmshare/artifact_version.go`](../../atomic/internal/realmshare/artifact_version.go) | Validates authored metadata, computes native link effects, and attests executable identity and version against the capability row. |
| [`atomic/internal/runtimeproof/realm_sharing_claude_test.go`](../../atomic/internal/runtimeproof/realm_sharing_claude_test.go), [`atomic/internal/runtimeproof/realm_sharing_codex_test.go`](../../atomic/internal/runtimeproof/realm_sharing_codex_test.go), [`atomic/internal/runtimeproof/realm_sharing_omp_test.go`](../../atomic/internal/runtimeproof/realm_sharing_omp_test.go) | Native startup request evidence for shared and private guidance. |
| [`atomic/internal/runtimeproof/realm_artifacts_claude_test.go`](../../atomic/internal/runtimeproof/realm_artifacts_claude_test.go), [`atomic/internal/runtimeproof/realm_artifacts_codex_test.go`](../../atomic/internal/runtimeproof/realm_artifacts_codex_test.go), [`atomic/internal/runtimeproof/realm_artifacts_omp_test.go`](../../atomic/internal/runtimeproof/realm_artifacts_omp_test.go) | Discovery and explicit invocation evidence at the realm root and member boundary. |
| [`atomic/internal/runtimeproof/realm_wiki_claude_write_test.go`](../../atomic/internal/runtimeproof/realm_wiki_claude_write_test.go), [`atomic/internal/runtimeproof/realm_wiki_codex_write_test.go`](../../atomic/internal/runtimeproof/realm_wiki_codex_write_test.go) | Compare fresh native writes with and without saved checkout permissions. |

### Orchestration and CLI

| Path | Role |
|---|---|
| [`atomic/internal/install/install.go`](../../atomic/internal/install/install.go) | `Steps`, `DefaultRegistry`, `Resolve` (with installed-harness detection), `Converge`, `ConvergeEnrolled`, `Adopt`, `AdoptLegacyClaude`. |
| [`atomic/internal/install/report.go`](../../atomic/internal/install/report.go), `rules.go` | `List`, `Status`, `Diff`; `RulesStatus`, `RulesSync`. |
| [`atomic/internal/install/uninstall.go`](../../atomic/internal/install/uninstall.go) | `UninstallTarget` (raw unparseable keys included), `UninstallAll`, dry-run plans, `Recover`, `PreviewRecovery`. |
| [`atomic/cmd/atomic/cmd_install.go`](../../atomic/cmd/atomic/cmd_install.go) | `atomic install` flags: `--harness`, `--instance`, `--all`, `--replace`, `--leave-unowned`, `--dry-run`, `--yes`, `--json`. |
| [`atomic/cmd/atomic/cmd_harness.go`](../../atomic/cmd/atomic/cmd_harness.go) | `atomic harness` verbs, including `adopt --acknowledge-snapshot`, `uninstall --all --discard-changed`, `recover --rollback`. |
| [`atomic/cmd/atomic/cmd_state.go`](../../atomic/cmd/atomic/cmd_state.go) | `atomic state adopt` (`--dir`, `--clear`, `--dry-run`, `--json`) and `atomic state migrate`; behavior in [`docs/wiki/config.md`](config.md). |
| [`atomic/cmd/atomic/cmd_cards.go`](../../atomic/cmd/atomic/cmd_cards.go) | `convergeRepoCards` (`cardWrite` fields `link`, `stage`, `rendered`) and the hooks it installs into `config` and `wiki`. |
| [`atomic/cmd/atomic/cmd_steering.go`](../../atomic/cmd/atomic/cmd_steering.go) | `convergeSteeringMode` and `cwdSteeringRoot`, called from `atomic repo init` and `atomic update`. |
| [`atomic/cmd/atomic/cmd_claude.go`](../../atomic/cmd/atomic/cmd_claude.go) | Legacy `atomic claude` verbs; enrolled roots route through the install engine. |

### Durable state, primitives, and corpus

| Path | Role |
|---|---|
| [`atomic/internal/installstate/schema.go`](../../atomic/internal/installstate/schema.go), `lock.go`, `flock.go` | `Header` refusal of newer state; `AcquireLock` with writer identity. |
| [`atomic/internal/installstate/ledger.go`](../../atomic/internal/installstate/ledger.go), `target.go` | `Ledger` (`Upsert`, `Find`, `RemoveRows`), `Row`, `AppliedValue`, `LeftResource`, `TargetRecord`. |
| [`atomic/internal/installstate/journal.go`](../../atomic/internal/installstate/journal.go), `transaction.go` | `Journal`, `Mutation`, unit states; `Transaction` ordering. |
| [`atomic/internal/installstate/recovery.go`](../../atomic/internal/installstate/recovery.go), `legacy.go` | Recovery decisions and rollback; `PlanAdoption`, `Adopt`, `RecoverJournals`, `RollbackJournals`, simulations. |
| [`atomic/internal/installstate/classify.go`](../../atomic/internal/installstate/classify.go), `retention.go` | Installation-state classifier; `ComputeRetention` and `Cleanup` for full uninstall. |
| [`atomic/internal/managedfile/managedfile.go`](../../atomic/internal/managedfile/managedfile.go), `observe.go`, `evidence.go` | `<atomic>` block boundaries, `ReplaceBlock`, `AppendBlock`, `RemoveBlock`; `Observe`, `TreeDigest`, resource kinds; `Claim`, `Assess`. |
| [`atomic/internal/managedfile/publish.go`](../../atomic/internal/managedfile/publish.go), `backup.go` | Atomic file writes, journaled tree publication, durable backups. |
| [`atomic/internal/rules/`](../../atomic/internal/rules) | `RuleRecord` parsing, `Bind`, `CompileGlob`, `Matcher`, `Select`; `card.go` holds `CardDescription` and `YAMLString`, shared by the canonical card and the OMP copy. |
| [`atomic/internal/artifacts/`](../../atomic/internal/artifacts) | `Catalog` (`Load` from [`context/`](../../context), `NewCatalog`), artifact kinds, delivery and tier constants, `Renderer`. |
| [`atomic/internal/embeddedcorpus/embeddedcorpus.go`](../../atomic/internal/embeddedcorpus/embeddedcorpus.go) | `Load` builds the catalog from the embedded bundle, the source both OMP and Codex adapters publish from. |
| [`atomic/internal/runtimeproof/`](../../atomic/internal/runtimeproof) | Bounded launches of real harness binaries against isolated homes; OMP scenarios enroll through the production adapter. Filesystem observation skips descendants that vanish during enumeration. Imported by its tests only. |
| [`atomic/internal/ids/ids.go`](../../atomic/internal/ids/ids.go) | `Slug` and `ShortID` helpers; imported by [`atomic/internal/bus/room.go`](../../atomic/internal/bus/room.go). |

## Constraints


- **Public-doc contracts kept out of the guides.** Lifecycle mutations take an advisory lock, and unresolved journals recover oldest-first before planning; ownership lives in `~/.atomic/install/ledger.json` with in-flight state under `~/.atomic/install/{journals,transactions}/`. `atomic update` takes over an update lock older than `selfupdate.StaleLockAfter` (10 minutes). `atomic claude install --no-hooks` skips hook registration without removing a registered hook; `atomic hooks uninstall` removes it, and a later update of an enrolled root can register it again. The OMP extension runs `atomic hooks session-start --format text --harness omp --cwd <cwd>` on `session_start`/`session_switch`, appends the output at `before_agent_start`, republishes missing wiki cards, and leaves context empty on a missing binary, failure, or timeout. An unenrolled Claude install over a CLAUDE.md with no `<atomic>` block leaves the file intact and writes `~/.atomic/proposed/CLAUDE.md`; `atomic prompt claude-merge` produces `CLAUDE.md.atomic-merged`.
- **Managed artifacts are refreshed, not preserved as overrides.** Atomic backs up owned agents and native-kind files before replacement or retirement, including edited bytes unless `--leave-unowned` blocks them. An edited owned OMP extension still blocks under every decision; a changed Codex hook member blocks until restored, removed, or `--replace`. Unowned files retain the replace-or-leave-unowned decision.
- **Never guess a block boundary.** A file with `<atomic>` tags that do not parse as exactly one block refuses with `carries an ambiguous <atomic> block`. Fixing the tags by hand is the only path forward; Atomic appends a block only to a file that never carried tags.
- **Bare `atomic install` skips a missing Codex root.** `atomic harness list` still reports it. Explicit Codex selection or `atomic install --all` can enroll it. `CODEX_HOME` takes precedence over `~/.codex`.
- **Do not ignore `.omp/rules/atomic-wiki-*.md`.** OMP's rule scan skips files any Git ignore source covers, judged on the link path, so an ignore rule hides every card from OMP. The links are committed beside the cards they point to; Atomic reports an ignored link and does not stage it.
- **Codex cards need trust.** An untrusted `PreToolUse` member never runs, so Codex sessions get no cards until the user trusts it in `/hooks`. Cards reach the model only on `apply_patch` edits, not on reads or shell edits.
- **A mode change converts only the working directory's scope.** `atomic update` reshapes the pairs at `cwdSteeringRoot`; other repositories keep their old shape until `atomic repo init` or `atomic update` runs there, or `atomic wiki init` reshapes their wiki pair alone.
- **Agents carry no user policy.** An agent declaring `model`, `effort`, `tools`, `disallowedTools`, or `mcpServers` fails projection, which fails `BuildPackage`, `BuildPlugin`, and every install. Model choice belongs in `config.toml` overrides.
- **No concrete provider or model IDs in generated bytes.** `BuildPackage` and `BuildPlugin` refuse any file matching `harness.ProviderID` (for example `openai/` or `claude-` followed by a digit).
- **One generation per shared package.** A row for a target the ledger does not enroll, whose key still parses, pins the OMP package or Codex plugin tree; `EnsureSharedGeneration` then refuses before mutation. Enrolled consumers are rewritten in the same commit, never treated as pins.
- **A disabled Codex plugin stays disabled.** `DefaultRegister` refuses to re-enable it, and a plugin the user removed is re-registered only with `--replace`.
- **Capability rows decide what ships.** Flipping a row in `capability.go` changes which OMP kinds are copied, which extension events are wired, and which rules get a tier. [`docs/research/harness-capability-matrix.md`](../research/harness-capability-matrix.md) holds the evidence each row cites.
- **Bounds suppress, never truncate.** An OMP baseline index over 8192 UTF-16 units ships no baseline block; a Codex index over `InstructionByteBound` (32 KiB) is refused. A truncated index would misreport rules.
- **Consent is explicit.** Without a terminal and without `--yes`, every mutating verb refuses. `--replace` and `--leave-unowned` are mutually exclusive, and `--all` with `--harness` or `--instance` is refused so a named harness is never dropped.
- **Newer state is read-only to an older binary.** A ledger or journal with a higher `SchemaVersion` or `MinimumReader` refuses before any mutation; downgrading the binary after an upgrade blocks installs until the newer binary is back.
- **Realm artifacts cannot declare native grants.** The metadata validator rejects tool grants or dependencies, hooks, MCP configuration, and plugin activation. For a skill's `agents/openai.yaml`, it accepts only the `policy.allow_implicit_invocation: false` setting.

## Coupling

- **bundle**: the Claude adapter and `embeddedcorpus.Load` read `embedded.Manifest()`, which `make bundle` writes from [`context/`](../../context). `claude.Generation` digests that manifest, so any corpus change makes every Claude row `stale`. `bundlespec.GlobalSteering` and `bundlespec.ScopeSteering` name the steering paths `Renderer` writes.
- **config**: owns `~/.atomic` path helpers (`config.LedgerPath`, `config.PackageRoot`, `config.TransactionDir`), the per-harness agent overrides (`AgentOverrides`) that `atomic config agents` edits after `harness.SelectAgentsHarness`, the repository state ladder behind `atomic state adopt|migrate`, `config.ResolveSteeringMode` behind the `[steering] claude` key, `config.CodexCardsSentPath`, the `hooks` package that owns the Claude `settings.json` and Codex `hooks.json` members and the `atomic hooks pre-tool-use` verb ([`docs/wiki/config.md`](config.md)), and `atomic update`, which calls `AdoptLegacyClaude` then `ConvergeEnrolled`. The legacy `claudeinstall` writer serves unenrolled Claude roots.
- **wiki** and **signals**: `/refresh-wiki` and the `atomic-wiki-inferrer` agent write the canonical cards under `<state-root>/rules/wiki/`; `wiki.ProjectRepoCards`, wired in `cmd_cards.go`, projects them after a refresh. The steering pair is written by `wiki.InitRepoScope` and `wiki.InitRealmScope` and reshaped by `wiki.ConvertSteeringPair`; `wiki.RenderRepoCards` re-renders canonical cards with `description` and `globs` before OMP publication.
- **realm sharing**: [`docs/wiki/wiki.md`](wiki.md) owns publication, the binding and link lifecycle, and sync. The harness reads native activation from those local receipts and does not make the startup settings or write grants portable.
- **code-intel**: `realm.MoveCodeIndexBlock` moves a realm's code-index block to the mode's file before the pair converters run.
- **doctor**: `checks_codex.go` reports `ObserveSessionHookTrust`, `ObservePreToolUseHookTrust`, `RuntimeState`, `RegistrationStateRow`, and `KindState`; `validate/projection.go` calls `artifacts.Load` and the agent projections to audit for policy-key leaks.
- **CLI verbs, bus, and retro**: `harness.Detect` is read by CLI verbs that name the running harness (`cmd_where.go`, `cmd_workflow.go`, `cmd_config.go`, `cmd_doctor.go`), bus identity, and retro; `bus` also uses `ids`.
- **commands**: `/atomic-help` documents `atomic install`, `atomic harness`, `atomic update`, and uninstall. See [Install](../guides/install.md) for a fresh installation, [Upgrade](../guides/upgrades/index.md) for migrations, and [Harness lifecycle](../reference/harness-lifecycle.md) for maintenance.
- **lockstep contracts**: [`docs/spec/omp-plugin-compatibility.md`](../spec/omp-plugin-compatibility.md) is the contract for this domain. `hooks.CodexSessionStartCommand`, `CodexSessionStartMatcher`, `CodexPreToolUseCommand`, and `CodexPreToolUseMatcher` must change together with `trustedMember.identityHash`, or every trusted member reads `modified`. A change to the owned member set also needs a predecessor digest like `CodexLegacyDigest`, or existing installs block instead of converging. The OMP extension's `loadSessionContext` arguments must match the flags `atomic hooks session-start` accepts.
- **design**: [`docs/design/omp-plugin-compatibility.md`](../design/omp-plugin-compatibility.md) carries the decision record; [`docs/design/uninstall.md`](../design/uninstall.md) is a pre-v6 record of the snapshot-based Claude uninstall and describes paths this domain no longer uses.
