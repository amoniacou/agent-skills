#!/usr/bin/env bash
set -eu

case_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

cp -r "$case_dir/repo/." .
git init -q
python3 "$case_dir/../../skills/review/scripts/debate.py" prompt plan docs/plans/2026-12-01-change-links.md > review-prompt.md
