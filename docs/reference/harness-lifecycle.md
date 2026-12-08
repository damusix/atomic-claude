# Add, repair, or remove a harness


A harness is the AI coding tool Atomic plugs into: Claude Code, Oh My Pi (OMP), or Codex. Enrolling a harness copies Atomic's commands, skills, agents, and steering (the standing instructions the agent reads) into that tool's config folder, so they show up inside it, and records which files Atomic now owns. Those records let Atomic update or remove its files later without touching yours.

This page covers listing harnesses, enrolling one, repairing it, and removing it. First install: [install guide](/guides/install). Updates: [upgrades](/guides/upgrades/).


## What enrolling writes


Add `--dry-run` to `enroll` to see the verdict without writing anything. These outputs are real, from a throwaway home directory with paths shortened:

```
$ atomic harness list
claude	/Users/you/.claude	discovered
codex	/Users/you/.codex	discovered
omp	/Users/you/.omp/agent	discovered

$ atomic harness enroll claude --dry-run
claude:/Users/you/.claude	enrolled
(dry-run — no changes written)

$ atomic harness enroll claude --yes
Profile created at ~/.atomic/profile.md. …
claude:/Users/you/.claude	converged	applied
```

`discovered` means a known harness location that is not enrolled yet; the folder may not exist. `enrolled` means Atomic owns files there. `converged` means those files match what this version of Atomic ships. `atomic harness status` lists every file it wrote. For Claude, that is this tree:

```
~/.claude/
├── CLAUDE.md                  steering: Atomic's block sits between <atomic> tags
├── settings.json              session-start hook and the "Atomic" output style
├── agents/                    8 files   atomic-implementer.md, atomic-reviewer.md, ...
├── commands/                  18 files  atomic-plan.md, implement.md, retro.md, ...
├── output-styles/             1 file    atomic.md
├── rules/                     4 files   python/style.md, typescript/style.md, ...
└── skills/                    45 files in 11 skills
    ├── atomic-debug/SKILL.md
    ├── atomic-git-discipline/SKILL.md
    └── ...

~/.atomic/
├── install/ledger.json        which files Atomic wrote, and the digest of each
└── backups/                   copies kept before Atomic replaces or discards a file
```

The session-start hook in `settings.json` is the part that runs Atomic when a Claude session opens:

```json
{"hooks":{"SessionStart":[{
  "hooks": [
    {
      "command": "atomic hooks session-start --harness claude",
      "type": "command"
    }
  ],
  "matcher": ".*"
}]},"outputStyle":"Atomic"}
```


## The life of an enrolled harness


Atomic compares every file it wrote against the digest it recorded. A file you did not touch is `applied`; a file you edited is `conflict`; a file left over from an older Atomic is `stale`. A harness is only as healthy as its worst file.

```mermaid
stateDiagram-v2
    [*] --> discovered
    discovered --> enrolled: harness enroll
    enrolled --> converged: files written
    converged --> stale: new Atomic version
    converged --> conflicted: you edit a file Atomic owns
    stale --> converged: harness repair
    conflicted --> converged: harness repair
    converged --> discovered: harness uninstall
```

Here is what a hand edit looks like, after appending a line to `commands/retro.md` (output trimmed):

```
$ atomic harness status
claude:/Users/you/.claude	conflicted
  conflict	commands/retro.md

$ atomic harness repair
atomic harness repair: refusing to mutate without explicit consent; re-run with --yes

$ atomic harness repair --yes
claude:/Users/you/.claude	converged	applied
```

Repair put the shipped file back, and the edited copy was kept under `~/.atomic/backups/`. Removal skips a file you changed instead of deleting it:

```
$ atomic harness uninstall "claude:/Users/you/.claude" --yes
removed	CLAUDE.md
removed	agents/atomic-auditor.md
...
skipped	commands/retro.md	/Users/you/.claude/commands/retro.md changed after Atomic wrote it (observed 116645c2..., recorded 1f14a483...); resolve it before uninstalling; re-run with --discard-changed to remove it
pruned	/Users/you/.claude/agents	(emptied directory)
```

| File state | Meaning |
|---|---|
| `applied` | The file is exactly what Atomic wrote. |
| `stale` | The file is Atomic's own older copy; this version ships a newer one. |
| `missing` | A file Atomic owns is gone. |
| `conflict` | The file matches neither Atomic's copy nor the newer one: someone edited it. |
| `unverifiable` | The record has no digest, so Atomic can prove nothing about the file. |


## Commands


Discovery only reads. [Enrolling](/reference/concepts#enroll) records which files Atomic owns and installs them.

| Command | Purpose |
|---|---|
| `atomic harness list` | List discovered and enrolled instances |
| `atomic harness status [<target-key>]` | Show a target's files and which enrolled harnesses use them |
| `atomic harness enroll <claude\|omp\|codex>` | Enroll and converge an instance with the same selection flags as `atomic install` |
| `atomic harness adopt [claude]` | Take over a legacy Claude install |
| `atomic harness repair` | Reconverge enrolled targets |
| `atomic harness diff` | Show how harness files differ from what Atomic ships, without writing |
| `atomic harness recover [--rollback] [--dry-run]` | Finish an interrupted operation, or with `--rollback` restore the pre-operation backups |
| `atomic harness uninstall <target-key>` / `--all` | Remove one or all enrolled targets |
| `atomic harness rules status` / `rules sync` | Report or sync path-scoped rules and their conflicts |

A target key looks like `claude:/Users/you/.claude`; `atomic harness status` prints it.


## Selection and ownership


A bare `atomic install` selects every harness whose root exists, or Claude if none do.

| Flag | Effect |
|---|---|
| `--harness <claude\|omp\|codex>` | Select one harness |
| `--instance <root>` | Select a non-default root |
| `--all` | Select every discovered instance; cannot combine with `--harness` or `--instance` |
| `--dry-run` | Print the plan without writing |
| `--yes` | Approve the printed plan without prompting |
| `--json` | One JSON document on stdout; the detection line goes to stderr |
| `--replace` / `--leave-unowned` | Decide what to do with older-version files Atomic cannot prove it owns |

A bare install or `--harness claude` over a legacy Claude root adopts it after one consent, which `--yes` covers. `--all` does not adopt: it replaces older files, keeping recovery copies under `~/.atomic/backups/<operation>/`, unless `--leave-unowned` keeps them. A blocked adoption stops with exit 1 and names the file to resolve. A kept file stays unowned until you use `--replace`, delete it, or Atomic stops shipping it.

Mutations are locked and recovered first: Atomic finishes any interrupted operation before planning. If it cannot decide a plan, it reports `blocked` and changes nothing. A dry run reports `blocked_on_recovery` when an interrupted operation cannot resolve safely.

## Claude Code


Claude's root is `CLAUDE_CONFIG_DIR` if set, otherwise `~/.claude`. For a custom root, export an absolute path in the shell that runs install, doctor, and the session-start hook. Each enrolled root is a separate target.

`atomic claude install` installs the Claude bundle without enrolling the root. It sets the output style and registers the session-start hook; `--no-hooks` skips registration but leaves an existing hook. `--target ./.claude` installs for one project and does not set a personal output style.

The hook gives the session your profile and workflow context and restores a missing output style. To remove it, run `atomic hooks uninstall`; bring it back with `atomic hooks install` (or `--scope project`). `--no-hooks` affects one install; a later update can register the hook again.

### Existing CLAUDE.md


`atomic claude install` keeps your own sections of `CLAUDE.md` and backs up the old file under `~/.atomic/backups/`.

| Your `CLAUDE.md` has | Result |
|---|---|
| An `<atomic>` block | Atomic updates the block |
| No `<atomic>` block | The file is untouched and `~/.atomic/proposed/CLAUDE.md` is written. Run `atomic prompt claude-merge` in a Claude session to produce `CLAUDE.md.atomic-merged`; later updates then maintain the block. |

`atomic install` (adoption) instead appends a managed block to a file with no Atomic tags and keeps your text. It refuses ambiguous tags and pending merge candidates, and takes `--replace` or `--leave-unowned` for files Atomic cannot prove it owns. If the historical snapshot is missing or corrupt, explicit adoption needs `--acknowledge-snapshot`. Preview with `--dry-run`.

## Oh My Pi


OMP uses the profile named by `OMP_PROFILE`, or the default profile. Atomic installs the profile `AGENTS.md`, commands, skills, agent files, and an extension that adds your repo context at session start and refreshes missing wiki cards. If the `atomic` binary is missing or fails, the session starts without that context.

Package installation, registration, agent delivery, and output-style selection report `WARN unsupported`. Agent files are listed with their model and thinking overrides, but delivery with those overrides is unproven. `converged` means the install finished, not that every feature is delivered.

## Codex


Codex uses `CODEX_HOME` if set, otherwise `~/.codex`; `--harness codex` can select a root that does not exist yet. Atomic writes a managed block in `AGENTS.md` (your surrounding text is untouched), agent files and hooks under that root, and a plugin.

| Hook member | Runs | Purpose |
|---|---|---|
| `SessionStart` | Startup and resume | Supply orientation and workflow preferences |
| `PreToolUse` | Before `apply_patch` | Supply matching wiki cards once per card per session |

Codex runs a hook only after you review and trust it in `/hooks`; Atomic never grants trust. `atomic doctor` reports each hook as:

| State | Action |
|---|---|
| `trusted` | None |
| `untrusted` | Review and trust in `/hooks` |
| `modified` | Review and trust again |
| `unknown` | Fix the missing or unowned hook, or an invalid `config.toml` |

Doctor also reports disabled hooks.

Install registers the plugin with `codex plugin marketplace add` and `codex plugin add`, which edit `config.toml` and appear in the plan. This needs `codex` on `PATH` or `CODEX_BIN`; without it, everything else is still written and registration reports `WARN unsupported`. A disabled plugin stays disabled. A plugin you removed by hand stays removed unless you run `atomic install --harness codex --replace`. Codex refuses to repoint a marketplace name that came from another source, and install reports it.

Commands, `@` imports, output-style selection, and automatic path-scoped rules are unsupported. The [capability matrix](/research/harness-capability-matrix) records observed behavior and remaining limits.

## Uninstall and recovery


```bash
atomic harness uninstall "claude:/Users/you/.claude"  # one target, by its target key
atomic harness uninstall --all
```

Uninstalling a target removes the unchanged files Atomic owns. Files you changed, and read-only settings, are reported as `skipped`. Files another enrolled harness still uses are kept. Preview with `--dry-run`.

| Flag | Effect |
|---|---|
| `--discard-changed` | Stop tracking changed files after listing and confirming each by name. Discarded copies go to `~/.atomic/backups/discard-<timestamp>/<target>/`. |
| `--yes` | Approve the plan. If any file is not in the approved list, exit 1 and discard nothing, including across `--all`. |

`--all` also removes completed install and adoption records, but keeps `~/.atomic/config.toml`, `profile.md`, `wikis.md`, and backups. Records of an interrupted operation stay until you recover it.

To recover, run `atomic harness recover --dry-run` to preview, then `atomic harness recover` to finish the operation, or `--rollback` to restore the backed-up pre-operation files. Unresolved conflicts are reported and exit non-zero.

Codex uninstall also removes the managed `AGENTS.md` block, the plugin when no other Codex home uses it, and the registrations Atomic made. If the Codex removal commands cannot run, uninstall completes and prints the commands to run by hand.

To remove Claude with a guided plan instead, run `atomic claude uninstall` inside a Claude Code session. Claude shows the plan and waits for your confirmation, merges `settings.json` and `CLAUDE.md`, restores your pre-install files, and removes files Atomic added. It prints the command to remove the binary but does not run it. In a plain terminal the command explains how to proceed.
