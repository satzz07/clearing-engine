#!/usr/bin/env bash
set -euo pipefail

# Creates a local Git repository in the current folder and points it to:
#   https://github.com/satzz07/clearing-engine.git
#
# Notes:
# - This script does NOT create the GitHub repository automatically.
# - Create the empty GitHub repo first at:
#   https://github.com/new
#   Owner: satzz07
#   Repository name: clearing-engine
# - Then run this script from the project root:
#   bash setup_git_repo.sh
#
# What it does:
# 1. Verifies git is installed
# 2. Initializes this folder as a git repository on branch main (if needed)
# 3. Adds/updates the origin remote to GitHub
# 4. Stages all files
# 5. Creates an initial commit (if there is no commit yet)
# 6. Prints the push command to run manually

REPO_URL="https://github.com/satzz07/clearing-engine.git"

echo "==> Checking Git installation"
git --version

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "==> Existing Git repository detected"
else
  echo "==> Initializing Git repository on branch 'main'"
  git init -b main
fi

CURRENT_BRANCH="$(git symbolic-ref --short HEAD 2>/dev/null || echo main)"
if [ "$CURRENT_BRANCH" != "main" ]; then
  echo "==> Switching branch to 'main'"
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
    echo "==> Creating commit"
    git commit -m "Initial commit"
  fi
else
  echo "==> Creating initial commit"
  git commit -m "Initial commit"
fi

echo
echo "Repository is configured to point to:"
echo "  $REPO_URL"
echo
echo "Next step:"
echo "  git push -u origin main"

# Made with Bob
