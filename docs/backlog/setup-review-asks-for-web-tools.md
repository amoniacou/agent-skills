---
worth: yes
where: skills/review/assets/templates/amoniac-review-claude.md:4
added: 2026-12-02
---
# setup-review asks the user for the web tools of the reviewer

The plan reviewer must open the source of each fact in the plan. The claude template allows only a fixed set of web tools: `WebFetch`, `WebSearch`, `firecrawl scrape`, `firecrawl search` and `mcp__claude_ai_Firecrawl__*`. Each user has different services, for example Exa, Tavily, Jina, Context7 or Brave.

One rule cannot allow all of them. Claude Code skips an allow rule such as `"mcp__*"` (https://code.claude.com/docs/en/permissions). Each service needs its own rule: `"mcp__<server>__*"` for an MCP server, `"Bash(<cli> <subcommand>:*)"` for a CLI.

A changed copy of the template stops `/amoniac:review`, because `debate.py` compares it with the shipped text. Thus, `/amoniac:setup-review` must ask the user for the extra tools and keep them outside the template. `debate.py` then adds them to the reviewer command.
