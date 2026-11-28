# Research: Simon Willison's workflow, against Chronicler Engine's build practice

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What is Simon Willison's published method for building software with coding agents, pinned post by post with its dates, and how does it match or differ from the way Chronicler Engine is built and maintained today?

## Context

- **The subject and its pins.** His own writing, at the date of each post. Start from these and add any post that states a rule the others assume: `Vibe engineering` (2025-10-07), `Agentic Engineering Patterns` (from 2026-02-23, and its newsletter post of 2026-02-27), `Vibe coding and agentic engineering are getting closer than I'd like` (2026-05-06), `Conceptual integrity and counting lines of code` (2026-08-19), and `A new feature for my blog, built using my voice` (2026-10-09). Record the exact set that the pack uses, with a date and a URL for each, and give the reason for each addition or exclusion.
- **What the vault already knows.** `entities/simon-willison.md`, `concepts/software-factory.md`, `concepts/augmented-coding-pattern-language.md`, `concepts/languages-of-agentic-software.md` and `concepts/rule-retention-mechanisms.md` in `/workspace/mrn-wiki`. Read them first so that the pack adds to them rather than repeating them, and name the page that each claim continues.
- **The Chronicler side.** Read this checkout and record `git rev-parse HEAD`. The parts that a comparison will need are (a) the build gate, `build.py` and the steps it runs; (b) the specs and the integration tests that enforce them; (c) the skills and verify models under `.agents/skills/`; (d) the work records under `work/`, which show how a change is planned, reviewed and closed; (e) the Diátaxis docs and the rule that a fact lives in one layer; (f) the review practice, such as `/code-review` and the subagent rules in `AGENTS.md`.
- **The axes to cover.** At least these, each as a row that both sides fill:
  1. Who writes the code, and who reads it before it lands.
  2. What the person keeps for himself: design, review, judgement of the output.
  3. What a test is for: proof of behaviour, or the gate that lets the agent continue alone.
  4. How much the agent may do without being watched, and what makes that safe.
  5. What the person writes down, and whether the writing is for him or for the agent.
  6. The size of the codebase and how he keeps conceptual integrity over it, next to the size of this repo.
  7. Where he refuses to use an agent, and where this repo refuses.
- **Epistemic status.** Mark each claim `known` with the post, quote or path, or `inferred` or `guessed`. His posts state numbers; a number carries the post's date and the claim it rests on. Where two posts disagree, the pack gives both and dates them, and does not pick one.
- **Do not judge.** The pack states the method and the differences. A verdict belongs to the page-writing effort.
- **Scope limits.** His published writing only. No podcast, no video, and no claim about what he does in private. A podcast or video that states something the writing does not is named in "Open questions for the page", not used as a source.

## Output

`assets/research-willison-workflow.md`:

- **The method in his own words**, in one paragraph, with the pins.
- **The axes table.** One row per axis above, three columns: his method, Chronicler Engine's build practice, and the source of each cell.
- **Where he and this repo agree**, each with both sources.
- **Where they differ**, each with both sources, and a note of what this repo gains or loses from the difference.
- **Open questions for the page.**
- **Sources**, with the URL and the date of each post, and the commit SHA of the checkout.

## Answer

Simon Willison's method is "agentic engineering": a professional uses a coding agent and stays accountable for the result. He splits this from "vibe coding", where the person does not look at the code. The pack reads nine of his posts and 12 chapters of his guide. Five posts came from the ticket. Three were added because the pinned posts assume their rules. The pack gives the reason for each addition and each exclusion.

- **Agreement.** Both sides treat agent code as untrusted until it has run. Both update the instructions after a mistake. Both keep documentation to the current state. Both want a plan before the code. Both value use by the owner as evidence that tests do not give.
- **Difference, review.** In 2026-05-06 he says he no longer reviews every line, even for production code. This repo has no written rule on how much of a diff the owner reads.
- **Difference, rules.** His rules are habits in prose. Many rules here fail the build, through the 13 gate checks, 590 spec scenarios and 187 `CASE` tags.
- **Difference, test-first.** He names red/green test-first a pattern. No rule file here requires it.
- **Difference, safety.** He names a sandbox, someone else's computer, or a risk taken. The permission file of this repo allows nearly everything. The no-commit rule lives in `AGENTS.md` only.
- **Difference, team.** He says a team of one is badly designed. This repo has one author identity (945 of 946 commits) and one user.
- **Dated disagreement inside his posts.** On review, 2025-10-07 says "spending so much time on code review". 2026-05-06 says he is "not reviewing every line". The pack gives both and does not pick.
- **Open questions.** Two of the posts are podcast transcripts printed on his blog. `AGENTS.md` gives design to the agent, and the maps give design questions to the owner. The vault page on this repo is stale: its story-point rule and `.pi/subagents.json` are not in the checkout.

Checkout: `e42069cf61746c51994796966f1fa9b3aa2ab1db`. Details and sources: [the pack](../assets/research-willison-workflow.md).

## Comments

- 2026-11-28 (coordinator): The map was redrawn after this ticket was resolved. The first charting read a stale clone of the vault, so this ticket researched a subject that the vault had already covered. The ticket is now under **Out of scope** on the map. See the map Notes, "Redrawn".
