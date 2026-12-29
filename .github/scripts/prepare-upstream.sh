#!/usr/bin/env bash
set -euo pipefail

target=${1:?usage: prepare-upstream.sh vX.Y.Z [upstream-url]}
upstream_url=${2:-https://github.com/SagerNet/sing-box.git}
current=$(cat UPSTREAM_VERSION)
python3 - "$current" "$target" <<'PY'
import re
import sys

versions = sys.argv[1:]
if any(not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", v) for v in versions):
    sys.exit("Only stable upstream versions are accepted")
if tuple(map(int, versions[1][1:].split("."))) < tuple(map(int, versions[0][1:].split("."))):
    sys.exit("Refusing an upstream downgrade")
PY
if [[ "$target" == "$current" ]]; then
  echo "Already based on $target"
  exit 0
fi
if [[ -n $(git status --porcelain) ]]; then
  echo 'A clean checkout is required' >&2
  exit 1
fi

git fetch --no-tags "$upstream_url" "refs/tags/$target"
upstream_commit=$(git rev-parse 'FETCH_HEAD^{commit}')
# Keep the patch commits in history and let Git detect conflicts in their hooks.
# CI belongs to this fork, so conflicts in .github/workflows resolve to the
# fork's side below; any other conflict stops the update.
if ! git merge --no-ff --no-commit "$upstream_commit"; then
  conflicts=$(git diff --name-only --diff-filter=U | grep -v '^\.github/workflows/' || true)
  if [[ -n "$conflicts" ]]; then
    echo "Upstream $target conflicts with the fork in:" $conflicts >&2
    if [[ -n "${CONFLICTS_FILE:-}" ]]; then
      printf '%s\n' "$conflicts" > "$CONFLICTS_FILE"
    fi
    git merge --abort
    exit 1
  fi
fi
# GITHUB_TOKEN cannot import changed workflow files, and upstream publishing
# automation must not replace the fork's checks: keep the fork's workflows.
git restore --source=HEAD --staged --worktree -- .github/workflows
if [[ -n $(git diff --name-only --diff-filter=U) ]]; then
  echo 'Unresolved conflicts remain' >&2
  git merge --abort
  exit 1
fi
printf '%s\n' "$target" > UPSTREAM_VERSION
printf '%s-ss.1\n' "$target" > FORK_VERSION
git add UPSTREAM_VERSION FORK_VERSION
git commit -m "Merge upstream $target for spoofskipper"
git merge-base --is-ancestor "$upstream_commit" HEAD
