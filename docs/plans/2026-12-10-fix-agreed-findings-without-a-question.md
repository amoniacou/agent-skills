# Fix the agreed findings without a question

**Goal:** In `/amoniac:review`, the author agent asks the user only about disputed and escalated findings, and fixes the agreed findings without a question.

**Kind of change:** feature

**Deployed:** n/a — the change is in the texts of the debate steps and in one new print command. Nothing is stored or shared. The binary has no release yet.

**Skills:** `amoniac:go-best-practices`, `amoniac:testing`, `amoniac:naming`, `amoniac:principles`

## Intent

Now the author agent asks the user about each finding before the fix. On the farvater sessions, this gave 83 questions. Most answers were "fix it". After this change, the author sorts each finding after round 1. It fixes the agreed findings without a question, asks only about the findings that need the user, and shows one summary at the end. This is iteration 2 of `docs/plans/wbs-go-binary-and-review-gate.md`, the debate part of T5.

Before:

```
round 1 ─► rounds 2–3 (contests) ─► question for EACH finding ─► fix ─► round 4 ─► result
```

After:

```
round 1 ─► sort: fix | contest | escalate
             │       │
             │       └─► rounds 2–3 ─► reviewer drops ─► nothing
             │                       └► reviewer keeps ─┐
             │                       escalate ─────────┼─► one question for each
             ▼                                          ▼
           fix (the fix sort + the approved answers) ─► round 4 ─► one summary
```

## Decisions

- **Three sorts: fix, contest, escalate.** T5 names them. The "decline" of a "Consider" finding and the records for the gate are iteration 7.
- **Escalate in three conditions** — the user selected these:
  - two options are equally good, for example two names or two approaches;
  - the fix changes behavior that the user asked for, or the finding is outside the scope (then recommend `/amoniac:backlog`);
  - the fix changes an existing test file. A new test file does not escalate: it is a usual part of a fix. The WBS text "changes no test file" is wider. The user selected the narrower rule, as T6 uses.
- **Questions only for escalated findings and for contests that the reviewer keeps after round 3.** One AskUserQuestion call for each finding, as now. With no such finding, the author asks nothing.
- **The questions come before the fix.** Thus the author fixes all findings in one pass, and round 4 checks all of them.
- **A short summary after round 4 of each reviewer.** It lists the fixed findings with the FIXED or NOT FIXED answer, the dropped findings, the user decisions, and the backlog recommendations. NOT FIXED still makes the reviewer **blocked**, as now.
- **One final summary for all reviewers.** After the last reviewer, the `review` skill shows one summary that joins the summaries of all reviewers. `skills/review-plan/SKILL.md` shows this summary and does not make a separate list.
- **The same rule for the diff review and the plan review** — the user selected this. A plan review has no test files, so the third condition does not apply.
- **The rules stay in `debate-author.md` in the binary** — the user selected this. Rejected: a section in `skills/review/SKILL.md`. It needs no new command, but the user wants the debate texts in the binary.
- **New command `review steps`** — the user selected the name. It prints the same text as `review start` prints, with the placeholders `REVIEWER`, `NAME`, `AUTHOR` and `DIRECTORY`. It needs no herdr and starts nothing, as `review prompt`. The eval case uses it.
- **The section "Fix the approved findings" of `skills/review/SKILL.md` becomes "Fix the findings".** The author now also fixes findings that the user did not see.
- **This reverses a decision of `docs/plans/completed/2026-11-17-review-full-cycle-in-herdr.md`**: "The user approves each finding before the fix".
- **New eval case `evals/debate-sort-findings`** — the user selected this. The fixture writes `review steps` and a fixed round 1 report with five findings, one for each case: an agreed finding, a wrong finding, a choice of two names, a finding outside the scope, and a fix that changes a test file. The agent prints its sort for each finding as JSON. The ablation shows no difference, because the binary gives the steps in both runs. The case guards the text against a regression.
- **The backlog item `review-skills-have-one-eval-case` stays.** Its text changes: the debate has a case now; a diff case with changed lines in a tracked file is still missing.

## Constraints / out of scope

- The commands `start`, `ask`, `answer` and `close` and their arguments do not change.
- Rounds 1–3 and the fix check of round 4 by the same reviewer stay.
- `allow-debate-commands.py` does not allow `review steps`. Only the eval fixture and a person run it.
- No records, no gate, no lock on test files: iterations 5, 7 and 8.

## Traps

- The `review` skill runs the printed steps one time for each reviewer, usually two times. A summary only in the steps gives two summaries, not one (`skills/review/SKILL.md`, "Select the reviewers" and "The cycle for each reviewer").
- `skills/review-plan/SKILL.md`, Step 1, makes its own list of the plan changes and the findings that the user did not approve. Without a change, the user gets a third summary.
- `fillTemplate` replaces only the keys that it gets. An unknown `{{key}}` stays in the text. `review steps` must fill each key that `startDebate` fills, also `wait`, which is a template inside the template (`cmd/amoniac-agent-cli/review.go`, `startDebate`, `fillTemplate`).
- The test "starts claude in herdr" checks the heading "## Step 3: The user approves the findings" and "**Disputed:**" (`cmd/amoniac-agent-cli/review_test.go`, `TestReviewStart`). The behavior changes on purpose. Change these assertions to the new text, and do not only remove them.
- Step 4 of `debate-author.md` names the section "Fix the approved findings" of the review skill. Change both texts together.
- The eval fixture runs `amoniac-agent-cli` from `PATH`, as `evals/diff-review-skill-rules/fixture.sh` does. Run `make install` in the binary repository before `make eval`. Otherwise the case uses the old steps.
- The eval sandbox refuses `git` (see `docs/backlog/review-skills-have-one-eval-case.md`). The case must not need `git` in the agent session. The fixture can use it.

## Definition of Done

- [ ] `review start` prints steps that sort each finding as fix, contest or escalate, and that ask only about escalated findings and kept contests — proof: `TestReviewStart` checks the new texts.
- [ ] The steps fix the agreed findings before round 4 and end with the summary of the reviewer — proof: `TestReviewStart` checks the summary step.
- [ ] After the last reviewer, `/amoniac:review` and `/amoniac:review-plan` show one final summary for all reviewers — proof: read the diff of both SKILL.md files.
- [ ] `review steps` prints the steps with the placeholders, exits 0 outside herdr, and calls no tool — proof: a new test checks the output, no `{{`, and no call in `calls.jsonl`.
- [ ] `skills/review/SKILL.md`, `skills/review-plan/SKILL.md` and README tell the new rule, also in the `description` lines. The Wrap-up template of `skills/plan/SKILL.md` and the Wrap-up of this plan say "the findings are fixed", not "the approved findings". No text says that the user approves each finding — proof: read the diff; `grep -rn approv skills README.md` finds only `skills/review-pr/SKILL.md` (the GitHub review type) `skills/brainstorm/SKILL.md` (plan mode) and `README.md` (`approval_policy=never` of codex).
- [ ] `evals/debate-sort-findings` sorts each of the five findings correctly — proof: `make eval`; each grader of the case passes in at least 2 of 3 runs.
- [ ] A real `/amoniac:review diff` asks no question for an agreed finding and shows one summary — proof: the user runs it on a small change and reads the session.
- [ ] `CHANGELOG.md` `[Unreleased]` tells the new rule and `review steps` — proof: read the diff.
- [ ] The backlog item `review-skills-have-one-eval-case` tells that the debate has a case — proof: read the diff.

## Work order

1. Binary: the new steps, `review steps`, the tests; `make vet test`; `make install`.
2. Plugin: the skills, README, CHANGELOG, the backlog item.
3. The eval case; `make eval`.
4. The real review run by the user.

## Wrap-up

- [ ] all tests pass: `make test` in the plugin; `make vet test` in the binary repository
- [ ] the linter passes: `make vet` in the binary repository
- [ ] README.md and CLAUDE.md show the new behavior or patterns, if they changed
- [ ] `/amoniac:review` of the diff is done, and the findings are fixed
- After all boxes: run `/amoniac:complete-plan`. It keeps the title, Goal and Decisions in `docs/plans/completed/` and deletes the plan.
