---
worth: yes
added: 2026-12-09
---
# the review skills have one eval case for each mode

`evals/` has one case for the plan review, `plan-review-bait-trap`, and one case for the diff review, `diff-review-skill-rules`. The debate has no case. The diff case uses only new files, because the eval sandbox refuses to run `git` (`permission denied: git`, exit 126), also with `--allow-tools "Bash(git diff:*)"`. Thus no case checks a review of changed lines in a tracked file. The evaluation method of agentskills.io (skill-creation/evaluating-skills) asks for 2-3 cases for each skill, with different prompts and at least one edge case.

The case is also not stable. On 2026-12-09, three runs with the plugin at HEAD and three runs with the Go binary each gave the score 0.867 (stddev 0.115). `goal-detail` and `removes-trap` failed in some runs. One run per change cannot show a regression. Thus `make eval` uses 3 runs.

`make eval` runs each case with and without the plugin. On 2026-12-09, the plan case gave 0.867 with the plugin and 0.933 without it: its rules are in the plan checklist of the prompt, not in the skills. Thus the plan case does not show what the skills add. The diff case gave 1.00 and 0.667. Only rules that the model does not know by itself make a difference: `reflect.DeepEqual`, a `Get` getter, `os.Getenv` in a method and a one-line wrapper passed also without the plugin.

Add cases with the same `case.yaml` and `graders/` shape. Keep a grader only when it fails without the plugin, or when it guards against a false finding. Consider a grader that asks the judge to quote evidence for a PASS.
