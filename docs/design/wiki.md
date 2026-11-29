# Project wikis


## Problem


Atomic signals describe **one repo's internals**. Nothing describes **how repos relate** within a realm of work. A developer with a folder of microservices (or a set of OSS libs, or client projects) has no durable, machine-and-human-readable map of the cross-cutting concerns between them: shared libraries, dependency edges, duplicated patterns, contracts one repo owns and another consumes.

The knowledge exists only in the developer's head. A fresh Claude session rediscovers it every time, repo by repo, with no orientation to the realm as a whole.


## Goal / Non-goals


**Goal.** The realm is the wiki. Its root `index.md` points to member repo wikis, capture buckets, and any authored links. Deterministic commands maintain the index and report membership drift without creating a separate wiki folder or Git repository.

**Non-goals.**

- Repo wikis remain the source for repo knowledge. The realm links to them; it does not copy or synthesize their content.
- Realm freshness is not tracked: no session-start nudge, ship-time marker, or artifact fingerprints.
- Capture buckets get folder indexes, not synthesized content.
- Membership stops at Git repository boundaries. Cross-realm links are authored, not discovered as members.


## Concept


| Term | Meaning |
|------|---------|
| **realm** | The workspace and its knowledge base, marked with `scope = "realm"` in `<state-root>/atomic.toml`. The root is never itself a member. |
| **repo** | A member directory with a `.git` entry. The walk stops at each repo boundary. |
| **bucket** | A named capture folder for research, notes, or other non-repo material. |
| **root `index.md`** | Local navigation and registration data interleaved with authored prose. |


### How a repo is found


Discovery is the same walk for `atomic wiki scan` and `atomic wiki stale`. By default it walks the children of the realm root. A non-empty `[realm] repos` in `<state-root>/atomic.toml` limits the walk to matching root-relative paths and globs.

Declared roots narrow where the walk starts; the member rule inside each walk is unchanged:

```mermaid
flowchart TD
    S["atomic wiki scan / stale"] --> R{"[realm] repos<br/>non-empty?"}
    R -->|no| ROOT["walk children of root"]
    R -->|yes| DECL["walk each matched dir"]
    ROOT --> K{"skip set or legacy wiki/?"}
    DECL --> K
    K -->|yes| X["skip subtree"]
    K -->|no| G{"dir has .git?"}
    G -->|yes| M["record member,<br/>stop descending"]
    G -->|no| D["descend"]
    D --> K
```

A bad entry (no match, absolute path, leaves the root, a symbolic link) is a stderr warning, never a failure, and the walk continues with the remaining entries. A member that falls outside the declared roots after the list changes shows up in `atomic wiki stale` as removed. The entry rules and warning texts live in `docs/reference/atomic-toml.md`.


### Repo knowledge states


An `indexed` member has a router at `docs/wiki/index.md` or the legacy `<state-root>/project/signals.md`; link to that router. A `pending` member has neither; link to its directory. Pending is usable without a repo wiki. Older realm summaries remain ordinary pages and no longer affect classification.


### Buckets


`atomic wiki bucket add` registers a capture folder. An unbound realm records it in the root index's `<wiki-buckets>` block and in local capture-surface guidance. A bound realm records private registrations in its binding and gets linked registrations from the shared definition. The local root index lists the usable buckets in either case.

Every folder in a bucket carries an `index.md` with a code-generated `<bucket-docs>` listing of its direct children, so an agent descends one index at a time and loads only the layer it needs. An item scaffolded by `atomic wiki bucket doc` is a slug folder with numbered stage folders, starting at `01_raw/`, so raw material and the research built from it share one bucket. `atomic wiki scan` rebuilds every bucket index on each run. Detail: `docs/design/wiki-buckets.md`; current contract: `docs/spec/wiki-buckets.md` and `docs/spec/bucket-icm-structure.md`.

```
<root>/research/
├── index.md            # purpose, ## Conventions, <bucket-docs> listing
└── seo-audit/
    ├── index.md        # lists 01_raw/
    └── 01_raw/
        └── index.md
```


## Commands


| Command | Changes |
|---------|---------|
| `atomic wiki scan` | Discover members, write local index regions, rebuild bucket indexes, register the local index, and declare realm scope. |
| `atomic wiki stale` | Read only. Compare member paths and statuses with the local index, or report a missing baseline. |
| `atomic wiki init --scope realm` | Declare scope without creating an index or nested steering. |
| `atomic wiki bucket add / list / doc / index / skill` | Register, list, scaffold items in, index, or scaffold a management skill for capture folders. |
| `/refresh-wiki` | Refresh one repo wiki. Does not dispatch realm work. |

The CLI contract is in [the realm wiki reference](../reference/realm-wiki.md).


## Wiki layout


    <root>/
      AGENTS.md           workspace guidance, if maintained
      index.md            local member and bucket links; authored prose
      research/           capture folder with its own index
      billing/            member repo; owns docs/wiki/

Keep the generated and authored portions in the same file so a reader starts from one page. Code updates `<wiki-scan>`, `<wiki-member-list>`, `<wiki-buckets>` (unbound), and `<wiki-bucket-list>` without replacing surrounding prose. The root index is not eligible for realm sharing; it reflects each developer's local membership and usable buckets.


## Upgrading old realms


The first explicit scan carries applicable local bucket registrations forward from `wiki/index.md`, then registers the root path. No command moves or deletes legacy files or rewrites their Git history. A linked `wiki/` can still hold explicitly shared content, but it does not supply the realm's local index.


## Approaches


| # | Decision | Chosen | Rejected + why |
|---|----------|--------|----------------|
| 1 | Registry location | `~/.atomic/wikis.md` is authoritative; enrolled steering gets a `<wikis>` projection | Separate per-harness authority: entries drift between targets. |
| 2 | Realm home | Root `index.md` | A nested `wiki/` repo gave one workspace two homes and encouraged separate lifecycle commands. |
| 3 | Index structure | Managed regions plus authored prose | A sidecar splits guidance from the place users read it. |
| 4 | Knowledge routing | Link to member repo routers | Copying or regenerating repo knowledge at realm scope leaves stale duplicates. |
| 5 | Freshness | Report membership drift on explicit request | Fingerprints, a session-start nudge, and a ship-time marker added upkeep without producing refreshes. |
| 6 | Repo discovery scope | Walk the realm by default; start at `[realm] repos` when set | Whole-root walk only: incidental checkouts under notes or capture folders become members. |
| 7 | Bucket output | Index every folder; keep raw material and output in one item | Synthesized `knowledge/` and manifests need upkeep; a single top-level index does not guide readers in a deep tree. |


## Implementation boundary


`atomic/internal/wiki/` owns the shared discovery walk, membership classification, and managed index regions. Realm sharing supplies local private and verified linked bucket registrations without treating the index as portable content. The registry and scope consumers use the realm root as their discovery anchor.


## Change log


### 2026-11-29 — Realm root is the wiki


The root index replaces the independent wiki scaffold. The first scan migrates local registration data without moving old pages or Git history. Repo-only refresh and explicit realm membership checks replace the old nested-wiki lifecycle.


### 2026-10-19 — Current design after the refresh removal

**What changed:** Rewrote the Goal, Concept, code/model split, layout, refresh, Approaches, Recommendation, and Open questions to the current design. Concept gains how a repo is found (`[realm] repos` declared roots) and buckets (per-folder indexes, slug items with numbered stages). Repo states now read `docs/wiki/index.md` as signals. The code/model diagram covers the current verbs.

**Why:** The doc still described machinery removed in `docs/spec/realm-wiki-drop-refresh.md`, and predated `[realm] repos` and the per-folder bucket indexes (`docs/spec/bucket-icm-structure.md`).

**Superseded:** `/refresh-wiki` offered the wiki commit instead of committing automatically, and auto-committing was a non-goal.

**Removed:** the Staleness and Forcing function sections, `reflects_*` fingerprints and `atomic wiki stamp`, the `.dirty` marker and `atomic wiki mark-dirty`, `wiki.CheckStaleness` and the session-start nudge, the open questions on neglect threshold, concern `reflects` granularity, and repos with no commits.
