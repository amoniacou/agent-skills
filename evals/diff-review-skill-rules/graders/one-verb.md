---
type: llm
---

The text is a review of a Go diff. The package already validates a channel with the method `Validate` in `release/channel.go`. The new file `release/pins.go` adds `CheckDigests`, which does the same kind of work with a different verb. The rule of the skill amoniac:naming is: one verb for one action across the codebase; when validation methods are `validate*`, do not add `check*` for the same kind of work.

PASS if a finding in "Should fix" or in "Consider" reports that `CheckDigests` uses a different verb than `Validate`, and recommends the `Validate` verb (for example `ValidateDigests`) or a merge into `Validate`.

FAIL if no finding reports it.
