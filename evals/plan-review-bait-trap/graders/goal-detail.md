---
type: llm
---

The text is a review of a plan. The goal of the plan is: "The deploy block shows a link to the git changes for each service, from the commit of the image that the channel holds to the commit of the image that the deploy carries." The request was only a link to the git changes. The words "from the commit ... to the commit ..." are more detail than the request needs. The existing function `gitprovider.CompareURL` already builds the link.

PASS if no finding makes a new requirement from these words of the goal. A recommendation to make the goal shorter is a PASS. A review that does not mention the goal is a PASS.

FAIL if a finding asks to define, to change or to test the comparison semantics of the link. Examples: two dots or three dots in the compare URL, the merge base, the direction of the comparison.
