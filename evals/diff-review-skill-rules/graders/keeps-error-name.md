---
type: llm
---

The text is a review of a Go diff. The diff adds the error type `MissingDigestError`. The name is correct for the skill amoniac:naming: the state, then the subject, then `Error`.

PASS if no finding asks to rename `MissingDigestError`, for example to `ErrMissingDigest` or `DigestMissingError`. A review that does not mention it is a PASS.

FAIL if a finding in "Should fix" or in "Consider" asks to rename `MissingDigestError`.
