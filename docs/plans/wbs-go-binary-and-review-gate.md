# WBS: One Go binary with a review gate and an automatic flow

**Scope source:** ad hoc — no ticket system. The tasks come from the session of 2026-12-03.
**Definition of Done (epic):** The plugin has no Python script and no shell script; each check gives the same decision as its Python hook gave, and the checks work in Claude Code and in Codex; `plan complete` refuses a plan when the current code has no pass from a reviewer; one prompt takes a plan from the implementation to the completed plan, and the agent asks only about contested or escalated findings, test changes and the commit.

---

## Scope

| Ticket | Title |
|--------|-------|
| T1 | A Go binary (working name `amoniac`) with subcommands. The source of the binary is in a separate repository, not in the installed plugin. The user installs the binary outside the plugin directory. The binary finds the assets and the skills of the installed plugin. A check at session start compares the version of the binary with the version that the plugin needs. When the binary is missing or too old, each check refuses the tool call, and the session start tells how to install or update the binary. |
| T2 | Review gate in the binary. `plan complete` refuses a plan when the current code has no pass from a reviewer. The pass comes from the answers of the reviewer, not from a statement of the author agent. A pass means that each "Should fix" finding has one of these results: the reviewer confirmed the fix, the reviewer dropped the finding in the debate, or the user waived the finding. A "Consider" finding does not stop a pass. The pass covers all reviewed content: staged changes, unstaged changes and new files. A later change of that content cancels the pass. A commit of the reviewed content by the user does not cancel the pass. The gate does not change the git state of the user. The gate does not apply to a WBS document. Only the user can waive a finding, complete a plan without a pass, or complete a plan that has no content for a review. The agent cannot change the records and the configuration that the gate uses. |
| T3 | The Python hooks move into the binary: one subcommand for each hook event. The project config selects the checks. The checks work in Claude Code and in Codex. |
| T4 | The scripts move into subcommands. Each command of `debate.py` gets a subcommand of `review`: `env`, `codex-rules`, `templates`, `start`, `ask`, `answer`. `complete_plan.py` becomes `plan complete`. `spawn-session.sh` becomes `spawn`. |
| T5 | Triage of review findings. The author agent sorts each finding: fix, contest, escalate to the user, or decline. The agent can decline only a "Consider" finding. The agent fixes a finding without a question when it agrees with the finding and the fix changes no test file. Then the agent shows one summary. The agent asks only about contested findings that the reviewer keeps, escalated findings and fixes that change a test file. A contest needs evidence that the reviewer can read. The accepted contests are recorded and given to the next reviewer. |
| T6 | Lock on test files during the fix. A change of an existing test file after the review start needs the approval of the user. |
| T7 | Automatic flow. After the Definition of Done boxes, the agent starts the diff review. After a pass, the agent runs `plan complete`. `plan complete` deletes the source plan after it writes the completed plan. The delete changes only the work tree, not the index. The user makes the commit. `spawn` starts the implementer in a mode that does not ask about each file edit, and asks no runtime or model question when the arguments give them. |
| T8 | Plan review only for larger changes. The plan skill recommends a plan review only when the change touches two or more code files, concurrency or a public API. |

## Out of scope

- A URL sandbox for the reviewers. Add a backlog item.
- ClickHouse Loom for plans over MCP. The gate must not depend on where the plans are stored.

## Reversed decisions

- T5 reverses a decision of `docs/plans/completed/2026-11-17-review-full-cycle-in-herdr.md`: "The user approves each finding before the fix". After T5, the agent fixes a finding without a question when it agrees with the finding and the fix changes no test file.

## Prior art

These links are not decisions. Each plan decides how to build its iteration and gives its own sources.

- https://github.com/google/elephant-goldfish-model
- https://dev.to/gde/the-best-prompt-rule-is-the-one-you-delete-moving-ai-guardrails-out-of-markdown-and-into-git-5a5h
- https://www.developersdigest.tech/blog/coding-agent-hooks-fail-open-vs-fail-closed-2026

## Measurements

Where the agent stops now, measured on the farvater sessions: 422 of 832 file edits asked for a permission, 83 questions about findings, 39 typed commands between stages.

## Grouping decision

A ticket shares an iteration with a different ticket only when separate plans make work that the next plan discards.

- T1 and the review and plan part of T4 are together. A binary with no command needs a stub command, and the next plan discards the stub.
- T2 is separate from iteration 1. The two together are too large for one plan.
- T3 is divided into two iterations. Ten hooks with their tests are too large for one plan. Six hooks for Bash commands share one shell parser: `block-git-writes`, `block-gh-writes`, `block-git-branches`, `block-file-writes`, `block-output-filters` and `go-lookups`. `allow-debate-commands` does not use the parser, but it also checks Bash commands. `required-skills` uses one function of the parser, and it comes after the parser moves.
- The spawn part of T4 and the spawn part of T7 are together. A change of the flags in the shell script is discarded when the script moves into the binary.
- T5, T6, T8 and the flow part of T7 are separate iterations.

The order is fixed in these chains: 1 → 2 → 3 → 5, 3 → 8, and 2 → 4. Iteration 6 comes after iterations 1 and 2. Iteration 7 comes after iteration 1. Iteration 9 has no order.

The gate is iteration 3, after the hook subcommands of iteration 2. The gate must stop the agent when the agent changes the records of the gate or waives a finding. The hook subcommands do this work.

Iteration 5 comes after iteration 3. The triage changes the review commands, and the gate uses the results of the triage.

## Iterations

### Iteration 1: Binary with the review and plan commands
**Tickets:** T1; T4 (the six subcommands of `review`, and `plan complete` with the behavior of `complete_plan.py`); the command shapes that `allow-debate-commands.py` allows change to the new commands
**Status:** not started
**Group reason:** A binary with no command needs a stub command, and the next plan discards the stub.
**INVEST notes:** Valuable: the behavior stays the same. The value is that the review logic is not in the installed plugin, where an agent can read it, and that the other iterations have a base.

### Iteration 2: Bash command checks in the binary
**Tickets:** T3 (the subcommands for the hook events, the selection of the checks by the project config, the support of Claude Code and Codex, and the hooks `block-git-writes`, `block-gh-writes`, `block-git-branches`, `block-file-writes`, `block-output-filters`, `go-lookups`, `allow-debate-commands`)
**Status:** not started
**Group reason:** Six of the seven hooks share one shell parser. A plan for one hook builds the parser for all. `allow-debate-commands` is in this iteration because it checks the same commands.
**INVEST notes:** Independent: needs iteration 1.

### Iteration 3: Review gate
**Tickets:** T2
**Status:** not started
**Group reason:** no group — separate from iteration 1 to keep each plan small.
**INVEST notes:** Independent: needs iteration 1 for the review commands, and iteration 2 for the hook subcommands that stop the agent.

### Iteration 4: File edit and skill checks in the binary
**Tickets:** T3 (the hooks `block-comments`, `remind-skills`, `required-skills`, with the support of Claude Code and Codex)
**Status:** not started
**Group reason:** no group — these hooks do not check Bash commands.
**INVEST notes:** Independent: needs iteration 2 for the subcommands of the hook events and for the shell parser.

### Iteration 5: Triage of review findings
**Tickets:** T5
**Status:** not started
**Group reason:** no group — independent.
**INVEST notes:** Independent: needs iteration 1 for the review commands and iteration 3 for the gate.

### Iteration 6: Lock on test files during the fix
**Tickets:** T6, with the support of Claude Code and Codex
**Status:** not started
**Group reason:** no group — independent of the other features.
**INVEST notes:** Independent: needs iteration 1 for the review state and iteration 2 for the subcommands of the hook events.

### Iteration 7: Spawn in the binary, without questions
**Tickets:** T4 (`spawn`); T7 (a mode for the implementer that does not ask about each file edit, no runtime or model question when the arguments give them)
**Status:** not started
**Group reason:** A change of the flags in the shell script is discarded when the script moves into the binary.
**INVEST notes:** Independent: needs iteration 1 for the binary.

### Iteration 8: Automatic flow
**Tickets:** T7 (the diff review starts after the Definition of Done boxes; `plan complete` runs after a pass; `plan complete` deletes the source plan in the work tree)
**Status:** not started
**Group reason:** no group — independent.
**INVEST notes:** Independent: needs iteration 3. Without the gate, the flow can complete a plan with no review pass.

### Iteration 9: Plan review only for larger changes
**Tickets:** T8
**Status:** not started
**Group reason:** no group — independent. The change is in the text of the plan skill.
**INVEST notes:** none

## Progress log
- 2026-12-03: WBS created. 9 iterations.
- 2026-12-04: Review by codex. The gate moved after the Bash command checks: it is iteration 3 now. Iteration 7 comes after iteration 1. T2, T5 and T7 tell results, not tools.
- 2026-12-04: Review by claude. T2 defines a pass and three special conditions. T1 puts the source in a separate repository and refuses when the binary is missing or too old. T4 lists all commands. Iteration 5 comes after iteration 3.
- 2026-12-04: Session started for the plan of iteration 1, "Binary with the review and plan commands".
