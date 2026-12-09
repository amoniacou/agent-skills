---
worth: yes
added: 2026-12-09
---
# the review skills have one eval case

`evals/` has one case, `plan-review-bait-trap`, for the plan review. The diff review and the debate have no case. The evaluation method of agentskills.io (skill-creation/evaluating-skills) asks for 2-3 cases for each skill, with different prompts and at least one edge case.

The case is also not stable. On 2026-12-09, three runs with the plugin at HEAD and three runs with the Go binary each gave the score 0.867 (stddev 0.115). `goal-detail` and `removes-trap` failed in some runs. One run per change cannot show a regression. Thus `make eval` uses 3 runs.

Add cases with the same `case.yaml` and `graders/` shape. Consider a baseline arm (`--ablation with-without`) to show what the skill adds, and a grader that asks the judge to quote evidence for a PASS.
