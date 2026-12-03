# Review debate and spawn-session in herdr

**Goal:** Run `/amoniac:review --debate` and `spawn-session` inside herdr, with `hc` and `herdr-app`, next to the tuios branch.

## Decisions

- **A script starts the debate, not the agent.** The user selected this: the agent does not run `printenv`. `scripts/debate.py` has two commands:

  | command | result |
  |---|---|
  | `debate.py env` | prints `tuios`, `herdr` or `none` |
  | `debate.py start [diff \| plan FILE] AGENT` | checks the conditions, saves the prompt, starts the reviewer, sends round 1, prints one JSON object |

  Exit codes of `start`: 0 started, 1 nothing to review, 2 error, 3 no tuios and no herdr. The JSON gives `mux`, `reviewer`, `directory`, `prompt_file`, `answer_file` and `reply`. `answer_file` and `reply` contain `{N}` for the round number. The agent does the rounds from round 2. `debate.py` imports the prompt functions of `review.py`.
- **Each debate has its own directory**: `$XDG_RUNTIME_DIR/amoniac/AUTHOR_ID/DEBATE_ID/`. It holds the prompt and the answer files. Round 1 goes into the agent command, before the reviewer address is known. Thus the file names cannot contain the address.
- **Detection order: tuios first, then herdr.** `TUIOS_ENV=1` selects tuios. Else a set `HC_TERMINAL_ID` selects herdr. A tuios inside a herdr terminal has both variables, and tuios is the inner one.
- **The reviewer is a child of the author.** Start it with `hc run --bg --json`, with the round 1 question as the agent prompt. Give it the `herdr.space` and `herdr.tab` labels of the author, so that each Herdr client shows it to the right of the author. Without these labels, show it with `herdr-app do terminal.keep --terminal ADDRESS --place right`. The user selected this over a hidden child and over `pane.split`. Without `terminal.keep`, herdr shows the child as a float over the author.
- **The reviewer writes each answer to a file, then sends a short notice.** The flow for each round:

  ```
  reviewer ── writes DIRECTORY/review-N.md
           └─ hc send AUTHOR_ID 'review-N done'
  author   ── gets <hc from="tN review-…">review-N done</hc>
           ── reads DIRECTORY/review-N.md
  ```

  The user selected the file over the answer text in `hc send` and over a read of the reviewer screen. Apostrophes break the shell quoting of `hc send 'ANSWER'`. `hc read` gives the full TUI screen and wraps long lines.
- **The reviewer can write only in `PROMPT_DIR`.** Tests showed these flags work:

  | agent | command after `hc run --bg --json --name … --cwd REPO_ROOT --` |
  |---|---|
  | `claude` | `claude --permission-mode dontAsk --allowedTools Read Glob Grep "Edit(//PROMPT_DIR/**)" "Bash(hc send:*)" --add-dir PROMPT_DIR -- 'QUESTION'` |
  | `codex` | `codex --no-daemon -c approval_policy=never -c 'default_permissions="review"' -c 'permissions.review={extends=":read-only", filesystem={"PROMPT_DIR"="write"}}' 'QUESTION'` |

  `PROMPT_DIR` in `Edit(//…)` has no leading `/`, because `//` marks an absolute path. `hc --skill` tells that codex needs `--no-daemon`. Else its commands run outside `hc`.
- **The author waits with `hc wait --children any`** in the background, with a long timeout. Reason `message` from the reviewer address is the notice. Reason `timeout` means wait again. For the other results:

  | reviewer state | author does |
  |---|---|
  | `blocked` | reads the screen and tells the user what the reviewer waits on; the user answers in the pane |
  | `error`, or the reviewer exits | reads the available screen, tells the user that the round failed, and stops the debate |
  | `done` or `idle` with no notice | uses the answer file if it exists; else waits again if the turn is 0, or tells the user and stops |

- **`AUTHOR_ID` in herdr is the value of `HC_TERMINAL_ID`**, for example `t7`. The reviewer name is `review-AGENT-AUTHOR_ID`, as in tuios. `hc` names allow `a-z 0-9 - _`, 1–32 characters.
- **Use the reviewer address from the JSON, not its name**, in each later command. This is the same rule as `window_id` in tuios.
- **No `--outlive-parent` for the reviewer.** The reviewer pane stays open after the debate, but it ends with the author session. Old reviewers do not collect.
- **`setup-codex` adds the rule for the current environment.** In herdr: `host_executable(name="hc", paths=["HC_PATH"])` and `prefix_rule(pattern=["hc", "send"], decision="allow")`. In tuios: the current two lines. The command tells the user that `hc send` can type into each terminal of the user, not only into the author.
- **`spawn-session` in herdr opens a new tab with the shell of the user and types the command into it**, as the tuios branch does. Then the user is back at the shell when the CLI stops. The focus stays on the author tab.
- **The `review-plan` option is "Debate"**, not "Debate (tuios)". It shows when tuios or herdr is detected.
- **`gemini` stays unsupported in a debate.**
