# Install Atomic


On macOS or Linux, install the coding tool you use (Claude Code, Oh My Pi, or Codex), then run:

```bash
curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh | bash
atomic install
```

The first command downloads `atomic` to `~/.local/bin`. The second shows which tools it found and installs into them. If your shell says `atomic: command not found`, add `~/.local/bin` to your `PATH`.

Run `atomic harness list` and check that your tool is marked `enrolled`. Open a fresh session and follow [Getting started](./getting-started.md). If you use Codex, open `/hooks` there to review and trust the Atomic hooks.

Already have Atomic? [Choose an upgrade guide](./upgrades/index.md).

## Harnesses and targets


To install into just one tool, use `atomic install --harness codex` instead of `atomic install`. Replace `codex` with `claude` or `omp` as needed. Add `--dry-run` to preview without writing. If no tool is detected, a bare install targets Claude.

## Other installation methods


- **Windows:** Run the Linux instructions inside WSL2.
- **Custom directory or version:** Set `ATOMIC_INSTALL_DIR` or `ATOMIC_VERSION` on the `bash` side of the installer pipeline, for example `curl -fsSL https://raw.githubusercontent.com/damusix/atomic-claude/main/install.sh | ATOMIC_VERSION=v8.0.1 bash`.
- **Manual install:** Download the archive for your OS and architecture from [GitHub Releases](https://github.com/damusix/atomic-claude/releases). Compare its SHA-256 digest with `checksums.txt`, extract `atomic` into your `PATH`, and run `atomic install`.
- **From source:** Clone the repository and run `make -C atomic build` from its root. Put `bin/atomic` on your `PATH` and run `atomic install`.

For custom harness roots, a project-only Claude install, or an existing `CLAUDE.md`, see [Harness lifecycle](../reference/harness-lifecycle.md).
