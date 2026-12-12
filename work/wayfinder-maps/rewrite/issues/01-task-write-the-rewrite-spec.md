# Write the Rewrite spec

Type: task (AFK, decide and do)
Status: resolved
Blocked by: —

## Question

Write the scenarios that pin down the decisions of [the map](../map.md), before any code. Settle the points under "Not yet specified" that the scenarios need.

## Context

- Every decision is in the map's "Decisions so far". The words Rewrite and Draft are defined in its Notes.
- The scenarios go in `assets/spec/`, not in `docs/specs/`. A spec in `docs/specs/` describes the system as it is, and the `spec-coverage` step fails on a scenario that has no test (`tests/STRATEGY.md`). The build tickets move each file into `docs/specs/` with the tests that cover it.
- Follow the format of the files in `docs/specs/`, for example `swipe_new.md` (Retry) and `swipe_switch.md`. HTTP-observed scenarios go in `assets/spec/rewrite.md`, and DOM-observed ones in `assets/spec/browser_rewrite.md`. Number the sections from 47. On 2026-12-12 the highest section was 46, and the build tickets renumber if another spec took 47 first.
- The open points for this ticket:
  - The memory entries of a Swipe made from a Draft. Either copy the entries of the old Swipe, or run the story memory writer in the Job that uses the Draft. The rule that an entry belongs to the Swipe whose Job wrote it is in `docs/specs/story_memory.md`. A change to that rule goes in `assets/spec/` as the changed scenarios, and ticket 02 applies it.
  - The wording of the closing block of a Draft prompt.
  - What the panel shows while a Draft is written, and after a failed Draft Job.
  - An open panel when the story changes under it: a Retry or a delete of the Message, or a switch of Game.
- A point that changes what the player sees goes to the owner before the spec settles it. A point inside the engine is decided here, with the reason written in the spec or the map.

## Done when

- `assets/spec/rewrite.md` has a scenario for each of these cases:
  - writing a Draft, a comment that revises it, and another Draft from the Swipe arrows
  - using a Draft, and the Quantifier after it, also for a typed Input, where the Quantifier does not run
  - a Trigger that fires after a Draft is used
  - the copied `/guide` direction
  - a request on a Message that is not the last one, and a request while the Game is busy.
- `assets/spec/browser_rewrite.md` covers the panel: it opens from the last Message, it replaces the picture sidebar, and it closes.
- The open points above are settled, and the map's "Not yet specified" says so.
- `vale` passes on the new files, `python build.py validate-work-records` passes, and the owner approves the commit.

## Answer

Written on 2026-12-12 by a strong-implementer sub-agent. The owner decided its open points the same day. The scenarios are in three files in [assets/spec/](../assets/spec/):

- [rewrite.md](../assets/spec/rewrite.md): 47 scenarios in section 47, seen through HTTP.
- [browser_rewrite.md](../assets/spec/browser_rewrite.md): 17 scenarios in section 48, seen in the browser.
- [story_memory-changes.md](../assets/spec/story_memory-changes.md): 5 scenarios, the changed rule for memory entries.

The files stay in the map. A spec in `docs/specs/` describes the system as it is, and the `spec-coverage` step fails on a scenario with no test. So tickets 02 and 03 move each file into `docs/specs/` with the tests that cover it.

Each file has a section "Decisions of the owner". These decisions changed the map:

- A Draft of an Input uses the Impersonate preset. The System preset has an Agency Rule that forbids the narrator to write the player's actions.
- A used Draft of an Input makes no new Options.
- A Swipe made from a Draft gets copies of the old Swipe's memory entries.

The look of the panel and its share of the width wait for [ticket 04](04-prototype-the-look-of-the-rewrite-panel.md). Scenario 48.3 says so.
