# Task: the playtest round of the new design

Type: task (AFK)
Status: resolved
Blocked by: [30](30-build-blind-playtests-with-options-on.md), [36](36-build-the-pk-girl-data-for-the-new-design.md)

## Question

Does the new design move The PK Girl's story on? Play one round of blind playtests and one Autoplay run on `new-worlds/integration`, review each story, and compare the round with the runs of ticket 19. This is the one playtest round of [the whole design](../assets/how-a-story-moves-on-design.md), section 5 (decision 37 of [ticket 21](21-grilling-how-a-story-moves-on.md)).

## Context

- **What the design should fix (known, from the ticket 15 and 19 runs).** An Objective stayed current when the story took another route. The material of an Objective that ended on its first Narration never loaded. The first night never ended, and no run reached the second day. The narrator invented villains and places. See section 2 of the design.
- **The ticket 19 results to compare with** ([its report](../assets/pk-girl-material-trial-report.md)): furthest source steps A7 to A10, 5 or 6 Objectives done, the longest stretch with no Objective done 33 to 60 Messages, and no run past Objective 7.
- **What each run counts (decision 40 and 43).** The wrong ends: an Objective that the engine ended before the story showed its outcome.
- **The rule for running at once.** In ticket 19, playtests that ran at the same time lost calls to HTTP 429. Run at most two at once, as ticket 19 did.

## The task

1. Start probe servers from `new-worlds/integration` with tickets 32 to 36 merged, each on its own port and a new database, never the dashboard's.
2. Play from the Scenario `an_evening_at_the_mall`, 50 Cycles each: the four blind styles (Achiever, Explorer, Socialiser, Killer) and one Autoplay run. The Socialiser run has Options on ([ticket 30](30-build-blind-playtests-with-options-on.md)). The round costs about $0.55 (inferred from ticket 19, about $0.50, plus the Objective calls).
3. A `reviewer` sub-agent writes `story-review.md` next to each pack, with the rubric of `docs/diataxis/reference/trials.md` and the Options heading for the Socialiser run.
4. Write the report as an asset of this map, and its summary as the Answer of this ticket.

## Checks

The report gives:

- for each run, a table of the Objectives: the Message where each became current and where it ended, done or skipped, and each wrong end with the review's reason.
- each "yes" of the Objective call with its quote, and whether the quote shows the outcome.
- the nudges: where each showed, and whether the narrator brought it up or pushed it on the player.
- whether the first night ended, and by the nudge or by the event.
- the furthest source step, the Objectives done, and the longest stretch with no Objective done, next to ticket 19.
- the invented villains and places of each run, next to ticket 19.
- for the Socialiser run, each set of Options with the review's mark.
- the cost, and the tokens of each call kind.

If a run loses a call to HTTP 429, run that style again once.

## Not in scope

- Fixes. Each fault goes into the report with a proposal, and the owner decides (the rule of 19 December, reworded 2026-12-20).
- The merge of `new-worlds/integration` into `main`. The coordinator proposes it after the report.
- Runs from the other two Scenarios.

## Failure modes

- **One run cannot tell a change from chance.** Say so in the report wherever a run differs from ticket 19 by a small amount.

## Answer

Ran on 2026-12-20 from `new-worlds/integration` (`035f7460`, with Issue 108 and Tickets 32 to 36 merged), max two probe servers at once (ports `3061` and `3062`, fresh databases), 50 Cycles each from `an_evening_at_the_mall` on `opencode-go-deepseek-v4.1-flash`. Full report: [the new-design playtest report](../assets/new-design-playtest-report.md). Evidence (on `wsl`): `~/.local/share/chronicler-evidence/new-worlds/design-round-1/` (each pack holds `story-review.md`, plus `compare.md`).

- **Completion and cost:** All 5 runs finished 50 of 50 Cycles with **0 failed calls and 0 HTTP 429 retries** (`976` engine calls + `240` blind player calls). Total list cost: **`$0.8119`** (`$0.5448` engine, 79.3 % cached + `$0.2672` blind players). `objective_check` achieved 81.0 % cache reuse (`$0.1641`) and `options` achieved 87.8 % cache reuse (`$0.0163`).
- **First night and Day 2:** **Autoplay reached the second day (A12, `ethan_and_rosa`)** for the first time across all trials (`known`). The first night (`monikas_house`) ended at `#73` via the `second_morning_backstop` event (not the bedtime nudge), with zero invented villains. None of the four blind runs reached Monika's house.
- **Objective check and far-Objective skipping:** Across 25 `"yes"` answers, 5 were clear wrong ends and 1 was structurally wrong (`Achiever #21` `the_bridge_lead`, `Achiever #69` `where_is_the_base`, `Explorer #45` `the_bridge_lead`, `Killer #63` `the_chase` and `#73` `the_bridge_lead`, plus `Killer #79` `the_rescue` in a tow yard). Achiever `#69` confirmed the exact risk noted in point 2 of the design: an invented doctor naming an invented base closed `where_is_the_base` on Night 1 and skipped 8 Objectives.
- **Nudges:** Most nudges landed naturally (`cassie_wants_ice_cream`, `laurie_breaks_down`, `pk_aftermath_escape`, `bridge_bar_locals`, `laurie_suggests_ethan`), while Autoplay's repeating `monikas_bedtime_nudge` (`#68`) walked the sisters back downstairs just to repeat the bedtime line.
- **Socialiser Options (50 Cycles, Options on):** **35 clean sets**, **14 sets with faults** (19 faulty Options of 147, with 11 of 50 Actions picked). **Zero PK-power leaks** occurred before revelation. Remaining faults were early place/name leaks (`Heavenly 21`, `the dingy bar`, `the grey office building`, `Samson` in Cycles 2 and 8 to 14) and impossible physical actions against an invented 4-storey window.
- **Next:** Seven faults and proposals are recorded in [the report](../assets/new-design-playtest-report.md) for the owner's decision. No fixes were applied during this task.
