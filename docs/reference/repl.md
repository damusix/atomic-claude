# REPL


`atomic repl` runs a named Python or Node interpreter that stays alive between the agent's shell commands. Normally every shell command the agent runs starts from zero, so a variable, an open database connection, or a loaded dataset from one command is gone by the next. With a repl session, the agent loads the data once and keeps working on it, instead of re-running every earlier step each time.

Here is a session in `shop-api`, the example repo of the fictional Acme Coffee shop, on its `data/stock.csv` file: one row per product, with the columns `sku`, `name`, and `qty`.

```
sku,name,qty
ETH-250,Ethiopia Guji 250g,48
COL-250,Colombia Huila 250g,62
SUM-1K,Sumatra Mandheling 1kg,15
GRIND-HAND,Hand grinder,9
V60-02,Ceramic V60 dripper size 02,21
FILTERS-100,Paper filters (100),140
```

Call 1 sets variables. Call 2 is a separate command that reads them:

```
$ atomic repl start --name analysis --lang py
started: analysis (pid 57162)

$ atomic repl eval --name analysis 'import csv; rows = list(csv.DictReader(open("data/stock.csv"))); total = sum(int(r["qty"]) for r in rows)'

$ atomic repl eval --name analysis 'print(len(rows), "rows"); total'
6 rows
295

$ atomic repl stop --name analysis
stopped: analysis
```

The first `eval` prints nothing: it ended on a statement, not an expression. The second `eval` is a new process, yet it still sees `rows` and `total`, because the interpreter never restarted. Printed text (`6 rows`) comes first, then the value of the last expression (`295`).

Sessions work on macOS and Linux, on localhost only. The agent drives them through the CLI over Bash; there is no MCP server.


## How it works


The `atomic` command you run exits after each call. The interpreter is a separate background process that keeps running and holds your variables.

```mermaid
flowchart TD
    A["atomic repl eval<br/>runs, prints, exits"] -->|"code over a local socket"| B["Python or Node process<br/>keeps running"]
    B --> C["Your variables<br/>stay for the next eval"]
```

A session ends in one of four ways:

```mermaid
stateDiagram-v2
    [*] --> Running: start
    Running --> Running: eval, reset
    Running --> [*]: stop
    Running --> [*]: idle for one hour
    Running --> [*]: eval passes its timeout
```

After any of these, `eval` exits 2 with "session not found", and `atomic repl start` brings a fresh one back.


## Commands


Every command takes `--json`.

| Command | Does |
|---|---|
| `start --name <s> --lang py\|js [--env <file>] [--bin <path>]` | Start a session, or report that one with that name is already running. |
| `eval --name <s> [--timeout <duration>] [--] [<code>]` | Run code in the session. |
| `list [--all]` | List sessions: name, origin root, language, pid, whether alive. |
| `status --name <s> [--all]` | Report one session's liveness, pid, and origin root. |
| `reset --name <s>` | Clear the session's variables; the session keeps running. |
| `stop --name <s>` | End the session. |

| Flag | Effect |
|---|---|
| `--lang` | `py` or `js`. `python`, `node`, and `javascript` are accepted too. |
| `--bin <path>` | Use a specific interpreter instead of the one on `PATH`. |
| `--env <file>` | Load a `KEY=VALUE` file into the session's environment. Its values never appear in `list` or `status`. |

A session name becomes a file name. A name that starts with `-`, contains a path separator, or makes the socket path longer than 103 bytes is rejected with exit 1. Pick a short name.

Real output of `list`, run from `shop-api` while `analysis` was running, with the interpreter path shortened to `/usr/bin/python3`:

```
$ atomic repl list
analysis	/Users/you/acme/shop-api	py	57162	alive

$ atomic repl list --json
[{"name":"analysis","root":"/Users/you/acme/shop-api","lang":"py","bin":"/usr/bin/python3","pid":57162,"started_at":"2026-12-08T03:49:55.134396-05:00","alive":true}]
```


## Evaluate code


`eval` takes the code as an argument or, if there is no argument, from piped stdin. Multi-line code runs as one unit.

```bash
atomic repl eval --name analysis 'rows[0]'
echo 'const x = 1 + 1; x' | atomic repl eval --name scratch --json
atomic repl eval --name s -- '-1 + 2'    # -- lets code start with a dash
```

The result has three fields: `stdout`, `stderr`, and `value`, the result of the final expression (empty after a plain statement). Each output stream is cut at 64 KiB and marked `[truncated]` (`truncated: true` in `--json`).

With `--json` the result of `print("hi"); total * 2` is:

```json
{"v":1,"ok":true,"stdout":"hi\n","stderr":"","value":"590","error":"","truncated":false}
```

If the code raises, `error` holds the full traceback, any output produced before the failure is still returned, and the command exits 3:

```
$ atomic repl eval --name analysis '1/0'
Traceback (most recent call last):
  File "<repl>", line 1, in <module>
    1/0
     ~^~
ZeroDivisionError: division by zero
$ echo $?
3
```

`reset` clears the variables but leaves the interpreter running:

```
$ atomic repl reset --name analysis
reset: analysis
$ atomic repl eval --name analysis 'total'
Traceback (most recent call last):
  File "<repl>", line 1, in <module>
    total
NameError: name 'total' is not defined
```

`--timeout` (default `30s`) limits the wait. When it passes, the session is interrupted, killed if it does not respond, and removed. Run `start` again to get it back.


## Exit codes


| Code | Meaning | Fix |
|---|---|---|
| 0 | Success | None |
| 1 | Usage error, such as no code to evaluate | Fix the command. |
| 2 | No session by that name, including one that timed out or never existed | `atomic repl start` |
| 3 | The evaluated code raised an error | Fix the code. |
| 4 | Eval timed out; the session was ended | `start` again, or raise `--timeout`. |
| 5 | Session crashed; its socket is unreachable | `atomic repl start` |
| 6 | The interpreter is not on `PATH`, or `--bin` does not resolve | Install it or fix `--bin`. |
| 7 | A running session speaks an older protocol than this `atomic` | `atomic repl stop`, then `start`. |

`list` always exits 0 and reports a dead session inline. `status` exits 2 or 5 when its session cannot be reached.


## Which sessions you can see


A session belongs to the repo where you ran `start`. Code in it runs with the repo root as its working directory. Commands find sessions from the current repo and from its enclosing [realm](/reference/concepts#realm), the folder that groups several repos.

| Started in | Visible from |
|---|---|
| The realm root | Every member repo and the realm root |
| A member repo | That repo only, not a sibling repo |

`list --all` and `status --all` show every session on the machine, with each origin root, so you can find a session started elsewhere.

Session sockets live under `~/.atomic/repl/` and only your user can read them. A socket runs code in a process that may hold your `--env` secrets, so treat it like a shell.


## Idle timeout


A session with no `eval` for an hour ends itself. Change the window in `.atomic/atomic.toml` (this repo) or `~/.atomic/config.toml` (all repos); the repo value wins.

```toml
[repl]
idle_timeout = "2h"
```

A value that is not a valid duration is skipped in favor of the next setting, and `start` prints a warning naming the file. `atomic doctor` reports it too. If you use a [custom state root](/reference/concepts#state-root-resolution-order), the repo setting lives in `atomic.toml` there.
