# g3b — every `docs/specs/browser_*.md`

Claim unit: one object per prose paragraph (12 files carry prose) or per scenario group.
The automated link these files have to the code is the SCENARIO tag only:
`scripts/validate_feature_spec.py:298` fails the gate on a declared scenario with no tagged test,
and `:211-232` fails a `browser_*` scenario tagged outside `tests/browser/`. It checks the
scenario **existence**, never the Gherkin text. I read the assertions of 23 covering units
across 19 test files, and all of them assert the Gherkin content, and a mechanical sweep of all 204 tagged units in `tests/browser/` finds no
unit without an assert or a panicking wait. The scenario groups are therefore `ENFORCED`, with
the test `file:line` as the evidence.

| file | bytes | RESTATES | ENFORCED | ENFORCEABLE | PROCESS-FACT | JUDGMENT | STALE | total |
|---|---|---|---|---|---|---|---|---|
| docs/specs/browser_autoplay.md | 5227 | 1 | 6 | 3 | 0 | 0 | 0 | 10 |
| docs/specs/browser_dashboard.md | 36283 | 1 | 25 | 4 | 1 | 0 | 0 | 31 |
| docs/specs/browser_games.md | 5644 | 0 | 5 | 1 | 0 | 0 | 0 | 6 |
| docs/specs/browser_llm_messages.md | 2325 | 1 | 4 | 0 | 0 | 0 | 0 | 5 |
| docs/specs/browser_options.md | 1196 | 0 | 5 | 0 | 0 | 0 | 0 | 5 |
| docs/specs/browser_prompt_presets.md | 2746 | 0 | 5 | 0 | 0 | 0 | 0 | 5 |
| docs/specs/browser_screen.md | 21939 | 3 | 15 | 1 | 0 | 0 | 0 | 19 |
| docs/specs/browser_settings.md | 2595 | 0 | 6 | 0 | 0 | 0 | 0 | 6 |
| docs/specs/browser_slash_menu.md | 2482 | 0 | 5 | 0 | 0 | 0 | 0 | 5 |
| docs/specs/browser_story_log.md | 10749 | 0 | 16 | 0 | 0 | 0 | 0 | 16 |
| docs/specs/browser_swipes.md | 472 | 0 | 2 | 0 | 0 | 0 | 0 | 2 |
| docs/specs/browser_worlds.md | 2077 | 0 | 4 | 1 | 0 | 0 | 0 | 5 |
| **total** | **93735** | **6** | **98** | **10** | **1** | **0** | **0** | **115** |

There is no `JUDGMENT` claim because the files are Gherkin: every behaviour sentence names an
observable outcome, so a test can pin it. The two `RESTATES` prose blocks worth deleting are
the parts table in `browser_screen.md:7-15` (it duplicates `parts.rs:27-44` and
`assets/index.html:76-215`, and `guardrails/mod.rs:426` already pins those two against each
other, so the doc table is the only unchecked copy) and the `data-revision`/`data-game`
mechanics paragraph at `browser_screen.md:17`.

## The 10 ENFORCEABLE claims, most valuable first

Exactly ten claims are `ENFORCEABLE`; two rules are stated twice (once in `browser_dashboard.md`,
once in `browser_autoplay.md`) so the ten claims carry eight distinct rules.

1. **Autoplay takes clicks while the action area is Checking or Preview** — `browser_dashboard.md:9`
   and `browser_autoplay.md:7`. Value: highest, because a "no script writes `disabled`" refactor
   would silently remove the only start path of a paid run, and nothing tests it. Check: in
   `tests/browser/stub/autoplay.rs`, hold the check request
   (`hold_requests_ending_with(&page, "/action/check")`) and the open preview, click
   `#autoplay-btn` in each state, and assert the recorded POST /autoplay. Cost M.
2. **The cycles field stays enabled while a Job runs, and Enter in it submits nothing** —
   `browser_dashboard.md:10-11` and `browser_autoplay.md:7`. Value: high, because Enter in the
   number field is the default-submit path to a paid run. Check: the same stub file, under
   `StubStatus::Job`, asserts `#autoplay-cycles` enabled and that Enter records no POST
   /autoplay. Cost S.
3. **The index of which scenario pins each reporting place is complete and its ids exist** —
   `browser_dashboard.md:723-734`. Value: high, because a new route adds a row and a stale id
   misdirects the next reader to the wrong scenario. Check: a rule in
   `scripts/validate_feature_spec.py` after `parse_spec_scenarios`: every `N.N` in a spec's
   non-gherkin text must be a declared scenario of some spec. Cost S.
4. **The browser POSTs `/worlds/test/posture` with the posture group** — `browser_worlds.md:7-16`.
   Value: medium-high, because the test passes on any route that saves the tense. Check:
   `select_option_and_await_saved` (`tests/test_utils/browser.rs:230`) waits only for the Saved
   flag; assert the recorded path in `tests/browser/worlds.rs:8`. Cost S.
5. **The fragment renders the four preset selects and posts `/games/{id}/posture`** —
   `browser_games.md:7-18`. Value: medium-high, same reason, plus a dropped preset select
   passes today. Check: `tests/browser/games.rs:8` asserts the four preset select ids and the
   recorded path and body. Cost S.
6. **A create and a Reset that this page sent keep the page naming the old Game** —
   `browser_dashboard.md:576`. Value: medium, because 16.57 pins only Switch while the three
   paths share the header logic. Check: a stub check in `tests/browser/stub/game_header.rs`
   that posts `/games` and `/reset`, then asserts `X-Chronicler-Game` and the 409 sentence.
   Cost M.
7. **Reading, scrolling and switching to another Game stay open during a run** —
   `browser_autoplay.md:9`. Value: medium, because it is the boundary of view-only and only the
   disabled selects are asserted. Check: extend `tests/browser/autoplay.rs:135` with a log
   scroll, a Switch click and a story-log read. Cost S.
8. **The scenarios start on the Game tab with the page quiet** — `browser_screen.md:29`. Value:
   medium, because a check that starts mid-load fails for the wrong reason. Check:
   `StubRunner::run` asserts each `check_*` first calls `start_current` or `load_screen_now` and
   that `<html data-revision>` equals the stub's stamp. Cost M.

## STALE

None. I checked 14 facts that the spec text asserts and the code could contradict: the parts
table against `parts.rs:27-44` (13 names, same order), the 10 s ask limit against
`assets/dashboard-screen.js:5`, the 50-Game page against `saved_games_page.rs:6`, the 1..100
cycles field against `assets/index.html:149-158`, the `Autoplay: cycle n/m` and the step labels
against `layout/handlers/endpoints.rs:78-98`, `Close the notice` against
`assets/index.html:89`, `Wait for the narration to finish` against `assets/styles.css:1584`, the
failure and refusal sentences against `utils/answer_words.rs:156-179`, and the 409 claim at
`browser_dashboard.md:754` against `games.rs:159-166`.

One residual, classified `PROCESS-FACT`: `browser_dashboard.md:7` compares the current behaviour
with "the script that wrote `disabled` before stage 7". That script is not in the tree — no
script may write `disabled` at all (`guardrails/screen.rs:838`) — so only git history can show
the baseline. The sentence costs a reader a search and returns nothing.
