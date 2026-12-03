# Move the commands into skills for Claude Code and Codex

**Goal:** Each plugin feature is a skill in the Agent Skills layout that Claude Code and Codex both run, and the debate is the only review.

## Decisions

- **Paths in skill text are relative to the skill directory** — the Agent Skills spec and its client guide say this. The skill tells the agent to use the absolute path in commands. Rejected: `${CLAUDE_PLUGIN_ROOT}` (Claude Code only) and a "PLUGIN_ROOT" placeholder (not documented anywhere).
- **The debate is the only review** — the user selected this. Remove the one-pass review: the CLI of `review.py`, `run_agent`, `AGENT_COMMANDS`, `gemini`, and the `agents` and `timeout` keys of `.agents/review.json`. The `exclude` key stays.
- **Move the prompt code of `review.py` into `debate.py`, and delete `review.py`** — after the removal, only `debate.py` uses the prompt code. One script is simpler than a module with one user.
- **Outside tuios and herdr, `review` stops** — it tells the user that the review needs tuios or herdr. `debate.py start` keeps exit 3 for this case.
- **`review` asks for the agent when the arguments name no agent** — the agent is `claude` or `codex`. One single-select question: OTHER (recommended), the agent that this session is not; SELF, the agent of this session.
- **No skill text refers to a script or an asset of another skill** — the docs do not describe it. `review-plan` and `setup-codex` call the `amoniac:review` skill. Rejected: `../review/…` paths, and merging all into one skill. The prompt code in `debate.py` keeps its reads of the `SKILL.md` files of other skills, because it puts their rules in the prompt (`build_rules`).
- **`review-plan` hands the review to `amoniac:review`** — it calls `amoniac:review` with `plan PLAN_FILE`. Then `review-plan` applies the findings in its own Step 3. Its own reviewer question goes.
- **Remove the Opus and Sonnet reviewers from `review-plan`** — they need a Claude subagent, and Codex has none. The user selected this.
- **`review` gets the mode `codex-rules`** — it runs `scripts/debate.py codex-rules` and prints the two rule lines. `setup-codex` keeps its steps and gets the lines from this mode.
- **Keep `$ARGUMENTS` in skill text** — Claude Code substitutes it in skills. Codex shows it as text, and the arguments are in the user message. Codex skips `$ARGUMENTS` only in commands, not in skills.
- **The `name` of each skill is the name of its directory** — the Agent Skills spec requires this.
