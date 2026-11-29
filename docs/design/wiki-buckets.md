# Wiki capture buckets

## Problem

Realms accumulate working knowledge outside their member repos: research notes, raw dumps (exports, transcripts, PDFs), business-facing work items. Without tooling this is hand-managed per realm: ad-hoc folders, conventions re-explained in a prompt document every time a new realm adopts the pattern, and no listing an agent can read to find out what a folder holds.

The wiki already gives repos a code-owned registry and listing (`<wiki-scan>`, `## Members`). Buckets apply the same split to non-repo content: code registers the folder and builds its indexes, and the model or the user writes what the folder is for.

Code writes every structural file and listing; the model writes only the bucket's meaning:

```mermaid
flowchart TD
    ADD["atomic wiki bucket add<br/>(code)"] --> REG["&lt;wiki-buckets&gt; entry,<br/>## Capture surfaces<br/>bullet"]
    ADD --> STUB["&lt;bucket&gt;/index.md stub"]
    STUB --> FILL["purpose + ## Conventions<br/>(model or user)"]
    DOC["atomic wiki bucket doc<br/>(code)"] --> ITEM["&lt;slug&gt;/index.md,<br/>&lt;slug&gt;/01_raw/index.md"]
    SCAN["atomic wiki scan /<br/>bucket index (code)"] --> IDX["&lt;bucket-docs&gt; listing<br/>in every folder"]
```

## Goals / Non-goals

- Goals:
  - Zero-dependency bucket tooling: `atomic wiki bucket add | list | doc | index | skill`, all Go.
  - Buckets carry **no semantics in code**: a bucket is a registered folder; its meaning lives in its own `index.md`.
  - An `index.md` in every folder of a bucket, rebuilt by code, so an agent descends one index at a time.
- Non-goals:
  - Per-bucket slash commands (`/wiki-from-research` etc.).
  - Hardcoded bucket names or per-name behavior (`research`/`notes`/`tickets` are prompt examples only).
  - Any relationship to `atomic followups` — buckets are arbitrary user folders; no shared tooling or taxonomy.
  - Choosing how the user versions capture content.
  - Any model pass over bucket content, and any fingerprint, manifest, or freshness state for a bucket.

## Concepts

| Concept | Definition |
|---------|-----------|
| Bucket | User-named capture folder at the realm root. |
| Registry | An unbound registration lives in `<wiki-buckets>` at the root `index.md`. A bound realm uses private registrations and verified links. The local root index lists usable buckets in either case. |
| Bucket index | `<bucket>/index.md`: purpose line plus a `## Conventions` block the user or model fills, and a code-generated `<bucket-docs>` listing. The only place a bucket's meaning exists. |
| Folder index | Every folder below the bucket root also carries an `index.md` whose `<bucket-docs>` region lists its direct children: markdown files and subfolders, with title and description from frontmatter or the fallback ladder. Numbered folders list in numeric order. |
| Item | A slug folder scaffolded by `bucket doc`: `<slug>/index.md` describes it, and its work lives in numbered stage folders starting at `01_raw/`. Raw material and the research built on it share one bucket. |

The folder and listing contract: `docs/spec/bucket-icm-structure.md` and `docs/design/bucket-doc-management.md`.

## Business rules

- Bucket names are user-defined. `wiki` stays reserved for backward compatibility.
- Add a bucket explicitly. The user or agent fills in its purpose and conventions; repo refresh does not offer realm buckets.
- Code writes only the `<bucket-docs>` region of an existing `index.md`; text outside it survives every rebuild byte-for-byte.
- `atomic wiki scan` rebuilds every bucket's indexes on each run, writing a file only when its content changes.

## Approaches

| # | Approach | Pros | Cons |
|---|----------|------|------|
| A | Status quo: per-workspace script + prompt doc | No atomic changes | Runtime dependency per realm; manual setup; conventions drift; script copies fork |
| B | Go verbs (`atomic wiki bucket …`) with code-built folder indexes | Zero deps; reuses the registry splice pattern; semantics stay user-side | New verb family to maintain |
| C | Per-bucket slash commands (`/wiki-from-research` …) | Mirrors original setup | Hardcodes bucket semantics into artifacts; N commands for N buckets; contradicts "no semantics in code" |
| D | B plus model synthesis into a topic-keyed `wiki/knowledge/` layer, tracked by content manifests | Distilled pages beside the raw capture | Built and removed: per-folder indexes give progressive disclosure at no model cost and never drift, so synthesis was unneeded, and it carried a manifest store, a two-phase promote, and fingerprint stamping |

## Recommendation

**B.** Use managed regions for the realm's local listing and for each capture folder's index. Buckets stay plain folders, without generated knowledge pages or a separate wiki store.

## Open questions

- Binary files in buckets (PDFs, images): not listed, since the index lists only markdown. Today the user describes them in the item's `index.md` or its `01_raw/index.md`. A `bucket describe` helper or OCR pass is out of scope.

## Change log

### 2026-11-29 — Root index and explicit bucket creation


Bucket registration and navigation use the realm root instead of a wiki subfolder. Repo refresh no longer offers buckets.


### 2026-10-19 — Buckets without synthesis, indexed at every level

**What changed:** Rewrote the Problem, diagram, Goals, Concepts, Business rules, Approaches, Recommendation, and Open questions to the current design: buckets are registered folders with a code-built `index.md` in every folder, items are slug folders with numbered stage folders starting at `01_raw/`, and raw material and research share one bucket. The verb family is `add | list | doc | index | skill`.

**Why:** Bucket synthesis and its manifests were deleted with the realm wiki refresh tracking (`docs/spec/realm-wiki-drop-refresh.md`), and per-folder indexes replaced the one-level bucket index (`docs/spec/bucket-icm-structure.md`).

**Removed:** SHA-256 manifests under `wiki/.buckets/`, the two-phase `bucket diff` / `bucket promote` contract, `wiki/knowledge/` pages with `sources:` frontmatter, the capture → knowledge → concerns citation DAG, bucket staleness in `atomic wiki stale`, the bucket-synthesis inferrer mode, and the `/refresh-wiki` synthesis phase order.
