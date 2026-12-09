# Contributing


## Setup


After cloning, install the git hooks:

```bash
make hooks
```

To run your changes, install the binary and its artifacts the way any user does:

```bash
make -C atomic build     # builds bin/atomic from your working tree
bin/atomic claude install
```

That writes the artifacts into `~/.claude/`, so a Claude Code session picks them up wherever you are. Rerun it after editing anything under `context/`.


## Day-to-day workflow


Everything that installs lives under `context/`, and it lives there exactly once:

```
context/
  AGENTS.md        agents/     commands/
  skills/          rules/      output-styles/
  _partials/       ← composed into commands, agents, and the global contract; never installs
```

1. Edit the artifact in `context/`. There is no separate template to keep in sync.
2. Run `make -C atomic build && bin/atomic claude install` to pick the change up.
3. Restart Claude Code.

A command, agent, or the global steering source may pull in a shared block with `{{ template "<name>" . }}`, which resolves against `context/_partials/`. Expansion happens on the way into the embedded bundle, so the file you edit is the source and the only copy. `_partials/` is never itself a bundle target: artifact enumeration (`artifacts.Load` in `atomic/internal/artifacts/catalog.go`) never walks it as an artifact source, which is why it never ships.

To let agents answer structural questions about this codebase from the real symbol graph while you work, run `atomic code index` once from the repo root. After that, `atomic code explore "<question>"` returns a digest of the relevant symbols and call edges, which is a fast way to find where a command, agent, or CLI verb is wired. Run `atomic code sync` after significant changes to keep the index current.


## Git hooks


The pre-commit hook has one stage: when a follow-up entry is staged, it regenerates the follow-ups `INDEX.md`. It warns and skips if `atomic` is not on your `PATH`.

There is no render, bundle, or frontend stage. Artifacts are committed in source form and expanded at build time, and the frontend `dist/` is gitignored, so nothing generated needs staging.

Install or uninstall the hook manually:

```bash
make hooks           # install
make hooks-uninstall # remove
```

::: tip This is a git hook, not a Claude Code hook
`atomic hooks install` is a separate thing — it registers a Claude Code session-start handler that injects orientation and workflow preferences. The git pre-commit hook is build automation. They share the word "hook" and nothing else.
:::

## Prereleases from `next`


Release Please opens a version PR for eligible changes on `next`. The CI workflow squash-merges the generated PR after the Go and frontend jobs pass for its current merge result. It uses the repository owner's existing `RELEASE_PLEASE_TOKEN` so the merge triggers tagging. The release workflow uploads the binaries; `atomic update --pre` can install the new version once they are available.

If the PR revision or `next` moves during CI, the merge job leaves the PR untouched. Check that CI passed for the current merge result before merging manually. Release PRs targeting `main` still require a manual merge.



## The embedded bundle


The `atomic` binary embeds `context/` at build time via `go:embed`. The embed directive cannot reach a parent directory and will not follow a symlink, so `context/` is mirrored into `atomic/internal/embedded/bundle/` before it can be embedded.

That mirror, and the `manifest.go` beside it, are build artifacts — gitignored, never committed. Partial expansion happens in the same pass, so this is the only generation step in the repo:

```
context/**  →  make bundle  →  atomic/internal/embedded/{bundle/**, manifest.go}  →  go:embed
   ↑ committed source              ↑ gitignored, expanded
```

`build`, `test`, and `vet` all depend on the `bundle` target, so `make` regenerates it for you. CI and goreleaser run `go generate ./...` for the same reason. A bare `go build` on a fresh clone that skips generation fails to compile with `pattern bundle: no matching files found` — run `make -C atomic bundle` and it clears.


## The serve frontend


`atomic serve`'s browser UI is a React + TypeScript SPA in a Bun workspace at `atomic/internal/serve/frontend/`. Bun is the package manager, bundler, and test runner — no npm, Vite, or Jest. Conventions (LogosDX data layer, Ark UI primitives, component layout) live in `frontend/CLAUDE.md`.

The built `dist/` is gitignored and embedded into the binary via `go:embed`, the same arrangement as the artifact bundle. `make build`, `make test`, and `make vet` run `make frontend` first, so building the binary needs Bun on the machine. The pipeline:

```
frontend/src/**  →  make frontend  →  frontend/dist/**  (gitignored)  →  go:embed
```

Run `bun test` from `frontend/` for the component suite. Nothing rebuilds `dist/` at commit time and nothing checks it in CI beyond `bun run build.ts` succeeding — there is no committed copy to drift from.


## Shared partials


A command, agent, or the global steering source can pull in a block that recurs across files, rather than repeating it:

```
context/commands/<verb>.md   ─┐
                              ├─  {{ template "<name>" . }}  →  context/_partials/<name>.md
context/agents/<name>.md     ─┤
context/AGENTS.md            ─┘
```

Command and agent templates share one pool of partials. Agent partials use the `agent-` prefix. `/autopilot` refers to the plan and implementation commands rather than expanding their prompts.

Expansion happens once, in `make bundle`, on the way into the embedded bundle. Nothing writes a rendered copy back into `context/`, so an artifact exists in exactly one place and a partial edit reaches every consumer on the next build.

Two things to know:

- **Commands, agents, and `context/AGENTS.md` expand.** Skills, rules, and output styles are copied through byte-for-byte, so a literal `{{` in their prose is safe.
- **An undefined partial fails the build.** A directive naming a partial that does not exist stops `make bundle` rather than shipping an artifact with a hole in it.

Adding a command or agent means adding one file under `context/commands/` or `context/agents/`. Removing one means deleting that file.


## Examples in the docs


Every example in the public docs uses one fictional project, Acme Coffee: a Python backend (`shop-api`), a TypeScript storefront (`shop-web`), and a realm folder of business notes around them. No example uses Atomic's own source, so a reader can always tell the example from the tool.

The project exists as real files in `examples/acme/`, with a script that builds it under a throwaway home directory:

```bash
T=$(cd "$(mktemp -d)" && pwd -P) && mkdir -p "$T/Users/you"
HOME="$T/Users/you" ATOMIC="$PWD/bin/atomic" examples/acme/build.sh "$T/Users/you"
```

When you add or change an example:

1. Build the project and run the real command there. Paste the output, with the temp prefix removed so paths read `/Users/you/acme/...`. `pwd -P` above resolves the macOS `/var` symlink, so the prefix you strip is the one the output prints.
2. Use the names the project already has. `examples/acme/README.md` lists the repos, people, tickets and buckets.
3. If the example needs a file the project lacks, add it to `examples/acme/` in the same change. A file that would change output other pages quote goes in `examples/acme/extras/`, which the build does not copy. A file the page has the reader or the agent create stays on the page.
