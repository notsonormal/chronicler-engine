# Repeat one test until it fails, without a hand-written loop

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

A browser stub check that passes once at its stage gate can still be flaky. The only way to measure a flake rate, or to confirm a flake fix, is to run the check many times. `build.py` has no option for this, so the lead wrote shell loops around `python build.py test-pattern … --test-target browser` and parsed each new log with `grep`. One loop ran 12 times with no stop condition. Each run hit the 180 s nextest timeout, and the loop used the full 1200 s bash timeout before it ended.

How should a repeat run work, and when must a gate use it?

## Context

- Source: `/retro` 2026-10-29, lead session `01a1743c-7303-77ca-953f-4e72116e9d9f` (the action-answers Final gate and its fix pass, branch `wf/change-driven-dashboard-refresh`).
- **The flake.** Scenario 30.26 (`check_a_delete_of_a_message_that_is_no_longer_last_reports_in_the_notice`, `tests/browser/stub/story_log_edit.rs`) was added in stage 5 (`70bf8dbc`). It passed the stage 5 full gate once. In the Final gate it failed 4 of 6 runs (`logs/build_20261029_021208.log` to `…021324.log`). Cause: `stop_page_timer` (`tests/test_utils/screen.rs:84`) changed `data-poll-ms`, but the tick that the old interval had already scheduled still ran, so a load after the stub append showed the new Message. The helper has 8 callers. Fixed in `a68ad764`; 12 of 12 runs then passed.
- **The loops.** Runs of 6, 8, 12 (hung: `logs/build_20261029_022918.log`, `…023220.log`, `…023522.log` each `TIMEOUT [180s]`, caused by the lead's own broken helper edit) and 12. Each loop iteration also rebuilt nothing but paid the `build.py` prelude.
- **Earlier need.** The visible-tab refresh plan required `run_live_regions_checks` to pass 10 runs in a row as a stage 3 exit check (flake F1); that was also done by hand.
- **Not ticket 84.** Won't do 84 is about re-running an unchanged tree by mistake. This finding is a deliberate repeat to measure a flake.
- **Possible shape (a proposal, not a decision).** `python build.py test-pattern "<p>" --test-target <t> --repeat N`: stop at the first failure or timeout, print "k of N passed" and the failing log. A gate line: a stage that adds or changes a stub browser check runs it with `--repeat 10` before the commit. Open: does nextest's own retry or `--stress` option already give this?

## Further evidence (2026-10-30, design-review fix pass, builder session `d0ca6bc4-7364-47ab-98b4-b354d422cbf8`)

- The brief required each added or changed stub check to pass 10 runs in a row. The builder wrote its own loop script (`tmp/dd-fixpass/loop10.sh`) and ran all 27 `*_checks` runners 10 times (`logs/loop10-run1.log` … `run10.log`), then a second hand loop for the review fixes (`tmp/dd-fixpass/rev-loop.result`). A third hand-written repeat loop in the same effort.

## Further evidence (2026-10-31, generic chat-completions connections, session `01a122c2-4e16-73db-89b0-50a2465e456b`)

- A full gate failed one stub check (`check_escape_closes_an_open_error_detail_before_it_closes_the_dialog`, `logs/build_20261031_011652.log`). The lead wrote two more hand loops of `test-pattern "run_dialog_checks" --test-target browser`: 3 runs to tell a flake from a real failure (0 of 3 passed), then 3 runs to confirm the fix (3 of 3). Root cause is ticket 92.

## Further evidence (2026-11-08, statechart-models tickets 08–16, coordinator `01a1bd22`)

- **known** `changes::test_a_read_moves_no_number` (`tests/http/changes.rs`) failed once in the full gate `logs/build_20261108_232514.log`: "the Job ends", its `wait_settled(&state, 2000)`. It then passed 3 times alone, the integration tier passed, and the next full gate passed.
- **known** Four agents built at the same time. The full gates took 376 to 532 s, against about 145 s typical, and the browser step took 256 s, against about 92 s. 144 tests in `tests/http/` use the same 2000 ms wait.
- **inferred** The wait is too short under load. A repeat run under load can measure the rate.

## Further evidence (2026-12-07, Game management ticket 09, coordinator `01a24b6a`)

- **known** The full gate `logs/build_20261207_002143_2852574.log` in the worktree `game-management` failed one stub browser check: `stub::options::run_options_checks`, step `check_option_click_during_generation_does_not_submit`. The panic is "The command was neither consumed nor held in a preview after 5s" at `tests/test_utils/wait.rs:177`, the fixed 5 s budget of `wait_for_action_acknowledged`. Ticket 09 did not touch `tests/browser/stub/options.rs` or `wait.rs`.
- **known** The browser step took 332.6 s, against 171 s and 181 s for the same tier earlier that night. `uptime` right after it showed load averages of 11.22, 12.06 and 7.66. Other agents were building.
- **known** The coordinator wrote one more hand loop: `test-pattern run_options_checks --test-target browser` 3 times (3 of 3 passed), then the browser tier once (50 of 50, 191 s, `logs/build_20261207_002911_2880972.log`).
- **inferred** This is the browser-tier form of the 2026-11-08 case: a fixed wait that is long enough on an idle machine and too short under load.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.
