import json
import os
import subprocess

HOOK = os.path.join(os.path.dirname(os.path.abspath(__file__)), "block-gh-writes.py")

ALLOW = "allow"
DENY = "deny"

CASES = [
    (DENY, "gh pr review 177 --request-changes --body-file /tmp/review.md"),
    (DENY, "gh pr review 177 --approve"),
    (DENY, "gh pr comment 177 --body 'looks good'"),
    (DENY, "gh pr merge 177 --squash"),
    (DENY, "gh pr close 177"),
    (DENY, "gh pr edit 177 --add-label bug"),
    (DENY, "gh pr create --fill"),
    (DENY, "gh issue comment 12 --body x"),
    (DENY, "gh issue close 12"),
    (DENY, "gh api repos/o/r/issues/1/comments -f body='Hi'"),
    (DENY, "gh api repos/o/r/pulls/1/reviews --input review.json"),
    (DENY, "gh api repos/o/r/pulls/1/reviews -F event=COMMENT"),
    (DENY, "gh api repos/o/r/pulls/1/reviews --raw-field=body=x"),
    (DENY, "gh api -X POST repos/o/r/pulls/1/reviews"),
    (DENY, "gh api --method=PATCH repos/o/r/pulls/1"),
    (DENY, "gh api -XDELETE repos/o/r/issues/comments/5"),
    (DENY, "gh api graphql -f query='mutation { addComment(input: {}) { clientMutationId } }'"),
    (DENY, "GH_REPO=o/r gh pr review 1 --comment -b x"),
    (DENY, "bash -c 'gh pr review 1 --approve'"),
    (DENY, "gh pr view 1 && gh pr review 1 --approve"),
    (DENY, "/usr/bin/gh pr merge 1"),
    (ALLOW, "gh pr view 177 --repo o/r --json title,body"),
    (ALLOW, "gh pr diff 177 --repo o/r"),
    (ALLOW, "gh pr checks 177"),
    (ALLOW, "gh pr list --state open"),
    (ALLOW, "gh issue view 12"),
    (ALLOW, "gh api repos/o/r/pulls/1/comments"),
    (ALLOW, "gh api -X GET search/issues -f q='repo:o/r is:open'"),
    (ALLOW, "gh api graphql -f query='query { viewer { login } }'"),
    (ALLOW, "gh search prs --owner o 'spec 150'"),
    (ALLOW, "gh run view 5"),
    (ALLOW, "echo 'gh pr review 1'"),
    (ALLOW, "ls -la"),
]


def verdict(command):
    payload = json.dumps({"tool_name": "Bash", "tool_input": {"command": command}})
    out = subprocess.run(["python3", HOOK], input=payload, capture_output=True, text=True).stdout.strip()
    if not out:
        return ALLOW, ""
    parsed = json.loads(out)["hookSpecificOutput"]
    return parsed["permissionDecision"], parsed["permissionDecisionReason"]


failures = 0
for expected, command in CASES:
    got, reason = verdict(command)
    ok = got == expected
    failures += 0 if ok else 1
    print(f"{'ok  ' if ok else 'FAIL'} [{expected:5}] {command[:72]}")
    if not ok:
        print(f"       got={got} {reason[:80]}")

print()
print(f"{len(CASES) - failures}/{len(CASES)} passed")
raise SystemExit(1 if failures else 0)
