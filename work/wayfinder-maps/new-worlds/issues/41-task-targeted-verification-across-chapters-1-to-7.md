# Task: targeted verification across Chapters 1 to 7

Type: task (AFK)
Status: resolved
Blocked by: [38](38-build-objective-check-respects-needs-and-recent-proof.md), [39](39-build-quantifier-and-options-knowledge-boundaries.md), [40](40-build-simplify-the-pk-girl-flow.md)

## Question

Did Tickets 38, 39, and 40 fix the Ticket 37 faults and give *The PK Girl* coherent coverage across Chapters 1 to 7? Run Quantifier and Options regression checks plus playtest Games from all three existing Scenarios (and SQLite checkpoint resumes where needed). Report whether `new-worlds/integration` is ready to merge to `main`.

## Context

- **What was untested in Ticket 37 (known).** All five Ticket 37 Games started on Scenario 1 (`an_evening_at_the_mall`). Zero Games played Chapters 4–5 (Day 2's plaza, cafe, dinner, warehouse, or Laurie taken), and zero Games started from Scenario 2 (`the_second_morning`, Chapter 3) or Scenario 3 (`laurie_is_gone`, Chapter 6).
- **Existing setups & resume tools (known, `new-worlds/integration` at `c6983e3f`).**
  - `scripts/trial_setups/pk_girl.json` (Scenario 1, Chapter 1), `scripts/trial_setups/pk_girl_s2.json` (Scenario 2, Chapter 3), and `scripts/trial_setups/pk_girl_s3.json` (Scenario 3, Chapter 6) already exist.
  - `scripts/trial.py resume <pack> --db <db>` already supports resuming a saved SQLite test Game from a checkpoint with real lived-in Message history and Story memory.
- **Rate-limit rule (known).** Run at most two probe servers at once, each on its own port and fresh SQLite database, never touching the dashboard database.

## The task

1. **Regression check A — Quantifier & Options (cheap, targeted).**
   - Verify on stored/fresh mall openings that unnamed strangers produce zero guessed Character IDs (`saffy`, `katryn`, `josie`, etc.) before names appear, and that named introductions still load cleanly.
   - Verify on a Socialiser Game with `options_always_on: true` (at least 25 Cycles from Chapter 1) that early place/name leaks (`Heavenly 21`, `the dingy bar`, `the grey office building`, `Samson`, `Monika's house` before Laurie suggests it) drop near zero, with zero pre-reveal PK leaks.
2. **Playtest Games covering all 3 Days (Chapters 1 to 7).** Write all evidence packs under `~/.local/share/chronicler-evidence/new-worlds/design-round-2/` (never overwriting `design-round-1` or `pk-girl-trials-2`). Copy `pk_girl.json`, `pk_girl_s2.json`, and `pk_girl_s3.json` into temporary run setups with the new `out` directory. Run on `opencode-go-deepseek-v4.1-flash` (`reasoning=low`, max 2 probe servers at once, total estimated cost `$0.50`–`$0.80`, inferred):
   - **Day 1 & Night 1 (Scenario 1, `an_evening_at_the_mall`):**
     - `Socialiser` (Options on, 35–50 Cycles): tests mall stranger framing, Options boundary, east-window reachability (no 4-storey stall), and escape to Monika's.
     - `Achiever` (50 Cycles): tests `Objective check` frontier (no 8-Objective Night-1 skip), `region_id` Triggers, Escape Nudge, and Night-1 transition without duplicate door/bedtime loops.
   - **Day 2 freeform & transition to Day 3 (Scenario 2, `the_second_morning` via `pk_girl_s2.json`):**
     - `Autoplay` (35–40 Cycles) and one blind style (`Explorer` or `Socialiser`, 35–40 Cycles): tests Option B (`the_second_day`) Nudges (Ethan, Plaza/Katryn, companion tag-along), optional Events (`card_in_the_crowd`, `octal_at_the_warehouse`), zero `done_by` deadlocks, and transition into `the_empty_chair`.
   - **Day 3 complex & climax (Scenario 3, `laurie_is_gone` via `pk_girl_s3.json`):**
     - `Autoplay` or `Achiever` (35–40 Cycles): tests umbrella seller lead, Wautomec Valley approach, `region_id` Events in `research_complex` (monitor, forcefield, Chadwick, roof duel), and reaching `the_sunset`.
   - **Optional SQLite checkpoint resume:** If Scenario 1's `Achiever` reaches Day 2 morning cleanly, copy its SQLite DB and run a short `trial.py resume` pass to verify Day 2 with real lived-in Day-1 history as well.
3. **Review and report.** Have a `reviewer` subagent write `story-review.md` beside each pack (`docs/diataxis/reference/trials.md`, with Heading 11 for the Options Game). Write the consolidated report as an asset under `work/wayfinder-maps/new-worlds/assets/` and summarize the findings in this ticket's Answer.

## Checks

The report must show explicit pass/fail outcomes for each target:
- Every `objective_check` `"yes"` across all Games, its quote, and whether it was valid (pass bar: zero multi-Objective skips past an active `needs` barrier, zero stale quotes from `> 4` Messages earlier).
- Quantifier accuracy on unnamed mall Characters (pass bar: `0` false `saffy`/`katryn`/`josie` guesses before names appear, while named introductions still load).
- Socialiser Options mark breakdown (clean vs. fault sets, early name/place leaks, PK leaks, with pass bar `0` pre-reveal PK leaks and `<= 2` early place/name leaks across the Game).
- Night-1 behaviour (`monikas_house` transition without duplicate door or downstairs bedtime loop).
- Day-2 Option B behaviour (which leads were taken or declined, `0` `done_by` deadlocks, and how Day 2 converged to `the_empty_chair`).
- Day-3 complex/climax behaviour (whether monitor, forcefield, Chadwick, roof duel, and sunset fired cleanly without `added_*` Room misses).
- Cost and token/cache breakdown by call kind next to [Ticket 37](../assets/new-design-playtest-report.md).
- Clear merge recommendation for `new-worlds/integration` → `main` (ready vs. remaining blockers).

## Not in scope

- Making further engine or World-data fixes inside this task (log any remaining fault as a proposal for the owner).
- Merging `new-worlds/integration` into `main` without explicit owner approval.

## Failure modes

- **Single-Game variance:** One Game per style or Scenario cannot measure small score changes reliably. Report structural pass/fail outcomes (skips, deadlocks, misses, leaks) rather than over-reading 1-point review score shifts.
- **HTTP 429 rate limits:** Keep concurrency to at most two probe servers. Rerun once if any Game loses a call to HTTP 429.

## Answer

Completed on 2026-12-21 against `new-worlds/integration` (`d3154a4c`, Tickets 38–40 merged). Full evidence packs and `reviewer` story reviews sit under `~/.local/share/chronicler-evidence/new-worlds/design-round-2/`. See the full breakdown in [the Round-2 playtest report](../assets/new-design-playtest-report-round-2.md).

**Pass/fail summary (known):**
- **Multi-Objective skips (`objective_check`):** **PASS** (`0` skips across `202` calls and `21` `"yes"` answers. Output tokens per call dropped `57 %` and cache rose to `88.7 %`.)
- **Stale `objective_check` quotes (`<= 4` Messages):** **FAIL** (`19 / 21` fresh at `0`–`2` Messages. `2` stale quotes occurred: `S1 Achiever` call 71 [18 Messages stale, false] and `S2 Explorer` call 102 [6 Messages stale, outcome true].)
- **Quantifier unnamed-stranger accuracy:** **PASS** (`0 / 10` false guesses on unnamed `Explorer #6`, `10 / 10` exact on named `Explorer #21`, and `0` false `saffy`/`katryn`/`josie` guesses across all `5` Round-2 Games.)
- **Socialiser Options (`44` shown sets):** **FAIL** (`19 / 44` strictly clean. `Heavenly 21` and `Gene` stayed clean, while `16 / 44` sets had major leaks including `2` pre-reveal PK sets at Cycles 29–30 and unseen room/NPC names.)
- **Night-1 behaviour (`monikas_house`):** **PARTIAL** (`S1 Achiever` had `0` duplicate doors and `0` bedtime loops, but left `monikas_house` for an invented church lead before `story_memory` call 134 hit `finish_reason: length` at Cycle 43. The conditional SQLite resume did not trigger.)
- **Day-2 Option B (`the_second_day`):** **PASS (structural) / MIXED (narrative)** (`0` `done_by` deadlocks in both S2 Games. Both converged to `the_empty_chair`. `S2 Explorer` played Plaza, Katryn, and Day 3. `S2 Autoplay` compressed Plaza via early `dinner_knock` at `#17`.)
- **Day-3 complex and climax (`S3 Autoplay`):** **PASS** (all `6` Day-3 Objectives completed in order through `the_sunset` at `#75`, with `0` `added_*` `region_id` misses and clean `after: 2` stagger on `laurie_behind_the_forcefield`.)

**Merge recommendation:** Recommend merging `new-worlds/integration` into `main` after owner approval and the `/chronicler-ui-investigator` check, and logging the `5` remaining non-blocking items from the report as separate follow-up tickets (`story_memory` reasoning cap, shared prompt framing for Options, engine-side quote recency check, four small *The PK Girl* data edits, and Event-Narration Quantifier room sync).
