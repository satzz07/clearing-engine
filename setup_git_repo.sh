#!/usr/bin/env bash
set -euo pipefail

# Per-repository Git setup for this folder only.
# This keeps other repositories, such as ~/git/coligo, unchanged.
#
# Why this script uses SSH:
# Your global ~/.gitconfig rewrites https://github.com/... to git@github.com:...
# via:
#   url.git@github.com:.insteadof https://github.com/
# Because of that, HTTPS remotes to github.com are automatically converted to SSH.
# To avoid changing global config and avoid impacting github.ibm.com, this repository
# should explicitly use SSH with the satzz07 GitHub account.
#
# What this script configures only in the current repository:
# - git user.name
# - git user.email
# - remote origin -> git@github.com:satzz07/clearing-engine.git
#
# What this script does NOT change:
# - global ~/.gitconfig
# - any other repository config
# - github.ibm.com settings
#
# Before running:
# 1. Create the empty repo on GitHub:
#    https://github.com/new
#    Owner: satzz07
#    Repo: clearing-engine
# 2. Add your GitHub.com SSH key to the satzz07 account
# 3. Update GIT_USER_EMAIL below to your GitHub email
# 4. Run from this project root:
#    bash setup_git_repo.sh

REPO_URL="git@github.com:satzz07/clearing-engine.git"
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

==> Important

Your global config contains:
  url.git@github.com:.insteadof https://github.com/
So github.com remotes are forced to SSH globally.

That does NOT affect github.ibm.com unless you change the IBM rewrite rule.
This script does not modify ~/.gitconfig at all.

For this repository to push successfully to github.com as satzz07:
1. Ensure the GitHub repository exists:
   git@github.com:satzz07/clearing-engine.git
2. Ensure your SSH key is added to the satzz07 GitHub account
3. Test SSH auth:
   ssh -T git@github.com
4. Push:
   git push -u origin main

Verification for this repo:
  git remote -v
  git config --local --get user.name
  git config --local --get user.email

This script only changes .git/config in the current folder.
EOF

# Made with Bob
