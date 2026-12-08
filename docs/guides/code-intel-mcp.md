# Code MCP


`atomic code mcp` is an MCP server that exposes your [code graph](/reference/concepts#code-graph), a local index of your functions and which one calls which, so your agent can look up "what calls this function?" itself instead of grepping. It is opt-in: Atomic never registers the server for you, and Atomic's own subagents do not need it because they run `atomic code … --json` directly.


## What your agent gets


Register the server in `.mcp.json` at your project root. Here the project is `shop-api`, the example repo of the fictional Acme Coffee shop, at `/Users/you/acme/shop-api`:

```json
{
  "mcpServers": {
    "atomic-code-shop-api": {
      "command": "atomic",
      "args": ["--repo", "/Users/you/acme/shop-api", "code", "mcp"],
      "type": "stdio"
    }
  }
}
```

The key (`atomic-code-shop-api`) is a name you choose; the server itself reports its name as `atomic-code`.

After a restart, your agent can call the server's tools. `shop-api` has 14 indexed files, so it gets the reduced tool set described below. This is the exchange behind the question "what calls `charge_card`?", captured over stdio:

```json
{"jsonrpc": "2.0", "id": 3, "method": "tools/call",
 "params": {"name": "atomic_code_node", "arguments": {"symbol": "charge_card"}}}
```

The tool answers with text the agent reads:

````
#### function `charge_card`

- **id:** `function:92a29b96d57d42a41ce0df1de480b201`
- **file:** `shop/payments.py`
- **lines:** 8–17
- **language:** python
- **exported:** true

```python
   8  def charge_card(card_token, amount_cents):
   9      """Charge the card. A negative amount credits it back (a refund)."""
  10      if amount_cents == 0:
  11          raise ValueError("amount must not be zero")
  12      if not card_token.startswith("tok_"):
  13          raise PaymentDeclined("not a card token")
  14      if card_token == "tok_declined":
  15          raise PaymentDeclined("card declined")
  16      kind = "ch" if amount_cents > 0 else "re"
  17      return {"ref": f"{kind}_{card_token[4:]}_{abs(amount_cents)}", "amount_cents": amount_cents}
```

**Callers:**

- `place_order` (`function:5fd3446c4b2c2ed55d8731f23e2e28b6`)
- `charge_card` (`function:92a29b96d57d42a41ce0df1de480b201`)
- `PlaceOrderTest::test_charge_card_declines_a_declined_token` (`function:ba67d2a8c5047ddb4bebd6cfb20a94bc`)
- `refund_order` (`function:d1af5c0b31d0c5cfda16f8e835d3a9e4`)

**Callees:**

- `charge_card` (`function:92a29b96d57d42a41ce0df1de480b201`)
````

The same answer is available without MCP as `atomic code callers charge_card`; see [Code intel](/reference/code-intel). MCP is for your own interactive session, where the agent decides when to ask.


## Set it up


Build the index from your project root:

```bash
atomic code index
```

Keep it fresh with `atomic code sync`. The MCP server also re-syncs every 10 seconds on its own; pass `--no-watch` to turn that off or `--watch-interval 30s` to change it. The index location and state-root rules are in [where the index lives](/reference/code-intel#where-the-index-lives).

`--repo` in the config makes the server independent of the directory your agent starts in, so use an absolute path. To serve several repositories (a [realm](/reference/concepts#realm), a folder that holds your repositories), add one entry per repository, such as `atomic-code-shop-api` and `atomic-code-shop-web`, each with its own `--repo` path. Servers for different repositories never collide, and a realm member's index is read from the realm without writing into the member.

Restart your agent after saving. Each server starts when the agent first calls one of its tools.

The `.mcp.json` file is the Claude Code format. For other [harnesses](/reference/concepts#harness), register the same command (`atomic --repo <path> code mcp`, stdio) through that harness's own MCP configuration.


## Verify it works


1. Run `atomic code status` and confirm the index reports files.
2. In your agent, list its MCP servers or tools (in Claude Code, `/mcp`). `atomic-code-shop-api` should show as connected.
3. Ask: "Use atomic_code_search to find `charge_card`." You should get a definition with file and line. The server returned this:

```
2 result(s)

- **`charge_card`** (function) — `shop/payments.py` line 8  `function:92a29b96d57d42a41ce0df1de480b201`
- **`PlaceOrderTest::test_charge_card_declines_a_declined_token`** (function) — `tests/test_orders.py` line 25  `function:ba67d2a8c5047ddb4bebd6cfb20a94bc`
```

If the agent answers without calling a tool, name the tool explicitly.


## Available tools


| Tool | What it answers | Inputs |
|------|-----------------|--------|
| `atomic_code_explore` | Context for a natural-language question | `query`, `maxFiles` |
| `atomic_code_search` | Symbols by name, kind, or language | `query`, `kind`, `limit` (default 20) |
| `atomic_code_node` | Details for one symbol, with its callers and callees | `symbol`, `includeCode`, `file`, `line` |
| `atomic_code_callers` | What calls a symbol | `symbol`, `limit` (default 20) |
| `atomic_code_callees` | What a symbol calls | `symbol`, `limit` (default 20) |
| `atomic_code_impact` | Blast radius of changing a symbol | `symbol`, `depth` (default 3) |
| `atomic_code_files` | Indexed files | `path`, `pattern`, `format` (`list` or `json`) |
| `atomic_code_status` | Index health and statistics | none |

How many tools the server offers depends on how many files are indexed when it starts:

| Indexed files | Tools offered |
|---------------|---------------|
| Fewer than 500 | `atomic_code_explore`, `atomic_code_search`, `atomic_code_node` |
| 500 or more | All eight |

The rest add little when the graph is small enough to grep. `shop-api` has 14 indexed files, so listing its tools returns exactly the first three:

```
atomic_code_explore  ["query", "maxFiles"]
atomic_code_node     ["symbol", "includeCode", "file", "line"]
atomic_code_search   ["query", "kind", "limit"]
```

Asking `shop-api` for a tool outside that set is an error:

```json
{"jsonrpc": "2.0", "id": 4, "method": "tools/call",
 "params": {"name": "atomic_code_callers", "arguments": {"symbol": "charge_card"}}}
```

```json
{"code": -32602, "message": "unknown tool \"atomic_code_callers\""}
```

For a question in words, `atomic_code_explore` returns the matching symbols and the call paths. For "what calls charge_card":

```
## Call paths

- main → place_order → charge_card
- test_charge_card_declines_a_declined_token → charge_card
- refund_order → charge_card
```

The full answer starts with a `# Context: what calls charge_card` header and lists the matching symbols by file before the call paths, then the relationships.


## Troubleshooting


| Symptom | Fix |
|---------|-----|
| Tools return nothing | The index is empty. Run `atomic code index`, then ask again. The server starts on an empty index rather than failing. |
| Server not listed | Check that the `--repo` path is absolute and that `atomic` is on your `PATH`; restart the agent. |
| Results are out of date | Run `atomic code sync`, or check that the server was not started with `--no-watch`. |
| Not sure the index is healthy | Run `atomic doctor`. Check 11 reports a stale index as a warning; a missing index is informational. |
| `callers`, `callees`, `impact`, `files`, or `status` is missing from the tool list | The repository had fewer than 500 indexed files when the server started, so only `explore`, `search`, and `node` are offered. Use `atomic_code_node`, which lists callers and callees, or run `atomic code callers` in a shell. |
