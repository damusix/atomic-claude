# Install Atomic


Atomic is an add-on for AI coding tools such as Claude Code, Oh My Pi (OMP), and Codex. Installing it puts one program, `atomic`, on your machine, then copies Atomic's slash commands (like `/atomic-plan`), skills (habits the tool loads when your request matches), and agents (helper workers) into your coding tool. It takes two commands, and you can paste them as one block.

Install Claude Code, OMP, or Codex first, then run:

```bash
curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh | bash
atomic install
```

If your shell says `atomic: command not found`, add `~/.local/bin` to your `PATH`. Already have Atomic? [Choose an upgrade guide](./upgrades/index.md).


## What you see


The first command downloads `atomic`, checks its SHA-256 against the release's `checksums.txt`, and puts it in `~/.local/bin`. This is real output from a clean machine:

```text
Downloading atomic_8.0.1_darwin_arm64.tar.gz ...
Verifying checksum ...

atomic v8.0.1 installed at /Users/you/.local/bin/atomic.

To install the artifact bundle into every coding harness you have, run:

    atomic install
…
```

The second command finds your coding tools and installs into each. The word *harness* means the coding tool Atomic adds to; Atomic enrolls it, which means it records every file it writes there so updates and removal touch only those files. Output for a machine with Claude Code:

```text
$ atomic install --yes
detected: claude (/Users/you/.claude)
Profile created at ~/.atomic/profile.md. Mention your role, projects, and preferences in conversation and Claude will record them. Run /retro to review the session.
claude:/Users/you/.claude	converged	applied
```

Plain `atomic install` asks for your approval before it writes. In a script, where it cannot ask, add `--yes` to approve the plan up front.

```mermaid
flowchart TD
    A["install.sh"] --> B["atomic in ~/.local/bin"]
    B --> C["atomic install"]
    C --> D(["Looks for each tool's folder"])
    D --> E["~/.claude found:<br/>Claude Code files"]
    D --> F["~/.omp/agent found:<br/>OMP files"]
    D --> G["~/.codex found:<br/>Codex files"]
```


## What it writes


For Claude Code, `atomic install` leaves this on disk (counts are for 8.0.1):

```text
~/.claude/
├── commands/        18 slash commands: atomic-plan.md, implement.md, setup-wiki.md, …
├── skills/          11 skills: atomic-debug/, atomic-tdd/, atomic-review/, …
├── agents/          8 helper agents: atomic-reviewer.md, atomic-implementer.md, …
├── rules/           rules that load when you touch matching files (python, typescript, …)
├── output-styles/   atomic.md, the short-reply style
├── CLAUDE.md        a marked <atomic> block of instructions; your own text is left alone
└── settings.json    a session-start hook, and the output style turned on

~/.atomic/
├── profile.md       facts about you that stay true across repos, filled in over time
├── config.toml      Atomic's settings
└── install/         the record of every file Atomic wrote
```

See [Harness lifecycle](../reference/harness-lifecycle.md) for how OMP and Codex are laid out.


## Check that it worked


```bash
atomic --version
atomic harness list
atomic doctor
```

```text
$ atomic --version
atomic 8.0.1 (3c8e469c)

$ atomic harness list
claude	/Users/you/.claude	enrolled
codex	/Users/you/.codex	discovered
omp	/Users/you/.omp/agent	discovered
```

| State | Meaning |
|---|---|
| `enrolled` | Atomic installed into it and manages it. |
| `discovered` | Atomic knows where that tool keeps its files but has not touched it. |

`atomic doctor` runs an integrity check. Trimmed output, run inside `shop-api`, the example repo of the fictional Acme Coffee shop, before its wiki exists:

```text
$ atomic doctor
atomic doctor — integrity check  (project: shop-api)

[1] PASS  install                    77/77 files match bundle
[2] PASS  hooks                      session-start hook installed
[3] WARN  signals                    signals not generated; run 'atomic signals scan'
…
[14] PASS  output-style               output style set to "Atomic"
[15] PASS  targets                    1 enrolled target(s), 3 discovered instance(s)
…

21 PASS, 2 WARN, 0 FAIL, 2 SKIP. exit 0.
```

| Result | What to do |
|---|---|
| `PASS` | Nothing. |
| `WARN` | Usually safe to ignore on a new repo. The `signals` warning goes away after [`/refresh-wiki`](./getting-started.md#step-1-set-up-the-repo). |
| `FAIL` | Run `atomic doctor --fix`; it asks before each repair. The exit code is 1. |

Then open a fresh session and follow [Run your first task](./getting-started.md). In Codex, open `/hooks` and trust the Atomic hooks first.


## Harnesses and targets


To install into one harness, add `--harness`:

```bash
atomic install --harness codex   # or claude, omp
atomic install --dry-run         # preview without writing
```

If no harness is detected, a bare install targets Claude. For custom roots, a project-only Claude install, or an existing `CLAUDE.md`, see [Harness lifecycle](../reference/harness-lifecycle.md).


## Other installation methods


| Method | How |
|---|---|
| Windows | Use the Linux steps inside WSL2. |
| Custom directory or version | Set `ATOMIC_INSTALL_DIR` or `ATOMIC_VERSION` on the `bash` side: `curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh \| ATOMIC_VERSION=v8.0.1 bash` |
| Manual | Download the archive for your OS from [GitHub Releases](https://github.com/damusix/atomic-claude/releases), check its SHA-256 against `checksums.txt`, put `atomic` on your `PATH`, and run `atomic install`. |
| From source | Run `make -C atomic build` in a clone, put `bin/atomic` on your `PATH`, and run `atomic install`. |
