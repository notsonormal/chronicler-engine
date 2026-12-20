# Task: the demo check

Type: task (AFK)
Status: open
Blocked by: [27](27-build-options-read-the-narrators-story.md), [28](28-build-the-objective-block-says-that-it-is-a-plan.md), [29](29-task-jake-knows-no-one-at-the-mall.md), [30](30-build-blind-playtests-with-options-on.md)

## Question

Before the owner shows The PK Girl, do the Options fit the scene? Run one blind playtest with Options on from the mall, and review it. Report what a person sees in the first part of the story. The owner wants to show a stable, playable game by 2026-12-22 (owner, 2026-12-19). Options are to be on, because they show Chronicler best as an interactive fiction game (owner, 2026-12-20). The demo does not need to reach a given part of the story: the person who plays it steers (owner, 2026-12-20).

## Context

- **The faults to look for (known, 2026-12-20).** Options ran ahead of the story twice in the owner's Game: the ride to Langston Bridge during the kidnapping, then the bar and the grey building while the player still stood in the ice cream parlor. Options also greeted Monika as a friend when she was a stranger. The evidence is in `~/.local/share/chronicler-evidence/new-worlds/owner-play-2026-12-20/`.
- **What changes before this check.** [Ticket 27](27-build-options-read-the-narrators-story.md): Options read the narrator's story. [Ticket 28](28-build-the-objective-block-says-that-it-is-a-plan.md): the `<Objective>` block says that it is a plan. [Ticket 29](29-task-jake-knows-no-one-at-the-mall.md): the mall's opening says that Jake knows nobody. [Ticket 30](30-build-blind-playtests-with-options-on.md): a blind run can show and pick Options.
- **A known fault outside these tickets.** At Message 4 of the owner's Game, the narrator put a woman in Laurie's dress on the fountain bench, and the Quantifier marked her as Monika. The review notes any such case, but this check does not fix it.
- **The rule of 19 December (reworded 2026-12-20).** This run is the check that the demo build needs. It is not a loop of quick fixes: a fault that it finds goes into the report, and the owner decides what follows.

## The task

1. Start a probe server from `main` with tickets 27 to 30 merged, on its own port and a new database, never the dashboard's.
2. Run one blind playtest of 15 Cycles from the Scenario `an_evening_at_the_mall`, in the Socialiser style, with Options on. Use a copy of a PK Girl setup with `options_always_on` true and its own `out` folder under `~/.local/share/chronicler-evidence/new-worlds/demo-check/`. It costs about $0.10 (inferred from the ticket 19 runs, about $0.32 of engine calls per 50 Cycles plus the Options calls).
3. A `reviewer` sub-agent writes `story-review.md` next to the pack with the rubric of `docs/diataxis/reference/trials.md`, including the Options heading of ticket 30. It quotes every set of Options next to the Narration before it, and marks each Option as fits, runs ahead, treats a stranger as known, or other, with one line of reason.
4. Write the report as the Answer of this ticket.

## Checks

- The run ends with no failed engine call. If a call fails (for example HTTP 429), say which, and run again once.
- The report gives:
  - a table of the 15 Cycles: Message numbers, the current Objective, whether the player picked an Option, and the review's mark for each Option.
  - the count of Options that run ahead of the story or treat a stranger as known, against the owner's two cases.
  - whether the narrator still follows the Objective direction after ticket 28. For example: does the kidnapping happen, and does Laurie ask Jake to follow the helicopter?
  - the cost, and the prompt tokens and cached tokens of the Options calls.
- **The outside check is the owner's own play.** The report ends with what the owner does to play the demo: which commit, a new database, Options on.

## Not in scope

- A fix of any fault that the run finds. Each one goes into the report with a proposal, and the owner decides.
- The design build of [ticket 21](21-grilling-how-a-story-moves-on.md) (tickets 32 to 37).
- Runs in the other styles, or a second run, unless a failed call forced it.
- The git tag of the demo. The coordinator proposes it after the report, and the owner decides.

## Failure modes

- **The player never picks an Option.** Then the run shows the Options but not how a picked Option plays. If fewer than 3 of the 15 Actions are picks, say so, and propose one more short run with a brief line that the player likes to use the Options.
- **The engine moves to the next Objective early.** The engine still uses the Objectives design of ticket 14. An Objective can end on the Narration where it starts, as the chase did in the ticket 19 runs. The report says where this happened and what the Options did there, but it does not count it as a fault of ticket 27 or 28.
