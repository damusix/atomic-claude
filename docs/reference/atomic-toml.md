# Project settings (atomic.toml)


`atomic.toml` is one small settings file, committed in the repository at `.atomic/atomic.toml`, that tells Atomic how to treat this project: which folders to leave out of the code graph and the wiki scan, how long a [repl](/reference/repl) session may sit idle, which steering files to write, and so on. Because it is committed, everyone who clones the repository gets the same settings. Every key is optional, and a missing file is fine.

Here is a complete example, annotated, for `shop-api`, the example Python repo of the fictional Acme Coffee shop. `atomic repo init` writes only the first line; you add the rest by hand:

```toml
# What this folder is: a single repository (the other value is "realm")
scope = "repo"

# Keep these out of the code graph, the searchable index of your code's symbols
[code]
ignore = ["data/**", "*.csv"]

# Wiki scan: leave data/ out entirely; keep lockfiles but do not write wiki pages from them
[scan]
ignore = ["data/**"]
generated = ["*.lock"]

# The longest run of full-line comments `atomic code comments` accepts
[comments]
max_lines = 3

# End idle repl sessions after 30 minutes instead of 1 hour
[repl]
idle_timeout = "30m"

# Which steering files Atomic writes for Claude
[steering]
claude = "loader"
```

Run in `shop-api` with `atomic code index`, `atomic code status` and `atomic doctor`, this file's two `[code] ignore` patterns were loaded:

```
$ atomic code status
...
ignore patterns: 2 (/Users/you/acme/shop-api/.atomic/atomic.toml)

$ atomic doctor
[13] PASS  repo-config                .atomic/atomic.toml ok (scope=repo, 2 ignore pattern(s))
```

Check number 13 is the one that reads this file. A typo in a key does not break anything; it is reported and skipped:

```
[13] WARN  repo-config                config: unknown key "repl.idle_timout" (ignored); config: comments.max_lines 0 must be at least 1, using default 2
```

`atomic repo init` creates the file with `scope = "repo"`. `atomic wiki scan` does the same for a [realm](/reference/concepts#realm), a folder that groups several repositories. If a custom [state root](/reference/concepts#state-root) is in use, read it wherever this page says `.atomic`.


## Project file or personal file


| File | Holds | Committed |
|------|-------|-----------|
| `.atomic/atomic.toml` | Facts about the project: ignore lists, realm members, steering shape | Yes |
| `~/.atomic/config.toml` | Your preferences: update behavior, agent models, state directory | No |

Manage the personal file with `atomic config get|set|unset|list|path`. If your repo gitignores `.atomic/` wholesale, keep this file committed:

```gitignore
.atomic/*
!.atomic/atomic.toml
```


## Keys


| Key | Default | What it does |
|-----|---------|--------------|
| `scope` | none | `"repo"` or `"realm"`: says what this directory is |
| `[code] ignore` | `[]` | Globs kept out of the [code graph](/reference/concepts#code-graph) |
| `[scan] ignore` | `[]` | Globs removed from the wiki scan |
| `[scan] generated` | `[]` | Globs kept in the scan but skipped for wiki content |
| `[comments] max_lines` | `2` | Longest comment `atomic code comments` accepts |
| `[repl] idle_timeout` | `1h` | How long an idle `atomic repl` session lives |
| `[steering] claude` | `loader` | Which steering files Atomic writes for Claude |
| `[realm] repos` | whole realm | Where a realm looks for member repos |
| `[serve] schema` | auto-detect | Force the Schema view in `atomic serve` on or off |


## scope


`scope = "repo"` or `"realm"` states what the directory is, so Atomic does not have to guess. `atomic repo init` and `atomic wiki scan` write it. `atomic where` shows what Atomic resolved, and `atomic doctor` warns when `scope = "repo"` contradicts a realm registered at the same path.


## [code] ignore


Keeps vendored trees, generated output, and build artifacts out of the code graph.

```toml
[code]
ignore = ["data/**", "*.csv"]
```

| Pattern | Matches |
|---------|---------|
| `data/**` | A pattern with a slash matches the full repo-relative path |
| `*.csv` | A pattern without a slash matches the file name at any depth |
| `data/` | Nothing. Write `data/**` |

These are not gitignore rules: there is no negation, and an invalid pattern is dropped with a warning. Newly ignored files leave the graph on the next `atomic code index` or `atomic code sync`.


## [scan] ignore and [scan] generated


These control what the [repo wiki](/reference/concepts#repo-wiki) scan sees. Anything already gitignored is excluded before they run, so use them for committed paths.

| Key | Effect | Use for |
|-----|--------|---------|
| `ignore` | The path never appears in the scan | Vendored code, fixtures, large data files such as `data/stock.csv` |
| `generated` | The path stays, marked, and is skipped for wiki content | Protobuf output, lockfiles, build output |

```toml
[scan]
ignore = ["data/stock.csv"]
generated = ["*.lock"]
```

Patterns match the same way as `[code] ignore`. These keys replace the old repo-root `.signalsignore` file: `atomic update` converts it and deletes it, and `atomic migrate --repo <path>` does the same on demand.


## [comments] max_lines


The longest run of full-line comments `atomic code comments` accepts before flagging it. A value under `1` warns and uses `2`. See [code intelligence](/reference/code-intel).

```toml
[comments]
max_lines = 3
```


## [repl] idle_timeout


How long `atomic repl` keeps an idle session alive. It takes a duration such as `90s`, `30m`, or `2h`. The repo value wins over `~/.atomic/config.toml`, which wins over the `1h` default.

```toml
[repl]
idle_timeout = "30m"
```


## [steering] claude


Picks the steering files Claude reads in this repository or realm.

| Value | Writes | Notes |
|-------|--------|-------|
| `loader` (default) | `AGENTS.md` with the guidance, plus a thin `CLAUDE.md` containing `@AGENTS.md` | Works on every Claude version |
| `agents-md` | `AGENTS.md` only | Needs Claude Code 2.1.277 or newer, and no `CLAUDE.md`, `.claude/CLAUDE.md`, or `CLAUDE.local.md` beside it |
| `claude-md` | `CLAUDE.md` only, with the guidance inline | OMP and Codex then read no guidance |

```toml
[steering]
claude = "agents-md"
```

This repo's value wins over `[steering] claude` in `~/.atomic/config.toml` (set it with `atomic config set steering.claude <mode>`), which wins over `loader`. An unknown value is an error.

After changing it, run `atomic repo init` or `atomic update` in the repository or realm. Your own text in either file is kept. A file holding your text stays in `loader` shape under `claude-md`, and `atomic doctor` warns about it. Doctor also warns when `agents-md` meets a sibling `CLAUDE.md`, an older Claude Code, or `claude-md` while OMP or Codex is [enrolled](/reference/concepts#enroll).


## [realm] repos


By default a [realm](/reference/concepts#realm) scan walks the whole realm root and treats every git repo it finds as a member. Set `[realm] repos` in the realm root's `.atomic/atomic.toml` to name the folders that hold your repos. In the Acme Coffee example, the realm is `~/acme` and its members are `shop-api` and `shop-web`. Say Sam moves both under `~/acme/repos/`, so the realm root keeps only notes folders next to it:

```
acme/
├── .atomic/atomic.toml
├── repos/
│   ├── shop-api/
│   └── shop-web/
├── facts/
├── research/
└── tickets/
```

Then the realm's `.atomic/atomic.toml` names that folder:

```toml
scope = "realm"

[realm]
repos = ["repos"]
```

`atomic wiki scan` then finds both members under `repos/`:

```
$ atomic wiki scan
2 repos · 1 indexed · 1 pending

indexed repos/shop-api → /Users/you/acme/repos/shop-api/docs/wiki/index.md
pending repos/shop-web

NEXT STEPS
  Optional: run /refresh-wiki from inside the member repo repos/shop-web
```

Each entry is a path relative to the realm root, and it accepts globs.

| Entry | Matches |
|-------|---------|
| `repos` | The `repos` folder |
| `repos/{shop-api,shop-web}` | Both folders |
| `repos/*/` | Each directory directly under `repos` |
| `repos/shop-*` | Each folder under `repos` whose name starts with `shop-` |

Avoid `**`: it reads every folder under its fixed prefix on each scan. A fixed-depth `*` is cheaper.

Only the matched folders are walked, and a repo outside them is not a member. An entry of `.` walks the whole realm root. An empty list also walks the whole realm root, with a warning. A bad entry (it matches nothing, is a file, is absolute or leaves the realm root, or goes through a symbolic link) never stops the scan. `atomic wiki scan` and `atomic wiki stale` print a warning on stderr that names the entry and the file to fix, then continue with the rest. With `repos = ["repos", "missing"]`:

```
atomic wiki scan: warning: [realm] repos entry "missing" matches nothing (realm root /Users/you/acme); fix or remove it in /Users/you/acme/.atomic/atomic.toml
```

Narrowing `repos` drops members on the next scan; see [membership drift](/reference/realm-wiki#membership-drift).


## [serve] schema


`atomic serve` shows a Schema view only when the code index holds SQL objects. Set `schema` to force it on or off; leave it unset to auto-detect.

```toml
[serve]
schema = false
```


## Agent overrides


Per-agent model and effort are personal, so they live in `~/.atomic/config.toml`, never in this file. Write them with `atomic config agents --harness <claude|omp|codex>`:

```toml
[claude.agents.atomic-implementer]
model = "claude-opus-4-8"
effort = "high"
```

The [agents reference](/reference/agents#model-and-effort) lists the model and effort values each harness accepts.


## Where the file lives


The [state root](/reference/concepts#state-root) decides the file's location; this file cannot change it. `atomic where --json` prints the resolved `state_root`. See [where Atomic keeps things](/reference/conventions) for the full layout.


## When the file has a mistake


A config problem never blocks your work. An unknown key warns and the rest of the file loads. An invalid glob is dropped with a warning. Malformed TOML is reported and Atomic carries on without the file. `atomic doctor` checks the file (category 13) and only ever warns.
