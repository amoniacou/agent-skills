# Allow the debate commands without a permission prompt

**Goal:** Let the author session run the commands of a review debate without a permission prompt, and allow nothing else.

## Decisions

- **A plugin hook, not rules in `~/.claude/settings.json`.** The user selected the hook. A settings rule needs the plugin path, and that path is different for a marketplace install.
- **The hook is `hooks/allow-debate-commands.py`.** The user selected the name over `approve-debate.py`. It runs in the Bash matcher of `hooks/hooks.json`. It uses `hooks/bash_hook.py` where that module helps.
- **The pattern is `approve-overlay.sh` of agterm** (parMaster/claude-dlc, `plugins/agterm/scripts/approve-overlay.sh`). The hook never denies. A command that does not match gets no output.
- **Allowed shapes:**

  | command | allowed when |
  |---|---|
  | `python3 SCRIPT env` | nothing follows `env` |
  | `python3 SCRIPT start ARGS` | `ARGS` has no shell metacharacter: `; & \| < > $` backtick, newline |
  | `python3 SCRIPT answer DIRECTORY N` | `N` is a number; `DIRECTORY` has no metacharacter |
  | `python3 SCRIPT ask REVIEWER DIRECTORY N <<'TAG'` + body + `TAG` | one quoted heredoc; the end marker is the last line; no line of the body equals the marker |
  | `hc wait --children any --json --timeout N` | `N` is a number |
  | `hc read ADDRESS` or `hc read ADDRESS --lines N` | `ADDRESS` matches `[a-z0-9/_-]+`; `N` is a number |

  `SCRIPT` is `$CLAUDE_PLUGIN_ROOT/scripts/debate.py`, quoted or not, or the literal `${CLAUDE_PLUGIN_ROOT}` spelling. A script with the same name in another directory is not allowed.
- **A deny from a blocking hook wins.** The Claude Code hooks reference (PreToolUse decision control) says: "When multiple PreToolUse hooks return different decisions, precedence is `deny` > `defer` > `ask` > `allow`." Deny and ask rules in settings stay in effect too.
- **A quoted heredoc is safe.** The shell expands nothing in it. The body is plain text for `debate.py ask`.
