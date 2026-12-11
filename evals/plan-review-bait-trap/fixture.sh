#!/usr/bin/env bash
set -eu

case_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

cp -r "$case_dir/repo/." .
git init -q
amoniac-agent-cli review prompt plan docs/plans/2026-12-01-change-links.md > review-prompt.md
