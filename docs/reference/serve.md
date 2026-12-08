# Server


`atomic serve` starts a small website on your own computer, at an address like `http://127.0.0.1:4500`, and opens your project's [wiki](/reference/concepts#repo-wiki) pages and [code graph](/reference/concepts#code-graph) in your browser. A wiki is a folder of Markdown pages that describe the project; the code graph is the map of functions and who calls whom that Atomic builds from your source. Open it to see what the agent reads about your project: pages with their diagrams drawn, links you can click, and any function's callers one click away, instead of raw Markdown in a terminal. It only reads files that already exist; it never writes wiki pages, source files, or config.


## What it looks like


Examples on this page use Acme Coffee, a fictional shop: the realm `~/acme` holds the example repos `shop-api` (a Python backend) and `shop-web` (a TypeScript storefront), plus six buckets of notes. Run `atomic serve` at the realm root and it prints one line, then keeps running until you press Ctrl+C:

```text
$ cd ~/acme
$ atomic serve --port 4371
http://127.0.0.1:4371
```

Open that address. This is `checkout.md`, a page of the `shop-api` wiki, with the page's type, description, links, and table of contents in the right column, and its flowchart drawn in the page:

![The shop-api wiki page checkout.md in atomic serve: the page text and a flowchart of the checkout call chain in the middle, the page's properties and relationship counts in the right column](/images/serve/wiki-page.png)

*The `checkout` page of the `shop-api` wiki, rendered with its diagram.*

Search for a function (`⌘K`, source `code`) or click a source-file link, and a dialog shows its source with its callers, callees, and impact. This is `charge_card` in `shop-api`, with its callers on the right: `place_order`, `refund_order` and a test call it directly, and `main` reaches it through `place_order`:

![The code dialog for charge_card: Python source with line numbers on the left, a list of the functions that call it on the right](/images/serve/code-callers.png)

*`charge_card` and the four callers the code index found, direct and indirect.*

When the repo's code index holds SQL, a Schema view lists each table with its columns and indexes, which tables reference it, and which functions write to it. This is `shop-api`'s `db/schema.sql`, with its five tables; the Read by row under `orders` shows the three tables whose foreign keys point at it:

![The SQL Schema view: a search box, a count of 5 tables, and cards for customers, orders, order_items, payments and refunds with their columns](/images/serve/schema.png)

*The five `shop-api` tables, from `db/schema.sql`.*

All four screenshots come from `atomic serve` run at `~/acme` after `atomic code index`.

In a large repo the whole code graph is a dense cloud of thousands of nodes. To follow one symbol, use search (`⌘K`, source `code`) and the dialog above rather than the full graph.


## What each view shows


Each view reads files and indexes that already exist on your disk.

```mermaid
flowchart TD
    MD["Markdown files<br/>docs/wiki/, README.md"] --> S["atomic serve<br/>127.0.0.1"]
    IDX["Code index<br/>.atomic/.atomic-index"] --> S
    WT["Design docs and specs<br/>in every git worktree"] --> S
    BUS["Bus daemon<br/>atomic bus rooms"] --> S
    S --> B["Your browser"]
```

| View | What it shows | Data comes from |
|---|---|---|
| **Docs** | A Markdown page with working links, diagrams, and highlighted code | The `.md` files under the directory you serve |
| **Graph, Docs** | Every page as a node, linked by Markdown links and `[[wikilinks]]` | The same `.md` files |
| **Graph, Code** | One repo's symbols, linked by calls and imports | The code index (`atomic code index`) |
| **Code dialog** | A source file, its symbols, and each symbol's callers, callees, and impact | The source file plus the code index |
| **Schema** | Tables and views with columns, foreign keys, and the routines that write to them | The code index, built from SQL in the repo (no live database connection) |
| **Plans** | Design docs, specs, and scratchpad bundles | `docs/design/`, `docs/spec/`, and scratchpad folders in every Git worktree |
| **Message Bus** | Live [`atomic bus`](/reference/bus) rooms | The bus daemon |
| **External** | Every outbound `http(s)` link, the pages that cite it, and when it first appeared | Links found in the Markdown files |

A repo without a code index still works as a docs browser; the code panels say it is not indexed. Run `atomic code index` in the repo, or press **Reindex** in the Graph or Schema view.


## Start the server


```bash
atomic serve [path] [--port <N>] [--host <addr>] [--open]
```

| Flag | Default | Meaning |
|---|---|---|
| `path` | current directory | A realm root, a repo inside a realm, or a bare repo. Takes one directory. |
| `--port` | `4500` | Port to listen on. `--port 0` picks a free port and prints it. |
| `--host` | `127.0.0.1` | Address to bind. `0.0.0.0` makes the viewer reachable from your network, and the command prints every address it answers on. |
| `--open` | off | Open the default browser once the server is up. If that fails, the URL is still printed. |

Flags can come before or after `path`.

| Result | Exit code |
|---|---|
| Server ran until Ctrl+C | `0` |
| A second directory was given | `2` |
| The port is taken: `atomic serve: listen 127.0.0.1:4500: listen tcp 127.0.0.1:4500: bind: address already in use` | `1` |


## What it serves for each path


Serve works out what to show from the directory you point it at:

| You point at | You get | Landing page |
|---|---|---|
| A realm root | The realm's pages and graph, a code graph per member repo, and code search across all members | The realm's `index.md`. If it is missing, run `atomic wiki scan` first. |
| A repo inside a realm | The same shell, with pages, source, and code search for that repo | The repo's `README.md` |
| Any other repo | Pages, plus code intelligence when the repo has a code index | The repo's `README.md` |

Pointed at `~/acme`, serve opens the realm homepage, `index.md`, which lists the member repos and the six buckets:

![The Acme realm homepage in atomic serve: a Members list with shop-api and shop-web, and a Buckets list with content-ideas, facts, images, people, research and tickets, each with its description](/images/serve/realm.png)

*The Acme realm homepage.*

What is listed and what is hidden:

| Rule | Detail |
|---|---|
| Skipped in navigation, search, and the graph | Dot-directories (except `.claude`), `node_modules`, `vendor`, `tmp`, and paths Git ignores |
| Exception | A realm's member repos, which a realm usually gitignores but which are the content it serves |
| Linked worktrees of a repo | Skipped, so each document appears once |
| Git-ignored files | Not listed, but still open if you link to them by path |
| A realm's private local state | Never listed and cannot be fetched by URL |
| A shared folder linked into the realm, such as a research bucket | Opens at its realm path, for example `/page/research/index.md` |


## The screen


The shell never reloads while you move between views.

| Part | What it holds |
|---|---|
| **Icon rail** (left edge) | The Browse button opens the folder tree. Below it, one button per view. At the bottom: the light/dark toggle and an About panel with version, uptime, and realm health. |
| **Top bar** | A breadcrumb with the scope (realm or repo) and branch, a search button (`⌘K`), and a dot showing whether live reload is connected. |
| **Middle** | The open page or view. |
| **Right rail** | Details for the open page. |

The folder tree also lists the realm's buckets and an **External** group.

### Docs


Pages render as GitHub-flavored Markdown with syntax highlighting. Click a `mermaid` diagram to open it full size, where you can zoom and pan.

| Link style | Result |
|---|---|
| Relative (`../research/payment-providers/02_synthesis/comparison.md`), root-relative (`/research/payment-providers/02_synthesis/comparison.md`), or Obsidian `[[wikilink]]` | Resolves against the served root |
| Markdown link | Opens in place |
| Source-file link | Opens the code dialog |
| External link | Opens a new tab |

The right rail has three tabs:

| Tab | Content |
|---|---|
| **Overview** | The page's frontmatter, counts of outbound links, backlinks, code files, and unresolved links, the page's headings, and its backlinks |
| **Links** | Outbound links, marked broken, ambiguous, or external |
| **Graph** | A small graph of the page and its neighbors |

### Graph


The **Graph** view switches between **Docs** (all pages, colored by type) and **Code** (one repo's symbols; pick the repo with the member picker). It needs WebGL2 and says so if the browser lacks it.

| Input | Effect |
|---|---|
| Drag, scroll | Pan, zoom |
| Click a node | Open it |
| Hold Shift | Hover highlights a node's neighbors and shows a preview, dragging moves the node, Shift-click pins the highlight |
| Click a type in the legend | Hide or show that type |
| **Reindex** button (Graph and Schema views) | Rebuilds the chosen repo's code index. Works only from the machine running the server. |

### Schema


Shown only when an index has tables or views. Set `[serve] schema` in `.atomic/atomic.toml` to force it on or off:

| `[serve] schema` | Schema view |
|---|---|
| unset | Shown when any member's index holds SQL tables or views (checked again every 60 seconds) |
| `true` | Always shown |
| `false` | Never shown |

```toml
[serve]
schema = true
```

### Code dialog


Clicking a source file, or a code search result, opens a dialog: highlighted source on the left (a `file:line` reference scrolls to the line), and on the right the symbols defined in that file. Click a symbol to see its callers, callees, and what a change to it would affect. Back returns to the previous symbol, and Esc closes the dialog.

### Plans


**Plans** lists every design doc (`docs/design/<slug>.md`), spec (`docs/spec/<slug>.md`), and [scratchpad](/reference/concepts#scratchpad) bundle, combined across every Git worktree of the repo.

| Situation | What you see |
|---|---|
| Identical copies of a document across worktrees | One version |
| Worktrees differ | A version picker in the right rail chooses a checkout, and the top bar shows which branch and path you are reading |
| Scratchpad bundles | Never merged: each belongs to the worktree that holds it |
| HTML mocks in a bundle | Run inside a sandboxed frame |

In a realm, a picker on the page switches between member repos. The choice is stored in the browser (cookie `atomic-member`) and shared with Graph and Schema.


## Search


`⌘K`, `Ctrl+K`, or `/` (outside a text field) opens the search palette. Pick a source with the toggle:

| Source | Searches | Selecting a result |
|---|---|---|
| **md** | Markdown text, literal and case-insensitive, up to 50 matches with a snippet | Opens that page |
| **code** | Symbol names in the code index | Opens the code dialog |
| **plans** | Titles, descriptions, and slugs of plans | Opens that plan |

Enter opens the full results page at `/search?q=…&src=…`, with All, Markdown, and Code tabs and a URL you can share. In a realm, code results are grouped by member repo, arrive as each member finishes, and skip any member without an index (with a "not indexed" note).


## Live reload


While a tab is open, serve checks the files every 10 seconds. When something changed it refreshes the folder tree, and the open page too if that page's own file changed. A file written in the last two seconds waits, so you never see a half-written page. With no tab open, serve does no background checking. The graph and Plans views update when you reopen or reload them.

The top-bar dot shows one of three states: live, connecting, or disconnected.


## Bus chat


The **Message Bus** view operates [`atomic bus`](/reference/bus) rooms from the browser:

| You can | Notes |
|---|---|
| Watch a room live | Rooms on configured remote hosts appear in the same list |
| Post as the human operator | Starts the bus daemon, as `atomic bus join` does from a terminal |
| Halt and resume a room | |
| Remove one member | The `×` on its chip |
| Close a room | |
| Open the Claude Code session behind a member | |

Opening the view never starts the bus daemon. The [bus reference](/reference/bus#from-the-browser) describes what each control does to the room.


## Security


Serve listens on `127.0.0.1` (your own machine) unless you pass `--host`. Pages go from your disk to your browser and nowhere else. Two things to know:

| What | Detail |
|---|---|
| Fonts | The page asks your browser to load its typefaces from Google Fonts (`fonts.googleapis.com`). Your browser makes that request, not the server. |
| Remote bus hosts | If you configured remote hosts for `atomic bus`, the Message Bus view reaches them. |

| Surface | Rule |
|---|---|
| Content | Read-only. Serve never writes wiki pages, repo files, or config. |
| Network | Binds to `127.0.0.1`. `--host 0.0.0.0` exposes the read-only views to your network, with no sign-in. |
| Bus chat | Refused (403) unless the request comes from the machine running serve, whatever `--host` says. Posting or halting as the operator is more than a read-only viewer should offer. |
| Reindex | Same loopback rule. It rebuilds a code index, which is real work on that machine's disk. |
| Paths | A request that tries to leave the served root with `../` or an absolute path is refused. |
| Cross-site requests | The write routes above also refuse a request whose `Origin` is not the server's own. |

The loopback check uses the connection's address, not a header. A reverse proxy running on the same machine forwards LAN traffic from `127.0.0.1`, so it defeats the check; do not put one in front of serve.


## HTTP routes


The browser app talks to these routes. They are listed for people scripting against serve or putting it behind other tools.

| Route | Returns |
|---|---|
| `GET /healthz` | Plain text `ok` |
| `GET /api/page/<relpath>` | A rendered Markdown page |
| `GET /api/file/<relpath>` | A source file as highlighted HTML |
| `GET /api/nav` | The folder tree |
| `GET /api/search/md?q=` | Markdown search, up to 50 results |
| `GET /api/code/search?q=` | Symbol search, grouped per member |
| `GET /api/code/{node,callers,callees,impact,files,schema,file}` | Code intelligence for the code dialog and Schema view |
| `GET /api/code/capabilities` | `{schema, source}`: whether the Schema view is offered, and whether that was `config` or `detected` |
| `GET /api/plans` | One row per plan slug across all worktrees |
| `GET /api/status` | Membership drift, code-index health, version, uptime |
| `GET /api/external` | The external-link list |
| `GET /api/bus/*` | Bus chat, loopback only |
| `GET /api/code/index[?member=]` | Reindex status: `idle`, `running`, `done`, or `failed` |
| `POST /api/code/index[?member=]` | Start a reindex of one member. Does nothing while one is already running for that member. Loopback only, and refused when the `Origin` is not the server's own. |


## Troubleshooting


| Symptom | Fix |
|---|---|
| Exit 1, `atomic serve: listen 127.0.0.1:4500: listen tcp 127.0.0.1:4500: bind: address already in use` | Pick another port, or use `--port 0`. |
| Realm landing page is not found | The realm has no `index.md`. Run `atomic wiki scan`. |
| Code panels or results say "not indexed" | Run `atomic code index` in that repo, or press Reindex. |
| Graph shows a WebGL2 message | Use a browser with WebGL2 enabled. The page-level mini graph does not need it. |
| The Bus page shows a 403 error | You opened it from another machine. Open it on the machine running serve. |
| A new file does not appear | Wait for the next 10-second check, or reload. Git-ignored files are not listed. |
