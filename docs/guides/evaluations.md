# Evaluations


Try Atomic in an isolated Docker container before installing it on your machine. The container runs Claude Code with Atomic installed, and your work and login survive when the container is removed.

You need Docker with docker compose v2.


## Try Atomic in Docker


```bash
atomic docker init
cd atomic-docker
docker compose build
docker compose run --rm atomic-eval
```

`atomic docker init` writes a self-contained setup into `./atomic-docker/`. Use `--target <dir>` to write it elsewhere and `--force` to overwrite existing files. The image installs Atomic with the official install script.

On first launch Claude Code shows a URL and a code. Open the URL in your host browser and paste the code. The login is saved and later launches skip it.


## Add your project


Put your project in `atomic-docker/tmp/workspace/`, or symlink your repo into it. That folder is `/workspace` inside the container.

| Host path | Container path | What lives here |
|---|---|---|
| `tmp/workspace/` | `/workspace` | Your project. Persists across runs. |
| `tmp/claude-home/` | `/home/atomic/.claude` | Claude config, login, and memory. Persists across runs. |


## Try code intelligence


Inside the container, in the workspace:

```bash
atomic code index
atomic code explore "<question about the codebase>"
```

The answer lists symbols, files, and call relationships from the [code graph](/reference/concepts#code-graph) instead of from grep, which is the clearest way to see what it adds.


## Fix root-owned files on Linux


Bind mounts use the host user ID. If files end up owned by root, rebuild with your ID:

```bash
HOST_UID=$(id -u) docker compose build
```

Docker Desktop on Mac and Windows handles this for you.


## Reset


To wipe the workspace and login and start fresh, run this from `atomic-docker/`:

```bash
rm -rf tmp/claude-home/* tmp/claude-home/.[!.]* tmp/workspace/* tmp/workspace/.[!.]*
touch tmp/claude-home/.gitkeep tmp/workspace/.gitkeep
```


## For contributors


In a clone of the Atomic repo, the root `Makefile` runs the same environment with the checkout's Dockerfile:

| Command | Does |
|---|---|
| `make docker-build` | Build the image once. Add `HOST_UID=$(id -u)` on Linux. |
| `make docker-up` | Start Claude Code in the container. |
| `make docker-shell` | Open a plain bash shell, for fast iteration. |
