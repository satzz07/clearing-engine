#!/usr/bin/env bash
set -euo pipefail

# Per-repository Git setup for this folder only.
# This keeps other repositories, such as ~/git/coligo, unchanged.
#
# What this script configures only in the current repository:
# - git user.name
# - git user.email
# - remote origin -> github.com/satzz07/clearing-engine
#
# What this script does NOT change:
# - global ~/.gitconfig
# - any other repository config
# - credentials for other hosts such as github.ibm.com
#
# Recommended authentication:
# - Use GitHub CLI: gh auth login
#   or
# - Use a GitHub Personal Access Token over HTTPS
#
# Before running:
# 1. Create the empty repo on GitHub:
#    https://github.com/new
#    Owner: satzz07
#    Repo: clearing-engine
# 2. Update GIT_USER_EMAIL below to your GitHub email
# 3. Run from this project root:
#    bash setup_git_repo.sh

REPO_URL="https://github.com/satzz07/clearing-engine.git"
GIT_USER_NAME="satzz07"
GIT_USER_EMAIL="asatvik5@gmail.com"

echo "==> Checking Git"
git --version

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "==> Existing Git repository detected"
else
  echo "==> Initializing Git repository on branch 'main'"
  git init -b main
fi

echo "==> Setting repository-local Git identity"
git config --local user.name "$GIT_USER_NAME"
git config --local user.email "$GIT_USER_EMAIL"

echo "==> Verifying repository-local Git identity"
echo "user.name  = $(git config --local --get user.name)"
echo "user.email = $(git config --local --get user.email)"

CURRENT_BRANCH="$(git symbolic-ref --short HEAD 2>/dev/null || echo main)"
if [ "$CURRENT_BRANCH" != "main" ]; then
  echo "==> Renaming current branch to 'main'"
  git branch -M main
fi

if git remote get-url origin >/dev/null 2>&1; then
  echo "==> Updating existing 'origin' remote"
  git remote set-url origin "$REPO_URL"
else
  echo "==> Adding 'origin' remote"
  git remote add origin "$REPO_URL"
fi

echo "==> Current remote configuration"
git remote -v

echo "==> Staging files"
git add .

if git rev-parse HEAD >/dev/null 2>&1; then
  if git diff --cached --quiet; then
    echo "==> No staged changes to commit"
  else
    echo "==> Creating commit using repository-local identity"
    git commit -m "Initial commit"
  fi
else
  echo "==> Creating initial commit using repository-local identity"
  git commit -m "Initial commit"
fi

cat <<'EOF'

==> Authentication note

To authenticate this repository to github.com as satzz07 without affecting github.ibm.com:

Option A: GitHub CLI recommended
  gh auth login --hostname github.com

Option B: HTTPS with personal access token
  git push -u origin main
  # Git will prompt for:
  # Username: satzz07
  # Password: use a GitHub Personal Access Token, not your account password

Optional per-repo credential isolation:
  You can store credentials separately for this repo by running:
    git config --local credential.helper store
  Then the token used for this repo will be stored and reused for this repo's host operations.

Repository points to:
  https://github.com/satzz07/clearing-engine.git

This script only changes .git/config in the current folder.
EOF

# Made with Bob
