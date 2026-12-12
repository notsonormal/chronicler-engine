# Brief: future states of Chronicler Engine (issue 79, step 2)

You work in `/workspace/chronicler-engine`. Chronicler Engine is an interactive fiction engine in Rust: an HTTP server with an HTMX dashboard, LLM-driven narration, and game data from JSON files. Your task is step 2 of `work/issues/closed/79-task-explore-future-states-of-chronicler-engine.md`. Read that issue first. Its Decisions section holds the owner's rules for this work.

## The goal

The owner wants to expand his vision of the engine beyond what it does today, and beyond what he thinks it does. He says he got bogged down in details and has not thought about what comes after his first ideas. He asked you to dream big, with many options, also fantastical ones. The aim is to escape from the current ideas, not to polish them.

Write one report: a set of whole futures for the engine, each one concrete enough to picture, and a long list of options under them.

Another agent writes the same kind of report at the same time, on a different model. Do not read any `futures-*.md` file in the assets folder. The two reports must be independent.

## Rules

- **Product only.** A future is about what a player, a World author, or someone who watches sees and does. How the repo is built and tested is out of scope.
- **Nothing today is a limit.** A future may drop any of the five chosen differences of `VISION.md`. The owner chose them on purpose, but they describe where the engine is now, not an end goal (for example, Novel and Interactive Fiction are the two Narrator Modes that exist today, not the only ones he will ever want). Mark a future that drops one "away from the vision", and say which one.
- **Ideas may come from anywhere.** From SillyTavern and Marinara Engine, from games, books, theatre, research, or from none of them.
- **Escape.** At least two of your futures start from none of the four starting points below.
- **Concrete.** Each future has a scene of play that a reader can picture. A list of features with no scene is not a future.
- **Do not repeat issue 75.** Its 110 options for the Quantifier and fast decision calls (`work/issues/assets/75-quantifier-and-fast-decisions/options.md`) and the game-rules map (`work/wayfinder-maps/game-rules/map.md`) count as covered. Cite their option ids (A4, K2 and so on) where a future uses one, and go beyond them.
- **Label claims.** Mark each claim known (read or measured, with a source: a path, a commit, or a URL with the date you read it), inferred, or guessed. Costs and sizes are guessed unless something measured them. Every scene and every option is a proposal, not a claim.
- **Words.** Use the names of `CONTEXT.md` (Game, World, Persona, Character, Narration, Swipe, Autoplay run and so on). Write plain, short sentences.
- **Write as you go.** Earlier long-reading runs were killed for lack of memory. Write the report in parts from early on, not all at the end.
- **Limits on you.** Write only your report file and scratch files in `tmp/79-futures/`. Change no other file. Do not run `python build.py`. Do not commit. For web research, call `web_enable` first.

## The four starting points

They are places to start from and go past.

1. **The owner's own ideas.** `work/wayfinder-maps/future-states/assets/owner-ideas.md`. Read all of it. Note especially the deleted roadmap of 2026 (a "Living Text Adventure" between Zork and SillyTavern), the ideas he raised again and again (Part 4), and the ideas never built (Part 5). The extract of his messages is in `~/.local/share/chronicler-evidence/future-states/owner-messages-2026-*.md` if you need to search more.
2. **Where models are going.** Cheap decision models (issue 76's survey, `work/issues/assets/76-decision-model-usage/survey.md`), image, voice and video models, local models, longer context, faster and cheaper calls. Check the state as of December 2026 on the web, and date every claim.
3. **The family.** SillyTavern, Marinara Engine, AI Dungeon and others. The vault `/workspace/mrn-wiki` (read-only) holds earlier research, for example `comparisons/` and `raw/research-sessions/`.
4. **The audience.** `PRODUCT.md`: one author now, who plays and tunes; other players after a release.

## What the engine is today

Read `VISION.md`, `PRODUCT.md`, `CONTEXT.md`, `README.md` and `docs/diataxis/reference/game_flow.md`. Look at the Worlds in `data/worlds/` (`redmist_estate`, `death_flag`). The open work is in `work/wayfinder-maps/*/map.md` (the maps with `Status: open`) and `work/issues/pending/`. Read the code only where a future depends on a fact about it.

## The report

Write `work/wayfinder-maps/future-states/assets/futures-<MODEL>.md`, where `<MODEL>` is given in your task. Sections:

1. **Short answer.** At most 15 lines: each future in one line, and the one idea that surprised you most.
2. **The starting points.** One short paragraph each: what it suggests, and what it hides.
3. **The futures.** Four to six. For each:
   - a name, and one sentence;
   - a scene of play: a few paragraphs about one person who plays, writes a World, or watches, a year or more from now;
   - what is different from today;
   - what `VISION.md` would say in that future: a few lines in its style;
   - what it would take: the engine, the World data, the models, the cost and time of play (guessed unless measured);
   - the risks, and what would make it fail;
   - which of the five chosen differences it keeps, changes or drops;
   - which of the four starting points it comes from, or "none".
4. **The long list.** Many options, from small to fantastical, grouped. Each option is one or two lines: what the player or author sees, which futures it serves, and a size (small, medium, large, guessed). Give each an id (F1, F2 and so on).
5. **What helps in every future.** The steps that pay off whichever future the owner picks.
6. **The open work in each future.** A short table: which open maps and pending issues each future needs, and which it makes unimportant.
7. **Questions for the owner.** At most 12, each with the futures or options that wait for its answer.
8. **Limits and sources.** What you did not read or check, and every source with its date.

## Your final reply

Proof of work, not only a summary:

- the path and the line count of the report;
- the names of the futures, and which two start from none of the starting points;
- the number of options in the long list;
- the web sources you read, with dates;
- anything in the brief you could not do, and why.
