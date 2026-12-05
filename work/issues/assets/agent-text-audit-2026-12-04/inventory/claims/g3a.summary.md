# g3a — docs/specs/*.md (non-browser) claim classification

Scope: 20 feature specs. 201 claims. Coverage rule: `scripts/validate_feature_spec.py`
(SCENARIO_RE:42, declared ids:274-278, gap check:298) reports 603 declared / 603 covered / 0 gaps, so every
declared scenario in these files has a tagged test. Vale also lints `docs/specs/`: its
error-level STE rules (styles/Chronicler/SentenceLength.yml, ParagraphLength, Semicolon) fail
`python build.py vale` (the `vale` step, build.py:391-397). Verified: `python scripts/vale_lint.py docs/specs/autoplay.md docs/specs/changes.md`
returns 0 errors, so the specs are in scope and the wording rules really bite.

## Per file

| file | bytes | claims | ENFORCED | RESTATES | ENFORCEABLE | JUDGMENT | PROCESS-FACT | STALE |
|---|---|---|---|---|---|---|---|---|
| docs/specs/actions.md | 18520 | 15 | 7 | 2 | 5 | 1 | 0 | 0 |
| docs/specs/autoplay.md | 17658 | 12 | 10 | 1 | 0 | 1 | 0 | 0 |
| docs/specs/changes.md | 12317 | 13 | 9 | 1 | 2 | 0 | 0 | 1 |
| docs/specs/dashboard.md | 10147 | 7 | 4 | 1 | 1 | 0 | 1 | 0 |
| docs/specs/failure_display.md | 11512 | 6 | 5 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/games.md | 15971 | 9 | 7 | 2 | 0 | 0 | 0 | 0 |
| docs/specs/llm_messages.md | 4150 | 5 | 3 | 2 | 0 | 0 | 0 | 0 |
| docs/specs/narrator_mode.md | 3141 | 4 | 3 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/options.md | 10303 | 8 | 7 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/prompt_presets.md | 24714 | 24 | 20 | 1 | 1 | 2 | 0 | 0 |
| docs/specs/reset.md | 1726 | 2 | 1 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/retrigger.md | 5637 | 9 | 5 | 1 | 2 | 1 | 0 | 0 |
| docs/specs/screen.md | 16627 | 17 | 11 | 3 | 2 | 1 | 0 | 0 |
| docs/specs/settings.md | 24235 | 16 | 15 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/story_log.md | 8917 | 4 | 3 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/story_memory.md | 11503 | 13 | 11 | 1 | 0 | 1 | 0 | 0 |
| docs/specs/swipe_new.md | 17443 | 16 | 11 | 1 | 3 | 1 | 0 | 0 |
| docs/specs/swipe_switch.md | 3243 | 2 | 1 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/visual_sidebar.md | 784 | 2 | 1 | 1 | 0 | 0 | 0 | 0 |
| docs/specs/worlds.md | 11877 | 17 | 15 | 1 | 0 | 1 | 0 | 0 |
| **total** | | **201** | 149 | 25 | 16 | 9 | 1 | 1 |

## Spot checks of the assertion claim (12 scenarios, body read)

- actions 1.5 -> tests/http/actions.rs:273-308 (no Input, 2 Narrations, label Ready)
- changes 43.9 -> tests/http/changes.rs:497+ (loops six save paths, asserts no number moved)
- screen 45.1 -> tests/http/screen.rs:101+ (walks the POST route list, asserts the stamp)
- settings 20.19 -> tests/http/settings.rs:939-985 (no LLM row, no role-health move)
- worlds 25.5 -> tests/http/worlds.rs:118-142 (empty body, tense persisted)
- story_memory 46.16 -> tests/http/story_memory.rs:697-725 (two writer calls, equal prompts)
- games 20.41 -> tests/http/games_pages.rs:80-115 (50 rows, newest first, pager)
- options 24.13 -> tests/http/options.rs:971-1000 (option submitted as Input)
- prompt_presets 21.29 -> tests/http/prompt_presets.rs:1272-1300 (400 plus its text)
- story_log 8.7 -> tests/http/races.rs:311-340 (both refusals write nothing)
- autoplay 41.7 -> tests/http/autoplay/run.rs:371-400 (stop between Jobs ends the run)
- llm_messages 33.6 -> tests/http/llm_messages.rs:326-350 (four labelled payload messages)

Table-driven scenarios that my assert counter scored as 0 do assert: dashboard 39.4
(tests/http/races.rs:1039 drives STOP_ROWS through run_stop_row), autoplay 41.24
(tests/http/autoplay/run.rs:1026), screen 45.22 (tests/http/answer_words.rs:683).

## The 10 most valuable ENFORCEABLE conversions

1. actions I.2, Input before Narration (S): assert the Input-before-Narration ordering inside the shared story-reading helper (`story_of`) so every HTTP test checks it on every read.
2. actions I.4, a failed narration adds no Narration (S): extend tests/http/actions.rs:393 to assert the story length is unchanged after the failure.
3. actions I.3, at most one main Narration per Action (S): count Narrations in the same shared helper and assert the bound for every Action test.
4. screen 12, a client reads the data from the screen, not the answer (M): in the route-answer tests, assert that a success POST body holds no story data; a table over the router's routes like 45.1 does.
5. dashboard 166, no script writes the disabled state (M): a browser assertion, or a guardrail grep over assets/ for the Send/Autoplay selectors.
6. retrigger I.9 and swipe_new I.9, a failed run keeps the recovery path (S): one test each that retriggers or retries after the failure and asserts the new Message.
7. retrigger I.7 and swipe_new I.7, a missing start state is a 500 with the missing-data line (S): add a Retry and a Retrigger row to the missing-data table of failure_display 38.15.
8. swipe_new I.5, each retry appends exactly one Swipe (S): retry the same Message twice and assert the Swipe count after each.
9. screen S.1, the screen reads the revision before it renders (S): assert in the screen handler test that the rendered revision is not below the value read first.
10. prompt_presets 14-16, the panel holds no form that waits for a Save (S): render the panel part and assert the body holds no <form>, beside the 21.1 test.

Not in the JSONL because no sentence claims it, but the largest gap I found: a duplicate
`## Scenario N.M` id inside one spec passes silently, because the validator keeps a set of ids
(scripts/validate_feature_spec.py:274-278) and the tag then covers both. A duplicate check in
parse_spec_scenarios is S, and it would catch a real class of mistake in these 20 files.

## STALE

- docs/specs/changes.md:33 says a new or a removed Message raises the `games` number
  *because the Games list is ordered by the newest Message of each Game*. The saved-Games
  list orders by `updated_at DESC, id DESC` (src/adapters/driven/storage/games.rs:47), and a
  Message write does not touch it: only the active-pointer move does
  (src/application/games/active.rs:57 -> src/adapters/driven/storage/core.rs:259). Only
  `newest_game_of_world` orders by the newest Message (games.rs:149). The rule that a
  Message raises `games` is enforced (changes 43.14); the stated reason is false.
