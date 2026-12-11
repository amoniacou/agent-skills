---
name: complete-plan
description: Keep only the title, Goal and Decisions of a finished plan or WBS document in docs/plans/completed/
argument-hint: "[plan file] [--force]"
---

# Complete a plan

1. Find the plan. If `$ARGUMENTS` has a file path, use it. If not, use the most recently changed `.md` file in `docs/plans/`. Do not use files in `completed/`. If there are two or more possible plans, show the list and ask the user.
2. Run:

   ```bash
   amoniac-agent-cli plan complete PLAN_FILE
   ```

   Add `--force` only when `$ARGUMENTS` has `--force`.

3. Use the exit code:
   - **127** (`command not found`): tell the user to download the archive for the system from https://github.com/amoniacou/amoniac-agent-cli/releases and to put `amoniac-agent-cli` in a directory on `PATH`. Stop.
   - **0:** show the two lines of the output. The program wrote the completed plan and deleted the source plan in the work tree. The user commits the change.
   - **1:** the plan has open boxes. Show them. Ask the user with AskUserQuestion: complete the open boxes first, or complete the plan with `--force`. With `--force`, run the command again.
   - **2:** show the line that starts with `complete_plan:`. Stop.
