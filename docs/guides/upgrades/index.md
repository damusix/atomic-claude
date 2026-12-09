# Upgrade Atomic


Run `atomic --version`, then pick your row before updating:

| Installed version | Path |
|---|---|
| 6.10 | [6 to 7](./6-to-7.md), then [7 to 8](./7-to-8.md) |
| 7.x | [7 to 8](./7-to-8.md) |
| 8.x | [Routine updates](#routine-updates) below |

New to Atomic? Use the [install guide](../install.md).

## Routine updates


```bash
atomic update
```

The updater replaces the binary, refreshes the harnesses you already enrolled, runs migrations, and runs a health check. It does not enroll new harnesses (the one exception is a one-time adoption of a legacy Claude install). Files in your harness that Atomic manages are restored to the shipped version, with a backup under `~/.atomic/backups/<operation>/`; put custom behavior in your own files or supported config. Your personal steering text, model overrides, and hook trust settings are left alone.

| Option | Effect |
|---|---|
| `--check` | Check for an update without downloading |
| `--pre` / `--channel prerelease` | Use the latest pre-release for this run |
| `--channel stable` | Use stable for this run |
| `--no-doctor` | Skip the health check |
| `--skip-claude-update` | Skip refreshing harness targets; migrations still run |
| `--force` | Take over an update lock you know is stale |

Locks older than ten minutes are taken over automatically. If you skipped the refresh, run `atomic harness repair`. If an update reports a blocked adoption, fix the file it names and rerun. See [harness lifecycle](/reference/harness-lifecycle) for recovery.

## Pre-releases


`atomic update --pre` tracks the newest `next` pre-release, even when its version is lower than your stable one. The stable channel only moves forward. To change the default:

```bash
atomic config set update.channel prerelease
atomic config unset update.channel            # return to stable
atomic config set update.check false          # disable background checks
atomic config set update.stage false          # check without pre-downloading
atomic config set update.run_doctor false     # disable the post-update health check
```

The default is stable, with background checks and staging on. A channel flag applies to one run.

### Go back to an older stable version


Unset `update.channel`, then install the release you want into an empty directory, because the installer skips a binary it considers current or newer:

```bash
dir=$(mktemp -d)
curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh | ATOMIC_VERSION=v8.0.1 ATOMIC_INSTALL_DIR="$dir" bash
"$dir/atomic" --version
```

Replace `v8.0.1` with your release. Find your active binary with `command -v atomic` and replace it with the verified copy. This does not undo migrations or restore earlier harness files; see the "Return to" section of the guide for the major version you are leaving.

## Migrations and repository state


`atomic update` runs versioned migrations after refreshing harnesses, and runs `atomic state migrate` once when you run it inside a repository. To run any step yourself:

| Operation | Manual command |
|---|---|
| Adopt a legacy default-root Claude install after replacing the binary | `atomic claude update` |
| Refresh enrolled targets | `atomic harness repair` |
| Move the current repository's state from legacy `.claude` | `atomic state migrate` |
| Run pending install-scope transforms | `atomic migrate` |
| Run repository transforms | `atomic migrate --repo <path>` |
| Run transforms across a realm's Atomic repositories, prompting per repository | `atomic migrate --realm <path>` |

`atomic migrate` does not adopt an install or move repository state. `atomic doctor` suggests it when the binary is newer than the recorded install version. Custom state locations: [state root resolution order](/reference/concepts#state-root-resolution-order). Claude steering defaults: [`atomic.toml`](/reference/atomic-toml#steering-claude).
