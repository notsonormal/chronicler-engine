# Give the reviewer, strong-reviewer and scout sub-agents their session tools

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Why do sub-agents of the roles that list `session_list`, `session_search` and `session_read` start without them, though agent-extensions v0.1.12 was to give sub-agents the session tools (`a922c8af`, `f731b06a`)?

## Context

Source: `/retro` 2026-12-17 of the character-and-persona-editor integration session (`01a284c7-a900-707f-8198-7f3984f4eb29`), branch `character-and-persona-editor/integration`.

- **known** Each `reviewer` and `strong-reviewer` answer in the session ended with: "Role "reviewer" names tools this session has not registered, so the sub-agent does not have them: session_list, session_search, session_read." (five reviews, 2026-12-17).
- **known** `.pi/agents/reviewer.md:5`, `strong-reviewer.md:5`, `scout.md:5` and `researcher.md:5` list the three tools.
- **known** The test `.pi/git/github.com/notsonormal/agent-extensions/pi/extensions/pi-inline-subagents/index.test.ts:254` expects the extension at `~/.pi/agent/npm/node_modules/pi-session-search/dist/index.js`. On `wsl`, `~/.pi/agent/settings.json:20` also loads `/home/moridin84/projects/pi-session-search` (a local path).
- **guessed** The sub-agent looks the tools up by the npm path only, and this machine registers them from the local path.

## Done when

1. A `reviewer` sub-agent started on `wsl` can call `session_list`, and its answer has no "names tools this session has not registered" line.
2. The cause is named in the ticket's Answer, with the fix in agent-extensions or in the machine settings.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The warning was in the sub-agent results of each day from 2026-12-12 to 2026-12-17, and in none since. The cause was not named. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
