# Wiki capture buckets


## Goal


Register and index capture folders at the realm root through `atomic wiki bucket`. The `atomic-wiki` skill routes capture intent to `bucket add`. Derived output consists of the local bucket listing and per-folder indexes, not synthesized pages.

Design: `docs/design/wiki-buckets.md`.


## Non-goals


- Per-bucket slash commands (`/wiki-from-research` etc.).
- Hardcoded bucket names or per-name behavior. `research`, `notes`, and `tickets` are prompt examples only.
- Any relationship to `atomic followups` — buckets are arbitrary user folders with no shared tooling or taxonomy.
- Choosing how users version capture content.
- Any model pass over bucket content, and any fingerprint, manifest, or freshness state for a bucket.


## Concepts


| Concept | Definition |
|---------|-----------|
| Bucket | User-named capture folder at the realm root. |
| Registry | `<wiki-buckets>` in the root `index.md` when unbound; local binding registrations and verified linked buckets when bound. The local root index lists usable buckets in either case. |
| Bucket index | `<bucket>/index.md` — purpose line + `## Conventions` block, plus the code-generated `<bucket-docs>` listing. The only place a bucket's meaning exists. |


## Business rules


- Bucket names are user-defined. `wiki` and `index.md` are reserved, regardless of case.
- Register buckets explicitly. Repo `/refresh-wiki` does not manage realm buckets.
- Code writes folder structure and listings; the user supplies purpose and conventions.


## Success criteria


### `atomic wiki bucket add`

- [ ] `bucket add` prepares `<realm>/<name>/`, creates a bucket index stub if needed, registers the bucket, and rebuilds its folder indexes. It creates no `wiki/`.
- [ ] `bucket add` writes the `## Capture surfaces` section to the realm steering file Claude loads, chosen in this order: the realm `AGENTS.md` or `CLAUDE.md` (or `claude.md`) that already holds the section, `AGENTS.md` first; else `<realm>/AGENTS.md` when Claude loads it, meaning no `CLAUDE.md`/`claude.md` beside it or one that imports `@AGENTS.md` (`bundlespec.SteeringSource.LoaderWithoutImport`, the rule doctor uses); else the existing `CLAUDE.md` that does not import it. It never edits prose outside the section and never adds an import. When the section stays in `AGENTS.md` beside a `CLAUDE.md` that does not import it, `bucket add` prints one stderr warning naming that `CLAUDE.md` and the `@AGENTS.md` line it needs.
- [ ] The section lists each bucket's `index.md` path with a `<!-- describe what this bucket is for -->` purpose placeholder. A missing target file is created containing only the section; an existing one gains the section at EOF with all content outside it preserved byte-for-byte. Subsequent adds append a bucket bullet to the section rather than overwriting it.
- [ ] When the section goes to `AGENTS.md` and neither `<realm>/CLAUDE.md` nor `<realm>/claude.md` exists, `bucket add` writes the thin loader that imports `AGENTS.md` (`bundlespec.ScopeSteering`), so Claude loads the section. An existing loader of either name is left byte-identical.
- [ ] A new local registration clears the old `declined` attribute if present; no command issues a repeat offer.
- [ ] Refuses with exit 1 and a message if `<name>` fails validation (`docs/spec/wiki-bucket-arg-hardening.md`), is reserved (`wiki` or `index.md`, regardless of case), or is already registered.

### `atomic wiki bucket list`

- [ ] `atomic wiki bucket list [--root=<path>]` prints one `<name>\t<abs-path>` line per usable registration from the local registry or the local binding and verified links.
- [ ] Exits 0 even when no buckets are registered (prints nothing).

### Realm index

- [ ] Explicit scan and bucket indexing refresh the local `<wiki-bucket-list>`. A named bucket index rebuilds only that bucket's tree.
- [ ] On the first explicit scan, eligible unbound legacy registrations are copied to the root. A bound realm takes private and shared registrations from its binding and verified links instead.

### Checklist + gates

- [ ] `/atomic-help` discovers the `atomic wiki bucket` verbs (cli topic); help-coverage reports no `MISSING:`.
- [ ] `cliusage.go` (`atomic/internal/cliusage/cliusage.go`) has entries for `wiki bucket add` and `wiki bucket list` and their flags; `atomic validate artifacts` passes.
- [ ] `go test ./...` green; `go vet ./...` clean; `gofmt -l .` empty (from `atomic/`).


## Conversational entry point (`atomic-wiki` skill)


The `atomic-wiki` skill (`skills/atomic-wiki/SKILL.md`) is the conversational routing layer for wiki and bucket operations. It is a bundled auto-firing skill, not a command.

**Trigger surface:** fires on capture-intent phrases ("I want a place for notes/tickets/research", "add a bucket"), karpathy-realm setup ("set up a wiki for my projects"), and wiki query/staleness phrases ("what does my wiki know about X", "is my wiki stale"). The trigger description in the skill frontmatter is the canonical list.

**Realm resolution:** reads the registered realms. `~/.atomic/wikis.md` is the authority; the `<wikis>` block in each enrolled harness's global steering file (CLI-managed, outside `<atomic>`) is a projection of it (`docs/spec/wiki.md`). cwd under a realm root → that realm is active. No registered realm + setup intent → `atomic wiki scan --root <path>` bootstraps.

**Bucket creation contract:** when capture intent is detected and the cwd is under a registered realm, the skill routes to `atomic wiki bucket add <name> --root <realm>` — never a bare `mkdir`. After the binary creates the structure, the skill drives the meaning-fill: asks what the bucket is for, replaces the `<!-- describe what this bucket is for -->` placeholder in the `## Capture surfaces` section of whichever realm steering file holds it (`AGENTS.md` or `CLAUDE.md`), and writes the bucket `index.md` purpose line + `## Conventions`. Code writes structure; model writes meaning.

**Setup:** `atomic wiki scan --root <realm>` writes the local index. Add capture folders by name when needed.

**Query and staleness:** Start with the root `index.md` and follow its bucket links. `atomic wiki stale --root <realm>` checks membership only and never scaffolds or scans.


## Approach


Reuse the realm root index and binding; keep capture semantics in each bucket's own `index.md`.


## Checkpoints


| # | Checkpoint | Files/areas | Verifies |
|---|------------|-------------|----------|
| 2 | Local and bound registration and indexing | `atomic/internal/wiki`, `atomic/internal/realmshare` | Targeted checks verify root registration, duplicate refusal, and usable linked bucket listings. |
| 7 | **Contracts + discovery + docs**: `/atomic-help` rows for `atomic wiki bucket add/list`; `README.md`, `docs/reference/commands.md`, `docs/reference/realm-wiki.md` | `context/commands/atomic-help.md`, `README.md`, `docs/reference/*.md` | help-coverage no `MISSING:`; `npm run docs:build` clean |


## Deterministic CLI contract


**`<wiki-buckets>` block.** Stores the unbound realm's `<bucket name="…" path="…"/>` entries in the root `index.md`. Keep text outside the region unchanged.

**`## Capture surfaces`.** Unbound `bucket add` adds a path and purpose placeholder to local realm guidance. Bound private buckets stay in the binding and do not rewrite team guidance.


## Risks


| Risk | Likelihood | Mitigation |
|------|-----------|------------|
| Local bucket registrations or paths are shared by mistake | med | The root index is local-only; portable definitions are scoped to selected shared mappings. |
| Realm steering write crosses git boundary | low | Walk stops at the realm root by design; the write targets the realm-root `AGENTS.md` or `CLAUDE.md`, not any member-repo file |


## Change log


### 2026-11-29 — Register buckets at the realm root


**What changed:** Unbound registrations live at the root. Bound listings use the local binding and verified links. Bucket creation is explicit.

**Why:** The realm is its own wiki.

**Superseded:** The nested wiki registry and realm refresh offer.


### 2026-06-12 — Correction: bucket dispatch guard scoped to bucket intent

**What changed:** The bucket-synthesis dispatch guard fired on "any one of the three args present" — but `wiki_dir` is shared with wiki-output mode, so a legitimate wiki-output dispatch (`target_repo` + `wiki_dir`) would have tripped the bucket guard. Guard rewritten: it fires only when `bucket_name` or `bucket_path` shows bucket intent; `wiki_dir` alone never triggers it.

**Why:** Correction — CP5 code reviewer caught the conflict between the guard as written and the existing wiki-output mode contract.

**Superseded:** "If any of the three are missing while any one is present, refuse."

### 2026-06-12 — Correction: promote recomputes the walk live

**What changed:** The Deterministic CLI contract's Promote rotation paragraph said `cp current baseline` (reading the previously written `current` file). Rewritten: promote recomputes the manifest walk live, writes `current`, then rotates `baseline`→`previous` and fresh manifest→`baseline`; a previously written `current` is never read as input.

**Why:** Correction — internal spec conflict caught by the CP1 code reviewer: the `bucket promote` success criterion already said "recomputes `current` live" while the contract paragraph said copy-on-disk. Recompute-live matches the reference fingerprint script (snapshot always precedes rotation within one invocation) and removes the stale-`current` hazard.

**Superseded:** "Promote rotation = `cp baseline previous; cp current baseline`."

### 2026-06-12 — Adding behavior: `atomic-wiki` conversational entry point skill

**What changed:** Added the `atomic-wiki` bundled skill (`skills/atomic-wiki/SKILL.md`) as the conversational routing layer for wiki and bucket operations. The skill fires on capture-intent phrases, karpathy-realm setup intent, and wiki query/staleness phrases. It routes bucket creation to `atomic wiki bucket add` (never bare mkdir), handles realm resolution via the `<wikis>` block, drives meaning-fill after the binary scaffolds, and routes staleness queries to `atomic wiki stale`. A new `## Conversational entry point` section was added to this spec documenting the skill's contract.

**Why:** Capture-intent phrases ("I want a space for tickets") had no deterministic route to `atomic wiki bucket add`. Without the skill the harness would mkdir a bare folder, bypassing the manifest system. Skills are the harness's intent-routing mechanism; the description is the trigger surface.

### 2026-07-24 — Adding behavior: bucket doc management (child spec)

**What changed:** Added `docs/spec/bucket-doc-management.md` as a child spec of this one, covering: a six-key bucket-doc frontmatter contract (`title`, `type`, `description`, `tags`, `status`, `created`); a two-level deterministic index (a `<bucket-docs>` region per bucket `index.md`, a `<wiki-bucket-list>` region in the realm `wiki/index.md`), both spliced through one shared managed-region primitive; and two scaffold verbs, `atomic wiki bucket doc <bucket> <slug> [--router]` and `atomic wiki bucket skill <bucket>`, plus `atomic wiki bucket index [<bucket>]` to rebuild the index regions on demand. `atomic wiki scan` now rebuilds both index levels as part of its existing pass. The `## Members` region in `wiki/index.md` was also migrated from the legacy `<!-- wiki-members:start/end -->` comment markers to the same XML managed-region form, for one delimiter syntax across the file.

**Why:** Bucket content (`wiki/knowledge/`) had no bucket-facing index of its own — a bucket's docs were discoverable only by listing the directory. This child spec makes the frontmatter contract and the two listing regions cheap to produce and keep current, without touching manifest or staleness granularity (both unchanged, per the child spec's non-goals).

### 2026-10-18 — Removed: bucket manifests, synthesis, and staleness

**What changed:** Body rewritten to the surviving surface: `bucket add` (no manifest directory; duplicate check reads the `<wiki-buckets>` block) and `bucket list` (`name<TAB>path`), the one-time offer, and the `atomic-wiki` skill. Approaches and Recommendation collapsed to a one-line `## Approach`; checkpoints reduced to the surviving work, keeping their numbers so the implementation log still matches.

**Why:** Realm wikis no longer need refreshing; every mechanism whose job was to track or force a refresh is deleted.

**Removed:** `bucket diff`, `bucket promote`, the SHA-256 manifests under the wiki, `STALE bucket` lines, knowledge pages and their `sources:` stamping, knowledge-page concern citations, the inferrer bucket-synthesis mode, and the `/refresh-wiki` synthesis phase order. See `docs/spec/realm-wiki-drop-refresh.md`.

### 2026-10-18 — Bucket name examples: `research`, `notes`, `tickets`

**What changed:** The offer and setup examples name `research`, `notes`, and `tickets`.

**Why:** Raw material now lives in each research item's `01_raw/` stage, so a separate `raw` bucket is no longer the example to give; `notes` takes its place. `tickets` stays an example. See `docs/spec/bucket-icm-structure.md`.

**Superseded:** examples `research`, `raw`, `tickets`.

### 2026-10-18 — `bucket add` rebuilds the bucket's indexes

**What changed:** The `bucket add` criterion now includes the index rebuild that gives every walked folder of the new bucket an `index.md`.

**Why:** Audit found the criterion listed the stub, registry, and capture-surfaces writes but not the rebuild, which `docs/spec/bucket-icm-structure.md` criterion 9 requires.

**Correction:** The criterion omitted the index rebuild that `bucket add` performs.

### 2026-10-19 — Artifacts assume atomic is installed

**What changed:** The `atomic-wiki` skill section no longer has a degradation rule for a missing binary.

**Why:** Issue #298: artifacts ship inside and install through the `atomic` binary, so the binary is always present when they run. See `docs/spec/artifacts-mermaid-flows.md`.

**Superseded:** with the binary absent, the skill said so and pointed at `/refresh-wiki` and `docs/reference/realm-wiki.md`.

### 2026-11-11 — Capture surfaces go to the realm steering file Claude loads

**What changed:** `bucket add` writes the `## Capture surfaces` section into the realm file that already holds it (`AGENTS.md` first), else into `AGENTS.md` when Claude loads it, else into the existing `CLAUDE.md` that does not import `AGENTS.md`. When it writes `AGENTS.md` and the realm has no `CLAUDE.md` or `claude.md`, it adds the thin loader; when an `AGENTS.md` holding the section sits beside a `CLAUDE.md` that does not import it, it warns on stderr. It never edits prose outside the section or adds an import. The meaning-fill criteria and the skill contract point at whichever file holds the section. Realm resolution names `~/.atomic/wikis.md` as the authority and the `<wikis>` block as its projection.

**Why:** Audit row P-17 in `docs/research/harness-parity-audit.md`: the `atomic-wiki` skill and `/refresh-wiki` told the model to fill the placeholder in `AGENTS.md`, where it did not exist. Moving it to `AGENTS.md` unconditionally would leave a realm whose `CLAUDE.md` predates the steering pair with a second section that Claude never loads. The registry moved to `wikis.md` under `docs/spec/wiki.md`.

**Superseded:** The section always went to the realm `CLAUDE.md`, and realm resolution read the `<wikis>` block in `~/.claude/CLAUDE.md`.


## Implementation log


Delivered 2026-06-12 on branch `wiki-buckets` (autopilot run; 8 checkpoints + 1 verification fix round):

- `57cab82` — CP1 manifest core (walk/diff/promote + spec/design committed)
- `d92e72b` — CP2 CLI verbs + `<wiki-buckets>` registry + `## Capture surfaces`
- `02fadc0` — CP3 `atomic wiki stale` bucket lines
- `ac252db` — CP4 knowledge stamping + citation staleness
- `32f6ad6` — CP5 inferrer bucket-synthesis mode
- `d7b9100` — CP6 `/refresh-wiki` offer + synthesis phase; `docs/spec/wiki.md` amended
- `16362b8` — CP7 CLAUDE.md contract, help router, README, reference docs
- `e435fea` — CP8 signals refresh
- `4460f66` — e2e verification fixes: space-form `--root` + unknown-arg refusal, line-anchored `## Capture surfaces` matching with EOF fallback, list status field on never-promoted buckets

**End-to-end verification:** full Go suite green (3 pre-existing `internal/hooks` failures are a filed environment gap, not this feature); `go vet` + `gofmt` clean; render + bundle parity clean; `atomic validate` 0 FAIL; `/atomic-help` MISSING-scan zero; VitePress docs build clean; live binary smoke in a temp realm (HOME redirected): scan → bucket add → diff exit 1 → list `(no baseline) (pending)` → `STALE bucket` → promote → diff exit 0 → list `1 files (fresh)` → stale exit 0; no writes outside the realm.


### 2026-11-12 — Realm steering file follows the steering mode

**What changed:** The realm steering file that holds `## Capture surfaces` is the file the `[steering] claude` mode makes Claude load: `claude-md` realms hold it in `CLAUDE.md` with no `AGENTS.md`. The selection order above is unchanged for `loader` and `agents-md`.

**Why:** The `[steering] claude` mode changed how pairs are shaped; contract in `docs/spec/omp-plugin-compatibility.md`.
