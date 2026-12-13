# Build the dismissible banner, the Settings role rows and the Role health guards

Type: task
Status: open
Blocked by: —

## Question

Build answers 1 to 5, 7, 8 and 9 of [Decide the boundary between Role health and failure feedback](03-grilling-role-health-and-failure-feedback-boundary.md) (owner, 2026-12-13). No schema migration: every fact below is already a column of `llm_messages`.

1. **The dismissible banner** ([issue 57](../../../issues/closed/57-bug-role-health-failures-stick-and-settings-uses-story-words.md)). `RoleHealth` (`src/application/games/view_query.rs`) gains the `id` and the `created_at` of the Role's newest failed `llm_messages` row. Each Role's banner line gets a dismiss control. A dismiss stores that `id` per Role in the browser's `localStorage`. A failed call with `id <= dismissed id` stays hidden across screen loads, tab switches, and Game deletes and resets; the line comes back only for a newer failed call `id`. `#failure-banner-unreachable` keeps its live behaviour and gets no dismiss control (`assets/dashboard-errors.js`).
2. **The Settings role rows.** `role_health_cell` (`src/adapters/driving/http/builders/headers.rs`) stops sharing `role_failure_sentence` with `failure_banner_html`. A Degraded row reads "Last call failed at <date/time> — <backend> <model>", with the raw error behind Details, and no story effect ("keeping the Room…"). No "Clear Degraded" button: the row stays the durable record of the last real call, and a Connection test still records nothing (Scenario 20.19 of `docs/specs/settings.md`).
3. **An unusable or cut Quantifier answer is a failed call** (changes 15 and 17, D20 and D25, of [Engine fixes, second group](../../fable-audit/issues/06-task-engine-fixes-second-group.md), Quantifier half only). When both attempts end with a reading of Low confidence, or with `stopped_at_limit`, the attempt is judged before the save through `LlmCallRecorder::complete_judged` (`src/application/llm_recorder.rs`) and recorded with an `error_message`. The Quantifier banner shows; the Room and the Characters present are kept (Scenario 2.5 of `docs/specs/actions.md`); the status line still reads "Ready" (D3). A later usable answer writes a Healthy row and clears the banner. A valid JSON answer with an empty Character list stays a valid reading. A cut answer is a failed attempt, so the second attempt runs. The Options Agent half of change 17 stays with that ticket.
4. **An empty Narration is a failed call** (B10/Q11, narrator part of [Judge an empty answer once, before the record](../../uncomplect-audit/issues/06-task-judge-an-empty-answer-once.md)). The narrator (`src/application/narration/narrator.rs`) judges an empty answer through `complete_judged` before the save, instead of after it, so the row has an `error_message` and the Narrator reads Degraded. The failure line stays `EmptyText` (Scenario 38.9). The rest of that ticket (the empty branch of `MemoryEntriesAnswer::read`, `complete_checked`, the word merge of its ticket 01) stays there.
5. **A rare Role keeps its newest row** (U5, B10/Q6). The prune in `save_llm_message` (`src/adapters/driven/storage/llm_messages.rs`) adds `AND id NOT IN (SELECT MAX(id) FROM llm_messages GROUP BY agent_name)`, so a Role that runs rarely never reads "No calls yet" after 1,000 later calls of other Roles. Fix the `role_health` comment to match.
6. **A stopped Job does not move Role health** ([issue 02](../../../issues/closed/02-narrator-role-health-after-a-stop.md), B10/Q12 and Q5). Before the late answer of a call updates Role health, check that its Job is still live (the Job id check of `src/application/generation/gate.rs`). The answer of a stopped Job does not flip Role health and raises no banner later. Choose whether the late row is dropped or saved in a form that `role_health` skips, and write the reason under `## Answer`.
7. **A failed record write** (B10/Q12, Q9). No change: `complete_judged` keeps `tracing::warn!` and returns the original `Err(error)`. Pin it with a test if none exists.

## Context

- [Ticket 06](06-task-atomic-turn-save-pending-row-and-single-job-stop.md) is claimed and also touches `narrator.rs`, the Job and Stop. This ticket is not blocked by it, but rebase on it if it lands first, and take its single-Job Stop as the Stop of item 6.
- If item 6 changes a function that `/verify-gate` covers (`gate.rs`, `job.rs`, `autoplay/driver.rs`, and the others that the skill names), run `/verify-gate`.
- Specs before tests: `docs/specs/failure_display.md` (Scenarios 38.1, 38.6, 38.8, 38.9, 38.20 and new ones for the dismiss, the Quantifier banner, the stopped call and the rare Role), `docs/specs/settings.md` (the role rows), `docs/specs/actions.md` (Scenario 2.5), and the "Role health" section of `docs/diataxis/reference/frontend/dashboard.md`. Update `docs/diataxis/reference/storage.md` for the prune.
- Tests: HTTP tests with a scripted model for items 2 to 7 (the Quantifier test is plain text on both attempts, then a cut answer, then a usable answer that clears the banner); stub-tier browser tests in `tests/browser/stub/` (`failure_display.rs`, `settings.rs`) for the dismiss: it survives a reload, a tab switch and a Game delete, comes back for a newer failed call, and `#failure-banner-unreachable` cannot be dismissed.
- Visual styling of the dismiss control stays with [Show a generation](../../dashboard-design/issues/06-show-a-generation.md).

## Done when

1. Each item above is built, with its spec scenario and its test, and no migration is added.
2. `python build.py test-pattern` for each new test, `python build.py integration`, `python build.py browser` and `python build.py validate-docs` pass, and the answer lists them.
3. A line goes on [Engine fixes, second group](../../fable-audit/issues/06-task-engine-fixes-second-group.md) and on [Judge an empty answer once, before the record](../../uncomplect-audit/issues/06-task-judge-an-empty-answer-once.md) naming what this ticket built.
