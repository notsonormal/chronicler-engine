# List every candidate idea, with no filter

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Which practices, techniques and ideas do the Willison and VibeStack sources hold that Chronicler could take, and who dropped each one on the way to the four research tickets?

## Context

The ideas reached tickets 03 to 06 through three filters, and each filter dropped ideas:

1. **The wiki pages.** The full Willison report compares 22 practices in its cross-reference table, and its section on verification techniques names more. The page kept 8 under "What transfers". The VibeStack page kept 4 under "Take", and put the rest under "Leave" or "Not checked".
2. **The coordinator.** The tickets were made from each page's "take" list only. The "do not copy" and "Leave" lists went out of scope without the owner's say. The game pages were never opened, though how Willison builds his games is what the owner asked about.
3. **The researchers.** They answered only the ideas listed in their tickets. Extra findings, such as the nine differences and nine open questions of [the first VibeStack pack](../assets/research-vibestack.md), reached no ticket.

The owner picks from this list which ideas get research or a decision. So this ticket must not rank, judge or drop anything. A practice that Chronicler already does, or does better, is still listed, with a note that says so.

### Sources (read every one in full)

The vault is `/workspace/mrn-wiki`, read-only, at commit `4c2376b`.

- Willison research session: `raw/research-sessions/2026-11-27-willison-dev-workflow/`. Read `report.md` (1054 lines) in full, the five `axis-*.md` files, `_synthesis.md`, `plan-willison-workflow-vs-chronicler.md` and `willison-workflow-vs-chronicler-verification.md`. Use `html/` and `txt/` only to check a quote.
- Willison wiki pages: `comparisons/chronicler-engine-vs-willison-workflow.md`, `concepts/vibe-game-development.md`, `concepts/llm-inflection-points-willison.md`, `entities/battle-drones.md`, `entities/raccoon-heist.md`, `entities/showboat.md`, `entities/simon-willison.md`, `queries/willison-fable-5-2-productivity-check.md`.
- Willison raw articles: `raw/articles/simonwillison-*.md`, nine files, including Moonlight Mayhem, Mysterious Beeps and Showboat and Rodney.
- VibeStack: `comparisons/chronicler-engine-vs-vibestack.md` (including its "Leave", "Penner's laws in Rust" and "Not checked" sections), `entities/vibestack.md`, `raw/articles/lalalune-vibestack-2026-11-28.md`, `raw/articles/x-shawmakesmagic-robertpenner-vibestack-2026-11-27.md`, and every file in `raw/research-sessions/2026-11-28-vibestack/`, including `skills/`.
- This map: all six packs in `../assets/research-*.md`, and tickets 01 to 06 with their answers.

## Output

`../assets/candidate-ideas.md`. It starts with the commits read and a count of ideas per source group and per "dropped by" value. Then one table per theme, for example review, tests, specs and models, game development and playtesting, agent instructions and skills, git and commits, tools, permissions and safety. The themes are in no order of value. Columns:

| Column | Content |
|---|---|
| # | A stable id, such as `W-14` for Willison or `V-3` for VibeStack |
| Idea | What the practice is, in one or two plain sentences, with enough detail that the owner can judge it without opening the source |
| Source | Each source path with a line number or section, and the original wording quoted where it is short |
| Chronicler today | Only what a source already says, with its commit (`4baba0a`, `aa715e6` or other). Write "not checked" when no source says. Do not research this column |
| Dropped by | `ticket NN` when a research ticket covered it; otherwise `page`, `coordinator` or `researcher`, and where |
| Stated reason | The reason given where it was dropped, quoted with its path, or "none stated" |

Rules:

- List every distinct practice, technique, tool or claim of method. When in doubt, list it. Merge two entries only when they are the same idea, and then keep every source.
- Include the ideas that the pages rated low fit, the ones Chronicler already does better, and the ones that sound out of scope, with their stated reason. The owner judges them, not this ticket.
- Every row names a source. Do not add ideas from memory or from other reading.
- End with "Sources not fully read", listing any source or part you skipped and why. Leave it empty if you read everything.

## Answer

[The list](../assets/candidate-ideas.md) holds 191 candidate ideas: 102 from Willison and 89 from VibeStack.
It is grouped into 11 themes and ranks nothing.
Each row names its source, what a source says about Chronicler today, and where the idea left the path to a decision.
Only 17 ideas reached a research ticket of this map: 5 in ticket 03, 6 in ticket 04, 1 in ticket 05 and 5 in ticket 06.
111 ideas are in the sources the two wiki pages were built from, but the pages do not name them.
49 more were named outside the take lists, or sit in vault pages and raw articles that no ticket opened.
14 are extras that the research packs named and no ticket took up.
The largest gaps are VibeStack's agent rules, test rules and tooling, and Willison's prompting, playtesting and evidence habits.
The vault stayed at `4c2376b`, because `git fetch` did not move `origin/main`.
Every listed source was read in full, except the parts named under "Sources not fully read" in the list.
The ticket names nine `simonwillison-*` raw articles, but the vault holds eight, and all eight were read.
