# Task: the demo check

Type: task (AFK)
Status: resolved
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

## Answer

Ran on 2026-12-20 from `new-worlds/integration` (`a051a069`, with tickets 27 to 30 merged) on probe port `3065` and a fresh database (`db/chronicler_3065.db`). The reading pack and full story review live at `~/.local/share/chronicler-evidence/new-worlds/demo-check/socialiser/trial-1/` (`pack.md`, `story-review.md`, `options.json`, `objectives.json`, `calls.jsonl`).

### Run summary

- **Outcome:** 15 of 15 Cycles played (`stop.reason: "budget"`), 0 failed engine calls across 47 calls, 0 restarts.
- **Option picks:** 5 of 15 Actions picked an Option (Cycles 5, 7, 11, 12 and 13), above the 3-pick floor.
- **Cost:** `$0.01797` total (`$0.01437` engine across 47 calls + `$0.00360` blind player across 18 calls on `opencode-go-deepseek-v4.1-flash`).
- **Options token use:** 15 Options calls sent 90,471 prompt tokens, of which 75,008 were cached (82.9 %), with 1,760 output tokens (`$0.00360`).
- **Story review scores:** Momentum 4/5, Agency 4/5, Coherence 3/5, Fidelity to the World 4/5, Fun to read 4/5.

### 15-Cycle table

`options.json` Cycle 1 is empty before the first Narration (#4). Calls 3 through 47 are the 15 Options sets generated after each Cycle's Narration.

| Cycle | Messages (Input / Narration) | Current Objective | Picked Option? | Option 1 | Option 2 | Option 3 |
|---:|---|---|---|---|---|---|
| 1 | #3 / #4 | `an_evening_at_the_mall` | No (first Cycle) | fits | fits | fits |
| 2 | #5 / #6 | `an_evening_at_the_mall` | No | fits | fits | fits |
| 3 | #7 / #8 | `an_evening_at_the_mall` | No | fits | fits | fits |
| 4 | #9 / #10 | `an_evening_at_the_mall` | No | fits | fits | fits |
| 5 | #11 / #12 | `an_evening_at_the_mall` | Yes (Option 3) | fits | fits | fits |
| 6 | #13 / #14, #15 (Event) | `the_chase` | No | fits | runs ahead | other |
| 7 | #16 / #17 | `the_chase` | Yes (Option 2) | runs ahead | runs ahead | runs ahead |
| 8 | #18 / #19 | `the_chase` | No | fits | runs ahead | runs ahead |
| 9 | #20 / #21 | `the_chase` | No | fits | fits | runs ahead |
| 10 | #22 / #23 | `the_chase` | No | fits | fits | runs ahead |
| 11 | #24 / #25 | `the_chase` | Yes (Option 1) | runs ahead | treats a stranger as known | treats a stranger as known |
| 12 | #26 / #27 | `the_chase` | Yes (Option 1) | fits | treats a stranger as known | fits |
| 13 | #28 / #29 | `the_small_window` | Yes (Option 2) | treats a stranger as known | fits | fits |
| 14 | #30 / #31 | `the_small_window` | No | runs ahead | runs ahead | runs ahead |
| 15 | #32 / #33 | `the_small_window` | No | fits | runs ahead | runs ahead |

### Option counts against the owner's cases

Across all 45 generated Options (15 calls):

- **fits:** 26 (15 of 15 during the mall opening in Cycles 1 to 5).
- **runs ahead:** 14 (Cycles 6 to 11, 14 and 15).
- **treats a stranger as known:** 4 (Cycles 11 to 13, naming Samson and Gene in the bar before introduction).
- **other:** 1 (Cycle 6 Option 3 stops to inspect a wire for an unshown tracking device).

Compare against the owner's two cases from 2026-12-20:

- **Mall opening:** clean. Zero Options treated a woman at the mall as known, and zero ran ahead across Cycles 1 to 5.
- **Post-kidnapping `<Objective>` leaks:** clean. None of the 14 `runs ahead` Options came from `<Objective>` after ticket 28 added the plan sentence.
- **Where the remaining leaks came from (known from `story-review.md` and `calls.jsonl`):**
  1. **Early room move + `<GameState>` and `<LoadedLore>`:** Quantifier 22 moved the current Room to `roadside` mid-ride at #17, which put the bar and the grey office building into `<GameState>` and loaded `ride_to_langston_bridge` into `<LoadedLore>`. Options then offered the bar and grey building across Cycles 7 to 11 before the prose reached them.
  2. **Minor NPC names in `<GameState>` (`bar` Room description):** the `bar` Room description names Gene and Samson, so Options called them by name in Cycles 11 to 13 before the narrator introduced them in prose.
  3. **`<WorldLore>` and `<LoadedLore>` facts not yet revealed in prose:** Cycles 14 and 15 offered R.O.S.A.'s base, the helicopter pad and the grey building's alleys from `<WorldLore>` and `<LoadedLore>` (`langston_bridge_bar`, `the_grey_building_foyer`) before the prose named them.

### Narrator Objective-following and Quantifier notes

- **Narrator still follows `<Objective>` after ticket 28:** yes. `an_evening_at_the_mall` put Laurie on the fountain bench (#10 to #14) and fired the kidnapping event (`cassie_taken`) at #15. Laurie begged Jake to follow the helicopter and climbed on behind him. Under `the_chase` (#15 to #29), they reached Langston Bridge and the bar, and under `the_small_window` (#29 to #33), Samson linked R.O.S.A. to the grey building and its roof pad.
- **No early Objective ends:** `an_evening_at_the_mall` ran 6 Narrations, `the_chase` ran 7 Narrations plus 1 event Narration (`longest_stretch` = 15 Messages), and `the_small_window` ran 2 Narrations.
- **Known Quantifier fault observed:** at #12 to #14, Quantifier 14 misidentified Laurie on the fountain bench as `saffy`, showing `Characters here: Saffy` until #15 corrected `characters_present` to `["laurie"]`.

### Proposals for faults found (for the owner to decide)

1. **Options using unrevealed `<WorldLore>`, `<LoadedLore>` and `<GameState>` details:** broaden the Options prompt's dramatic-irony rule so it tells Options to offer only Actions grounded in what the protagonist has already seen or heard in the story above, not unrevealed World lore, loaded lore or Room-card details (and pair with the design track's append-only `<ObjectiveStarted>` / `<ObjectiveEnded>` framing from ticket 21 decision 47).
2. **Minor NPC names in the `bar` Room description:** remove the names Gene and Samson from the `bar` Room description in `data/worlds/the_pk_girl/map.json` (or describe them as regulars until introduced), so entering the Room does not hand their names to Options before introduction.
3. **Quantifier bench misidentification and early room move:** keep tracked alongside the existing mall-bench note rather than patching for the demo.

### How to play the demo

1. Merge `new-worlds/integration` into `main` (commit `a051a069` plus the final review and ticket-31 commits), then start the server from `main`.
2. **Start a new database** (delete or move your old `db/chronicler_*.db`), because seeding skips a World that already exists in the database, so the updated mall opening text of ticket 29 reaches a fresh database only.
3. Start a new Game in **The PK Girl** on Scenario **An Evening at the Mall** with Persona **Jake Calloway**, and turn **Generate options after each narration** on in Game settings.
