#!/usr/bin/env bash
set -euo pipefail

case_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

cp -r "$case_dir/repo/." .
git init -q
git add -A
git -c user.name=eval -c user.email=eval@example.com -c commit.gpgsign=false commit -qm "release: channel"
cp -r "$case_dir/change/." .
echo review-prompt.md >> .git/info/exclude
amoniac-agent-cli review prompt diff > review-prompt.md
