#!/usr/bin/env bash
# Create GitHub repo (if missing) and push. Run from project root.
# Requires: gh auth login

set -e
cd "$(dirname "$0")/.."

REPO_NAME="${1:-contract-monitor}"
REMOTE="${2:-origin}"

if ! git remote get-url "$REMOTE" 2>/dev/null; then
  git remote add "$REMOTE" "git@github.com:Shailu-s/$REPO_NAME.git"
fi

# Create repo if it doesn't exist (gh will no-op if already exists)
gh repo create "$REPO_NAME" --public --source=. --remote="$REMOTE" --description "Multi-chain contract change monitor: proxy upgrades, admin changes, role grants/revokes" || true

git push -u "$REMOTE" main
