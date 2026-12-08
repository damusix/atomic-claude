#!/usr/bin/env bash
# Build the Acme Coffee example under <home-dir>/acme.
#
#   HOME=<home-dir> ATOMIC=<path to atomic> build.sh [--repos-only] <home-dir>
#
# Without --repos-only it builds the whole realm: two git repos, six buckets,
# the notes, the local skills and every generated index. With --repos-only it
# stops after the two repos, so a single-repo walkthrough has no realm around it.
# It prints one line when it is done and nothing before that unless a step fails.
set -euo pipefail

usage() {
  echo "usage: build.sh [--repos-only] <home-dir>   (run with HOME=<home-dir>)" >&2
  exit 2
}

repos_only=0
if [ "${1:-}" = "--repos-only" ]; then
  repos_only=1
  shift
fi
[ $# -eq 1 ] || usage

here=$(cd "$(dirname "$0")" && pwd)
atomic=${ATOMIC:-atomic}

fail() { echo "build.sh: $1" >&2; exit 2; }

# Every check runs before anything is written.
resolve() { echo "$(cd "$(dirname "$1")" 2>/dev/null && pwd -P)/$(basename "$1")"; }
[ -d "$(dirname "$1")" ] || fail "the parent of $1 does not exist"
home=$(resolve "$1")
[ "$(resolve "${HOME:-/nonexistent/x}")" = "$home" ] ||
  fail "HOME must be set to $1 so no real Atomic state is touched"
# A directory that already holds harness or Atomic state is somebody's real home.
for d in .atomic .claude .codex .omp acme; do
  [ ! -e "$home/$d" ] || fail "$home/$d already exists; build into a fresh directory"
done
# atomic finds a realm by walking up from the working directory, so a realm
# above <home-dir> would receive the buckets instead of the one built here.
up=$home
while [ "$up" != "/" ]; do
  up=$(dirname "$up")
  [ ! -e "$up/.atomic/atomic.toml" ] && [ ! -e "$up/.claude/atomic.toml" ] ||
    fail "$up is an Atomic repo or realm; build outside it"
done
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_NOSYSTEM=1
mkdir -p "$home"
command -v git >/dev/null || { echo "build.sh: git is required" >&2; exit 2; }
command -v "$atomic" >/dev/null || { echo "build.sh: atomic not found; set ATOMIC=<path>" >&2; exit 2; }

# run <command...>: stay silent, but show everything if the command fails.
run() {
  local out
  out=$("$@" 2>&1) || { printf '%s\n' "$out" >&2; exit 1; }
}

realm="$home/acme"
mkdir -p "$realm"

# Commits use a fixed author and date so every build has the same hashes.
commit_all() {
  export GIT_AUTHOR_NAME="Sam Rivera" GIT_AUTHOR_EMAIL="sam@acme.example"
  export GIT_COMMITTER_NAME="Sam Rivera" GIT_COMMITTER_EMAIL="sam@acme.example"
  export GIT_AUTHOR_DATE="2026-11-02T09:00:00Z" GIT_COMMITTER_DATE="2026-11-02T09:00:00Z"
  run git -c commit.gpgsign=false -c core.hooksPath=/dev/null add -A
  run git -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -q -m "Initial commit"
}

make_repo() { # make_repo <name>
  local name=$1
  cp -R "$here/$name" "$realm/$name"
  find "$realm/$name" \( -name __pycache__ -o -name .DS_Store -o -name node_modules \) -prune -exec rm -rf {} +
  cd "$realm/$name"
  run git init -q -b main
  run git remote add origin "git@github.com:acme-coffee-example/$name.git"
}

# shop-api carries a repo wiki. The scan is the deterministic half of the wiki
# pipeline; the router records the blob hash of the scan it was written against.
make_repo shop-api
run "$atomic" signals scan
sha=$(git hash-object docs/wiki/scan.md)
sed "s|<scan-sha>.*</scan-sha>|<scan-sha>$sha</scan-sha>|" docs/wiki/index.md > docs/wiki/index.md.new
mv docs/wiki/index.md.new docs/wiki/index.md
run "$atomic" signals linkify
commit_all

make_repo shop-web
commit_all

if [ "$repos_only" -eq 0 ]; then
  cd "$realm"
  run "$atomic" wiki scan

  buckets="research facts tickets people images content-ideas"
  for b in $buckets; do
    run "$atomic" wiki bucket add "$b"
  done

  # The authored content replaces the stubs that `bucket add` wrote.
  cp -R "$here/realm/." "$realm/"

  # `bucket add` lists each bucket in AGENTS.md with a placeholder to fill in.
  # The description comes from the bucket's own index.md.
  for b in $buckets; do
    desc=$(sed -n 's/^description: *//p' "$b/index.md" | head -1)
    DESC=$desc BUCKET=$b awk '
      BEGIN { marker = "<!-- describe what this bucket is for -->" }
      index($0, "/" ENVIRON["BUCKET"] "/index.md`") && (i = index($0, marker)) {
        $0 = substr($0, 1, i - 1) ENVIRON["DESC"] substr($0, i + length(marker))
      }
      { print }
    ' AGENTS.md > AGENTS.md.new
    mv AGENTS.md.new AGENTS.md
  done

  run "$atomic" wiki bucket index
  run "$atomic" wiki scan
fi

echo "built $realm"
