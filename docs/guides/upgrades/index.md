# Upgrade Atomic

Check your installed version with `atomic --version`, then choose the path that starts with your version before running an update:

| Installed version | Path |
|---|---|
| 6.10 | [Upgrade from 6 to 7](./6-to-7.md), then [7 to 8](./7-to-8.md) |
| 7.x | [Upgrade from 7 to 8](./7-to-8.md) |
| 8.x | Follow the routine update guidance below |

New to Atomic? Use the [install guide](../install.md).

## Routine updates

```bash
atomic update
```

The updater swaps the verified binary, converges enrolled harness targets using the new binary, runs registered migrations, and reports health-check results. It does not enroll new harnesses, except for one-time adoption of a qualifying legacy Claude install. Convergence restores adapter defaults: for Claude, a missing session-start hook or output style is restored. Managed artifacts changed by hand are backed up before replacement or removal under `~/.atomic/backups/<operation>/`; use personal files or supported configuration for custom behavior. Unrelated files, personal steering text, model overrides, and hook trust settings are not overwritten.

| Option | Effect |
|---|---|
| `--check` | Check for an update without downloading |
| `--pre` / `--channel prerelease` | Select the latest pre-release for this run |
| `--channel stable` | Select stable for this run |
| `--no-doctor` | Skip the health check |
| `--skip-claude-update` | Skip target adoption and convergence, not separate migrations |
| `--force` | Take over an update lock known to be stale; checksum verification still applies |

An update lock older than ten minutes is taken over automatically. To converge enrolled targets after skipping convergence, run `atomic harness repair`. If first-time adoption was skipped, run `atomic update` without the flag instead; repair only reaches enrolled targets. If an update reports a blocked adoption, resolve the named file and retry. See [harness lifecycle](/reference/harness-lifecycle) for recovery and ownership details.

## Pre-releases

`atomic update --pre` tracks the newest `next` pre-release, even when its version is lower than the installed stable release. The stable channel only moves forward. Set a persistent channel or update preferences with:

```bash
atomic config set update.channel prerelease
atomic config unset update.channel            # return to stable
atomic config set update.check false          # disable background checks
atomic config set update.stage false          # check without pre-downloading
atomic config set update.run_doctor false     # disable the post-update health check
```

The default channel is stable. Background checks and staging are enabled by default. A channel flag applies to one run.

To return to an older stable version, unset `update.channel`. The installer skips a binary it considers current or newer, so install the chosen release into an empty directory first:

```bash
dir=$(mktemp -d)
curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh | ATOMIC_VERSION=v8.0.1 ATOMIC_INSTALL_DIR="$dir" bash
"$dir/atomic" --version
```

Replace `v8.0.1` with your chosen release. Once the version matches, use `command -v atomic` to locate your active binary and replace it with the verified copy. Replacing the binary does not undo migrations or restore earlier harness files; consult the rollback section of the guide for the major version you are leaving.

## Migrations and repository state

`atomic update` runs registered versioned transforms after target convergence. It also runs `atomic state migrate` once when invoked inside a repository. These are separate from legacy harness adoption:

| Operation | Manual command |
|---|---|
| Adopt a legacy default-root Claude install after replacing the binary | `atomic claude update` |
| Refresh enrolled targets | `atomic harness repair` |
| Move the current repository's state from legacy `.claude` | `atomic state migrate` |
| Run pending install-scope transforms | `atomic migrate` |
| Run repository transforms | `atomic migrate --repo <path>` |
| Run transforms across a realm's Atomic repositories, prompting per repository | `atomic migrate --realm <path>` |

`atomic migrate` does not adopt an installation or move repository state. `atomic doctor` suggests it when the binary is newer than the recorded install version, except for development builds. The [state root resolution order](/reference/concepts#state-root-resolution-order) explains custom locations. For Claude repository steering defaults and overrides, see [`atomic.toml`](/reference/atomic-toml#steering-claude).
