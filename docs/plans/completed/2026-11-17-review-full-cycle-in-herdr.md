# Review in herdr: approval, fix check and two reviewers

**Goal:** `/amoniac:review` runs a full cycle in herdr: debate, approval by the user, fix, and a fix check by the same reviewer, for two reviewers in sequence.

## Decisions

- **herdr only** — the user selected this. Remove tuios from `debate.py`, its assets, `allow-debate-commands.py`, the tests, `review`, `spawn-session` and README. `spawn-session` keeps tmux and kitty.
- **Reviewer roles are herdr-core templates** — the user selected this. This reverses the "no template" decision of the 2026-11-12 herdr plan. Names: `amoniac-review-claude` and `amoniac-review-codex`. The prefix keeps them apart from the templates of the user in `~/.config/herdr-core/templates/`.
- **One fixed folder for all debates** — a template `command` is a fixed string, so it cannot name the folder of one debate. The writable folder is `$XDG_RUNTIME_DIR/amoniac/reviews`, with one subfolder for each debate. herdr-core runs `command` through a shell: quotes work, and `$XDG_RUNTIME_DIR` expands outside single quotes (a test template showed this). Thus the templates are static files with `$XDG_RUNTIME_DIR` in them. The user selected this. Rejected: answers through `hc send` (long text in the terminal input); no template command (templates then add nothing).
- **The template body holds the role**: read-only review, the output format, write the answer to the given file, then `hc send` the notice. The first message holds the author address and the debate folder.
- **`setup-codex` becomes `setup-review`** — the user selected this name. It adds the codex rule as now, and it installs the two templates. It asks before each write. It reports "set up" when the files are already the same.
- **`debate.py templates` prints the two templates from `assets/`** — the same pattern as `codex-rules`. `review` gets the mode `templates`. `setup-review` uses the modes `codex-rules` and `templates`, and reads no file of `review`.
- **`debate.py start` refuses when a template is missing or different** — it tells the user to run `/amoniac:setup-review`. The same pattern as the check of the codex rule.
- **Two reviewers without a question** — the user selected this. The other agent goes first, then the agent of this session. If the arguments name one agent, only that agent reviews. The question OTHER/SELF goes.
- **The user approves each finding before the fix** — one multi-select question with the accepted findings, plus one question for each disputed finding. Only approved findings are fixed.
- **The fix check is round 4 of the same reviewer** — `debate.py ask` sends it as now. The question names the fixed findings. The reviewer replies FIXED X or NOT FIXED X with a reason. No second fix round.
- **"blocked" when the fix check does not agree** — this session shows both views and asks the user. Then the next reviewer starts, or the cycle stops, as the user tells.
- **`review` fixes plans too** — for `plan`, the fix changes the plan at its level, in ASD-STE100, as `review-plan` Step 2 tells now. That text moves into `review`. `review-plan` keeps Step 0 (find the plan) and calls `review` with `plan PLAN_FILE`.
