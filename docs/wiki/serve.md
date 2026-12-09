---
type: Domain
description: The `atomic serve` local HTTP server: a Go JSON API backing an embedded React SPA that renders a realm or repo as a graph, docs, and worktree plans.
tags: [web-ui, daemon, code-graph]
---

# serve


## What it does


A wiki realm is a set of markdown files and a set of SQLite symbol graphs. Read as files, the links between them stay invisible: nothing shows which pages reference each other, which members have drifted from the last wiki scan, or what a symbol connects to across members.

`atomic serve [path] [--port N] [--host H] [--open]` renders all of it in a browser (default port 4500, default bind `127.0.0.1`). Go serves a JSON API; the UI is a React + TypeScript SPA built by Bun into the gitignored `frontend/dist/` (`make -C atomic frontend`) and embedded with `go:embed`, so `go build` itself never invokes Bun or Node.

At a linked realm root, readers can browse selected shared documents at their realm-relative paths without browsing the rest of the shared checkout.

Serve is read-only with respect to realm and repo content. Two groups of routes write elsewhere, and both are refused unless the request's TCP peer is loopback: the `/api/bus/*` chat endpoints write to the bus daemon's own state (room membership and messages), and `POST /api/code/index` rebuilds a member's code index (the Reindex button on the Graph and Schema views). Neither writes realm or repo files.


## How it works


Every path that is not an API route returns the SPA shell, which is how a deep link works without a server-side route table.

```mermaid
flowchart LR
    B[browser] -->|/api/* and carried paths| API[Go handlers]
    B -->|any other GET| SPA[embedded frontend/dist]
    SPA --> RR[React Router resolves the path]
    RR -->|fetch| API
    API --> S[(snapshotStore<br/>fingerprint + nav + link graph)]
    API --> CE[(code-intel engine<br/>per-member SQLite)]
    API --> BUS[(bus daemon socket)]
```

`newSPAHandler` serves a file from `frontend/dist/` when one exists at the request path and otherwise returns `index.html`, so a deep link like `/page/docs/wiki/serve.md` reaches the client router instead of 404ing.

### HTTP surface

| Route | Returns |
|-------|---------|
| `GET /healthz` | Liveness probe, plain text `ok` |
| `GET /api/page/<relpath>` | Rendered Markdown in JSON with title, breadcrumb segments, and `hasMermaid`. Empty relpath serves the realm root `index.md` in realm scope or `README.md` otherwise. A directory with no index returns `{dir, entries}`. |
| `GET /api/file/<relpath>` | Chroma line-table HTML for a source file |
| `GET /api/rail/<relpath>` | One payload: `properties`, `out`, `in`, `graphDataURL` |
| `GET /api/nav` | Realm scope: the Realm, Repos, Concerns, Buckets, and External groups, with a membership-drift badge on a repo that `wiki.Stale` reports as drifted. Repo scope: docs file tree plus a Code placeholder. Carries `scope` (`realm` or `repo`), `name`, and `branch`, which the top bar's scope chip reads |
| `GET /api/search/md?q=` | Literal case-insensitive substring search over `*.md`, capped at 50 results |
| `GET /api/code/search?q=&only=&exclude=` | Federated symbol search, grouped per member. An unindexed member returns `indexed:false` with empty results, not an error |
| `GET /api/search/stream?q=&src=` | SSE: one `md` event, one `code` event per member as its search completes, terminal `end` |
| `GET /api/code/{node,callers,callees,impact,files,schema,file}` | Code-explorer JSON, backing the code modal and SQL schema view |
| `GET /api/code/capabilities` | `{schema, source}`: whether the shell offers the Schema mode. Detected from SQL objects in the index (memoized for 60 seconds), or forced by `[serve] schema` in `<state-root>/atomic.toml` (`source: "config"`) |
| `GET`/`POST /api/code/index[?member=]` | Reindex job for one member. `GET` reports `{state: idle\|running\|done\|failed}`; `POST` starts `Engine.Refresh` (sync, framework pass, resolution) on a detached goroutine with a 30-minute timeout and is a no-op while a job for that member runs. Loopback-only and `rejectCrossOrigin`-guarded; the client polls `GET` (`useReindex`). `api_reindex.go` |
| `GET /api/status` | Membership drift (`staleRepos`, `allFresh`, and `missingBaseline` if unscanned), code-index health, build identity (`version`, `commit`, `latestVersion`, `updateAvailable`), `uptimeSeconds`, `runId`, and `isRealmScope`. The Status page and the About panel both read it. |
| `GET /api/external` | External-link registry with first-seen dates |
| `GET /api/plans[?member=<key>]` | One row per plan slug, aggregated across every git worktree of the target repo (realm root or a named member). `<key>` matches a member's `Prefix` first, its `Key` second — `findPlansMember` (`api_plans.go`) |
| `GET /api/plans/page?worktree=<id>&path=<relpath>[&raw=1]` | One committed doc or bundle file, resolved by worktree id rather than the served root. `raw=1` streams the file's own bytes with `Content-Security-Policy: sandbox` (`sandbox allow-scripts` for an `.html`/`.htm` file) |
| `GET /api/plans/members` | Every repo Plans can aggregate — empty outside realm scope, where the page renders no picker |
| `GET /api/bus/*` | Bus chat facade, loopback-only (routes below) |
| `GET /events` | Live-reload SSE, `{fp, changed}` |
| `GET /graph/data[?node=&depth=]` | Docs link graph as Cytoscape elements. `node=` gives a BFS subgraph, default depth 2. Edge classes: `md-link`, `wikilink` |
| `GET /code/graph/data[?member=]` | One member's entire symbol graph as flat JSON, plus a content fingerprint |
| `GET /code/graph/members` | Realm members with indexed state, for the code view's member picker |
| `GET /*` | Static file from `frontend/dist/`, else `index.html` |

Bus routes, all under `/api/bus/`:

| Method | Routes |
|--------|--------|
| `GET` | `status`, `rooms`, `who`, `sessions`, `transcript`, `log`, `tail` |
| `POST` | `join`, `send`, `say`, `halt`, `resume`, `leave`, `end`, `close` |

### Security model


Each guard sits at a different layer:

| Guard | Where | Rejects |
|-------|-------|---------|
| `isLoopbackPeer` | every `/api/bus/*` request | a non-loopback TCP peer |
| `documentScope` ([`atomic/internal/serve/walk.go`](../../atomic/internal/serve/walk.go)) | page, rail, file | paths outside the served root without a verified mount, and protected paths in a bound realm |
| `requireRoom` | bus room names | a name that would escape `RoomLogPath` |
| `resolvePlansPath` (`api_plans_page.go`) | plans page and raw-file reads | a path escaping a worktree-issued root, or an unregistered worktree id |
| `rejectCrossOrigin` (`origin_guard.go`) | every `/api/bus/*` POST route, `POST /api/code/index` | a request whose `Origin` or `Sec-Fetch-Site` header does not match the server's own origin |

**Read-only, and the two exceptions.** `isLoopbackPeer` parses `r.RemoteAddr` with `net.SplitHostPort` and `net.ParseIP(...).IsLoopback()`, never a header, so `--host 0.0.0.0` extends browsing to the LAN but never bus send or halt, and never reindexing (`reindexHandler.ServeHTTP` runs the same gate before it reads the method). It also cannot see through a reverse proxy that terminates LAN traffic locally, which is outside the gate's threat model rather than a gap in it. Unparseable addresses fail closed.

**`rejectCrossOrigin` replaces containment the iframe sandbox used to provide.** Once a bundle-mock HTML file's iframe can run scripts (see the Plans section below), a script served from this origin could otherwise POST straight to the loopback-gated bus and reindex routes. An opaque-origin document — what a sandboxed frame produces — sends `Origin: null`, which never equals the server's own `scheme://host`, so `rejectCrossOrigin` refuses it with `403`. It checks `Origin` first, falling back to `Sec-Fetch-Site` when `Origin` is absent; either header naming a different origin is rejected.

**Document reads and Plans use separate roots.** `documentScope` resolves wiki and source paths against the handler's root, with the verified shared mounts described below. `resolvePlansPath` calls `resolveContained` against the checkout selected by the worktree registry, which can be outside that root. `requireRoom` guards bus room names before they become filesystem paths.

**`webSessionID` is derived from the served directory**, as `serve-web-<first 8 hex of sha256(TargetDir)>`, not from the pid, so a restarted server reclaims its existing roster entry instead of minting a new member each time. One identity per serve instance, shared by every browser tab.

### Scope and serving

**`Run` versus `RunWithContext`.** `Run` owns signal handling and returns an exit code to `main`. `RunWithContext` is the testable seam that takes a context and `Options` directly.

**Flags may follow the directory.** `parseFlags` uses `cliutil.ParseInterspersed`, so `atomic serve <dir> --port N` listens on `N`. Serve takes at most one directory: a second positional is reported through `cliutil.UnexpectedArgs` and `Run` exits 2. Everything after `--` is positional, so in `atomic serve -- dir --port 4711` the `--port` and `4711` tokens are stray positionals and the run exits 2.

**`--port 0` asks the OS for a free port** and the chosen URL is printed to stdout, so tests and scripts can parse it. A wildcard bind also prints every reachable LAN address below the loopback URL.

**`DisplayScopeRepo` covers a repo with no code index.** Docs-only mode is valid; serve never requires an index to start.

**The navigation root does not widen page or source requests.** `RunWithContext` uses the resolved realm root for navigation, the rail, Markdown search, and the docs graph in realm and member scope. `/api/page/` and `/api/file/` use the directory passed to `atomic serve`.

**[`.claude`](../../.claude) is not skipped by the walkers.** It holds servable project docs that `atomic wiki linkify` cites across members; skipping it would render valid links as broken and 404 their rails. Nested dotdirs inside it are still skipped.

**Wikilink resolution happens once.** `wikilinkResolverFromGraph` reads the focused page's already-resolved outbound edges filtered to `mdlink.Wikilink`, so the page body and the right rail cannot disagree. Renaming that constant breaks the resolver.

**The landing page depends on scope.** `landingRel` is `README.md`, except in realm scope where it is the basename of the realm's wiki index (`index.md`). `ResolveDisplayScope` maps `realm.Resolve` output to `DisplayScopeRealm` (realm root), `DisplayScopeMember` (inside exactly one member), or `DisplayScopeRepo` (anything else); realm and member scope both set `isRealmScope`, and `/api/nav` reports only `realm` or `repo`.

**One walk rule serves nav, markdown search, the docs graph, and the change fingerprint.** `shouldSkipDir` skips dot-directories (except `.claude`), `node_modules`, `vendor`, and `tmp`; `hiddenFile` skips dotfiles; `gitIgnores` (`walk.go`) skips Git-ignored paths. Ignored alone is not enough, because a realm gitignores its member repos and those are what it serves: an ignored directory is still walked when it is a repository of its own (its `.git` is a directory). A linked worktree carries `.git` as a file pointing at the repo it duplicates, which is how `.claude/worktrees/<branch>/` and `.atomic/worktrees/<branch>/` are told apart from a member repo and left out. Without that rule a repo with eight worktrees listed every doc nine times. Ignore rules govern enumeration only; an ignored file still renders by path where `documentScope` allows it. State roots are exempt from the dot-directory rule only where the server may expose them (`hiddenDir`).

**Link forms the renderer resolves.** In-page links resolve against the served root, not the browser URL: bundle-relative (`/path/page.md`, the OKF §5.1 form), relative (`../x.md`), and Obsidian wikilinks (`[[page]]`, `[[page|alias]]`, nearest-then-alphabetical, ambiguity surfaced rather than picked). A Markdown or folder target becomes an in-shell route, a source file opens the code modal, `http(s)` opens a new tab, and `#anchor` links and anything escaping the root are left untouched. A missing page still routes in-shell to a "not found" view. Rail links come from Markdown links and wikilinks, ignoring fenced code; a `resource:` key or any URL-valued property renders as a link.

**Federated code search draws members from two sources, unioned** (`realmCodeMembers`, `code_members.go`): declared realm federation (a `<code-index>` block in the realm root steering file, with per-member dbs under `<realm>/.atomic/`) and self-indexed members (`cd <member> && atomic code index`). A realm whose members were indexed individually therefore searches with no federation setup. A member with no index returns `indexed:false`; `only`/`exclude` filter the member set; the stream searches members concurrently so one large repo does not hold up the rest.

**Embedded UI.** `frontend/dist` is embedded in the binary and served from memory, so there is no runtime build step. The only network fetch is the webfonts (Newsreader headings, Inter UI text, a ligature-free monospace stack for code); offline falls back to system fonts. The theme toggle persists in `localStorage` (`atomic-theme`), defaults to the OS setting, and retints visible graphs without a reload.

### Shared documents and logical paths


A shared path can resolve outside the served root only through a verified mount. If the shared view omits an invalid mount, ordinary contained local reads can still succeed. If a mount returned by the view fails its recheck, the resolver refuses the path without falling back.

```mermaid
flowchart TD
    %% source: atomic/internal/serve/walk.go
    accTitle: Linked document resolution
    accDescr: The resolver checks the mount witness and applies path protection to descendants before reading a shared source.
    L["documentScope.locate"] --> P{"protected?"}
    P -->|yes| R["Refuse path"]
    P -->|no| M{"mount?"}
    M -->|no| O["Resolve under served<br/>root"]
    M -->|yes| V{"mountPath verified?"}
    V -->|no| R
    V -->|mount root| S["documentPath"]
    V -->|descendant| A{"openDir succeeds?"}
    A -->|no| R
    A -->|yes| D{"pathBelow blocks<br/>or cannot resolve?"}
    D -->|yes| R
    D -->|no| S
```

`loadDocumentScope` keys the roots returned by `realmshare.DocumentView` by their realm-local paths. `mountPath` rechecks the local link and its target, then checks the checkout and source identities. Mounts can point to directories or individual files. For a descendant, Serve opens the mounted directory and `pathBelow` checks for protected paths before resolving the suffix. Serve does not follow symlinks inside a mounted tree.

Realm navigation walks the accessible wiki and registered buckets. Markdown search, including the stream's `md` event, returns logical `RelPath` values. Page responses, breadcrumbs, and docs graph nodes use those same paths rather than exposing the backing checkout. For example, the linked-realm fixture returns `buckets/research/sessions/note.md` from search and serves it at `/api/page/buckets/research/sessions/note.md`.

The docs graph reflects edits and removals under verified mounts. Unlinking removes the shared nodes, navigation entries, and search hits; direct page and source requests for the removed paths return `404`.

### Shell and views


The shell is persistent; route changes swap only the middle pane and the context around it.

| Part | Role |
|------|------|
| `IconRail` | Browse toggle (overlay `NavDrawer`, Esc closes), one button per mode (Docs, Graph, Schema, Message Bus, Plans), theme toggle, About modal. Schema appears only when `/api/code/capabilities` reports it, or the route is already under `/code`. |
| `TopBar` | Brand, breadcrumb with a scope chip (`realm`/`repo`, name, branch), search trigger, live-reload connection dot |
| `Rail` (right) | Tabs for the focused page: Overview (properties, relationship counts, headings, backlinks), Links (outbound, marked broken/ambiguous/external), Graph (depth-1 mini-graph on cytoscape, no WebGL2) |
| `About` | Version, commit, uptime, update availability, realm health from `/api/status`, and bus rooms when `/api/bus` answers |

**The graph view has two profiles on one engine.** Docs and Code both run on the cosmos.gl engine, so behavior is shared and only data differs: a continuous physics layout that settles and pauses on first open, with settled positions cached in IndexedDB. Interaction is Shift-gated: without a modifier the pointer is a camera (drag pans, scroll zooms, click opens a node); with Shift, hover highlights a neighborhood and shows a preview card, drag moves and saves a node, and Shift-click pins the highlight until a background click, another pin, or the legend hiding that type. Legend chips toggle a type and show its visible count; label opacity and node size track zoom. Docs nodes are colored by concept type (frontmatter `type:`, then the `repos/`/`concerns/` path convention, then `page`) and open as a modal over the dimmed graph with an "Open full page" button; code nodes are colored by kind (`contains` faint, `calls`, `imports`, the rest one tier) and open the code modal. There is one code graph per repo and no merged cross-repo graph, the same federation-not-merging boundary as code search. Graph mode needs WebGL2 and shows a message instead of a blank pane when it is absent. The view is `/graph?view=docs|code`; the member pick is not in the URL.

**The code modal** is an Ark `Dialog` over the dimmed page. Source comes from `GET /api/file/<path>` (chroma, per-line anchors, `file:line` scrolls); intelligence comes from `GET /api/code/file?path=<path>`. In a realm the file path maps to its owning member, that member's index is opened, and the query uses the member-relative path; drill-down links carry `member=` so callers, callees, and impact stay inside one index. A repo with no index shows source only. Drill actions push onto the modal's back-stack; Back pops it and re-syncs the source pane to the popped entry, scrolling without a re-fetch for a same-file hop. Esc, the close button, or a backdrop click closes it and clears the stack.

**Search has one palette and one page.** `⌘K`/`Ctrl+K`, or `/` outside a text field, opens `SearchPalette` with an `md | code | plans` source toggle; Enter opens `/search?q=&src=` (All, Markdown, Code tabs). Results stream: the `md` block first, then each member's `code` block as that member finishes. The query is only ever a substring, never a path.


### Bus facade


**No bus read route spawns a daemon.** `status`, `rooms`, and `who` go through `h.do` to `bus.Dial`; `log` reads the room log file with no daemon involved; `tail` dials directly for a subscription. All degrade to a not-running or empty response. Only `join` and `send`'s join-if-needed path use `h.doEnsure` to `bus.EnsureDaemon`. Opening `/bus` never starts a daemon; sending into a room does.

**The composer is a human member.** `join` takes its name from `bus.JoinIdentity(home, targetDir, "web")`, the `<realm>-<repo>-web` form `atomic where` reports, and joins with `kind: human` and `mode: participate`. Room `halt` rejects publishes from non-human members only (`room.go`), so the operator keeps posting into a halted room. The page uses `send`; `say` exists on the route but the frontend does not call it. The room list polls `rooms` every 4 seconds; opening a room backfills from `log`, then follows `tail` (SSE), deduplicated by envelope id.

**`end` and `close` stop listeners rather than pause them.** `end` (`handleEnd`) delivers one closing envelope to the evicted member's own stream only, drops the membership, and closes the stream; delivering `closing` to a peer that stays would prime it to treat the next daemon restart as a shutdown and stop reconnecting. A stalled reader's channel is full and would drop that envelope, so the daemon also refuses a `recv` from an evicted session until it rejoins. `close` ends the room for everyone with no resume. Both persist: the daemon rewrites `~/.atomic/bus-roster.json`, and serve calls `clearPersisted` to remove the room or session from `~/.atomic/bus.json` (`ClearRoom`/`Leave`), so a daemon restart does not replay what was removed. A failed `clearPersisted` is swallowed on purpose; the cost is a stale entry that `prune` reaps. The room log still records the eviction.

**Remote rooms go through the same gateway as `--host`.** When `~/.atomic/config.toml` has a `[bus.remotes]` table, `handleRooms` fans out to every remote concurrently under `dialTimeout` each (a sequential fan-out let one unreachable remote stack later polls) and tags rooms by host; the one-shot ops, `handleTail`, and `handleRooms` resolve a remote room through `bus.DoRemote`. `handleLog` is the exception: there is no bulk-history wire op (`OpTail` is live-only, `OpRead` answers one id), so a remote room's backlog is always empty and the SSE tail fills the transcript. Same-named rooms on different hosts stay distinct in the list and URL. The session rail lists a remote room's members without session chips, since each transcript is on its own machine.

**Transcript parsing is deliberately tolerant.** `api_bus_transcript.go` skips unknown line types, malformed JSON, and over-length lines rather than failing the read, bounds memory with a sliding window, and truncates each rendered block. A future change to Claude Code's `.jsonl` format degrades rendering quality, not availability. Session chips come from globbing `~/.claude/projects/*/<session-id>.jsonl`; session ids are validated against `^[A-Za-z0-9._-]{1,128}$` before being spliced into a glob. The transcript modal renders through the same server-side Markdown pipeline as realm pages.

### Plans


`/plans` lists one row per slug — the shared filename stem of `docs/design/<slug>.md` and `docs/spec/<slug>.md` — and `/plans/:slug/*` opens one. A row aggregates across every git worktree `git worktree list --porcelain` reports for the repo, so a slug worked on in more than one worktree at once still reads as one row.

A committed document collapses across worktrees by content SHA-256, never by filename or branch name, so checkouts holding byte-identical bytes fold into one version, and checkouts holding different bytes each produce their own version. A scratchpad bundle never collapses this way: each worktree's `<state-root>/.scratchpad/<slug>/` (`.atomic/.scratchpad/<slug>/` by default) is its own `planBundle` entry, attributed to the checkout that holds it, because nothing merges an uncommitted directory.

```mermaid
flowchart TD
    W["git worktree list --porcelain"] --> DA["checkout A:<br/>docs/design/&lt;slug&gt;.md, docs/spec/&lt;slug&gt;.md"]
    W --> DB["checkout B:<br/>docs/design/&lt;slug&gt;.md, docs/spec/&lt;slug&gt;.md"]
    DA --> H["sha256 per (slug, relpath)"]
    DB --> H
    H --> G["group by sha -&gt; planDocVersion"]
    G --> M{"a checkout in the<br/>set is the default branch?"}
    M -->|yes| L1["label = that checkout's branch,<br/>isMain: true"]
    M -->|no| L2["label = newest-fileMtime<br/>checkout's branch"]
```

Checkouts editing the same bytes read as one version, listing every matching checkout under it; a checkout that has diverged reads as its own version, never an additional row.

`resolveDefaultBranch` (`plans.go`) decides which checkout's version counts as merged — `refs/remotes/origin/HEAD`, else `init.defaultBranch` from the shared git config, else `main` when some checkout holds it, else `master` — with no `git` subprocess beyond the one `worktree list` call. `checkoutID` derives each worktree's opaque id as the first 12 hex characters of `sha256(resolved checkout path)`, re-issued by `resolverFor` on every aggregator rebuild and never accepted from a client; `plansRegistry.resolveWorktree` looks an id up against the one aggregator that issued it and confirms it is still current before resolving.

**A root with no `.git` aggregates as one branchless checkout.** `plansAggregator.worktrees` used to return `nil` when `runGitWorktreeList` failed, dropping every row for a realm root that is not itself a git repository. It now falls back to a single `checkoutInfo{id: checkoutID(root), path: root, branch: "", isMain: false}`, so a bare non-git root still surfaces its docs and bundles instead of an empty Plans page.

**`planBundle` carries `Path` and `OutsideRoot`** alongside `WorktreeID`/`Branch`. `checkoutDisplayPath(root, path)` renders a checkout's path relative to `root` when it lies inside it, or returns the absolute path with `OutsideRoot: true` when it doesn't — reusing `walk.go`'s symlink-resolved comparison so a root that resolves differently across mount points (macOS `/var` vs `/private/var`) never flags an in-root worktree as outside.

**A doc version's default is the newest by mtime, with no merged-branch preference.** `resolve.ts`'s `resolveDocVersion` used to fall back to `mergedOrNewest` (the default-branch version if one existed, else newest); it now always falls back to `newestByMtime` when `at` holds no match, so the reader lands on whichever checkout touched the file last rather than the merged one.

A row's title and description come from `extractMeta` reading the representative version's content (the merged version when one exists, else the newest) — the first heading for the title, the `## Goal` paragraph for the description, falling back to the document's first body paragraph. A bundle's `meta.toml` `description` field is never used for a row's display text; it is provenance only. The dot picker's count and merged state come from one document's version set — the spec doc's when present, else the design doc's — never a union of both.

Bundle files render by classification, never by client-supplied extension: `.md`/`.markdown` fetches through `/api/plans/page` and renders server-side, identically to a committed doc; `.html`/`.htm` renders through `BundleFileViewer`'s `HtmlWindow`, the same code-fence window chrome (dots bar, filename caption) a markdown code block gets, filling the pane via a `mode-plans-frame` body class rather than the prose measure, in an `iframe` with `sandbox="allow-scripts"` so an HTML mock can run its own scripts — everything else is never fetched into the React tree, the client points a download link straight at `/api/plans/page?...&raw=1`. Every raw fetch gets `Content-Security-Policy: sandbox` on the response, except an `.html`/`.htm` fetch, which gets `sandbox allow-scripts` to match the iframe; the frame's opaque origin keeps a running script from the app's cookies and storage, and `rejectCrossOrigin` (Security model, above) is what now stops that script from reaching the write routes on this origin.

**`usePlansScope` is the one place Plans code reads or writes `?at=` and the `/plans/:slug/*` route.** Before it existed, call sites each re-derived the same state from their own `useSearchParams`/`useLocation` calls and assembled their own `/plans` URLs, which is how they drifted. Every consumer now either reads a field (`at`, `slug`, `relpath`, `isPlansRoute`) or calls a writer (`openSlug`, `openFile`, `setAt`) — never `react-router` directly. `setAt` navigates through `{ pathname, search, hash }` rather than `setSearchParams`, because `setSearchParams`'s `"?" + params` form drops a heading anchor open at the time of the write. Which member is selected is no longer a URL concern — `usePlansScope` dropped `member`/`setMember`/`scopedSearch` entirely; `plansHref` and `slugHref` no longer carry a member query param.

**`utils/memberStore.ts` is the one module-level store for the reader's picked member**, cookie-backed (`atomic-member`, one JSON map keyed `<scope>:<name>` so a realm pick and a repo pick never collide) rather than URL-carried, so the selection survives a reload without living in every page's query string. `useCurrentMember()` (`useSyncExternalStore`, same pattern as `components/code-modal/store.ts`) resolves the scope identity from one `GET /nav` per page load; `ready` is false until that resolves, and Graph and Schema both hold their member-scoped fetch on `!ready` rather than fetching against an empty member and refetching once identity lands. `memberLabel(prefix, realmName)` renders the empty prefix (the realm root or bare-repo scope) as the realm's own name instead of blank; `graphEngineAdapter.ts`'s `pickerLabel(m, realmName)` composes it with the `— not indexed` suffix for the Graph and Schema member `<select>`s, replacing the near-identical `memberLabel` helpers those files used to define locally.

**Graph and Schema both read `member` from the store, not `?member=`.** `Graph.tsx`'s effect used to correct a stale or unresolvable `?member=` by rewriting the URL and re-running on the next pass; now `resolveMember(fetched, member)` picks the render/fetch fallback locally and never writes it back to the store, so a member missing from one page's own list doesn't leak into another page's pick. `SchemaView.tsx` follows the same shape (`resolveMember` computed inline, `setMember` from the store passed straight to `SchemaToolbar`). The `/graph` URL now carries only `?view=`.

**The top bar names the checkout on screen.** `TopBar.tsx`'s `provenanceLabel` reads `utils/planViewStore.ts`'s `useOnScreenCheckout()` — a second module-level `useSyncExternalStore` store, set by `SlugView` to `{branch, path, outsideRoot}` for whichever checkout resolved onto the page — and renders `<branch> · <path>` after the breadcrumb's file crumb, gated on `scope.slug` (not `isPlansRoute`, which also holds on bare `/plans` and would show the outgoing slug's provenance for a frame during unmount). The plans breadcrumb itself (`plansCrumbs`) inserts a member crumb between "plans" and the slug only when `member.scope === "realm"`, labeled through the same `memberLabel`.

Reading a slug means the body and the rail agreeing on one resolution. `SlugView` owns the sticky `?at=` query parameter, naming a checkout's branch, through `usePlansScope`'s `setAt`; `PlansRail` (mounted separately in the shell's aside) computes the identical resolution read-only through `components/plans/resolve.ts`'s `resolveDocVersion`, so the body and the rail's version picker can never show different versions. When the resolved checkout's branch does not match `at` — no selection yet, or the requested branch has no version for a newly opened file — `SlugView` rewrites the URL to match rather than blocking on it: navigation always wins over the sticky preference.

A row's `updatedAt` is `rowUpdatedAt` (`plans.go`): the newest mtime across every doc version and every bundle file, never `meta.toml`'s own `updated` field (a Save-verb rewrite stamp, not a per-file one). `/api/plans` sorts rows by it, descending, with a slug tiebreak, so the list reads newest-touched first. `PlansView`'s toolbar is sticky and carries a client-side filter (`filterPlanRows` in `searchItems.ts`, case-insensitive substring over title/description/slug) shared with the ⌘K palette's plans tab, so the toolbar and the palette never disagree on a match; ⌘F/Ctrl+F focuses the filter input while `/plans` is mounted, unless focus already sits in a text field, and Escape clears it.


### Graph pane

The carried scripts form a dependency chain, and each stage reads the previous one's `window` global at its own top-level init:

```
cosmos-graph.js  ->  graph-core.js  ->  system-graph.js
(window.Cosmos)      (window.GraphCore)  code-graph.js
```

The rail mini-graph's `cytoscape.min.js` is an unrelated load; the rail never uses cosmos.gl.

**Graph fingerprints are content-derived**, from sorted node and edge tuples rather than counts and a timestamp, so a renamed symbol invalidates the cached layout. The code view namespaces its IndexedDB key as `code:<member>:<fingerprint>` to avoid colliding with the docs profile in the same store.

**`/code/graph/data` dedups parallel edges before responding.** The database correctly stores one `calls` edge per call site, so a helper invoked from N places produces N identical `(source, target, kind)` rows that the client would draw as N stacked links. `dedupParallelEdges` collapses them preserving first-seen order, and `graphFingerprint` runs on the deduped set so a duplicate-count-only change does not churn the layout cache.

### Live reload

The expensive rebuild sits behind gates, so an idle server does no periodic filesystem work at all and a burst of edits rebuilds once rather than once per tick.

```mermaid
flowchart TD
    T["ticker fires"] --> G1{"any /events<br/>subscribers?"}
    G1 -->|no| SK["skip"]
    G1 -->|yes| F["stat-only<br/>fingerprint walk"]
    F --> G2{"fingerprint<br/>changed?"}
    G2 -->|no| SK
    G2 -->|yes| G3{"rebuild already<br/>in flight?"}
    G3 -->|yes| SK
    G3 -->|no| RB["rebuild: nav walk +<br/>BuildLinkGraph, diff manifest"]
    RB --> SW["atomic.Pointer swap,<br/>broadcast {fp, changed}"]
```

Gate 3 skips rather than blocks: a caller that finds a rebuild in flight gets the current snapshot back and picks up the change on a later pass. Every per-request handler shares this same `ensureFresh` path, so the ticker is a freshness nudge for subscribers rather than the only thing that rebuilds.

**The realm snapshot is swapped, never mutated.** `snapshot.go` publishes an immutable `realmSnapshot` through a single `atomic.Pointer` swap, so a torn read is structurally impossible. Page and rail handlers reach it through the `graphProvider` interface rather than holding a `*Graph`.

The ticker starts once at startup and stops on the same context that drives graceful shutdown.

**Timing.** The ticker interval is 10 seconds (`defaultTickInterval`) and the quiet window is 2 seconds (`defaultQuietWindow`): a file modified more recently than that is held back until a later pass, so a tool writing incrementally never publishes a half-written page. The top-bar dot reflects the `/events` connection (`live`, `connecting…`, `disconnected`).

**The `changed` list in an `/events` payload is capped at 100 entries** and omitted above the cap. The client treats an omitted list as "everything changed" and refetches.

**Live-reload does not patch the graph pane or Plans.** A subscribed tab refetches its nav tree unconditionally and its open page and rail conditionally, but the graph pane reflects a realm change only on its next `/graph/data` or `/code/graph/data` fetch, and Plans has no live-reload wiring at all — `PlansView` and `SlugView` refetch `/api/plans` only on mount and on navigation. Tracked by the `cosmos-graph-live-reload-reconcile` follow-up.


## Where it lives


Go, all in [`atomic/internal/serve/`](../../atomic/internal/serve):

| Path | Role |
|------|------|
| `serve.go` | `Run` / `RunWithContext`, `Options`, `DisplayScope`, `ResolveDisplayScope`, the whole mux (including the `/api/plans*` routes), `newSPAHandler`, listener and graceful shutdown |
| `api_handlers.go` | The page, file, rail, nav, md-search, code-search, and search-stream handlers; `writeAPIJSON` / `writeAPIError` share one `{"error": "..."}` envelope |
| `context_handler.go` | Relpath resolution shared by page and rail (index files, directory listing) |
| `render.go` | goldmark + chroma renderer, mermaid fence pass-through, `RenderMarkdownWithGraph`, `safeResolve`, and `resolveContained` for paths constrained to a root |
| `wikilink.go` | goldmark inline parser and renderer for `[[page]]` / `[[page\|alias]]` |
| `graph.go` | `BuildLinkGraph` plus the `Graph` queries: `Has`, `Outbound`, `Backlinks`, `IsOrphan`, `NodeType`, `Meta` |
| `snapshot.go` | `snapshotStore` — fingerprint, nav paths, and link graph behind one `atomic.Pointer` |
| `events.go` | `/events` SSE endpoint and the subscriber-gated ticker |
| `graphoverlay.go` | `/graph/data` Cytoscape element assembly |
| `graphcache.go` | Fingerprint-invalidated cache for the whole-realm graph payload |
| `nav.go` | Realm and repo nav group builders, `computeStaleness` (the drifted-member set behind the repo badges) |
| `rail_handler.go` | Rail properties from key-ordered YAML frontmatter |
| `search_md.go`, `search_stream.go` | Markdown search and the SSE framing around it |
| `codesearch.go` | Federated symbol-search fan-out across members |
| `codeexplorer.go` | `CodeEngine` / `EngineProvider` seams and the `/api/code/*` handlers |
| `codegraph.go` | `/code/graph/data` export, `dedupParallelEdges`, `graphFingerprint` |
| `code_graph_members.go` | `/code/graph/members` |
| `code_members.go` | `memberResolver` — realm federation union self-index discovery; `codeMember`, reused by `plansMembers` |
| `health.go` | `/api/status` realm health |
| `external.go` | `BuildExternalRegistry`, `GitOrMtimeDateFn` |
| `stale.go` | Sole parser for `wiki.Stale` output, reading `DRIFT` lines only |
| `staleness_cache.go` | `navStalenessCache`: one `wiki.Stale` walk shared by `/api/nav` and `/api/status`; an aged answer is served while a background refresh runs |
| [`atomic/internal/serve/walk.go`](../../atomic/internal/serve/walk.go) | `documentScope` for mount witnesses, private-state exclusion, and logical document walking; `shouldSkipDir` for walker exclusions |
| [`atomic/internal/serve/serve_test.go`](../../atomic/internal/serve/serve_test.go) | `TestRunWithContext_LinkedRealmContent` covers logical paths, direct refusals, graph refresh, and unlink; `TestScopeMappingTable` covers ordinary scope resolution |
| [`atomic/internal/serve/walk_test.go`](../../atomic/internal/serve/walk_test.go) | Ordinary docs graph coverage, including configured state roots and non-duplication through aliases |
| `plans.go` | `plansAggregator` — the worktree enumeration, content-SHA version grouping, bundle collection, `rowUpdatedAt` (newest mtime across a row's doc versions and bundle files, rows sorted descending with a slug tiebreak), and the stat-only fingerprint cache the Plans surface reads from |
| `api_plans.go` | `/api/plans` and `/api/plans/members`; `plansRegistry` sharing one `plansAggregator` per root and indexing worktree ids across every aggregator built |
| `api_plans_page.go` | `/api/plans/page`; `resolvePlansPath`, `plansContentType`'s HTML/XML-sniff clamp for `raw=1` responses |
| `api_bus.go` | `/api/bus/*` handler: loopback gate, dial-vs-ensure split, `requireRoom`, `writeBusError`, `rejectCrossOrigin` on every POST route |
| `origin_guard.go` | `rejectCrossOrigin` — the same-origin check every bus POST route and the reindex POST route call before touching daemon or index state |
| `api_reindex.go` | `/api/code/index` reindex jobs (`reindexRegistry`, one job per member key), plus `RunID` and `Uptime` for the status payload |
| `api_code_capabilities.go` | `/api/code/capabilities`: Schema-mode detection from SQL objects in the index, overridden by `[serve] schema` |
| `api_bus_transcript.go` | `/api/bus/sessions` and `/api/bus/transcript` |
| `frontend_dist.go` | `//go:embed all:frontend/dist` and `//go:generate bun run --cwd frontend build.ts` |

Frontend, all under [`atomic/internal/serve/frontend/`](../../atomic/internal/serve/frontend):

| Path | Role |
|------|------|
| [`atomic/internal/serve/frontend/CLAUDE.md`](../../atomic/internal/serve/frontend/CLAUDE.md) | The workspace's own conventions: Bun only, LogosDX for data, Ark UI for primitives, one folder per component |
| `build.ts` | `Bun.build` into `dist/assets/`, copies `public/` verbatim, writes `dist/index.html`; copies `mermaid.min.js` from the pinned `mermaid` dependency and builds `@mermaid-js/layout-elk` into split ES module chunks, both into `dist/vendor/` |
| `index.html` | SPA shell, loads the carried scripts |
| `src/routes.tsx` | `/`, `/page/*`, `/graph`, `/plans`, `/plans/:slug/*`, `/bus`, `/search`, `/status`, `/external`, `/code/schema` |
| `src/layouts/Shell/` | Three-pane shell (top bar, nav tree, content, rail); installs `window.AtomicGraphUI` |
| `src/pages/` | Route screens, including `Graph/` (Docs and Code views), `Bus/`, `Plans.tsx` and `PlansSlug.tsx` (thin wrappers over `components/plans/`) |
| `src/components/` | `nav`, `rail`, `search`, `code-modal`, `mermaid-lightbox`, `schema`, `plans`, and generic `ui` primitives |
| `src/components/plans/PlansView.tsx` | The `/plans` list: sticky toolbar, one row per slug with `updatedAt`, ⌘F-captured client-side filter (`filterPlanRows`), member picker, `chipsFor` (design/spec/brief/state/followups/findings/options chips from what a row actually carries) |
| `src/components/plans/SlugView.tsx` | The opened slug: owns the sticky `?at=` write and its yield via `usePlansScope`, fetches the active doc or bundle file, mounts mermaid, emits page headings for the rail's Contents tab |
| `src/components/plans/usePlansScope.ts` | The one hook that reads and writes `?at=` and the `/plans/:slug/*` route (member selection lives in `utils/memberStore.ts`, not here); every other Plans component reads its fields or calls its writers instead of `react-router` directly |
| `src/components/plans/VersionPicker.tsx` | Right-rail type-ahead over a doc's version set (Ark `Combobox`), hidden when a doc has one version |
| `src/components/plans/BundleFileViewer.tsx` | Renders a bundle file by kind: markdown through the page fetch, html through `HtmlWindow`'s code-fence chrome (`mode-plans-frame`), file through a raw-URL download link |
| `src/components/plans/resolve.ts` | `resolveDocVersion`, `resolveBundleFile`, `findDoc`, `findCheckoutById` — the one resolution algorithm `SlugView` and `PlansRail` both call, so they cannot compute different answers |
| `src/components/rail/PlansRail.tsx` | Right rail for an opened slug: version picker, the row's docs + bundle files as nav entries, active file's headings — mounted outside `SlugView`'s route subtree, re-derives slug/path from the URL itself |
| `src/utils/memberStore.ts` | Module-level, cookie-backed store (`atomic-member`) for the reader's picked member; `useCurrentMember`, `setMember`, `memberLabel` |
| `src/utils/planViewStore.ts` | Module-level store for the checkout `SlugView` currently has on screen; `useOnScreenCheckout`, read by `TopBar` for provenance |
| `src/components/nav/IconRail.tsx` | The mode icons (Docs, Graph, Schema, Message Bus, Plans) routed below the Browse toggle |
| `src/components/search/SearchPalette.tsx`, `searchItems.ts` | Cmd-K palette; a `plans` source tab fetches the full `/api/plans` payload once and filters client-side (`planPaletteItems`, built on `filterPlanRows`, the same filter `PlansView`'s toolbar uses), since Plans has no search endpoint |
| `src/hooks/useLiveReload.ts` | `EventSource('/events')` to a `realm.changed` observer event; `shouldRefetchPage` decides page and rail refetch |
| `src/utils/api.ts` | The single shared `FetchEngine` |
| `src/utils/plansApi.ts` | Typed shapes and fetchers for `/api/plans`, `/api/plans/members`, `/api/plans/page`; `bundleLocalPath` strips a bundle file's `relpath` down to its part after `.scratchpad/<slug>/` |
| `src/utils/graphEngineAdapter.ts` | Lazy-loads the carried scripts in dependency order, mounts a profile, owns member resolution |
| `src/utils/typeColors.ts` | Single-source type-to-color derivation, exposed on `window` for the carried scripts |
| `public/graph-core.js` | View-agnostic cosmos.gl engine: mount, teardown, retheme, WebGL2 detection, IndexedDB layout cache, label overlay, drag |
| `public/system-graph.js`, `public/code-graph.js` | The docs and code profiles: data fetch, palette, cache key, hover and click hooks |
| `public/vendor/` | `cosmos-graph.js` and `cytoscape.min.js`, each with a `*.provenance.txt` where one exists |
| `mermaid-layout-elk.entry.ts` | Re-exports `@mermaid-js/layout-elk` as the ELK build's entry; `src/utils/mermaidElk.ts` imports the built entry at runtime |

Outside the package:

| Path | Role |
|------|------|
| [`atomic/cmd/atomic/main.go`](../../atomic/cmd/atomic/main.go) | Dispatches `atomic serve` |
| [`atomic/internal/cliusage/cliusage.go`](../../atomic/internal/cliusage/cliusage.go) | `serve` entry: args `[path]`, flags `--port`, `--host`, `--open` |
| [`atomic/internal/mdlink/`](../../atomic/internal/mdlink) | `ExtractLinks` for markdown links and wikilinks |
| [`atomic/internal/frontmatter/`](../../atomic/internal/frontmatter) | `Parse` (strip before goldmark, and before Plans' `extractMeta` reads a doc's `## Goal`) and `ParseOrdered` (rail properties) |
| [`atomic/internal/scratchpad/`](../../atomic/internal/scratchpad) | `List` walks a repo's scratchpad root for `meta.toml`-bearing bundles; `plans.go` calls it per worktree, never rewrites it |
| [`scripts/graph-gates.mjs`](../../scripts/graph-gates.mjs) | Playwright gate harness for both graph views, run by hand |
| [`scripts/test-system-graph-culling.cjs`](../../scripts/test-system-graph-culling.cjs) | Manual unit test for `graph-core.js`'s `computeLabelSet()` |

Docs:

| Path | Covers |
|------|--------|
| [`docs/spec/atomic-serve.md`](../spec/atomic-serve.md) | Success criteria, non-goals, the read-only contract and its bus-chat narrowing |
| [`docs/design/atomic-serve.md`](../design/atomic-serve.md) | Scope model, asset vendoring, route map |
| [`docs/reference/serve.md`](../reference/serve.md) | User-facing: starting the server, what each view shows, search, bus chat, and the security rules |
| [`docs/spec/serve-react-frontend.md`](../spec/serve-react-frontend.md), [`docs/design/serve-react-frontend.md`](../design/serve-react-frontend.md) | The React SPA and the `/api/*` contract table |
| [`docs/spec/serve-live-reload.md`](../spec/serve-live-reload.md), [`docs/design/serve-live-reload.md`](../design/serve-live-reload.md) | Snapshot store, `/events`, page-mode reconcile |
| [`docs/spec/serve-bus-chat.md`](../spec/serve-bus-chat.md), [`docs/design/serve-bus-chat.md`](../design/serve-bus-chat.md) | The `/bus` page, loopback gate, session rail, transcript parsing |
| [`docs/spec/cosmos-system-graph.md`](../spec/cosmos-system-graph.md), [`docs/design/cosmos-system-graph.md`](../design/cosmos-system-graph.md) | The cosmos.gl rendering contract both graph views delegate to |
| [`docs/spec/code-graph.md`](../spec/code-graph.md), [`docs/design/code-graph.md`](../design/code-graph.md) | The code graph view: granularity, palette, layout cache, member picker |
| [`docs/spec/serve-plans-page.md`](../spec/serve-plans-page.md), [`docs/design/serve-plans-page.md`](../design/serve-plans-page.md) | The Plans surface: aggregation model, worktree-id containment, `atomic scratchpad` and project-keyed state paths it shares a spec with |
| [`docs/spec/serve-realm-ux.md`](../spec/serve-realm-ux.md), [`docs/design/serve-realm-ux.md`](../design/serve-realm-ux.md) | The member store, on-screen-checkout provenance, and non-git-root plan aggregation |


## Constraints


**The SPA fallback returns 200, not 404.** Any unknown non-API path serves `index.html`. A typo in an asset path yields HTML where JavaScript was expected, which surfaces as a parse error in the browser rather than a missing-file error.

**Carried script load order matters, and getting it wrong fails silently.** Both graph profiles read `window.GraphCore` at their own top-level init, so loading a profile before `graph-core.js` produces no error, just a pane that never mounts.

**`code-graph.js`'s `KIND_GROUPS` table must track every value of `AllNodeKinds`** in [`atomic/internal/codeintel/types/types.go`](../../atomic/internal/codeintel/types/types.go), each mapped to a visual group. A kind missing from the table falls through to the `other` bucket instead of erroring, so a taxonomy gap is invisible until someone cross-checks `KIND_GROUPS` against `AllNodeKinds`.

**`public/` is copied verbatim into `dist/` by `build.ts`; `public/` is committed, `dist/` is gitignored.** Editing `public/code-graph.js` without re-running `make -C atomic frontend` leaves the served copy stale in a binary you built earlier — `make build|test|vet` rebuild it first, a bare `go build` does not. CI has a dedicated frontend job that runs `bun test` and `bun run build.ts`; there is no committed copy to diff against.

**The `main.js` build disables identifier minification on purpose.** At this dependency-graph size the renamer's tie-breaker is non-deterministic, which would make otherwise-identical builds differ byte-for-byte. Whitespace and syntax minification stay on.

**`bun:test` does not reset modules between test files.** `loadScript`'s `loaded` cache and `railCytoscapeStyle`'s `window.__railCy` global both leak across files, so `src/test/setup.testing.ts` resets them in a global `afterEach` on top of whatever individual suites do.

**A Plans row never reads a file inside the quiet window.** `plansAggregator.build` and `plansAggregator.fingerprint` both skip a [`docs/design`](../design)/[`docs/spec`](../spec) entry whose mtime is under 2 seconds old (`defaultQuietWindow`, shared with `snapshot.go`'s), so a file mid-write cannot tear a version's content SHA across the build and fingerprint reads.

**A symlink under [`docs/design/`](../design) or [`docs/spec/`](../spec) is never followed.** The docs walk spans every checkout including review-only worktrees, and a symlink there would hash and title-extract an arbitrary file from outside the repository into a row.

**An absent navigation entry is not a read guard.** In a bound realm, direct `/api/page/` and `/api/file/` requests return `404` for unknown targets and protected paths, including configured state directories of nested repos. Mounting a wiki does not make an unlinked bucket in the shared checkout readable.

**The private-state rule is scoped to the bound realm.** An ordinary repo or unbound realm can still include documents from configured state roots, such as wiki pointer cards, in its docs graph.


## Coupling


- **Wiki domain ([`docs/wiki/wiki.md`](wiki.md)).** Serve reads realm membership through the local root index. `parseStaleLines` distinguishes per-member `DRIFT` lines from the missing-baseline line; only per-member lines create nav badges. `realmshare.DocumentView` authorizes explicit linked content and supplies verified bucket registrations.
- **code-intel domain.** `serve` calls `realm.Resolve` for scope, opens per-member indexes through `engine.NewWithDBPath`, and talks to the engine only through the `CodeEngine` interface in `codeexplorer.go`. Adding a method there means every fake in `codeexplorer_fakes_test.go` grows too. `api_plans.go` reuses `realm.Resolve` and the `codeMember` type from `code_members.go` to build its member list, rather than defining a second one.
- **bus domain.** `api_bus.go` imports `internal/bus` in-process, not as a subprocess, and uses `bus.JoinIdentity`, `bus.Dial`, `bus.EnsureDaemon`, and `bus.RoomLogPath`. The wire types `bus.Request`, `bus.Response`, `bus.Envelope`, `bus.RoomInfo`, `bus.Member`, and `bus.Error` cross the boundary with no translation layer, so their JSON shapes are also serve's contract with the `/bus` frontend. `bus.Error.Code` drives the HTTP status mapping.
- **doctor domain.** `health.go` calls `doctor.RunCheckCodeIndexRealmWith` and `doctor.RunCheckCodeIndexWith` for the code-index half of `/api/status`. Separately, `atomic validate artifacts` lints `atomic serve` citations against the live Cobra tree, which `main.go` hands to `cliusage.SetRoot(rootCmd)` and `DeriveCommands` walks. The static `commands` slice in `cliusage.go` is the golden table `TestDeriveCommandsGolden` checks, so a new flag registered in Cobra also needs a matching golden entry or that test fails.
- **config domain (`cliutil`).** `parseFlags` in `serve.go` parses argv through `cliutil.ParseInterspersed` and `cliutil.UnexpectedArgs` in [`atomic/internal/cliutil/args.go`](../../atomic/internal/cliutil/args.go), shared with `atomic code` and `atomic validate`. Contract: [`docs/spec/cli-trailing-flags.md`](../spec/cli-trailing-flags.md).
- **config domain.** `memberDB` in `code_members.go` tries the realm database (`realm.Resolution.DBPath(key)`) first and falls back to the member-local `config.IndexDBPath`, which follows the repository state root ([`.atomic`](../../.atomic) by default), only when the realm database is absent. A member whose `config.RepositoryStateDir` refuses gets no member-local lookup and a one-time stderr warning. Serve never hardcodes [`.atomic/.atomic-index/`](../../.atomic/.atomic-index). `plans.go` resolves each worktree's bundle root through `config.ScratchpadDir` and validates a doc's filename stem with `config.ValidateSegment` before it can become a path or row key.
- **workflow domain.** `plans.go` calls `scratchpad.List` per worktree to enumerate `meta.toml`-bearing bundles; `atomic scratchpad new/path/archive` — the write side of that same bundle layout — is a workflow-domain verb serve never calls, since Plans stays read-only.
- **bundle domain.** `go generate ./...` runs the Bun frontend build through `frontend_dist.go`'s `go:generate` directive, so the bundle step depends on a populated `frontend/node_modules`. CI installs Bun and runs `bun install --frozen-lockfile` before generating.
