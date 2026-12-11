---
name: setup-review
description: Prepare /amoniac:review in herdr - let codex send its notice from its sandbox
---

# Set up the review debate

A codex reviewer of `/amoniac:review` replies with `hc send`, and the sandbox of codex refuses the socket of `hc`. A rule in `~/.codex/rules/default.rules` lets only this command run outside the sandbox.

Ask before the write. Never remove or change other lines or files of the user.

## The codex rule

1. Get the two rule lines: use the `amoniac:review` skill with the argument `codex-rules`.

   On exit 3, tell the user to run this skill inside herdr. Stop. On exit 2, show the `debate:` line. Stop.
2. Read `~/.codex/rules/default.rules`. The file can be missing. If the file has the two lines already, go to the end.
3. Show the two lines to the user. Tell the user that the rule applies to all codex sessions, not only to the reviewer, and that `hc send` can type into each terminal of the user. Ask with AskUserQuestion if you can add the lines.
4. If the user agrees, add only the missing lines at the end of the file. Keep all other lines. If the file is missing, create it with the two lines.

## End

- If nothing was written, tell the user that the review is set up.
- If the codex rule changed, tell the user to start again each running codex session, because codex reads the rules when it starts.
- Tell the user to start codex in herdr with `codex --no-daemon`.
