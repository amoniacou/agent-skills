# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The version is the `version` in `.claude-plugin/plugin.json`.

## [Unreleased]

### Added

- `/amoniac:review` runs a full cycle for each reviewer: the debate, the approval of the findings by the user, the fix, and a fix check by the same reviewer. Two reviewers run one after the other: first the other agent, then the agent of this session.
- `/amoniac:setup-review` installs the two reviewer templates of herdr-core and the codex rule for `hc send`.
- The plan review checks that each fact about a tool, a library, an API, a service or a config format has a source, and that the source says what the plan says.
- The reviewers can read documentation on the web. The claude reviewer gets `WebFetch`, `WebSearch`, `firecrawl scrape`, `firecrawl search` and the claude.ai Firecrawl MCP server. The codex reviewer gets `web_search="live"` and network access for commands.
- The diff review reports a test that the change makes weaker, code with a branch only for test values, and a test that checks internals only to kill a mutant.
- `amoniac:testing`: rule 9, do not fit the test to the code, or the code to the test.
- `amoniac:plan`: each fact needs a source. The Wrap-up has a box for `/amoniac:review` of the diff before `/amoniac:complete-plan`.
- `/amoniac:review-pr` prepares the review of a GitHub pull request with the user. The user agrees on each finding and on the full text. The skill gives the `gh pr review` command, and the user runs it.
- `block-gh-writes.py` blocks the `gh` commands that publish or change data on GitHub: `gh pr` and `gh issue` subcommands other than `view`, `diff`, `checks`, `list` and `status`, `gh api` with a method other than `GET` or with fields, and GraphQL mutations.
- `amoniac-agent-cli review prompt diff` and `amoniac-agent-cli review prompt plan FILE` print the review prompt and start no reviewer. The eval cases in `evals/` use this command.
- `block-file-writes.py` blocks `make -n`, `--dry-run`, `--just-print` and `--recon`, because make still runs recipe lines with `$(MAKE)` or a `+` prefix.
- The session start runs `amoniac-agent-cli version --require v0.0.0`. When the program is missing or older, the agent gets the text that tells how to install it.

### Changed

- `/amoniac:review` and `/amoniac:complete-plan` run the Go program `amoniac-agent-cli` (repository `amoniacou/amoniac-agent-cli`): `amoniac-agent-cli review env | codex-rules | start | prompt | ask | answer` and `amoniac-agent-cli plan complete`. The review texts are part of the program. The arguments, the output and the exit codes are the same as in `debate.py` and `complete_plan.py`, except for the changes below.
- The review prompt names all skills in one line, and the reviewer loads them itself. The prompt has no `<rules>` block of a skill. The language rules stay in the prompt. The reviewer can read the `SKILL.md` of each named skill outside the repository. The diff review gives the names of the loaded skills.
- The claude reviewer gets `Skill` in `--allowedTools`.
- The reviewer starts without a herdr-core template: `review start` runs claude or codex with `hc run` and gives round 1 as its task. The first message starts with the reviewer instructions. The reviewer can write only in the folder of its debate.
- `/amoniac:setup-review` sets up only the codex rule.
- `allow-debate-commands.py` allows `amoniac-agent-cli review env`, `start`, `answer` and `ask` with one quoted heredoc, by the bare name of the program. It does not allow `python3 …/debate.py` and does not read `CLAUDE_PLUGIN_ROOT`.
- The diff review lists a renamed file by its old path and its new path. Thus, a file that moves into an excluded folder still shows as deleted.
- `review start claude` and `review start codex` without a subject review the diff.
- A pattern in `.agents/review.json` or `.agents/required-skills.json` that is not a valid glob stops the review with exit 2 and a message with the file and the pattern.
- The claude reviewer can run `git log`. The plan review tells the reviewer to use Bash only for `git log`, not for `go doc`.
- `plan complete` deletes the source plan after it writes the completed plan. The delete changes only the work tree, not the Git index. `/amoniac:complete-plan` does not tell the user to delete the plan.
- At the end of the debate, the author closes the reviewer pane with `amoniac-agent-cli review close REVIEWER`. The command ends only a reviewer whose parent is the terminal of the author. `allow-debate-commands.py` allows `review close` with one terminal address.

- `/amoniac:review` shows all findings first, then asks about each finding in a separate question.
- The diff reviewer gets the `git diff` command and the list of new files, not the text of the diff. A large diff made the prompt larger than the Read limit.
- The reviewer pane opens in the herdr space of the author when the author has only the `herdr.space` label.
- The claude reviewer starts without `--add-dir`, so no trust dialog stops it.
- `amoniac:principles`: rule 1 tells to copy a trivial helper, and to take a maintained library for a feature with logic and tests of its own.
- `amoniac:plan`: a trap is only a fact where the easy approach gives a wrong result. The goal has no detail that the user did not ask for.
- The plan review reports a trap, a Definition of Done item or a detail of the goal that the request does not need. It does not ask for a proof of each trap, or for a test for a mistake that the change cannot make.

### Removed

- The tuios support of `/amoniac:review` and `spawn-session`. The review needs herdr.
- The `setup-codex` skill. `/amoniac:setup-review` replaces it.
- `allowed-tools` from all skills. A skill must not approve tools without a question to the user.
- `skills/review/scripts/debate.py`, `skills/complete-plan/scripts/complete_plan.py`, their tests and `skills/review/assets/`. The program `amoniac-agent-cli` replaces them.
- The herdr-core templates `amoniac-review-claude` and `amoniac-review-codex`, and `debate.py templates`. You can delete the old files in `~/.config/herdr-core/templates/`.
- The exit code 4 of `review start` and its Step 0. A reviewer that waits on a dialog shows as `blocked`, and the user answers in its pane.
