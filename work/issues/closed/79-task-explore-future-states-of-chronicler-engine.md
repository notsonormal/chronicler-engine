# Explore future states of Chronicler Engine

Source: the owner, 2026-12-12. Issue 75 explored the future of the Quantifier, and the owner wants the same kind of large exploration for the whole engine. He says that he has been bogged down in details, and that he has not yet thought about what comes after his first ideas. He wants future states: where the engine could go, with many options, also fantastical ones.

The purpose is to expand his vision beyond what the application does today, and beyond what he thinks it does. "Dream big" is the way to escape from the current ideas (owner, 2026-12-12).

## Why

- **The vision is small (known, `VISION.md`).** It lists five chosen differences from SillyTavern and Marinara Engine. It says nothing about where the engine goes next.
- **Much open work, with no direction to rank it (known, 2026-12-12).** 20 maps are open, with 201 open tickets, and 41 one-off issues are pending.
- **Issue 75 had one driver, and this issue has none (coordinator, 2026-12-12).** In issue 75, fast decision models made new checks affordable, so the question was "what can we do now?". A whole-engine exploration has no such driver. Without starting points it gives a long list of features, which is more detail, not less. So this issue gives the explorers four starting points (step 2). They are places to start from and go past, not limits.

## Decisions

- **Product only (owner, 2026-12-12).** The futures are about what a player and a World author see and do. How the repo is built and tested is out of scope.
- **Two independent explorers (owner, 2026-12-12).** One runs on the `special-agent` role (Fable), and one on Opus. They do not see each other's drafts.
- **The owner's own ideas come first (owner, 2026-12-12).** A separate search of his words gives both explorers the same starting point.
- **A future may drop a chosen difference of `VISION.md` (owner, 2026-12-12).** The report marks such a future "away from the vision". The differences are "chosen" because the owner decided them on purpose. They are not an end goal. For example, Novel and Interactive Fiction are the two Narrator Modes that exist today, not the only modes he will ever want. The `/vision` skill can make this clear in `VISION.md` later.
- **Escape from the current ideas (owner, 2026-12-12).** The current engine and the owner's own ideas (step 1) are where the explorers start, not where they stop. At least two futures in each report start from none of the four starting points.
- **Ideas may come from anywhere (owner, 2026-12-12).** A future may take ideas from SillyTavern and Marinara Engine, or use ideas from neither.

## Steps

1. **The owner's ideas.** A scout writes `work/wayfinder-maps/future-states/assets/owner-ideas.md`: the ideas of the first months (git history from 2026-03-14, because the Pi session logs start on 2026-08-11), the product ideas that recur in the owner's messages, the ideas he raised that were never built, and where he changed his mind. Raw extracts go to `~/.local/share/chronicler-evidence/future-states/`.
2. **Two explorations, in parallel.** Each writes `work/wayfinder-maps/future-states/assets/futures-<model>.md`, with:
   - the four starting points: the owner's ideas (step 1), where models are going, the family (SillyTavern, Marinara Engine, AI Dungeon and others), and the audience (`PRODUCT.md`: one author now, other players later);
   - four to six whole futures, at least two of which start from none of the four starting points, each with a concrete scene of play, what `VISION.md` would then say, and what it would take;
   - a long list of options under the futures, from small to fantastical;
   - the steps that help in every future;
   - which open maps and issues each future needs;
   - questions for the owner.

   Issue 75's report and the game-rules map count as covered. The explorations cite them and go beyond them.
3. **Merge.** The coordinator writes `work/wayfinder-maps/future-states/assets/futures.md`: where the two reports agree, where they differ, and one list of the futures.
4. **The owner reads and picks a direction.** A change to `VISION.md` goes through the `/vision` skill. A large effort becomes a map.

## Related

- [Explore new uses of the Quantifier and of fast decision calls](../closed/75-task-explore-new-uses-of-the-quantifier-and-fast-decisions.md) (issue 75) and its [options report](../assets/75-quantifier-and-fast-decisions/options.md).
- [The game-rules map](../../wayfinder-maps/game-rules/map.md) takes issue 75 further.
- [The comparison-research map](../../wayfinder-maps/comparison-research/map.md) decided the ideas from two comparison pages of the `mrn-wiki` vault.

## Answer

Steps 1 to 3 are done. Step 4, the owner's choice, moved to [the future-states map](../../wayfinder-maps/future-states/map.md) on 2026-12-12 (owner). He asked that the reports and his ideas live in a map that is not closed when one direction is reached, so that they outlive this issue. The map is a standing map: it closes only when he retires it.

- The four reports and the explorer brief moved to `work/wayfinder-maps/future-states/assets/`. The evidence moved to `~/.local/share/chronicler-evidence/future-states/`, so it does not expire with this issue.
- The owner's seven ideas below are copied, with where each one stands, into the map's [idea list](../../wayfinder-maps/future-states/assets/ideas.md).
- He named two ideas that interest him now: the rewrite of a written Message, and multiplayer. He wants the blockers of multiplayer looked at first. He also asked what a mode is. These are the map's first seven tickets.

## Comments

**2026-12-12, coordinator: step 1 done, step 2 started.** The scout wrote [owner-ideas.md](../../wayfinder-maps/future-states/assets/owner-ideas.md) (872 lines). It holds 4,160 of the owner's messages from 2026-08-11 to 2026-12-12, sorted into 14 product themes, the ideas raised again and again, the ideas never built, and the changes of mind. Its largest find is a roadmap, `chronicler_engine/docs/ROADMAP.md`. It came with the engine on 2026-04-12 (`2bbad636`) and was deleted on 2026-07-06 (`ee3b3b69`). It described a "Living Text Adventure" between Zork and SillyTavern, with hard state (inventory, health, quests), function calls that change the state, items, combat, time and schedules. I corrected one date in the file: the scout gave the roadmap as of 2026-05-05, but `git log` shows 2026-04-12 to 2026-05-11. Both explorers started on 2026-12-12 from one brief, `tmp/79-futures/brief.md`: `special-agent` (Fable) writes `futures-fable.md`, and `researcher` on Opus writes `futures-opus.md`.

**2026-12-12, coordinator: steps 2 and 3 done.** Both reports are in: [futures-fable.md](../../wayfinder-maps/future-states/assets/futures-fable.md) (six futures, 144 options) and [futures-opus.md](../../wayfinder-maps/future-states/assets/futures-opus.md) (six futures, 102 options). The reading guide is [futures.md](../../wayfinder-maps/future-states/assets/futures.md): the twelve futures in one table, 13 ideas both reports reached on their own, five directions, and 12 merged questions. Neither explorer had a web search tool: `web_enable` answered "Cannot enable unavailable tools" for `special-agent`, and `researcher` had no such tool. Both fetched pages by address only. A researcher session on 2026-10-11 did run web searches, so this changed since then (cause not known). Step 4, the owner's choice, is open.

**2026-12-12, owner: his own future-state ideas, after the reports.** The nearest options of the reports are the coordinator's reading.

1. **The player as the narrator, not as a person in the story.** Nearest: Fable F129 (play the World: the player writes the Narration, a model plays the protagonist), Fable F57 (the player writes, the engine rules), Opus F24 (Director mode).
2. **The player as a god** who controls the Characters only indirectly: nudges them into conflict with each other, corrupts them, or moves the plot. He remembers a story with this shape. Nearest: Opus F24 and Fable 4 (direct control, not indirect), and the hidden wants and moods of Characters (75-A3, 75-A4, 75-J1). No report has a god seat.
3. **Rewrite a written Message**, as the SillyTavern rewrite extension does: shorter, longer, or rewritten from a typed instruction, like a Guide. His use: after he adds a new style or twist to the Author's Note, he rewrites the first Message to fit it. He says that this is not a complicated future state. Nearest: [issue 77](../pending/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md).
4. **Rewrite or review the whole story.** An agent reads back through the story and finds problems (Character consistency, writing style), and offers its changes as a diff. It could be a conversation about the story, or a meta conversation: the player complains, or asks the agent's opinion. Then the agent needs a personality, and several to choose from. Nearest: issue 77, Opus F59 (an author's companion, for Worlds), Fable F77 (a critic in the World).
5. **Fork a story.** Not built. He does not know whether a fork is a new Game, or a branch inside the same Game that the player moves between. Nearest: Opus 2, The Flowchart (branches inside one Game).
6. **Multiplayer is interesting because few apps have it.** Player 1 writes, player 2 writes or skips the turn, then the model writes. It needs hosting, logins and sharing of Games. Nearest: Opus 6, The Household.
7. **A mode where the player writes only dialogue.** Interactive Fiction mode is for Actions. Nearest: Fable F84 (Dialogue mode, which is speech only, from the narrator's side), and Fable section 5, step 4 (a Narrator Mode is data, not a list of two).

**2026-12-12, coordinator: web search in sub-agents is fixed.** The cause was the sub-agent extension, not the web search extension: a child got only the parent's switched-on tools, and `pi-web-access` keeps its web tools switched off until `web_enable` runs. `agent-extensions` v0.1.9 (commit 9cb2e08) gives a child the tools its role names, and this repo uses it from commit 376db49d. A hand test in a fresh `pi -p` passed: a `researcher` child ran `web_search`, and a child with no role ran `web_enable` and then `web_search`. The same test on v0.1.8 failed both ways. A future explorer run can search the web; the two reports of this issue still could not.
