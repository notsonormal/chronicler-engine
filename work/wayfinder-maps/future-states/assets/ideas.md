# The idea list of the future-states map

This file is the index of every future-state idea of [the future-states map](../map.md). It holds the owner's own ideas in full, and it points into the reports for the rest. Nothing here is a decision. An idea leaves the list only with a dated line under "Set aside" that says why.

## The owner's ideas after the reports (2026-12-12)

The owner gave these ideas after he read the reports. They were first recorded in issue 79. "Nearest" is the coordinator's reading of the reports, not the owner's.

1. **The player as the narrator, not as a person in the story.** Nearest: Fable F129 (play the World: the player writes the Narration, and a model plays the protagonist), Fable F57 (the player writes, and the engine rules), Opus F24 (Director mode).
   Stands: fog, under "The player's seat".
2. **The player as a god** who controls the Characters only indirectly: he nudges them into conflict with each other, corrupts them, or moves the plot. He remembers a story with this shape. Nearest: Opus F24 and Fable future 4 (direct control, not indirect), and the hidden wants and moods of Characters in issue 75 (75-A3, 75-A4, 75-J1). No report has a god seat.
   Stands: fog, under "The player's seat".
3. **Rewrite a written Message**, as the SillyTavern rewrite extension does: shorter, longer, or rewritten from a typed instruction, like a Guided Generation. His use: after he adds a new style or twist to the Author's Note, he rewrites the first Message to fit it. He says that this is not a complicated future state. Nearest: [issue 77](../../../issues/closed/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md) (an agent that corrects a Narration).
   Stands: decided in ticket [02](../issues/02-decide-how-the-player-rewrites-a-message.md), and being built in [the rewrite map](../../rewrite/map.md) (2026-12-12).
4. **Rewrite or review the whole story.** An agent reads back through the story, finds problems (Character consistency, writing style), and offers its changes as a diff. It could be a conversation about the story, or a meta conversation: the player complains, or asks the agent's opinion. Then the agent needs a personality, and several to choose from. Nearest: issue 77, Opus F59 (an author's companion, for Worlds), Fable F77 (a critic in the World).
   Stands: fog, under "Work on the whole story as text". The Rewrite panel of [the rewrite map](../../rewrite/map.md) is meant as its first step (owner, 2026-12-12).
5. **Fork a story.** Not built. He does not know whether a fork is a new Game, or a branch inside the same Game that the player moves between. Nearest: Opus future 2, The Flowchart (branches inside one Game). The engine already keeps a state for each Swipe; one rule refuses a swipe switch on a Message that is not the last (`docs/specs/swipe_switch.md`, Scenario 36.6, as of 2026-12-12).
   Stands: fog, under "Forks".
6. **Multiplayer is interesting because few apps have it.** Player 1 writes, player 2 writes or skips the turn, then the model writes. It needs hosting, logins and sharing of Games. Later the same day he named what blocks it: hosting, many Games running at once, and a way to invite someone into a Game. He does not know whether it needs logins. He wants to look at the blockers first, to see what is missing. Nearest: Opus future 6, The Household; [issue 01](../../../issues/pending/01-per-tab-games.md) (two Games in two browser tabs).
   Stands: tickets [03](../issues/03-research-what-stops-two-people-playing-one-game.md), [04](../issues/04-research-how-other-apps-share-a-story.md) and [05](../issues/05-decide-the-first-shape-of-multiplayer.md). The owner is interested (2026-12-12).
7. **A mode where the player writes only dialogue.** Interactive Fiction mode is for Actions. Nearest: Fable F84 (Dialogue mode, which is speech only, from the narrator's side), and Fable section 5, step 4 (a Narrator Mode is data, not a list of two). Later the same day he said that he is not interested in new modes as a topic. He worries about over-engineering, and about how far a model can be controlled in each mode. His questions: does a dialogue-only mode make sense, or is it Interactive Fiction? Which other modes would be useful? What is a mode at all, since the narrator is a mode too?
   Stands: tickets [06](../issues/06-research-what-works-as-a-mode-today.md) and [07](../issues/07-decide-what-a-mode-is.md).
8. **An agent that corrects a Narration after it is written** (2026-12-12, in passing, while he answered the questions of issue 75). The agent fixes one fault, such as a slip of person or tense, or a Character who should not be present, and keeps the rest of the Narration. The owner did not ask for it. Nearest: ideas 3 and 4 above, and the checks of group C in [the options report](../../../issues/assets/75-quantifier-and-fast-decisions/options.md), which count a fault, mark the Message, tell the narrator, or redo the text as a new Swipe, but never edit the written text.
   Stands: fog. Merged here from [issue 77](../../../issues/closed/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md) on 2026-12-15 (owner decision), and the issue is closed. The Rewrite panel of [the rewrite map](../../rewrite/map.md) covers the edit that the player drives, not an automatic corrector. A corrector needs a fault detector, and [prompt evals](../../_closed/prompt-evals/map.md) shows that detectors work only in part (its tickets 01 and 02 count the faults and measure who can detect them). The game-rules map leaves it out of scope, because it is about story quality, not rules.

## The reports

- [futures.md](futures.md): the reading guide. Start with its table of twelve futures and its five directions: a Game that lasts, a new shape of play, other people in the room, away from the desk, and Worlds for others.
- The 13 ideas both reports reached independently, the steps that help in every future, and the 12 questions for the owner: all in [futures.md](futures.md).
- The long option lists: [futures-fable.md](futures-fable.md) (F1 to F144) and [futures-opus.md](futures-opus.md) (F1 to F102). Cite them as "Fable F12" and "Opus F12".
- [owner-ideas.md](owner-ideas.md): the owner's product ideas from his messages and from git, with the deleted roadmap of 2026-04 (a "Living Text Adventure" with inventory, items, combat, a world clock and long-term memory).

## Also in other work

- Issue 75's 110 options ([options.md](../../../issues/assets/75-quantifier-and-fast-decisions/options.md), cited as "75-A4") go on in [the game-rules map](../../game-rules/map.md).

## Set aside

None yet.
