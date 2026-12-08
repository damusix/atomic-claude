# Harness lifecycle

Atomic projects its bundled corpus into harness targets. Discovery is read-only; enrollment records ownership and converges a target. For the first install, see the [install guide](/guides/install); for binary updates and migrations, see [upgrades](/guides/upgrades/).

| Command | Purpose |
|---|---|
| `atomic harness list` | List discovered and enrolled instances |
| `atomic harness status [<target-key>]` | Show a target's resources, enrolled consumers, and unenrolled instances that can see them |
| `atomic harness enroll <claude\|omp\|codex>` | Enroll and converge an instance with the same selection flags as `atomic install` |
| `atomic harness adopt [claude]` | Import a verified legacy Claude install into the ledger |
| `atomic harness repair` | Reconverge enrolled targets |
| `atomic harness diff` | Report native differences from the selected generation, without writing |
| `atomic harness recover [--rollback] [--dry-run]` | Reconcile an unresolved journal; roll forward by default or restore verified pre-mutation backups |
| `atomic harness uninstall <target-key>` / `--all` | Remove one or all enrolled targets |
| `atomic harness rules status` / `rules sync` | Report or converge rule tiers, digests, coverage, and conflicts |

## Selection and ownership

A bare `atomic install` selects harnesses whose native roots exist; if none exist, it selects Claude. `--harness` selects one explicitly, `--instance <root>` names a non-default target, and `--all` selects every discovered instance. `--all` cannot be combined with `--harness` or `--instance`. The detection line goes to stderr with `--json`, leaving stdout as one JSON document. `--dry-run` prints a plan without writing; `--yes` approves the printed plan without prompting.

`--replace` and `--leave-unowned` decide how to handle older-version artifacts whose ownership the selected generation cannot prove. A bare install or `--harness claude` selecting a legacy Claude root adopts it with one consent, covered by `--yes`. `--all` does not adopt: it replaces older artifacts with recovery copies under `~/.atomic/backups/<operation>/`, unless `--leave-unowned` keeps them. A blocked adoption stops the install with exit 1 and names the file to resolve. An explicitly kept file remains unowned until `--replace` is used, the file is deleted, or the artifact leaves the corpus.

Mutations take an advisory lifecycle lock and recover unresolved journals oldest-first before planning. Atomic re-observes the target; an undecidable plan reports `blocked` and changes nothing. A dry run takes no lock and reports `blocked_on_recovery` if a journal cannot resolve safely. Ownership is recorded in `~/.atomic/install/ledger.json`; in-flight operations live under `~/.atomic/install/{journals,transactions}/`.

## Claude Code

Claude's root is `CLAUDE_CONFIG_DIR` if set, otherwise `~/.claude`. Export an absolute custom path in the shell running install, doctor, and the session-start hook. Each enrolled root is a separate target. Resources reached at the same physical path by another enrolled target are retained on uninstall.

`atomic claude install` writes the embedded Claude bundle without enrollment when the root is not already enrolled. It seeds the output style and registers the session-start hook; `--no-hooks` skips registration without removing an existing hook. On an enrolled root, `atomic claude install` and `atomic claude update` use the lifecycle lock, journal, and ledger. The project-scoped `--target ./.claude` does not seed a personal output style.

The hook supplies profile and workflow context and restores a missing output style. Enrollment registers it. To remove it where hooks are disabled, run `atomic hooks uninstall`; reinstall with `atomic hooks install` (or `--scope project`). `--no-hooks` applies only to that Claude install invocation; a later update can register the hook again.

### Existing CLAUDE.md

The unenrolled Claude-only bundle writer preserves personal sections and backs up the prior file under `~/.atomic/backups/`. If it contains an `<atomic>` block, the writer updates that block. If it has no block, the writer leaves it intact and writes `~/.atomic/proposed/CLAUDE.md`. Run `atomic prompt claude-merge` in a Claude session to produce `CLAUDE.md.atomic-merged` and apply the suggested merge. Future updates can then update the block.

Generic adoption instead appends a managed block to a file with no Atomic tags, preserving its text. It refuses ambiguous tags and pending merge candidates. Explicit adoption supports `--replace` or `--leave-unowned` for undecidable artifacts and requires `--acknowledge-snapshot` if the historical snapshot is missing or corrupt; automatic adoption accepts that limitation. Use `--dry-run` to inspect the plan.

## Oh My Pi

OMP uses the profile selected by `OMP_PROFILE`, or the default profile. Atomic delivers the profile `AGENTS.md`, commands, skills, agent files, and an `extensions/atomic.ts` module. On `session_start` and `session_switch`, the extension runs `atomic hooks session-start --format text --harness omp --cwd <cwd>` and appends its context at `before_agent_start`. The same run republishes missing or stale repository wiki pointer cards. A missing binary, failed command, or timeout leaves the context empty without preventing the session.

`~/.atomic/packages/omp/atomic` is a corpus store, not an observed OMP discovery surface. Package installation, registration, agent delivery, and output-style selection report `WARN unsupported`. OMP lists agent files with configured model and thinking overrides, but delivery with those overrides has not been proven. A converged target is not necessarily fully delivered.

## Codex

Codex uses `CODEX_HOME` if set, otherwise `~/.codex`; an explicit `--harness codex` can select an absent root. Atomic writes a managed `AGENTS.md` block without touching surrounding personal text, agent files and hook members under the resolved root, and a plugin package under `~/.atomic/packages/codex/atomic`.

| Hook member | Runs | Purpose |
|---|---|---|
| `SessionStart` | Startup and resume | Supply orientation and workflow preferences |
| `PreToolUse` | Before `apply_patch` | Supply matching wiki cards once per card per session |

Codex only runs a hook after you review and trust that member in `/hooks`. Atomic does not grant trust. Doctor reports `trusted`, `modified` (review and trust again), `untrusted` (review and trust), or `unknown` (resolve the absent member, unowned member, or invalid `config.toml`); it also reports disabled hooks.

Install registers the plugin through `codex plugin marketplace add` and `codex plugin add`, which edit `config.toml` and appear in the plan. It requires `codex` on `PATH` or `CODEX_BIN`. If unavailable, other resources are still written and registration reports `WARN unsupported`. An already-current disabled plugin stays disabled; a manually removed plugin stays removed unless `atomic install --harness codex --replace` re-registers it. Codex refuses to repoint a marketplace name from another source; install reports the refusal.

Commands, `@` imports, output-style selection, and automatic path-scoped rule delivery remain unsupported. The [capability matrix](/research/harness-capability-matrix) records observed behavior and remaining limits, including agent delivery and wiki-card delivery outside primary-session `apply_patch` edits.

## Uninstall and recovery

```bash
atomic harness uninstall claude  # one target; use its target key
atomic harness uninstall --all
```

A target uninstall removes unchanged resources it owns. It reports changed resources or read-only settings as `skipped`; resources still needed by another enrolled consumer are retained. `--discard-changed` releases the claim on changed resources after listing and confirming each by name. With `--yes`, any additional resource not in the approved list causes exit 1 without discarding any, including across `--all`. Preview with `--dry-run`. Discarded bytes are backed up under `~/.atomic/backups/discard-<timestamp>/<target>/`.

Full uninstall removes enrolled targets and completed operational and adoption state, but preserves `~/.atomic/config.toml`, `profile.md`, `wikis.md`, and backups. Unresolved journals and the records and backups they reference remain until recovery. `atomic harness recover --dry-run` previews recovery; `--rollback` selects restoration of digest-verified pre-mutation bytes. Unresolved conflicts are reported and cause a non-zero exit.

For Codex, target uninstall also removes the managed block, the package when no other enrolled home uses it, and the registrations Atomic made. If the Codex removal commands cannot run, uninstall completes with a notice and manual commands.

The independent Claude snapshot route is `atomic claude uninstall` inside a Claude Code session. Claude presents a plan and waits for confirmation, merges changes to `settings.json` and `CLAUDE.md`, restores pre-install files, and removes files Atomic introduced. It prints the command to remove the binary rather than removing it. In a plain terminal the command explains how to proceed.
