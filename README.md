<h1 align="center">Atomic</h1>

<p align="center">
 <img src="./assets/atomic-claude.png" alt="Atomic" />
</p>

<p align="center">
 <strong>An add-on for Claude Code, Oh My Pi, and Codex that gives your coding agent a map of your repo and a plan, implement, review, ship workflow.</strong>
</p>

<p align="center">
 <em>Stop re-explaining your repo to your agent every session.</em>
</p>

<p align="center">
 <a href="docs/guides/install.md">Install</a> &bull;
 <a href="docs/guides/upgrades/index.md">Upgrade</a> &bull;
 <a href="docs/guides/getting-started.md">Getting started</a> &bull;
 <a href="docs/reference/concepts.md">Concepts</a> &bull;
 <a href="docs/reference/commands.md">Commands</a> &bull;
 <a href="docs/credits.md">Credits</a>
</p>

<p align="center">
 <img src="https://img.shields.io/badge/status-stable-brightgreen" alt="Status" />
 <a href="https://github.com/damusix/atomic-claude/releases/latest"><img src="https://img.shields.io/github/v/release/damusix/atomic-claude?label=latest" alt="Latest Release" /></a>
 <a href="./LICENSE"><img src="https://img.shields.io/github/license/damusix/atomic-claude" alt="License" /></a>
 <a href="https://deepwiki.com/damusix/atomic-claude"><img src="https://deepwiki.com/badge-maker?url=https://deepwiki.com/damusix/atomic-claude" alt="Ask DeepWiki"></a>
</p>

<p align="center">
 <img src="./assets/atomic-serve.gif" alt="atomic serve tour: wiki docs, search, SQL schema, bus chat between two Claude agents, plans, and the code graph" />
</p>

<p align="center">
 <em><code>atomic serve</code>, the whole tour: wiki docs, search, SQL schema, two agents on the bus, plans, and the code graph.</em>
</p>

## What it does


- **Repo wiki.** One scan writes a short markdown map of your repo (build commands, frameworks, where things live) that the agent reads before your code, so it stops guessing.
- **Code graph.** Finds callers and the blast radius of a change across 31 languages. Reads SQL files too, with no database connection.
- **Workflow commands.** `/atomic-plan`, `/implement`, and `/autopilot` take a task from design to a reviewed pull request, test first.
- **Local tools.** `atomic serve` shows what the agent sees in your browser; `atomic bus` lets agent sessions message each other.

## Install


On macOS or Linux, install Claude Code, Oh My Pi, or Codex first, then run:

```bash
curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh | bash
atomic install
```

`atomic install` finds the [harnesses](docs/reference/concepts.md#harness) on your machine and installs into each. Use `--harness claude`, `omp`, or `codex` to pick one. On Windows, use WSL2. Other methods and upgrades: [install guide](docs/guides/install.md) and [upgrade guide](docs/guides/upgrades/index.md).

## Try it


In a repo, open a fresh agent session and run:

```text
/setup-wiki
/refresh-wiki
/atomic-plan add rate limiting to the login endpoint
```

The first two build the repo wiki. The third plans a change; `/implement` then builds and reviews it. Lost at any point? `/atomic-help` reads your git state and names one next command. The full path is in [Getting started](docs/guides/getting-started.md).

## Learn more


| Want to | Read |
|---|---|
| Install and run a first task | [Getting started](docs/guides/getting-started.md) |
| Understand the terms | [Concepts](docs/reference/concepts.md) |
| See every command, skill, and agent | [Commands](docs/reference/commands.md), [Skills](docs/reference/skills.md), [Agents](docs/reference/agents.md) |
| Follow the plan-to-ship loop | [Workflow](docs/reference/workflow.md) |
| Share a wiki across repos | [Build a knowledgebase](docs/guides/knowledge-base.md), [Share a realm](docs/guides/realm-sharing.md) |
| Add or remove a harness | [Harness lifecycle](docs/reference/harness-lifecycle.md) |
| Contribute | [Contributing](docs/guides/contributing.md) |

Bugs and ideas: [Issues](https://github.com/damusix/atomic-claude/issues). Credits: [docs/credits.md](docs/credits.md).

## License


[MIT](LICENSE)
