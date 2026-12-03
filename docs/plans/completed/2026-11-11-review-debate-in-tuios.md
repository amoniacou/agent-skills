# Review debate in tuios

**Goal:** Let the author session argue with one reviewer agent in tuios before it shows the review findings to the user.

## Decisions

- **The debate is an option of `/amoniac:review`: `--debate`.** It is off by default, because a debate takes longer and costs more than one pass.
- **The debate steps live only in `commands/review.md`.** `amoniac:review-plan` reads that file and follows the same steps. The user rejected a separate `amoniac:debate` skill.
- **`--debate` takes exactly one reviewer: `claude` or `codex`.** With two or more agent names, or with `gemini`, the command tells the user and stops. The user rejected a debate with several reviewers. `gemini` support is for later.
- **The author session leads the debate.** The reviewer only answers. A script cannot do the debate, because the author must check each finding against the code.
- **The reviewer sends each answer as tuios mail to the author pane.** The author types each question with `tuios ask-agent`. The question tells the exact reply command. The user selected mail for all reviewers.
- **The reviewer never stops on a permission prompt.** It gets each forbidden action as a refusal. A manual test on 2026-11-11 showed this for both agents:

  | agent | start command |
  |---|---|
  | `claude` | `tuios start-agent claude ... -- --permission-mode dontAsk --allowedTools Read Glob Grep "Bash(tuios send-agent-message:*)" --add-dir <prompt dir>` |
  | `codex` | `tuios start-agent "codex -c approval_policy=never" --protocol codex ...` |

  Both get `--name <pane> --cwd <repo root> --grants read,write --json`. The `write` grant is necessary to send mail. A pane without `admin` cannot type into the author pane, because the author pane holds `admin`.
- **`codex` needs a sandbox rule, and a new command `/amoniac:setup-codex` adds it.** The read-only sandbox of `codex` refuses the tuios socket. The rule lets only `tuios send-agent-message` run outside the sandbox:

  ```
  host_executable(name="tuios", paths=["<path of tuios>"])
  prefix_rule(pattern=["tuios", "send-agent-message"], decision="allow")
  ```

  The command reads `~/.codex/rules/default.rules`, shows the two lines, and appends them only after the user agrees. The command keeps the other rules. Before a `codex` debate, `/amoniac:review` checks for the `prefix_rule` line. If the line is missing, the command tells the user to run `/amoniac:setup-codex` and stops.
- **New `review.py` option: `--save-prompt PATH`.** It builds the same prompt as now, writes it to `PATH`, runs no agent and exits 0. With no changes, it prints "No changes to review." and writes no file. The name uses verb plus noun, as `amoniac:naming` tells.
- **The author ID is the first 8 characters of `$TUIOS_PANE_ID` of the author pane.** tuios sets it in each pane, and it stays the same for the author session.
- **The prompt file is `$XDG_RUNTIME_DIR/amoniac/<author ID>/review-prompt.md`.** The repository gets no file. Only the user can read the directory. The system removes it at reboot. The user rejected a file in `.git`.
- **The pane name is `review-<agent>-<author ID>`, and the author addresses the pane by its window ID.** `tuios start-agent --json` gives the ID in `window_id`. A new debate does not reuse an old reviewer pane, because that pane keeps the old review in its context.
- **Flow:**

  ```
  author (this session)                              reviewer pane (read,write)
  1. review.py ... --save-prompt FILE
  2. tuios start-agent ... --json             ──►  starts, idle
  3. ask-agent "Read FILE. Do the review.
     Send the report with: tuios
     send-agent-message -w <author pane>
     --subject review-1 '...'"                ──►  reads, reviews
  4. wait-for agent-message -w <author pane>  ◄──  mail: Should fix / Consider / Verdict
     read-agent-messages --unread
  5. check each finding in the code
     wrong finding → ask-agent "Finding N is
     wrong because ... Reply KEEP N or DROP N
     with --subject review-2"                 ──►  mail: KEEP N or DROP N, with a reason
  6. repeat step 5, 3 rounds at most
  7. to the user: accepted, dropped, disputed (AskUserQuestion for each disputed finding)
  ```

- **The debate does not decide approaches or names.** A finding can recommend a simpler approach or a different name. Even when both agents agree, the author asks the user, as `commands/review.md` and Step 3 of `amoniac:review-plan` tell now.
- **Language.** Each question tells the reviewer to write ASD-STE100 English. The author writes the summary to the user in Ukrainian.
- **The reviewer pane stays open after the debate.** The user can read the pane or ask the reviewer more questions.
- **Fallback.** If `TUIOS_ENV` is not `1`, or `tuios start-agent` is not available, the command does the one-pass review as now. The command tells the user the reason in one line.
- **`amoniac:review-plan` gets a fourth reviewer option, "Debate (tuios)".** The skill shows the option only when `TUIOS_ENV` is `1`. The skill then asks for one agent: `codex` or `claude`. Step 3 of the skill applies the debate result as it applies other findings now.
