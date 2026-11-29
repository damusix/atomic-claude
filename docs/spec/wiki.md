# Project wikis


## Goal


Use the realm root as the knowledge base. `atomic wiki scan` updates its local `index.md`; `atomic wiki stale` reports membership drift without writing. Repo `/refresh-wiki` and `atomic signals scan --out` keep their repo-specific contracts.

Design: `docs/design/wiki.md`.


## Non-goals


- Copying or synthesizing a member repo's wiki at realm scope.
- Discovering out-of-tree or monorepo sub-packages as members.
- Session-start nudges, ship-time markers, or artifact freshness.
- Creating, moving, or deleting a nested `wiki/` or changing its Git history.


## Success criteria


### `atomic wiki scan`

- [ ] `atomic wiki scan [--root=<path>]` writes `<realm>/index.md` and declares realm scope. A root reached from a recognised realm descendant is still the target. It does not scaffold `wiki/`.
- [ ] Member discovery stops at each `.git` boundary, excludes the root and old `wiki/`, and honors `[realm] repos`. The root index links `indexed` members to their repo wiki or legacy signals router and `pending` members to their directory. Old summaries do not affect status.
- [ ] Scan updates managed membership and bucket regions and preserves authored prose. An existing regular index without generated regions is valid; a symlink or malformed generated region is not.
- [ ] On the first explicit scan, carry existing applicable local bucket registrations forward when the root lacks its own. Never import registrations from an unverified or shared wiki link. Never modify the legacy source.
- [ ] Register the canonical root index in `~/.atomic/wikis.md` and enrolled steering. Replace matching legacy registrations without disturbing other entries. If a detected scope or config error prevents declaring scope, report it without rewriting that configuration.
- [ ] Print the member counts and statuses. Rebuild usable capture bucket indexes; for a bound realm, list verified linked and private buckets in the local index only.

### `atomic wiki linkify`

- [ ] Explicit `atomic wiki linkify` renders path citations in the root index and existing local legacy summaries and concerns. It does not scaffold directories or rewrite linked shared pages. Fenced code is untouched.

### `atomic signals scan --out`

- [ ] `atomic signals scan --out <dir>` writes the deterministic substrate under `<dir>` (`<dir>/docs/wiki/scan.md`) instead of under `<root>`; the scanned repo is never written to. Without `--out`, behavior is unchanged (existing signals tests stay green).

### `atomic wiki stale`

- [ ] `atomic wiki stale [--root=<path>]` is read-only and exits `0` no drift / `1` drift / `2` error.
- [ ] Reports changes in membership and status against the root `<wiki-scan>` block. Reads no authored frontmatter, hashes no files, and runs no Git.
- [ ] stdout uses `DRIFT added <path>`, `DRIFT removed <path>`, and `DRIFT status <path> <old>→<new>`. Missing index or absent scan region reports a missing baseline as drift without writing one. Malformed data reports an error.

### Scope boundaries

- [ ] `atomic wiki init --scope realm` writes scope only. `/refresh-wiki` acts on a repo and does not run realm commands.
- [ ] `atomic serve` uses the root index for realm navigation and does not use old shared index data as a membership baseline.
- [ ] The root index stays local: sharing and incoming definitions refuse this path. Individual content paths are still shared explicitly.

### Checklist + gates

- [ ] Rebuild the embedded skill bundle and run the focused wiki, discovery, sharing, and serve tests.
- [ ] Exercise a fresh realm and a legacy realm through the CLI with isolated user state.


## Approaches


See [the design](../design/wiki.md) for coexistence with legacy `wiki/`, local versus portable data, and reasons for rejecting the nested scaffold.


## Recommendation


Reuse the same discovery walk for `scan` and `stale`, the existing managed regions for the root index, and the existing local binding for private and verified linked bucket registrations.


## Checkpoints


| # | Checkpoint | Files/areas | Verifies |
|---|------------|-------------|----------|
| 1 | Index and membership | `atomic/internal/wiki` | Existing prose survives; malformed regions refuse writes; stale reports missing, added, removed, and changed member states without writing. |
| 2 | Discovery and projection | `atomic/internal/wiki`, `where`, `codeintel`, `doctor` | A fresh root resolves without a nested wiki; an old registration upgrades on explicit scan. |
| 3 | Commands and compatibility | `atomic/cmd/atomic`, `realmshare` | Init does not scaffold; legacy local registrations migrate without modifying their source; root index stays local through sharing. |
| 4 | Browser navigation | `atomic/internal/serve` | Root landing uses `index.md`; member content and verified legacy links keep their access boundaries. |


## Agent roles


Three agent types run a refresh, and which type authors a page is a contract rather than a convenience, because the harness has no way to enforce it.

| Agent | Role | Why this type |
|-------|------|---------------|
| `atomic-wiki-inferrer` | Orchestrates: scan, classify, dispatch, assemble the router, wire the `@`-ref. Authors no page. | Holds `Agent`. Its isolated context keeps `scan.md`, which runs to thousands of lines, out of the caller's. |
| `atomic-wiki-writer` | Authors one page per dispatch, from the source paths it is given. | Declares `skills: [atomic-writing]`, so the reading order, the diagram rules, and the voice load as context. Holds no `Agent`, so it cannot fan out. |
| `atomic-reviewer` | Gates each written page against the source and the page shape. | Already the repo's review gate; `skills:` carries `atomic-writing` for the shape checks. |

**Every dispatch names its `subagent_type` explicitly.** Frontmatter grants tools, not agent types: an agent holding `Agent` can spawn any registered type, and an omitted `subagent_type` falls back to `general-purpose`, which declares no `skills:` frontmatter. That fallback fails open — it produces a page that looks finished and skipped the contract entirely. Naming the type is the only guard available.

## Deterministic CLI contract


**Repo discovery (shared `scan`/`stale`).** Without a non-empty `[realm] repos` (next paragraph), recurse `<root>`'s children (never the root). Member iff `os.Lstat(<dir>/.git)` succeeds (dir or worktree file). On a member: record, don't descend. On a non-member: descend unless base name in the skip set or it's the `wiki/` dir. Sort for stable output.

**Declared roots (`[realm] repos`).** When the realm root's `<state-root>/atomic.toml` (`.atomic` by default) sets a non-empty `[realm] repos`, discovery walks only the directories its entries match instead of `<root>`'s children; each matched directory is walked the same way, so a matched repo is itself a member. Each entry is a root-relative path expanded as a doublestar glob over the root; wildcards never descend into a symbolic link, and every hit that is or passes through one is skipped with a warning. A matched root nested in another is dropped, and a match that is `wiki/`, under it, or has a skip-set segment is dropped silently. A `"."` match walks the whole root. A matched directory inside a member repo is still a root unless another match contains it, so a repo nested below it becomes a member. Unset key, absent file, `repos = []`, or a read, parse, or decode error walk the whole root. Problems are warnings, never failures: an entry that matches nothing, is empty, is absolute or leaves the root, or is an invalid pattern is skipped; a hit that is a file, a symbolic link, a path through one, or unreadable is skipped, and the entry's directory hits are still walked; `repos = []`, a read, parse, or decode error, and an unknown `realm.*` key also warn. When every entry is skipped, there are no members. `scan` prints warnings as `atomic wiki scan: warning: <msg>` and `stale` as `atomic wiki stale: warning: <msg>`, both on stderr; neither changes stdout nor the exit code. A recorded member outside the declared roots is reported by `stale` as `DRIFT removed <path>`. User-facing semantics and the warning table: `docs/reference/atomic-toml.md`.

**Classification and rendering.** `indexed` means a repo wiki or legacy signals router exists; otherwise the member is `pending`. `<wiki-scan>` carries membership and status. `<wiki-member-list>` renders the links relative to the realm root.

**`<wikis>` projection.** Keep `~/.atomic/wikis.md` authoritative and enrollment-based projection derived. Change only the matching legacy path on migration. Continue reporting unresolved projection divergence rather than importing unrelated user entries.

**`atomic signals scan --out <dir>`.** Writes the deterministic substrate under `<dir>` (`<dir>/docs/wiki/scan.md`) instead of under `<root>`. With `--out`, the scanned repo is never written to. Without it, unchanged.

**Missing baseline.** Stale exits 1 without writing when there is no root index or scan region. An invalid root index path or malformed scan region exits 2.


## Risks


| Risk | Likelihood | Mitigation |
|------|-----------|------------|
| Huge-tree recursion (home as root) | med | Stop at repo boundary + skip set (walk only; see `**` row) + start from children; README notes `root` is a project container. |
| `**` in `[realm] repos` reads the whole subtree | med | Accepted: glob expansion runs before the repo-boundary and skip-set filters; the reference recommends fixed-depth `*`. |
| `scan --out` regresses normal signals | med | `--out` is additive; the default path is unchanged. |
| Legacy registrations are silently lost | med | Migrate applicable local entries on explicit scan, or fail with a diagnostic if migration data is malformed. |
| Local paths are accidentally published | med | Reject the root index as either source or destination. Select portable bucket definitions by shared mapping. |
| `<wikis>` changes on update | low | Keep the projection outside the managed `<atomic>` block and out of the shipped steering source. |


## Change log


### 2026-11-29 — Use the realm root as the wiki


**What changed:** The realm index lives at the root and remains local. Explicit scan migrates legacy local registrations; stale never scaffolds or refreshes. Repo refresh remains repo-only.

**Why:** A separate wiki folder and Git repository duplicated the workspace boundary.

**Superseded:** The nested scaffold, its summary classification, and the realm `/refresh-wiki` workflow.


### 2026-11-17 — Exact spelling for path citations


**What changed:** Realm wiki citations follow the shared linkify contract.

**Why:** A citation with the wrong case can resolve locally and still produce a broken link on GitHub.

**Superseded:** A successful disk lookup was sufficient to link a citation.


### 2026-11-12 — Legacy signals router follows the member's state root

**What changed:** The `indexed` classification reads the legacy router at `<state-root>/project/signals.md`, resolving each member's state root through `config.QuietStateRoots`, which probes every populated candidate when the ladder refuses.

**Why:** a member whose state moved to `.atomic` kept its legacy router there and classified as `pending`.

**Superseded:** the legacy router was always read from `.claude/project/signals.md`.


### 2026-11-11 — Zero-target projection follows CLAUDE_CONFIG_DIR

**What changed:** with no target enrolled, the `<wikis>` projection goes to an existing `<Claude config root>/CLAUDE.md`, resolved through `config.ClaudeConfigDir`: `CLAUDE_CONFIG_DIR` when set, else `~/.claude`.

**Why:** an unadopted Claude install under `CLAUDE_CONFIG_DIR` keeps its steering there, and install, doctor, and the session-start hook already resolve Claude's root that way.

**Superseded:** the zero-target projection always targeted `~/.claude/CLAUDE.md`.

### 2026-11-11 — Correction: registry authority named in the scan criterion

**What changed:** The registration criterion names `~/.atomic/wikis.md` as the registry's authority and the `<wikis>` block as a derived view of it, matching the Deterministic CLI contract. The scaffold criterion names the `wiki/AGENTS.md` and `wiki/CLAUDE.md` loader pair that `scaffold` writes through `InitRealmScope`.

**Why:** Correction. A review of the branch flagged the registration criterion as still reading like the block was the registry, and `scaffold` has written the loader pair since the `scan accepts init's loader pair` entry below.

**Superseded:** The scaffold criterion listed a lone `wiki/CLAUDE.md`.

### 2026-11-11 — Projection adds entries and reports divergence

**What changed:** Projecting `<wikis>` into a steering file inserts only the entries the block lacks, just before the `</wikis>` line with the block's line terminator, and keeps every other byte. Relative entries are never resolved against the working directory: they are not seeded or matched and always count as a divergence. `scan` warns on stderr about each block entry `~/.atomic/wikis.md` does not register and leaves it in place.

**Why:** Audit rows P-15 and P-16 in `docs/research/harness-parity-audit.md`: the projection re-rendered the whole block, so a hand-added line, comments, blank lines, and entry spellings were lost without a word.

**Superseded:** Each registration rewrote the block from the authority's entries.

### 2026-11-11 — State root defaults to .atomic

**What changed:** The member-discovery and scope-marker criteria and the Declared roots section read `[realm] repos` and write `scope = "realm"` in the realm root's `<state-root>/atomic.toml` (`.atomic` by default). Checkpoint 10 names `docs/wiki/*`. **Correction:** the `atomic signals scan --out <dir>` criterion and section now say the substrate lands under `<dir>` (`<dir>/docs/wiki/scan.md`) instead of under `<root>`; `signals.ScanWithOptions` joins `docs/wiki/scan.md` onto the output root. The legacy `.claude/project/signals.md` classification fallback stays.

**Why:** `docs/spec/omp-plugin-compatibility.md` moves repository state to the `.atomic` default, with a resolution ladder and `atomic state migrate`.

**Superseded:** the realm config at `<root>/.claude/atomic.toml` and a scan substrate described as `<root>/.claude/project/`.

### 2026-11-10 — Registration writes `wikis.md` and projects by enrollment

**What changed:** `scan` registers the wiki in `~/.atomic/wikis.md` first, then projects `<wikis>` into each enrolled target's global steering file, chosen from the install ledger without harness detection. A zero-target ledger updates an existing `~/.claude/CLAUDE.md` only. A projection failure keeps the registration and exits non-zero.

**Why:** Multi-harness support (`docs/spec/omp-plugin-compatibility.md`): an OMP-only install must receive the block in its own steering and must not grow a Claude file.

**Superseded:** The `<wikis>` block lived only in `~/.claude/CLAUDE.md`, which registration created when absent.


### 2026-10-20 — `scan` accepts init's loader pair

**What changed:** The collision exemption accepts the `AGENTS.md` scaffold plus `CLAUDE.md` loader that `wiki init --scope realm` now writes, alongside the lone scaffold `CLAUDE.md` an earlier init wrote.

**Why:** The multi-harness steering change (`docs/spec/omp-plugin-compatibility.md`) moved scope guidance to `AGENTS.md` with a thin `CLAUDE.md` loader, so the single-file exemption refused the pair and `init` then `scan` failed again.

**Superseded:** The exemption covered only a single `CLAUDE.md` equal to the scaffold.

### 2026-10-20 — `scan` accepts the `wiki/` that `init` wrote

**What changed:** The collision criterion and the Root collision contract exempt a `wiki/` whose only entry is the unedited `CLAUDE.md` that `wiki init --scope realm` writes. Every other `wiki/` without `index.md`, including an empty one, is still refused.

**Why:** Bug. The documented setup, `atomic wiki init --scope realm` then `atomic wiki scan`, failed: init writes `wiki/CLAUDE.md`, and scan refused any `wiki/` without `index.md`.

**Superseded:** Any existing `wiki/` without `index.md` was refused.

### 2026-10-19 — Correction: indexed repos are found by `docs/wiki/index.md` first

**Correction:** The classification criterion, the `## Members` criterion, and the matching contract paragraphs named only `.claude/project/signals.md`. `classifyMembers` (`atomic/internal/wiki/wiki.go`) checks `<repo>/docs/wiki/index.md` first and falls back to the legacy `.claude/project/signals.md`, and `memberLinkTarget` links to whichever file it found. The same criteria still named the `<!-- wiki-members:start -->` / `<!-- wiki-members:end -->` markers, which `docs/spec/bucket-doc-management.md` replaced with a `<wiki-member-list>` region; `writeMembersSection` writes only the region. The scaffold criterion also omitted `wiki/CLAUDE.md`, which `scaffold` writes through `InitRealmScope`. The body now states all three.

**Why:** Found while bringing `docs/design/wiki.md` up to date; the code moved to the `docs/wiki/` location and the spec did not.

### 2026-10-18 — Discovery honors `[realm] repos`

**What changed:** Repo discovery for `scan` and `stale` walks only the directories matched by `[realm] repos` in the realm root's `.claude/atomic.toml` when the list is non-empty, and reports bad entries as stderr warnings without failing. The discovery success criterion and the Deterministic CLI contract now describe the declared roots, and a Risks row records that `**` expansion reads the whole subtree below its prefix.

**Why:** Issue #300. A git repo inside a capture bucket or notes folder became a member, and a realm laid out as `agency/`, `experiments/`, and one folder per company could not be described.

**Superseded:** Discovery always recursed every child of the realm root.

### 2026-10-18 — Removed: realm wiki freshness tracking

**What changed:** `atomic wiki stale` reports membership drift only. `/refresh-wiki` re-authors only the existing summaries and concerns the user picks from a numbered list and commits the wiki automatically; the non-goal that ruled out auto-committing is dropped to match. `/refresh-wiki` no longer runs `atomic wiki stale`, because it would compare against the block its own scan had just rewritten. Scan no longer writes `wiki/.gitignore`. Checkpoints 5 and 6 (staleness primitives, forcing-function wiring) are gone; the remaining checkpoints keep their numbers so the implementation log still matches. Approaches row 8 now records that no freshness is tracked.

**Why:** Realm wikis no longer need refreshing; the session-start nudge repeated every session without producing refreshes.

**Removed:** The `stamp` and `mark-dirty` wiki subcommands, `reflects_*` fingerprints, `STALE summary` / `STALE concern` lines, `wiki.CheckStaleness`, the `.dirty` marker and its `.gitignore`, and the `.dirty` clear. The closing scan stays and runs before linkify. See `docs/spec/realm-wiki-drop-refresh.md`.

### 2026-09-30 — Scan writes the realm scope marker

**What changed:** `atomic wiki scan` now declares `scope = "realm"` at the root through the same `EnsureScopeMarker` path `atomic wiki init --scope realm` uses. A root already marked with another scope, or a marker file that fails to parse, is warned about and left unchanged; the scan continues.

**Why:** Bug. Scan is the documented realm bootstrap, but only `wiki init --scope realm` wrote the marker and no artifact calls it, so realms set up through `/refresh-wiki` or the `atomic-wiki` skill had none. Two things broke without it. `atomic repl` takes realm membership only from the marker, so realm sessions were invisible from member repos. And `atomic repo init` at an unmarked, non-git realm root wrote `scope = "repo"` there, a marker that then outranks git for every member repo lacking its own; with the realm marker present, `repo init` refuses at the realm root instead. Scan warns rather than failing because it is a re-runnable bootstrap that `/refresh-wiki` stops on, and the marker is not required for anything else it does.


### 2026-09-18 — `<wikis>` reader matches whole-line tags

**What changed:** The `<wikis>` block contract now states that readers match the tags as whole lines, as the writer already did. `ReadWikiIndexPaths`, which backs `mark-dirty`, `CheckStaleness`, `atomic where`, the doctor, and the code-intel realm resolver, now uses the same line-anchored parser as `RegisterWiki`.

**Why:** Issue #263. The reader took the first substring match of `<wikis>`, which is the prose mention inside the installed `<atomic>` block. Every bullet between that line and the real `</wikis>` became a registry entry. `` `atomic serve`: ... `` has no `/`, so `filepath.Abs` resolved it against the process cwd, and `mark-dirty` treated cwd as a wiki directory and its parent as the realm root. Every ship verb then wrote `.dirty` into whatever repo it ran in and returned before reaching the real entries, so registered wikis were never marked.

**Correction:** The CP9 implementation-log line below says `<wikis>` detection was hardened. Only the writer was; the reader kept the substring scan until this change.

### 2026-08-16 — Page authoring moves from `general-purpose` to `atomic-wiki-writer`

**What changed:** A new `## Agent roles` section names the three agent types a refresh dispatches. Per-domain page authoring moves from `general-purpose` to the new `atomic-wiki-writer`, and `atomic-wiki-inferrer` is described as an orchestrator that authors nothing.

**Why:** `general-purpose` declares no `skills:` frontmatter, so the page contract and the voice rules reached the agent that actually wrote pages only as a request inside the dispatch prompt ("invoke the `atomic-writing` skill"), while the orchestrator that never wrote a page held the skill in frontmatter. The wiring was inverted. Frontmatter cannot restrict which types an agent spawns, and an omitted `subagent_type` falls back to `general-purpose`, so naming the type explicitly on every dispatch is the only available guard.

**Superseded:** the prior rationale in `skills/atomic-wiki/references/repo.md` Step 4, which chose `general-purpose` on the grounds that `atomic-implementer` is scoped to code. That reasoning was correct about `atomic-implementer` and wrong to conclude `general-purpose` was the remaining option; the gap it identified is what the new agent fills.

### 2026-06-12 — `/refresh-wiki` extended with bucket synthesis phase

**What changed:** The `/refresh-wiki` success criterion now references the extended bucket phase order (scan → stale → bucket offer → placeholder fill → repo summaries → bucket synthesis → concern re-auth → linkify → dirty clear → commit offer) and points to `docs/spec/wiki-buckets.md` for the full contract. Disposition output gains `SYNTHESIZED` and `PLACEHOLDER (unfilled)` states alongside the existing `NEW` / `RE-AUTHORED` / `SKIPPED (fresh)`.

**Why:** The bucket synthesis phase (CP6 of wiki-buckets) ships behavior — the spec body must describe the current state, not the prior incremental-only flow. Pointer to `docs/spec/wiki-buckets.md` avoids duplicating the detailed phase contract that lives there.

**Superseded:** "Refreshes INCREMENTALLY (scan → stale → repo summaries → concerns → linkify → dirty clear → commit offer) with disposition `NEW` / `RE-AUTHORED` / `SKIPPED (fresh)`."


### 2026-06-11 — Classification discovers summaries on disk

**What changed:** `classifyMembers` gained a disk-discovery rule: a member with no signals but a summary on disk (`wiki/repos/<name>.md`, or `wiki/repos/<name>/` containing at least one `.md`) is classified `summarized` with the `summary` attribute set. Precedence: prior-`summarized` preservation → signals (`indexed`) → summary-on-disk (`summarized`) → `pending`. `memberLinkTarget` now links `summarized` members to the recorded `summary` path, so domain-split summaries link to `repos/<repo>/` instead of a nonexistent `repos/<repo>.md`.

**Why:** Bug — `summarized` was unreachable. Nothing ever wrote the status initially: scan only *preserved* a prior `summarized` entry, and `/refresh-wiki`'s closing re-scan could not see freshly written summaries. Summarized repos stayed `pending` forever and the `## Members` section linked to the repo directory instead of the wiki page, defeating the point of summarizing.

**Superseded:** "Each member is classified `indexed` or `pending`; `summarized` only survives via preservation" — derivation is now three-way.


### 2026-06-06 — Link navigability: `## Members` section + `atomic wiki linkify`

**What changed:** Added two behaviors. (1) `atomic wiki scan` now writes a managed `## Members` linked section into `wiki/index.md` (markers `<!-- wiki-members:start -->` / `<!-- wiki-members:end -->`), spliced idempotently like the `<wiki-scan>` block: `indexed` → `../<repo>/.claude/project/signals.md`, `summarized` → `repos/<repo>.md`, `pending` → `../<repo>/`. The realm is browsable from `index.md` after a deterministic scan. (2) A new user-runnable verb `atomic wiki linkify --root=<path>` renders path citations in `repos/**` (base = each summary's `repo:` frontmatter dir), `concerns/*.md`, and the `index.md` narrative (base = realm root) into file-relative markdown links. `/refresh-wiki` runs it after stamping (Step 6), so it never disturbs `reflects_*` fingerprints or `atomic wiki stale` verdicts. Full contract: `docs/spec/signals-wiki-linkify.md`.

**Why:** Plain backtick paths are inert in Obsidian, a markdown server, or GitHub. Linkifying makes the realm navigable as a graph. Relative-prefix computation is a deterministic transform — code's job, not the model's. A `[text](path)` link is not an `@-ref`. `linkify` is user-runnable (surfaced in `/atomic-help`), unlike the internal `stamp` / `mark-dirty` helpers.


### 2026-06-06 — Conform checkpoint table to validator schema

**Correction:** The `## Checkpoints` table shipped with six columns (`# | Checkpoint | Files/areas | Agent | Est. | Verifies`), but `atomic validate spec` rule S5 requires the canonical four-column header `| # | Checkpoint | Files/areas | Verifies |`. CI caught it: `FAIL  S5   docs/spec/wiki.md:97  ## Checkpoints table header mismatch`. The spec was drafted from the `/atomic-plan` template (which emits the six-column form) and shipped without `atomic validate` having run, so the deviation slipped through. Dropped the `Agent` and `Est.` columns; the build was already complete, so those were historical dispatch hints, not contract. No checkpoint, file/area, or verification changed.


## Implementation log


### Shipped — 2026-06-06


Built across 10 checkpoints via `/autopilot` → the `/subagent-implementation` loop on branch `feat/project-wiki`. Commits (chronological):

- `71444e3` — CP1 wiki-core package (discovery, scaffold, `<wiki-scan>` block, collision, summarized-preservation)
- `4b59005` — CP2 `atomic wiki scan` + `<wikis>` registry writer
- `0d14f5c` — CP3 `signals scan --out` + wiki `stamp` code fingerprinter
- `513f441` — CP4 `atomic wiki stale` comparator
- `ae3e6c5` — CP5 `CheckStaleness` + wiki `mark-dirty` primitives
- `8895bdb` — CP6 forcing-function wiring (session-start nudge + ship-time `mark-dirty`)
- `ee85475` — CP7 inferrer wiki-output mode
- `acde091` — CP8 `/refresh-wiki` orchestration command
- `4228d30` — CP9 discovery + docs (CLAUDE.md, `/atomic-help`, merger note, README, docs/reference) + hardened `<wikis>` detection
- (this commit) — CP10 implementation log; bundle + render parity confirmed

**Out-of-scope work performed during the build:**
- Hardened `RegisterWiki` to line-anchored `<wikis>` detection (folded into CP9). The original substring scan would have false-matched the documentation mention of the literal tag in the installed `~/.claude/CLAUDE.md` and written the user's registry entry inside `<atomic>`, where `atomic claude update` clobbers it. Caught by the CP9 reviewer; fixed in-iteration with a regression test.
- Bundle regenerated per artifact-touching commit (CP6–CP9) rather than once at CP10, per the build-pipeline hard rule ("any commit touching a source artifact includes its regenerated bundle"). CP10 is therefore a parity confirmation, not a bundle commit.

**Unforeseens:**
- CP3 reviewer reported an "all cited ids unresolvable → crash" 🔴 whose described mechanism did not actually exist (a nil `[]any` still matches the `[]any` type-switch arm and emits an empty sequence). The defensive empty-slice initializer + an all-unresolvable regression test were applied regardless.
- Isolation used a feature-branch-checked-out-as-worktree rather than a fresh `/worktree-start`, because the spec/design/follow-up were uncommitted on `main` and a fresh worktree from HEAD would have stranded them.

**Deferred items still open:** none. The scratchpad FOLLOWUPS ledger is empty — every reviewer finding (blocking and non-blocking) was addressed in-iteration per autopilot.

**End-to-end verification:** built the binary and ran `atomic wiki scan` on a fixture (with `HOME` redirected to a temp dir, never touching the real `~/.claude`) — correct `N repos · M indexed · K pending` handoff, scaffold, `<wiki-scan>` block, and `<wikis>` registration; `atomic wiki stale` returned fresh (exit 0); junk dirs skipped. Full Go suite green; `go vet` + `gofmt` clean; render + bundle parity clean; `/atomic-help` coverage complete (zero `MISSING`); VitePress docs build clean.
