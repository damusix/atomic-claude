# Code intel


The code graph is a local index of your source code: every function and class, and which one calls which. `atomic code index` builds it and `atomic code callers <name>` reads it, so "what calls this?" is answered from the index instead of by grepping and guessing. It runs on your machine with no model, no API key, and no network. Atomic's agents read it when it exists and fall back to `grep` when it does not, so it is optional.


## See it work


`shop-api`, the example repo of the fictional Acme Coffee shop, is a small Python backend. `charge_card` in `shop/payments.py` is called from `place_order` and `refund_order`, and `main` reaches it through `place_order`. The index covers its 14 source files:

```
shop-api/
├── db/
│   └── schema.sql
├── shop/
│   ├── __init__.py
│   ├── app.py
│   ├── catalog.py
│   ├── cli.py
│   ├── db.py
│   ├── money.py
│   ├── orders.py
│   ├── payments.py
│   ├── refunds.py
│   └── stock.py
└── tests/
    ├── __init__.py
    ├── test_orders.py
    └── test_refunds.py
```

Build the index once, then ask:

```bash
atomic code index
```

```
indexing /Users/you/acme/shop-api…
indexed: 14 files, 105 nodes, 127 edges
```

A node is a function, class, route, table, column, import, or file. An edge is a link between two of them, such as "calls".

```bash
atomic code search charge_card       # where is it defined?
```

```
function  charge_card  shop/payments.py:8  score=27.358
function  test_charge_card_declines_a_declined_token  tests/test_orders.py:25  score=22.960
```

Search matches names, so the test whose name contains `charge_card` is a hit too.

```bash
atomic code callers charge_card      # what calls it, directly or through other functions?
```

```
function  main  shop/cli.py:9
function  place_order  shop/orders.py:27
function  charge_card  shop/payments.py:8
function  test_charge_card_declines_a_declined_token  tests/test_orders.py:25
function  refund_order  shop/refunds.py:21
```

Each line is the kind, the name, and `file:line`. `main` is listed because it calls `place_order`, which calls `charge_card`. The symbol you asked about is always in its own result. Add `--depth 1` to keep only direct callers: `place_order`, `refund_order`, and the test.

```bash
atomic code explore "charge card"    # a digest for a question in words
```

```
## Call paths

- main → place_order → charge_card
- test_charge_card_declines_a_declined_token → charge_card
- refund_order → charge_card
```

The full `explore` output also lists the matching symbols grouped by file, and the call relationships (`place_order → charge_card (calls)`).

After you add code, refresh the index. This adds `retry_payment` to `shop/cli.py`, a new caller of `charge_card`:

```diff
--- a/shop/cli.py
+++ b/shop/cli.py
@@ -4,6 +4,7 @@ import argparse

 from . import db
 from .orders import add_to_cart, cart_items, cart_total, place_order
+from .payments import charge_card


 def main(argv=None):
@@ -20,3 +21,7 @@ def main(argv=None):
     order_id = place_order(conn, customer_id, items, args.token)
     print(f"order #{order_id} paid: {cart_total(items)} cents")
     return order_id
+
+
+def retry_payment(card_token, amount_cents):
+    return charge_card(card_token, amount_cents)
```

```bash
atomic code status | grep pending    # pending changes: 1
atomic code sync
atomic code callers --depth 1 charge_card
```

```
pending changes: 1
synced: 14 files, 107 nodes, 130 edges
function  retry_payment  shop/cli.py:26
function  place_order  shop/orders.py:27
function  charge_card  shop/payments.py:8
function  test_charge_card_declines_a_declined_token  tests/test_orders.py:25
function  refund_order  shop/refunds.py:21
```


## Which command answers which question


| You want to know | Run | What comes back |
|------------------|-----|-----------------|
| Where is `charge_card` defined? | `atomic code search charge_card` | Kind, name, `file:line` |
| What does one symbol look like? | `atomic code node charge_card` | Its file and line range |
| Who calls it? | `atomic code callers charge_card` | Every caller, up to `--depth` hops away |
| What does it call? | `atomic code callees place_order` | Everything it calls, up to `--depth` hops |
| What could break if I change it? | `atomic code impact charge_card` | Every symbol that reaches it through calls |
| Where do I start on a vague question? | `atomic code explore "how do refunds work"` | Matching symbols and call paths in one markdown digest |
| Which tests could a change affect? | `atomic code affected shop/payments.py` | Test files that depend on the changed files |


## How it works


```mermaid
flowchart TD
    S["Your source files<br/>(tracked and untracked in git)"] --> I["atomic code index / sync"]
    I --> DB[("Index: one SQLite file<br/>.atomic/.atomic-index/atomic.db")]
    DB --> Q["atomic code search, callers, ...<br/>run by you or your agent"]
```

`index` reads every source file once. `sync` re-reads only files that changed and drops deleted ones. Nothing refreshes the index in the background unless an [MCP server](/guides/code-intel-mcp) is running, and that one re-syncs every 10 seconds.


## Query reference


Every query verb accepts `--json`. Flags can go before or after the symbol: `atomic code impact charge_card --depth 2` equals `atomic code impact --depth 2 charge_card`. To pass a word that starts with `-`, put it after `--`.

| Verb | What it does | Notable flags |
|------|--------------|---------------|
| `index` | Build the index for every source file | `--profile` prints per-phase timing |
| `sync` | Re-index changed files, prune deleted ones | |
| `status` | Index health | `--json` |
| `search <query>` | Find symbols by name, kind, or language | `--limit N` (default 20) |
| `callers <symbol>` | What calls the symbol | `--depth N` (default 3) |
| `callees <symbol>` | What the symbol calls | `--depth N` (default 3) |
| `impact <symbol>` | Blast radius of changing the symbol | `--depth N` (default 3) |
| `node <symbol>` | Details for one symbol | `--file`, `--line` (needs `--file`) to pick between same-named symbols |
| `files [pattern]` | List indexed files | |
| `affected [paths…]` | Test files transitively affected by changed files | `--test-glob`, `--stdin`, `--depth N` (default 5) |
| `explore <query>` | Digest for a natural-language question | |
| `comments` | Comments a diff adds | `--diff <range>` (default `HEAD`) |
| `mcp` | MCP server over stdio; see [Code MCP](/guides/code-intel-mcp) | |

`callers`, `callees`, and `impact` follow graph edges, so `grep` has no equivalent. `grep charge_card` also matches comments and strings; `atomic code callers charge_card` returns call sites the indexer resolved.


## Use it in scripts and CI


Fail a build while anything still calls a function you are removing. In `shop-api`, `charge_card` is a stub until the payment provider is chosen, so this check fails while code still calls it:

```bash
test -z "$(atomic code callers --json charge_card | jq '.Edges[]')" \
  || { echo "charge_card still has callers"; exit 1; }
```

```
charge_card still has callers
```

Run only the tests a change can affect:

```bash
atomic code affected --json $(git diff --name-only main...HEAD)
```

`affected` follows imports between files. On `shop-api`, `atomic code affected shop/payments.py` prints `(no affected test files found)`, and `--json` prints `null`.


## Count comments in a diff


`atomic code comments` lists the full-line comments a diff adds. It needs git, not the index. It ignores trailing comments and docstring literals.

```
comments added: 2 (max_lines 2)
shop/payments.py:14   4 lines   Cards that the provider declines are never retried here. The   OVER
shop/payments.py:20   1 line    A negative amount is a refund, so the reference starts with
```

That is the output after adding a four-line comment and a one-line comment to `charge_card` in `shop/payments.py`.

It exits 1 when a comment exceeds `[comments] max_lines`. See [`.atomic/atomic.toml`](/reference/atomic-toml). The implementer, reviewer, and auditor agents run it on their diffs.


## What it indexes


| Layer | Coverage |
|-------|----------|
| Languages | 31, parsed with tree-sitter grammars, standalone extractors (SQL), or file-level indexing (YAML, Twig, properties) |
| Web frameworks | Routes for gin, chi, echo, fiber, gorilla (Go); express, nestjs, koa, hapi, fastify, sails, adonisjs (Node); fastapi, flask, django (Python); laravel, symfony (PHP); rails (Ruby); actix, axum, rocket (Rust); spring (Java); phoenix (Elixir) |
| SQL | Tables, views, columns, procedures, triggers, constraints, foreign keys, and write edges across Postgres, MySQL, SQLite, and T-SQL; also Snowflake and dbt models |
| SQL inside code | Statements in string literals of 20 host languages, such as a Python `db.execute(...)` |

On `shop-api`, the three routes in `shop/app.py` are nodes, and so are the tables in `db/schema.sql`. A table's callers include the file whose SQL strings mention it:

```bash
atomic code search route
atomic code callers refunds
```

```
route  GET /cart  shop/app.py:11  score=13.500
route  POST /checkout  shop/app.py:17  score=13.500
route  POST /refunds  shop/app.py:25  score=13.500

file  shop/db.py  shop/db.py:1
table  refunds  db/schema.sql:34
```

`shop/db.py` is listed because its `INSERT_REFUND` and `SUM_REFUNDS` strings refer to `refunds`.

The indexer reads the files `git ls-files` lists (tracked and untracked, honoring `.gitignore`) and their working-tree content. Outside a git repository it walks the directory and does not read `.gitignore`.

Embedded SQL, SQL lineage, and extractor rules are in the [code-intel wiki page](https://github.com/damusix/atomic-claude/blob/main/docs/wiki/code-intel.md).


## Where the index lives


The index is one SQLite file at `<state-root>/.atomic-index/atomic.db`: `.atomic/.atomic-index/atomic.db` under the default [state root](/reference/concepts#state-root). In `shop-api`:

```
shop-api/
└── .atomic/
    ├── .atomic-index/
    │   └── atomic.db
    └── rules/
        └── wiki/
```

The `rules/` folder is the repo wiki's pointer cards, which are committed. The index next to it is not.

`atomic where --json` prints the resolved `state_root`; the [resolution order](/reference/concepts#state-root-resolution-order) explains how it is chosen. `atomic code index` adds the file to `.gitignore`. It is project-scoped and never committed. Delete it to discard the index.

`atomic state migrate` deletes a legacy `.claude/.atomic-index/` instead of moving it, so run `atomic code index` once after migrating. If an MCP server is still running on the legacy index, the directory is kept and reported.

A `sync` after you add a function makes the graph reflect uncommitted changes, as with `retry_payment` above.

`atomic doctor` check 11 reports whether an existing index is stale. A missing index is informational, never a failure.


## Exclude files


Keep vendored trees, generated output, and build artifacts out of the graph in a committed `.atomic/atomic.toml`:

```toml
[code]
ignore = ["vendor/**", "*.min.js"]
```

A newly ignored file is pruned on the next `index` or `sync`. The patterns are not gitignore rules; see [`.atomic/atomic.toml`](/reference/atomic-toml) for matching rules and the caveat when `.atomic/` is gitignored.


## Realm repositories


A [realm](/reference/concepts#realm) is a folder that holds several repositories. From a realm root, `atomic code` indexes and queries member repositories without writing into them.

| You run it from | It queries |
|-----------------|------------|
| The realm root | Every member repository |
| Inside a member repository | That member only |
| A standalone repository with a local index | That repository, as usual |
| Anywhere else | Fails with "index not initialized" and tells you to run `atomic code index` |

- Member indexes live at `<realm>/.atomic/<key>.db`, configured by `<realm>/.atomic/code.toml`. Atomic creates that file on the first `atomic code index`, and your edits survive later runs.
- Output is grouped under `[<key>]` headers. With `--json` you get `{ "<key>": results }`. A member with no index is skipped with a `[key] not indexed` warning.
- `--only <keys>` and `--exclude <keys>` (comma-separated) choose which members are queried.
- Members are independent: a call from one repository into another stays unresolved. There are no cross-repository edges.
- After `atomic code index`, a `<code-index>` block in the realm's root [steering](/reference/concepts#steering) file (`CLAUDE.md`, or `AGENTS.md` in `agents-md` mode) lists the members, so a session knows which repositories are indexed. Unchanged membership produces no diff.
- `atomic doctor` check 11 summarizes member index health in one line.

In the example realm `~/acme`, which holds `shop-api` and `shop-web`, the first run indexes only `shop-api`:

```bash
cd ~/acme
atomic code index
```

```
[shop-api] indexing /Users/you/acme/shop-api…
[shop-api] indexed: 14 files, 105 nodes, 127 edges
```

`shop-web` has no repo wiki yet, so the realm scan reports it `pending`, and `.atomic/code.toml` marks it `exclude = true`:

```toml
[[member]]
key = 'shop-api'
path = 'shop-api'
exclude = false

[[member]]
key = 'shop-web'
path = 'shop-web'
exclude = true
```

Set `exclude = false` for `shop-web` and index again:

```
[shop-api] indexing /Users/you/acme/shop-api…
[shop-api] indexed: 14 files, 105 nodes, 127 edges
[shop-web] indexing /Users/you/acme/shop-web…
[shop-web] indexed: 4 files, 18 nodes, 25 edges
```

Queries from the realm root now fan out to both members. `charge_card` exists only in `shop-api`, and `shop-web` has its own `checkout`:

```bash
atomic code callers --depth 1 charge_card
atomic code search --only shop-web checkout
```

```
[shop-api]
function  place_order  shop/orders.py:27
function  charge_card  shop/payments.py:8
function  test_charge_card_declines_a_declined_token  tests/test_orders.py:25
function  refund_order  shop/refunds.py:21
[shop-web]
[shop-web] atomic code callers: symbol "charge_card" not found

[shop-web]
function  checkout  src/checkout.ts:3  score=22.563
import  checkout  src/main.ts:2  score=13.683
file  src/checkout.ts  src/checkout.ts:1  score=8.607
```

The `<code-index>` block in `~/acme/CLAUDE.md` lists both members:

```
<code-index>
<member key="shop-api" path="shop-api" />
<member key="shop-web" path="shop-web" />
</code-index>
```

The full contract is in the [code-intel wiki page](https://github.com/damusix/atomic-claude/blob/main/docs/wiki/code-intel.md).


## Use it from your agent


[Code MCP](/guides/code-intel-mcp) registers `atomic code mcp` as an MCP server, so you can ask "what calls this?" in a conversation. Atomic's own subagents do not need it; they run `atomic code … --json` directly.
