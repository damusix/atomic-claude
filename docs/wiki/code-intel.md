---
type: Domain
description: Tree-sitter symbol graph over a SQLite index, exposed through the `atomic code` verbs, an MCP server, and the serve code-graph view.
tags: [code-graph, cli, sqlite]
---

# code-intel

## What it does

Grep finds text. It cannot answer who calls this, what breaks if I change it, or where this route ends up, so an agent asking those questions reads files until it guesses.

This domain parses project source into symbols, resolves cross-file references into edges, and stores the graph in SQLite. The CLI, MCP server, and browser code view query that graph.

The index lives at `<state-root>/.atomic-index/atomic.db` (default [`.atomic/.atomic-index/atomic.db`](../../.atomic/.atomic-index/atomic.db)), derived by `config.IndexDBPath` in [`atomic/internal/config/harness.go`](../../atomic/internal/config/harness.go). The state root itself comes from the config domain's resolution ladder in [`atomic/internal/config/statelocation.go`](../../atomic/internal/config/statelocation.go).

## How it works

Extraction never creates a cross-file edge, which is why extraction and resolution can run at different times and on different file sets.

```mermaid
flowchart TD
    W["walk project files<br/>filterIgnored"] --> E{"extension"}
    E -->|"tree-sitter language"| TS["TreeSitterExtractor<br/>wazero pool"]
    E -->|".sql .vue .svelte<br/>.liquid .dfm .xml"| SA["standalone extractors"]
    TS --> PP["post-pass: embedded SQL,<br/>speculative SQL string/fragment refs"]
    PP --> ST
    SA --> ST["store nodes, edges,<br/>unresolved_refs"]
    ST --> FW["framework route extraction"]
    FW --> RES["resolution pipeline"]
    RES --> Q["query: CLI, MCP, serve, codectx"]
```

Extraction emits nodes plus `UnresolvedReference` rows; resolution is what turns a reference into an edge.

### Stored vocabulary

Kind strings persist in SQLite, so each slice's membership is asserted in a test, and the slice, not the comment beside it, is the truth:

| Slice | Pinned by |
|-------|-----------|
| `AllNodeKinds` | `TestNodeKindCount` |
| `AllEdgeKinds` | `TestEdgeKindCount` |
| `AllLanguages` (includes `unknown`) | `TestLanguageCount` |

`stage`, `stream`, `task`, `model`, `file_format`, `macro`, and `script` are SQL-dialect only.

**`ReferenceKindSQLString` and `ReferenceKindSQLFragment` are `EdgeKind` constants that are not edge kinds.** Both are valid only in `UnresolvedReference.ReferenceKind`, and are deliberately excluded from `AllEdgeKinds`. Edges built from them always carry `Kind: references`.

**Provenance marks how an edge was derived.** Empty for direct extraction and resolution, `"embedded"` for embedded SQL, `"string-match"` for SQL string-match, `"heuristic"` for synthesis. `mcp/server.go:isSynthesizedProvenance` treats `"heuristic"` and `"string-match"` alike, annotating them as inferred in tool output.

### Extraction

**Local variables are suppressed inside function scopes.** A `VariableTypes` match mints a node only at `scopeDepth == 0` and only when the name is a single identifier, not a destructuring pattern's rendered text (`{ a, b }`). `FunctionScopeTypes` is wired for TypeScript, TSX, and JavaScript only; languages without it are byte-identical to the pre-suppression output. Namespace-scoped consts and Vue/Svelte `<script setup>` top-level state survive, because those are not function scopes. A suppressed initializer is still walked, so calls and JSX inside it are harvested.

**Embedded SQL spans Shape 1 and Shape 2 grammars across the embedded-literal host languages.** Go uses a hand-written scanner, Python and TypeScript/TSX use dedicated tree-sitter harvesters, and every other language in `embeddedLiteralConfigs` goes through `HarvestEmbeddedLiterals`. Shape 1 grammars expose a content child; Shape 2 grammars require taking the node's own text, splicing `"?"` over interpolation byte ranges, and stripping the delimiter alphabet. The host extension set derives from `extToLanguage` plus the config table rather than a second hand-maintained list. `IsSQLLiteral` recognizes SQL structure only, with no stopword list; concatenated and multi-fragment queries are accepted false negatives.

**dbt and Snowflake parsing rules.** `modPat` in `sql.go` already absorbs `OR REPLACE`, `OR ALTER`, and `IF NOT EXISTS`; do not re-add them to new patterns. In `ref('pkg','model')` the package is the first positional, so a bare second string literal names a model only when two positionals are supplied, and the version is always a keyword argument. Path segment `/macros/` harvests macro definitions with no model node; `/tests/`, `/analyses/`, `/seeds/`, `/snapshots/` produce no model node. References inside a `{% macro %}...{% endmacro %}` byte span belong to the macro, not the model. Jinja `{# ... #}` comments are stripped before harvest.

### Reference resolution

Only a resolved match deletes a ref. An unmatched one is kept on purpose, because a later index may add the node it wants.

```mermaid
flowchart TD
    W["warmCaches +<br/>warmKnownPackages"] --> G{"GetUnresolvedRefsAfter<br/>cursor, batchSize"}
    G -->|empty window| P4["synth → SQL passes A/B →<br/>sweepOrphanPackages"]
    G -->|refs| C["cursor = last id,<br/>advanced before any delete"]
    C --> T{"per ref"}
    T -->|"resolved, or builtin/external"| E["createEdges,<br/>mark ref for delete"]
    T -->|"no match, not builtin"| K["left in place: a later<br/>index may add the target"]
    T -->|"sql_string / sql_fragment"| S["left in place:<br/>phase 4 consumes them"]
    E --> TX["one tx: mint packages,<br/>insert edges, delete marked"]
    TX --> G
```

**The loop ends on an empty window, not on a barren one.** Windows are keyset-paginated by ref id, and the cursor advances to the last id in the window *before* any delete, so every ref is visited exactly once. A window that resolves nothing does `continue`, never `break`: unresolvable refs are not deleted, so an earlier design that broke on a barren window accumulated them as a wall at the front of the id-ordered scan and abandoned every resolvable ref behind it.

Package mints, edge inserts, and ref deletes share one transaction per window, so a crash cannot leave an edge pointing at a package node that was never persisted. `sweepOrphanPackages` runs unconditionally at the end, even when the run minted nothing, because a package's last importer may have disappeared since a prior run.

**Import classification follows Node resolution, not an allowlist.** For JS-family languages, any specifier not starting with `.`, `/`, or `#` is external. A trailing `?query` or `#fragment` is stripped first, unless the `#` is the first character (a [`package.json`](../../package.json) `"imports"` subpath). A `://` substring marks a URL-scheme specifier external ahead of any per-language branch. Import refs never reach generic name matching in `resolveOne`, because an import node is named its own specifier and the fallback would resolve the ref back to its own owner.

**External JS imports converge on one package node.** A JS-family external import with a derivable npm name resolves to a shared `package:npm/<name>` hub via an `imports` edge, so every importer of `@hapi/hapi` points at one node instead of leaving an orphan import. Hubs are minted lazily in the resolution batch loop, never by extraction, and swept when the last importer disappears. They carry no `FilePath`, which is why neither `pruneDeleted` nor `DeleteNodesByFile` can reach them. Scoped to npm; Go, Python, and Rust imports are untouched, and a `://` specifier never mints one.

**SQL string-match never mints nodes.** An identifier-shaped literal that fails `IsSQLLiteral` becomes a speculative `sql_string` ref, matched after standard resolution against already-indexed table, view, procedure, and function names (pass A), then against columns for anchored owners (pass B). More than 3 exact-name candidates produces no edge at all. Confidence lands in `Edge.Metadata`; `high` requires the ref's `CalleeExpr` to be in the `QueryBuilderCallees` vocabulary, and membership alone never creates an edge. A literal that fails both the gate and the identifier shape gets one more chance at the fragment tier, whose tokens run the same passes and then have their confidence demoted one notch to offset prose-collision risk. Every ref of both kinds is deleted after the passes, so re-indexing is idempotent and no rows accumulate.

### Freshness and lifecycle

**Engine lifecycle.** `New` then `Init` or `Open`, use, `Close`. `Init` is idempotent; `Open` errors when the index is absent. Every facade method calls `requireDB()` first.

**Framework extraction ordering.** `ExtractFrameworkNodes` runs after `IndexAll` or `Sync` and before `ResolveReferences`, so route-to-handler references exist when resolution runs. `cli/code.go:runIndex` and `engine.ExtractFrameworkNodes` both encode this order.

**Watch is stubbed.** `Watch` and `StopWatch` return `ErrWatchNotImplemented`. Freshness comes from `atomic code sync` and the MCP daemon's poller.

### Scope and surfaces

**Tool gating.** Repos under 500 files get only `atomic_code_explore`, `atomic_code_search`, and `atomic_code_node`. `atomic_code_callers`, `callees`, `impact`, `status`, and `files` appear at 500 files and above.

**Repo-scoped ignore is exclude-only.** A committed `<state-root>/atomic.toml` with `[code] ignore = [...]` filters files out of discovery. There is no negation syntax. A newly ignored file drops out of the list `filterIgnored` produces and is then reclaimed by the ordinary `pruneDeleted` path, so there is no separate ignore-prune step. A malformed TOML, invalid glob, or unknown key degrades to unfiltered indexing with a warning on stderr and never fails the run. This repo dogfoods it: [`.atomic/atomic.toml`](../../.atomic/atomic.toml) ignores `atomic/internal/serve/frontend/dist/**`, `atomic/internal/serve/frontend/public/vendor/**`, and `scripts/code-eval/fixtures/**`.

**Flags go before or after the positional.** `search`, `callers`, `callees`, `impact`, `node`, `files`, `affected`, and `explore` parse with `cliutil.ParseInterspersed`, so `atomic code impact validateToken --depth 2` equals `atomic code impact --depth 2 validateToken`. Every non-flag word still joins into the query, symbol, or pattern (`affected` reads them as file paths), so these verbs reject no positional. A word starting with `-` parses as a flag: an undefined one exits 2 with `flag provided but not defined`, and a literal dash-leading word goes after `--`.

**Realm mode targets realm-owned databases.** At a realm root, `atomic code` fans out across members and each member's index lives at `<realm-state-root>/<key>.db`, configured by `<realm-state-root>/code.toml`, where the realm state root is `config.RepositoryStateDir(realmRoot)`. A realm whose state root resolves to [`.claude`](../../.claude) writes those files to `<realm>/.atomic` instead (`writeRoot` in `realm/config.go`), and reads fall back to `<realm>/.atomic` when the resolved root does not hold the file, so a pre-move database keeps its incremental state. `realm.EnsureDBIgnore` adds `/*.db` to the write root's [`.gitignore`](../../.gitignore) unless that root lies outside the realm. The member's own `<state-root>/.atomic-index/atomic.db` is not the destination, so an empty member-local db after a realm index is the design, not data loss.

**The `<code-index>` block follows the realm's steering mode.** After a realm `atomic code index`, even a partly failed one, `realm.WriteCodeIndexBlock` writes a `<code-index>` block of `<member key=… path=… />` lines for the full `code.toml` membership into the realm-root file Claude loads, so a session in any member repo sees the realm through the upward steering walk. `guidanceFiles` picks that file from `config.ResolveSteeringMode`: [`CLAUDE.md`](../../CLAUDE.md) under `loader` and `claude-md`, `AGENTS.md` under `agents-md`, where a [`CLAUDE.md`](../../CLAUDE.md) would hide `AGENTS.md`. A missing or empty file gets the block plus `wiki.CodeIndexStub`; an existing one has only the block's span replaced, or the block appended. The block carries no timestamp, so an unchanged membership writes nothing.

`realm.MoveCodeIndexBlock` relocates the block and its stub after a mode change: it splices the block into the mode's file, strips it from the other with `wiki.StripCodeIndex`, and deletes the other file when nothing else is left. `convergeSteeringMode` in [`atomic/cmd/atomic/cmd_steering.go`](../../atomic/cmd/atomic/cmd_steering.go) runs it before the pair converters, for realm-scope roots only.

### Contracts moved from the public pages


**Coverage counts.** 31 languages: 23 tree-sitter grammars, 5 standalone regex extractors (SQL among them), and 3 file-level (YAML, Twig, properties). 23 route resolvers: gin, chi, echo, fiber, gorilla (Go); express, nestjs, koa, hapi, fastify, sails, adonisjs (Node); fastapi, flask, django (Python); laravel, symfony (PHP); rails (Ruby); actix, axum, rocket (Rust); spring (Java); phoenix (Elixir). The engine runs without CGO: grammars are compiled to WebAssembly and run through an embedded runtime.

**Discovery.** `git ls-files` (tracked and untracked, `.gitignore` respected) reads working-tree content, so `sync` reflects uncommitted edits. Outside git it walks the directory, skipping common build and vendor directories without reading `.gitignore`.

**Embedded SQL admission.** A host-language string is admitted when it is DDL (`CREATE TABLE|VIEW|INDEX|SEQUENCE|TRIGGER|FUNCTION|PROCEDURE|SCHEMA` plus a valid identifier) or DML (`SELECT`, `INSERT INTO`, `UPDATE`, `DELETE FROM`, `MERGE INTO` first) with one structural corroboration: a comma, comparison operator, quoted string, or placeholder. Python docstrings are excluded. Interpolations become `?`; an interpolated table name (`FROM ?`) emits no reference. DML references belong to the enclosing function. Line numbers are file-absolute. Twenty host languages are covered, including C++/Rust raw strings, Kotlin/Scala/Swift triple-quoted blocks, PHP/Ruby heredocs, Lua long brackets, C# verbatim strings, and Java text blocks. Concatenated queries are not reconstructed.

**Standalone SQL.** `.sql`, `.ddl`, `.pgsql`, `.mysql`, `.sql.jinja` route to the SQL extractor: ANSI, Postgres, MySQL, T-SQL, RLS policies, Snowflake (stages, streams, tasks with `AFTER` edges, file formats, `COPY INTO` lineage, clones), and dbt (`ref()`/`source()` DAG, macros with scoped lineage, versioned refs `ref('m', v=2)` to `m_v2`, `config(alias=...)`). Node kinds include `stage`, `stream`, `task`, `file_format`, `model`, `macro`, `script`. T-SQL routines scope `#tmp` and `@t` per routine, record `OUTPUT ... INTO` targets, and resolve `alias.col` through `FROM`/`JOIN` aliases.

**MCP daemon sync.** The poller calls `Engine.Refresh` every 10 seconds (`SyncInterval` in `mcp/daemon.go`), single-flight (a tick is skipped while one runs). `Refresh` is sync, then the framework pass and resolution; it skips those two when the sync stored or pruned no file and the engine has resolved once. `--no-watch` disables it; `--watch-interval <dur>` overrides it. `--repo <abs-path>` serves any repo regardless of cwd; sockets and locks sit next to the db, so daemons for different repos never collide. A live daemon on a legacy `.claude/.atomic-index` makes `state migrate` keep and report that directory.

**Realm fan-out output.** Human output groups under `[<key>]` headers; `--json` returns `{"<key>": results}`. A member without a db is skipped with `[key] not indexed`. `--only` and `--exclude` (comma-separated keys) select members, not symbols. `<realm>/.atomic/code.toml` is seeded on first index and append-only. Position-sensing: realm root fans out; inside a member queries that member; a standalone repo with a local index is unchanged; otherwise `index not initialized — run atomic code index first`. Each member graph is independent: cross-repo calls stay unresolved by design. Doctor check 11 aggregates member health into one line naming only members that need action.

## Where it lives


Package layout under [`atomic/internal/codeintel/`](../../atomic/internal/codeintel):

```
types/          Node, Edge, Subgraph, kind and language enums
tsbinding/      wazero + tree-sitter WASM binding (separate go.mod)
grammars/       manifest README only; ts.wasm lives in tsbinding/lib/
extraction/     TreeSitterExtractor, wazero pool, string-literal harvesters
  languages/    per-language LanguageExtractor configs + registry
  standalone/   non-tree-sitter extractors: SQL, Vue, Svelte, Liquid, DFM, MyBatis
indexer/        Orchestrator: walk, dispatch, persist, post-passes, prune
db/             SQLite: schema.sql, CRUD, migrations, FTS search, tx
resolution/     reference -> edge pipeline, import resolver, name matcher
  frameworks/   web-route resolvers
  synthesis/    indirect-pattern edges (closures, emitters, interface impls)
graph/          Manager: BFS callers/callees, impact, paths, dead code
search/         FTS5 -> LIKE -> fuzzy tiers
codectx/        markdown context digest assembled from a subgraph
engine/         facade over everything above; the only type CLI and MCP compile against
cli/            CLI verbs under atomic code, plus realm fan-out
mcp/            MCP server, daemon, proxy
realm/          scope resolution across wiki-realm members
validation/     tests only, no production code
```

### Entry points

| Path | Role |
|------|------|
| [`atomic/internal/codeintel/engine/engine.go`](../../atomic/internal/codeintel/engine/engine.go) | `Engine` facade wrapping db, pool, orchestrator, resolution pipeline, graph manager, searcher, context builder. `New(projectRoot)` uses the default index path; `NewWithDBPath(projectRoot, dbPath)` takes an explicit one. `IndexPath(projectRoot)` is the canonical DB-path deriver and delegates to `config.IndexDBPath`. |
| [`atomic/internal/codeintel/cli/code.go`](../../atomic/internal/codeintel/cli/code.go) | `RunCode` dispatches `index sync status search callers callees impact node files affected explore mcp comments`. `mcp` (a proxy to a daemon, not a query) and `comments` (a `git diff` line scan that never opens the index) are both handled before the engine is built, so they skip it entirely. `EnsureGitignore` appends the index dir to [`.gitignore`](../../.gitignore). |
| [`atomic/internal/codeintel/cli/realm.go`](../../atomic/internal/codeintel/cli/realm.go) | `RunCodeWithRealm` resolves scope before `repoctx.Resolve`, because a realm root need not be a git repo. `mcp --daemon` and `comments` both bypass realm resolution and dispatch straight to `RunCode` — a spawned daemon carries explicit `--source`/`--db` and would be killed by the realm-verb-reject gate otherwise, and `comments` resolves the plain git root (`repoctx.Resolve`, falling back to cwd) with no fan-out, since a diff-scan has no per-member concept. Repo scope and no-index scope forward to `RunCode` byte-for-byte. |
| [`atomic/internal/codeintel/mcp/server.go`](../../atomic/internal/codeintel/mcp/server.go) | MCP server. `explore`, `search`, `node` always registered; `callers`, `callees`, `impact`, `status`, and `files` gated on `fileCount >= 500`. |
| [`atomic/internal/codeintel/mcp/daemon.go`](../../atomic/internal/codeintel/mcp/daemon.go), [`atomic/internal/codeintel/mcp/proxy.go`](../../atomic/internal/codeintel/mcp/proxy.go) | `RunDaemon(ctx, sourceRoot, dbPath, now, watchInterval)` with a flock-guarded auto-start; `SocketPathFromDB` / `LockPathFromDB` key the socket (`<stem>.mcp.sock`) and lock (`<stem>.mcp.lock`) next to the db file so per-repo daemons never collide. `DaemonArgv` spawns through the registered `code mcp --daemon --source --db` verb. `SpawnLockHeld` and `TryHoldSpawnLock` probe and hold the spawn lock without waiting. Default sync interval 10s. |
| [`atomic/internal/codeintel/realm/resolver.go`](../../atomic/internal/codeintel/realm/resolver.go) | `Resolve` gives a local code index precedence, then uses `wiki.FindRealm` (marker before legacy or current registry paths). Realm scope carries the local root index and resolved state root; `Resolution.DBPath(key)` reads each member's database there. |
| [`atomic/internal/codeintel/realm/config.go`](../../atomic/internal/codeintel/realm/config.go), [`atomic/internal/codeintel/realm/seed.go`](../../atomic/internal/codeintel/realm/seed.go) | `code.toml` holds `[[member]]` entries (`key`, `path`, `exclude`). `SeedConfig` reads the `<wiki-scan>` block in the realm root `index.md`, excluding `pending` and `trash/` members, and does not replace manual entries. |
| [`atomic/internal/codeintel/realm/codeindex_block.go`](../../atomic/internal/codeintel/realm/codeindex_block.go) | `WriteCodeIndexBlock` and `MoveCodeIndexBlock` over `guidanceFiles`, which maps the steering mode to the realm-root target file and the other one. `buildCodeIndexBlock` must stay byte-identical for the same membership. The markers, stub, and span finder are `wiki.CodeIndexOpen`, `wiki.CodeIndexClose`, `wiki.CodeIndexStub`, and `wiki.FindCodeIndexBlock` in [`atomic/internal/wiki/codeindex.go`](../../atomic/internal/wiki/codeindex.go). |
| [`atomic/internal/codeintel/cli/comments.go`](../../atomic/internal/codeintel/cli/comments.go) | `runComments`: a per-file `git diff -U0` line scan for added comments, classified by a per-extension `commentSyntax` table (line and block markers). Reports a run of consecutive added comment lines as one entry, flags one `Over: true` when its line count exceeds `[comments] max_lines` (config), and untracked files (a bare `--diff` with no `..`) are scanned in full via `git ls-files --others --exclude-standard`. Exit 1 when any entry is over the limit. |

### Extraction

| Path | Role |
|------|------|
| [`atomic/internal/codeintel/extraction/extractor.go`](../../atomic/internal/codeintel/extraction/extractor.go) | `TreeSitterExtractor`: a file through the grammar to `ExtractionResult{Nodes, Edges, UnresolvedReferences, Errors}`. `LanguageExtractor.FunctionScopeTypes` drives the local-variable suppression gate. |
| [`atomic/internal/codeintel/extraction/helpers.go`](../../atomic/internal/codeintel/extraction/helpers.go) | `GenerateNodeID`: `kind + ":" + hex(sha256("filePath:kind:name:line"))[:32]`. File nodes and package nodes break the formula: file nodes are `"file:" + filePath`, package nodes are `"package:npm/" + name`. |
| [`atomic/internal/codeintel/extraction/languages/registry.go`](../../atomic/internal/codeintel/extraction/languages/registry.go) | Maps `types.Language` values to grammar configs. `JSX` and `TSX` share the same grammar. |
| [`atomic/internal/codeintel/extraction/standalone/sql.go`](../../atomic/internal/codeintel/extraction/standalone/sql.go) | The SQL extractor. Regex-based, dialect-agnostic, no tree-sitter. Covers DDL/DML symbols, column-level foreign keys, Snowflake constructs, dbt models and macros, and T-SQL lineage. Reused verbatim for embedded SQL literals. |
| [`atomic/internal/codeintel/extraction/standalone/embedded_sql.go`](../../atomic/internal/codeintel/extraction/standalone/embedded_sql.go) | `IsSQLLiteral` admission gate and `ExtractEmbeddedSQL` entry point. Stamps `Provenance: "embedded"` on everything it produces. |
| [`atomic/internal/codeintel/extraction/standalone/exts.go`](../../atomic/internal/codeintel/extraction/standalone/exts.go) | `SQLExtensions`: `.sql`, `.ddl`, `.pgsql`, `.mysql`, `.sql.jinja`. Single source of truth for SQL routing. |
| [`atomic/internal/codeintel/extraction/standalone/standalone.go`](../../atomic/internal/codeintel/extraction/standalone/standalone.go) | Vue and Svelte SFC extractors delegate `<script>` to the TS/JS grammar, strip its `file:<path>` node, and rewire both edges and unresolved refs onto the component node. Skipping the ref half breaks the `unresolved_refs.from_node_id` foreign key. |
| [`atomic/internal/codeintel/extraction/python_literals.go`](../../atomic/internal/codeintel/extraction/python_literals.go), `typescript_literals.go` | Tree-sitter literal harvesters. Interpolations substitute to `"?"`; Python spans carry `IsDocstring`. Both set `CalleeExpr` to the nearest enclosing call's bare name. |
| [`atomic/internal/codeintel/extraction/embedded_literals.go`](../../atomic/internal/codeintel/extraction/embedded_literals.go) | `HarvestEmbeddedLiterals`: a generic harvester covering every embedded-SQL host language without a dedicated harvester (Go, Python, TypeScript/TSX are the exceptions), driven by an `EmbeddedLiteralConfig`. |
| [`atomic/internal/codeintel/extraction/standalone/go_harvester.go`](../../atomic/internal/codeintel/extraction/standalone/go_harvester.go) | Go literal harvester. Hand-written scanner, not tree-sitter. |

### Indexing and storage

| Path | Role |
|------|------|
| [`atomic/internal/codeintel/indexer/orchestrator.go`](../../atomic/internal/codeintel/indexer/orchestrator.go) | `IndexAll`, `Sync`, `IndexPaths`, `ScanFiles`. Owns the ignore filter, the extractor-version migration, the store-time owner guard, and deleted-file pruning. |
| [`atomic/internal/codeintel/indexer/embedded_sql_postpass.go`](../../atomic/internal/codeintel/indexer/embedded_sql_postpass.go) | Post-pass after host extraction: harvest literals, gate on `IsSQLLiteral`, find the owner node, extract, merge. Literals that fail the gate but look identifier-shaped become speculative `sql_string` refs. |
| [`atomic/internal/codeintel/indexer/sql_fragment_harvest.go`](../../atomic/internal/codeintel/indexer/sql_fragment_harvest.go) | The fragment tier for builder args like `where("title LIKE ?")`. Gate: at most 160 chars, at least one identifier token, at least one discriminator. Tokenizes past a stoplist into `sql_fragment` refs. |
| [`atomic/internal/codeintel/indexer/embedded_literals_config.go`](../../atomic/internal/codeintel/indexer/embedded_literals_config.go) | Per-language grammar node kinds for the generic-harvester host languages (everything `embeddedLiteralConfigs` covers). Probed from live grammars. |
| [`atomic/internal/codeintel/db/db.go`](../../atomic/internal/codeintel/db/db.go) | Connection setup: `SetMaxOpenConns(1)`, `SetMaxIdleConns(1)`, and a fixed pragma order with `busy_timeout` first. |
| [`atomic/internal/codeintel/db/schema.sql`](../../atomic/internal/codeintel/db/schema.sql) | Schema source of truth, embedded via `go:embed`. |
| [`atomic/internal/codeintel/db/tx.go`](../../atomic/internal/codeintel/db/tx.go) | Transaction-scoped writes. `Tx.NodeExists` backs the orchestrator's owner guard; `Tx.DeleteNodesByFile` / `DeleteUnresolvedRefsByFile` / `DeleteFile` back pruning. |

### Resolution and query

| Path | Role |
|------|------|
| [`atomic/internal/codeintel/resolution/pipeline.go`](../../atomic/internal/codeintel/resolution/pipeline.go) | `ResolveAndPersistBatched`. `resolveOne` runs these steps in order: external skip, pre-filter, JVM FQN fast path, framework resolve, import resolve, name match, highest-confidence pick. Import refs skip name match; SQL string and fragment refs skip the loop entirely. |
| [`atomic/internal/codeintel/resolution/resolver.go`](../../atomic/internal/codeintel/resolution/resolver.go) | `ResolveImport` classifies an import as internal, external, or unresolved, and derives `PackageName` for JS-family externals. |
| [`atomic/internal/codeintel/resolution/name_matcher.go`](../../atomic/internal/codeintel/resolution/name_matcher.go) | Name and qualified-name matching, with SQL-scoped routing for single-dot references. |
| [`atomic/internal/codeintel/resolution/sql_string_match.go`](../../atomic/internal/codeintel/resolution/sql_string_match.go) | Passes A and B for `sql_string` and `sql_fragment` refs. Never mints nodes. |
| [`atomic/internal/codeintel/resolution/frameworks/frameworks.go`](../../atomic/internal/codeintel/resolution/frameworks/frameworks.go) | Route resolvers across Express, Django, Flask, FastAPI, Gin, Echo, Fiber, Gorilla, Chi, NestJS, Koa, Hapi, Fastify, Sails, Adonis, Actix, Axum, Rocket, Spring, Rails, Laravel, Symfony, Phoenix. Insertion order is resolution priority. |
| [`atomic/internal/codeintel/graph/graph.go`](../../atomic/internal/codeintel/graph/graph.go) | `Manager`: `GetCallers`, `GetCallees`, `GetImpactRadius`, `FindPath`, `GetTypeHierarchy`, `FindDeadCode`, `FindCircularDependencies`. Every method hydrates its own start node into `Subgraph.Nodes`; an unresolvable `startID` is an error, not an empty result. |
| [`atomic/internal/codeintel/search/search.go`](../../atomic/internal/codeintel/search/search.go) | `Searcher.Search` falls FTS5 to LIKE to fuzzy, returning the `Tier` that produced the hit. `TierFilter` covers metadata-only queries with no free-text term. |
| [`atomic/internal/codeintel/codectx/codectx.go`](../../atomic/internal/codeintel/codectx/codectx.go) | `FindRelevantContext` + `BuildContext`: the markdown digest `atomic code explore` returns. |
| [`atomic/internal/codeintel/types/types.go`](../../atomic/internal/codeintel/types/types.go) | The stored vocabulary. Kind strings are persisted in SQLite and must never change once data exists. |

### Docs

| Path | Covers |
|------|--------|
| [`docs/reference/code-intel.md`](../reference/code-intel.md) | User-facing reference: verbs, index lifecycle, workflow integration. |
| [`docs/guides/code-intel-mcp.md`](../guides/code-intel-mcp.md) | Manual `.mcp.json` setup. MCP registration is opt-in and never written by `atomic claude install`. |
| [`docs/spec/code-intel-engine.md`](../spec/code-intel-engine.md) | Umbrella spec. Appendices A to O carry the schema, extraction contract, resolution order, MCP tools, and pragma order that the part-specs reference by letter. |
| [`docs/spec/code-intel-substrate.md`](../spec/code-intel-substrate.md) | DB, schema, indexer (CP1 to CP5). |
| [`docs/spec/code-intel-extraction.md`](../spec/code-intel-extraction.md) | Extraction (CP0 to CP9). |
| [`docs/spec/code-intel-resolution.md`](../spec/code-intel-resolution.md) | Resolution (CP10 to CP14). |
| [`docs/spec/code-intel-query.md`](../spec/code-intel-query.md) | Query, graph, context (CP15 to CP20). |
| [`docs/spec/code-intel-surfaces.md`](../spec/code-intel-surfaces.md) | CLI and MCP surfaces (CP21 to CP23). |
| [`docs/spec/code-intel-realm.md`](../spec/code-intel-realm.md), [`docs/design/code-intel-realm.md`](../design/code-intel-realm.md) | Realm scope resolution and fan-out across member repos. |
| [`docs/spec/code-mcp-per-repo.md`](../spec/code-mcp-per-repo.md) | Cwd-independent `atomic --repo <path> code mcp`. |
| [`docs/spec/code-intel-integration.md`](../spec/code-intel-integration.md), [`docs/design/code-intel-integration.md`](../design/code-intel-integration.md) | Historical prompt integration. |
| [`docs/spec/code-intel-package-nodes.md`](../spec/code-intel-package-nodes.md), [`docs/design/code-intel-package-nodes.md`](../design/code-intel-package-nodes.md) | Synthesized `package:npm/<name>` hubs: identity rule, mint loop, orphan sweep. |
| [`docs/spec/code-intel-local-variable-suppression.md`](../spec/code-intel-local-variable-suppression.md), [`docs/design/code-intel-local-variable-suppression.md`](../design/code-intel-local-variable-suppression.md) | Function-scoped local-variable suppression and the `extractor_version` migration. |
| [`docs/spec/graphignore.md`](../spec/graphignore.md), [`docs/design/graphignore.md`](../design/graphignore.md) | Repo-scoped `[code] ignore` globs. |
| [`docs/spec/sql-language-support.md`](../spec/sql-language-support.md) | The standalone SQL extractor: table, view, procedure, trigger, function nodes. |
| [`docs/spec/sql-dbt-snowflake.md`](../spec/sql-dbt-snowflake.md), [`docs/spec/sql-dbt-snowflake-v2.md`](../spec/sql-dbt-snowflake-v2.md) | Snowflake dialect and dbt extraction, plus their design docs and [`docs/research/sql-dbt-snowflake-coverage.md`](../research/sql-dbt-snowflake-coverage.md). |
| [`docs/spec/tsql-lineage-gaps.md`](../spec/tsql-lineage-gaps.md), [`docs/spec/tsql-lineage-gaps-v2.md`](../spec/tsql-lineage-gaps-v2.md) | T-SQL temp tables, `OUTPUT INTO`, PIVOT, column-level lineage. |
| [`docs/spec/embedded-sql-extraction.md`](../spec/embedded-sql-extraction.md), [`docs/spec/embedded-sql-language-expansion.md`](../spec/embedded-sql-language-expansion.md) | SQL inside host-language string literals. The expansion spec holds the probed grammar node-kind table. |
| [`docs/spec/sql-string-match.md`](../spec/sql-string-match.md), [`docs/design/sql-string-match.md`](../design/sql-string-match.md) | Matching identifier-shaped literals against indexed SQL names (C1 to C8). |
| [`scripts/code-eval/`](../../scripts/code-eval) | Eval harness: `fetch-corpus.sh`, `run-eval.sh`, `embedded-sql-eval.sh`, and fixtures for embedded SQL, T-SQL lineage, and SQL string-match. |
| [`atomic/internal/tools/embedded-sql-admission/`](../../atomic/internal/tools/embedded-sql-admission) | Standalone eval binary that reports which literals pass `IsSQLLiteral`. Not part of the [`atomic`](../../atomic) binary. |

## Constraints

**The kind-count comments in the source are wrong.** The section header comments in [`atomic/internal/codeintel/types/types.go`](../../atomic/internal/codeintel/types/types.go) state node-type and edge-type totals that the slices beneath them have since outgrown, and that `TestNodeKindCount` and `TestEdgeKindCount` contradict. Trust the slices and the tests, not the comments.

**One SQLite connection, one pragma order.** `db/db.go` pins `SetMaxOpenConns(1)` and `SetMaxIdleConns(1)`, and applies `busy_timeout` before any other pragma. Reordering breaks the appendix-O contract, and `foreign_keys=ON` is per-connection, so a second connection would silently drop FK enforcement.

**Extraction is best-effort; storage is not.** Extraction records failures in `ExtractionResult.Errors` and never aborts. Storage is stricter: `unresolved_refs.from_node_id` has a foreign key, so a ref whose owner node never made it into `result.Nodes` would fail the whole file's transaction, bubble through `indexFiles` to `IndexAll`, and skip resolution for the entire run. `storeExtractionResult` checks `Tx.NodeExists` first and, when the owner is missing from both the file and the DB, skips the ref and records the skip in the file's `errors` column.

**`IndexPaths` does not prune.** `pruneDeleted` runs after `IndexAll` and `Sync`, deleting rows for files no longer on disk, one transaction per orphan so a crash mid-run leaves the rest intact. `IndexPaths` receives an explicit subset and would wrongly delete everything outside it.

**`extractor_version` is a hand-bumped self-healing migration.** `project_metadata.extractor_version` is currently `"5"`. Bump it in `indexer/orchestrator.go` whenever an `extraction/` change would produce different nodes, edges, or refs for a file whose content has not changed, since the content-hash dedup would otherwise hide the drift forever. A mismatch forces one full re-extraction, stamped only after the run succeeds, so a crashed migration retries instead of recording a false success.

**`.sql.jinja` is a compound extension.** `filepath.Ext("stg.sql.jinja")` returns `.jinja`, which routes nowhere. `compoundExt` in `orchestrator.go` checks the compound suffix first, and `exts.go:SQLExtensions` lists `.sql.jinja` so the admission guard and the extension map agree.

**Branding.** The reference TypeScript engine's product name must never appear in code, comments, identifiers, strings, tool names, or output. The slug is [`atomic`](../../atomic), tools are `atomic_code_*`, the data dir is `.atomic-index/`.

## Coupling

- **config** owns the paths. `engine.go`, `mcp/daemon.go`, `realm/resolver.go`, and `cli/code.go` all resolve the index location through `config.IndexDir` / `config.IndexDBPath` / `config.RepoConfigPath` in [`atomic/internal/config/harness.go`](../../atomic/internal/config/harness.go), each a join under the state root that `config.RepositoryStateDir` resolves and caches ([`atomic/internal/config/statelocation.go`](../../atomic/internal/config/statelocation.go)), so a state-root change moves the index everywhere at once. `realm/config.go` resolves realm federation files through the same `config.RepositoryStateDir`. `atomic state migrate` does not move a legacy `.atomic-index/`: `removeLegacyIndex` in [`atomic/internal/config/repostate_migrate.go`](../../atomic/internal/config/repostate_migrate.go) deletes it, and `atomic code index` builds a fresh one. It deletes only after `config.IndexInUse` (wired to `codeIndexInUse` in [`atomic/cmd/atomic/cmd_state.go`](../../atomic/cmd/atomic/cmd_state.go)) finds no live daemon socket and wins `mcp.TryHoldSpawnLock`; otherwise the migration report names the index as in use and leaves it. Repo-scoped ignore globs come from `config.LoadRepoConfig` + `config.NewIgnoreMatcher`, called by `engine.ensureIndexer`. `cli/comments.go` reads the same `config.LoadRepoConfig` and resolves its line-count threshold through `config.ResolveMaxLines(cfg.Comments)` — the `[comments] max_lines` key, defaulting to 2 and warning (never failing) below 1.
- **config (`cliutil`)** supplies the positional verbs' argv parsing: `cli/code.go` calls `cliutil.ParseInterspersed` from [`atomic/internal/cliutil/args.go`](../../atomic/internal/cliutil/args.go), the same helper `atomic validate` and `atomic serve` use. Contract: [`docs/spec/cli-trailing-flags.md`](../spec/cli-trailing-flags.md).
- **wiki and config** own the `<code-index>` vocabulary and the mode. `realm/codeindex_block.go` imports `wiki.CodeIndexOpen`, `wiki.CodeIndexClose`, `wiki.CodeIndexStub`, `wiki.FindCodeIndexBlock`, and `wiki.StripCodeIndex` from [`atomic/internal/wiki/codeindex.go`](../../atomic/internal/wiki/codeindex.go), whose `initSteeringPair` also treats a [`CLAUDE.md`](../../CLAUDE.md) holding only that block as Atomic's own; `config.ResolveSteeringMode` and `bundlespec.SteeringAgentsMD` choose the file. The steering key and conversion are described in [`docs/wiki/config.md`](config.md) and [`docs/wiki/harness.md`](harness.md).
- **serve** consumes `engine.GetAllNodes` / `engine.GetAllEdges` for its full-graph export, and `graph.Manager`'s `GetCallers` / `GetCallees` / `GetImpactRadius` through the `CodeEngine` interface. Adding a `NodeKind` here requires a matching entry in serve's code-graph kind-to-group taxonomy, or the kind falls into the `other` bucket. See [`docs/wiki/serve.md`](serve.md).
- **doctor** category 11 ([`atomic/internal/doctor/checks_code_index.go`](../../atomic/internal/doctor/checks_code_index.go)) reports index health: absent is an informational PASS, stale is WARN, fresh is PASS. It imports `engine.IndexPath`, so a path-convention change touches both.
- **workflow** uses code-intel where available; `/refresh-wiki` can use the index to inform repo domain assignment.
- `runCode` in [`atomic/cmd/atomic/cmd_code.go`](../../atomic/cmd/atomic/cmd_code.go) dispatches `code` into `cli.RunCodeWithRealm`, from the cwd or the `--repo` path, with `~/.claude/CLAUDE.md` as the `<wikis>` fallback path. A new verb or flag needs a registration in `buildCodeCmd` there, which `cliusage.DeriveCommands` reads, and a matching entry in the golden slice in [`atomic/internal/cliusage/cliusage.go`](../../atomic/internal/cliusage/cliusage.go) (`TestDeriveCommandsGolden`), or `atomic validate artifacts` will misjudge citations of it.
- [`atomic/internal/codeintel/tsbinding/`](../../atomic/internal/codeintel/tsbinding) is its own Go module. Bumping wazero or tree-sitter means running `go mod tidy` inside that directory, separately from the main module.
- MCP tool names are the public contract for IDE and agent integrations. Renaming an `atomic_code_*` tool breaks them.
- Changing extraction output invalidates [`scripts/code-eval/`](../../scripts/code-eval) corpus results.
