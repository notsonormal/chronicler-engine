# Browser test classes

Go repo `/workspace/chronicler-engine-go` at `main` `346d68d`: all 219 Playwright tests of `tests/browser/*.spec.ts`, read one by one with their scenario in `docs/specs/browser_*.md`. Made for [ticket 03](../issues/03-task-classify-the-browser-tests.md) of the map [Make the Go gate fast](../map.md).

Epistemic status: **known** for every line number, scenario tag, setup group and "UI setup" mark (read from the test bodies by sub-agents; I read and checked the 25 tests of `characters`, `personas`, `worlds`, `slash_menu`, `prompt_presets` and `triggers` myself, and the one `go-http` row against its Go scenario). The class of each test is **inferred**: nobody ran a test or a refactor. A row with `?` after the class is a call I am unsure of.

## How to read the table

- **class**: `keep-browser`, `go-http`, `node-unit` or `merge`, as defined in the ticket. A `?` marks an unsure call. The rule was: when torn between `go-http` and `keep-browser`, pick `keep-browser`, because a wrong `go-http` tag drops real coverage and a wrong `keep-browser` only misses a saving.
- **seconds**: `pending`. Ticket 01 had not written per-test browser times to `~/.local/share/chronicler-evidence/go-gate-speed/` when this was written (the folder did not exist), and I was told not to run the suite. Every `seconds` cell is the literal `pending`; fill the per-class seconds later by joining on file and line.
- **setup group**: the label of the state the test starts from, inside one spec file. Two tests of one file with the same label start from the same launch script, `prepareData`, seeded POSTs and page setup. The label is only unique within a file. The labels were capped at about 8 per file, so a few groups are loose: the scripts differ in text or count inside them, and the group notes below say where. A fold of [ticket 22](../issues/22-task-fold-browser-tests-that-share-setup.md) must read the test bodies, not just the label.
- **UI setup**: `yes` when the body builds state through the page (play turns, open the preview with an Action, send `/options`, open dialogs, create Games or Connections through the Settings UI) before the step the scenario is about. `no` when the body starts at the state the scenario checks. State seeded with `page.request.post`, `prepareData`, `bumpRevision` or sqlite is **not** UI setup. Clicking to the tab under test is navigation, not UI setup. The border is a judgement: for example, in `story_log` and `screen_more` opening the Game settings dialog before a Save counts as `yes`, while edit-mode clicks that are part of the scenario's own steps count as `no`.

## Sums

Seconds per class: `pending` for all (see above). Counts:

| class | tests | of which unsure (`?`) | seconds |
|---|---|---|---|
| keep-browser | 209 | 20 | pending |
| go-http | 1 | 1 | pending |
| node-unit | 2 | 2 | pending |
| merge | 7 | 5 | pending |
| total | 219 | 28 | pending |

Tests that would leave Chromium if every non-`keep-browser` tag held: 10 of 219 (4.6 %). Counting the 20 `keep-browser ?` rows that are "partly go-http" (listed in Unsure), at most 30 of 219.

UI setup: 78 `yes`, 141 `no` (keep-browser 75 yes / 134 no; merge 3 / 4; node-unit 0 / 2; go-http 0 / 1).

Setup groups (a group is a file plus a label): 74 groups; 44 of them hold two or more tests, and those 44 groups hold 189 of the 219 tests. Tests per file and group: autoplay 4 groups, characters 1 (6 tests), dashboard 1 (5), dashboard_part1 8, dashboard_part2 6, games 7, llm_messages 2, options 4, personas 3, prompt_presets 2, rewrite 5, room 1 (2), screen 8, screen_more 5 (one group of 15), settings 4, slash_menu 1 (7), story_log 7, swipes 1, triggers 1 (2), worlds 3. 126 tests are both `UI setup: no` and in a group of two or more.

## Findings

- **Very little of the suite is server-only.** Nearly every test drives page JS, a live Idiomorph or HTMX morph, focus, a dialog, held in-flight requests, `MutationObserver` counts, fake clocks or geometry. The only `go-http` call is `dashboard_part2.spec.ts:1545` (scenario 69), and it is `?`: `internal/scenarios/dashboard_controls_test.go` already asserts the busy fragment (stop button, `#i-square`, disabled More button and its title). The Go test does not check the Stop button's `title` text, so that assertion must be added there, and the last step (a click on a disabled button does nothing) needs no test of ours: the browser does that natively.
- **`node-unit` is small and not free.** `slashMatchesFor` (`assets/dashboard-slash-menu.js`) for `slash_menu.spec.ts:48`, and `slugKeyFromName` (`assets/dashboard-panels.js`) for `triggers.spec.ts:88`. Both functions are pure but live in script files with no module exports today, so a node test needs an extraction or a small `vm` loader. Other tests the plan of go-port ticket 38 named (per-game unsaved action memory `dashboard_part2.spec.ts:1036`, announcer memory `:1182`, dismissed failure ids `:1269`, error routing `:309`) are tied to htmx events, `MutationObserver` or `sessionStorage`, so I kept them `keep-browser`. They are the next-best node-unit candidates if the owner wants to pay for an extraction.
- **Candidates that are mostly server HTML but keep a click path:** `rewrite.spec.ts:284`, `:344`, `:501`, `:619`, `:689`; `screen.spec.ts:586`, `:994`; `dashboard_part1.spec.ts:138`, `:187`; `dashboard.spec.ts:92`, `:106`; `swipes.spec.ts:4`; `llm_messages.spec.ts:83`; `options.spec.ts:38`, `:90`; `games.spec.ts:522`; `settings.spec.ts:129`; `prompt_presets.spec.ts:16`; `dashboard_part2.spec.ts:717`; `characters.spec.ts:106`. Go scenarios already cover the server half of most of them (named in their reasons). If one end-to-end rewrite flow (`rewrite.spec.ts:543` or `:117`) stays in the browser, the four rewrite panel tests could become `go-http`; that is a coverage trade for the owner.
- **`merge` candidates:** `dashboard_part1.spec.ts:85` into `:490`; `dashboard_part2.spec.ts:868` into `:824`; `dashboard_part2.spec.ts:983` into `:1397`; `games.spec.ts:967` into `:649` and `:724`; `story_log.spec.ts:92` into `:101`; `story_log.spec.ts:484` into `:278`; `personas.spec.ts:88` with `characters.spec.ts:106` (and `triggers.spec.ts:88`, one more copy of the key auto-fill rule).
- **Fold candidates for ticket 22 are the setup groups, not the classes.** The biggest groups: `screen_more.spec.ts` `fresh-default`/`slow-timer` (one group of 15), `dashboard_part1.spec.ts` (10 + 7 + 6), `dashboard_part2.spec.ts` (10 + 7), `screen.spec.ts` (10), `characters.spec.ts` (6) and `slash_menu.spec.ts` (7). The folds that need no UI setup are the safest: `slash_menu` (7 tests, same engine, no state change between them), `characters` (6), `worlds`/`personas`/`triggers` fresh groups.
- **UI setup for ticket 23** is concentrated in `rewrite.spec.ts` (13 of 14), `dashboard_part1.spec.ts`, `dashboard_part2.spec.ts` (12), `story_log.spec.ts` (8 played turns) and `screen_more.spec.ts` (6 dialog setups). `games.spec.ts:337`/`:394`/`:426`/`:481` start from 50 saved Games seeded through 51 `POST /games` calls in a loop; that is seeding, not UI setup, but it dominates those tests and a prepared data folder would remove it.
- **Setup-heavy tests that fold poorly:** `dashboard_part2.spec.ts:309` (8 sub-cases), `:542` (4), `:1269` (about 8 steps), `:1606` (3), `story_log.spec.ts:914` (4), `:236` (2), `screen.spec.ts:392` (9 parts) are already several checks in one body.

## Table

| file | line | scenario | class | reason | seconds | setup group | UI setup |
|---|---|---|---|---|---|---|---|
| autoplay.spec.ts | 90 | browser_autoplay.md#1 | keep-browser | Multi-tab flow: start run, status text, controls locked, Games badge, held dialog Save disabled, Stop; live screen morphs; UI: sendAction look and one turn | pending | scripted-narration-turn | yes |
| autoplay.spec.ts | 150 | browser_autoplay.md#2 | keep-browser | Status display and action-area parts morph via rewritten /screen; toBeHidden/Visible/Enabled of controls per phase | pending | slow-timer-default | no |
| autoplay.spec.ts | 222 | browser_autoplay.md#3 | keep-browser | Open story editor keeps client textarea text and data-editing state through a refused save and notice; error slot hidden | pending | slow-held-narration | no |
| autoplay.spec.ts | 258 | browser_autoplay.md#4 | keep-browser | Faked 409 on /autoplay: notice text, error popover toggle, controls stay enabled; client error handling | pending | slow-timer-default | no |
| autoplay.spec.ts | 290 | browser_autoplay.md#5 | keep-browser | Open Game settings dialog survives screen refresh and followTheRunOfTheDialog enables Save; typed text kept | pending | slow-held-narration | no |
| autoplay.spec.ts | 323 | browser_autoplay.md#6 | keep-browser | Open dialog Save disabled when run starts, via followTheRunOfTheDialog; second-Game run leaves it enabled; could pair with :290 | pending | slow-held-narration-2-games | no |
| autoplay.spec.ts | 373 | browser_autoplay.md#7 | keep-browser | Held /action/check in flight, computed pointer-events on #autoplay-btn, click during Checking state; UI: sendAction to reach Checking | pending | slow-held-narration | yes |
| autoplay.spec.ts | 402 | browser_autoplay.md#8 | keep-browser | Faked preview, Autoplay click while preview shown; data-state moves to autoplay and the preview stays visible; UI: sendAction to reach preview | pending | slow-held-narration | yes |
| characters.spec.ts | 30 | browser_characters.md#1 | keep-browser | ARIA tab arrow-key handling, dialog scroll reset, hidden-tab form validation in a live dialog | pending | worlds-tab-fresh | no |
| characters.spec.ts | 106 | browser_characters.md#2 | keep-browser ? | key auto-fill from Name through input events and the data-touched flag; slugKeyFromName itself is pure (assets/dashboard-panels.js) but the wiring is DOM | pending | worlds-tab-fresh | no |
| characters.spec.ts | 140 | browser_characters.md#3 | keep-browser | add/remove relationship rows in the dialog; JS builds relationships_json in the multipart POST | pending | worlds-tab-fresh | no |
| characters.spec.ts | 181 | browser_characters.md#4 | keep-browser | portrait slot picker grid, preview image and Remove toggle are client JS on a live dialog | pending | worlds-tab-fresh | no |
| characters.spec.ts | 218 | browser_characters.md#5 | keep-browser | full create/edit/delete user flow through dialogs, tree and preview morphs | pending | worlds-tab-fresh | no |
| characters.spec.ts | 276 | browser_characters.md#6 | keep-browser | file input preview and clearing of FileList via the picker, browser-only File API | pending | worlds-tab-fresh | no |
| dashboard.spec.ts | 7 | browser_dashboard.md#1 | keep-browser | status display must change within 500 ms in the live page (polling and morph); latency is page-driven | pending | script:scripted-narration | no |
| dashboard.spec.ts | 19 | browser_dashboard.md#9 | keep-browser | getBoundingClientRect: action area does not move, popover inside window at 375 px viewport, Escape | pending | script:scripted-narration | no |
| dashboard.spec.ts | 73 | browser_dashboard.md#21 | keep-browser | page shows the 409 refusal in the notice and keeps typed command (client JS); UI setup: Action sent to hold a generation | pending | script:scripted-narration | yes |
| dashboard.spec.ts | 92 | browser_dashboard.md#54 | keep-browser ? | input value given back after failed Job is client behaviour; server state part already covered in dashboard_status_test.go | pending | script:scripted-narration | no |
| dashboard.spec.ts | 106 | browser_dashboard.md#56 | keep-browser ? | pending row last in log then replaced by saved rows with input cleared; partly covered by dashboard_pending_test.go | pending | script:scripted-narration | no |
| dashboard_part1.spec.ts | 22 | browser_dashboard.md#2 | keep-browser | form DOM identity kept across morphs, Stop/Send swap, disabled More button during generation, preview click flow; UI setup: sends an Action to open the preview | pending | script:narration+preview-stub | yes |
| dashboard_part1.spec.ts | 54 | browser_dashboard.md#3 | keep-browser | route-intercepted screen load with a status-error template morphed live; Details popover toggle click; UI setup: sends an Action to open the preview | pending | script:narration+preview-stub | yes |
| dashboard_part1.spec.ts | 85 | browser_dashboard.md#4 | merge ? | preview confirm then Ready and usable form; folds into 490 plus a second send; UI setup: Action sent to open preview | pending | script:narration+preview-stub | yes |
| dashboard_part1.spec.ts | 108 | browser_dashboard.md#5 | keep-browser | preview opens while generating: textarea focus, status display kept attached across morph; UI setup: Action started a generation | pending | script:narration+preview-stub | yes |
| dashboard_part1.spec.ts | 124 | browser_dashboard.md#6 | keep-browser | focus moves into the preview textarea and back to the command input on cancel | pending | fresh-default+preview-stub | no |
| dashboard_part1.spec.ts | 138 | browser_dashboard.md#7 | keep-browser ? | tab click toggles aria-selected and panel visibility (dashboard-panels.js); static role/aria-controls part could be go-http | pending | fresh-default | no |
| dashboard_part1.spec.ts | 165 | browser_dashboard.md#8 | keep-browser | page-driven failed GET /screen: parts left unchanged, notice shown then cleared by next load | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 187 | browser_dashboard.md#10 | keep-browser ? | banner text is server HTML (cf. failure_display_health_test.go), Details popover toggle is client JS; UI setup: turn played to degrade | pending | script:quantifier-fails | yes |
| dashboard_part1.spec.ts | 212 | browser_dashboard.md#11 | keep-browser | MutationObserver counts on aria-live regions across polls; stop click; live page state | pending | script:scripted-narration+slow-timer | no |
| dashboard_part1.spec.ts | 255 | browser_dashboard.md#12 | keep-browser | MutationObserver counts: narration and options announcers fire once, not on unchanged loads; UI setup: loads a first option set via /options | pending | script:options-x2+slow-timer | yes |
| dashboard_part1.spec.ts | 304 | browser_dashboard.md#13 | keep-browser | open Details popover and focus survive a morph; same toggle element kept; Escape closes; UI setup: sends an Action so the narration fails | pending | script:scripted-narration+slow-timer | yes |
| dashboard_part1.spec.ts | 340 | browser_dashboard.md#14 | keep-browser | screen load flips Stop/Send in the live page; Enter key submits; page-driven polling | pending | script:scripted-narration+slow-timer | no |
| dashboard_part1.spec.ts | 378 | browser_dashboard.md#15 | keep-browser | failed panel loads on tab click leave panel empty and report in notice; page JS handling | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 412 | browser_dashboard.md#16 | keep-browser | failed row button keeps row DOM identity and focus; notice content; confirm dialog; row morph | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 490 | browser_dashboard.md#17 | keep-browser | preview confirm/cancel consumes or keeps the command input value (client JS onPreviewSendAfterRequest); UI setup: sends an Action to open the preview | pending | fresh-default+preview-stub | yes |
| dashboard_part1.spec.ts | 520 | browser_dashboard.md#18 | keep-browser | aborted fetches raise the unreachable banner; recovery on next load clears it; in-flight request handling | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 543 | browser_dashboard.md#19 | keep-browser | active tab persisted in sessionStorage (dashboard-panels.js) and restored after page.reload | pending | fresh-default | no |
| dashboard_part1.spec.ts | 559 | browser_dashboard.md#20 | keep-browser | aborted or refused confirm keeps the preview textarea and input values; banner and notice behavior in page; UI setup: sends an Action to open the preview | pending | fresh-default+slow-timer+preview-stub | yes |
| dashboard_part1.spec.ts | 594 | browser_dashboard.md#22 | keep-browser | action-area data-state and computed pointer-events while the screen load fails | pending | script:scripted-narration+slow-timer | no |
| dashboard_part1.spec.ts | 620 | browser_dashboard.md#23 | keep-browser | HTMX swap opens the modal dialog; focusin landing order; aria-labelledby title | pending | fresh-default | no |
| dashboard_part1.spec.ts | 653 | browser_dashboard.md#24 | keep-browser | dialog Escape/cancel/backdrop click and focus return to opener; request counting; UI setup: opens the dialog before closing it | pending | fresh-default+slow-timer | yes |
| dashboard_part1.spec.ts | 697 | browser_dashboard.md#25 | keep-browser | accepted save closes the dialog and empties its body (client JS after-request handling); UI setup: opens the dialog and fills the form | pending | fresh-default | yes |
| dashboard_part1.spec.ts | 713 | browser_dashboard.md#26 | keep-browser | held in-flight request answer must not replace the open dialog form; typed value kept; request timing; UI setup: opens the dialog and types before the answer | pending | fresh-default | yes |
| dashboard_part1.spec.ts | 739 | browser_dashboard.md#27 | keep-browser | Escape handling order: error popover before dialog; scrollIntoView; keyboard; UI setup: opens the dialog, fills it, clicks Test to get an error | pending | fresh-default | yes |
| dashboard_part1.spec.ts | 770 | browser_dashboard.md#28 | keep-browser | dialog close focuses opener by id after the opener row was morphed; focus and morph; UI setup: opens the edit dialog (preset seeded by POST) | pending | fresh-default+slow-timer | yes |
| dashboard_part1.spec.ts | 806 | browser_dashboard.md#29 | keep-browser | the page JS adds X-Chronicler-Game header to its own requests (browser request capture); server side is covered elsewhere | pending | fresh-default | no |
| dashboard_part1.spec.ts | 834 | browser_dashboard.md#30 | keep-browser | page-side Game id set only when a held screen load lands; in-flight timing | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 855 | browser_dashboard.md#31 | keep-browser | page sends the old Game header during a held switch load, gets refusal notice and keeps input text | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 898 | browser_dashboard.md#32 | keep-browser | held /action request: client clears the input only if text unchanged; in-flight race; UI setup: sends an Action to open the preview | pending | fresh-default+slow-timer+preview-stub | yes |
| dashboard_part1.spec.ts | 922 | browser_dashboard.md#33 | keep-browser | held check request: data-state checking, computed pointer-events, input stays enabled | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 948 | browser_dashboard.md#34 | keep-browser | double submit via click/requestSubmit/Enter during a held check sends one request; client guard | pending | fresh-default+slow-timer | no |
| dashboard_part1.spec.ts | 980 | browser_dashboard.md#35 | keep-browser | screen load landing during a held check renders Stop/disabled controls as server; client state merge | pending | script:scripted-narration+slow-timer | no |
| dashboard_part1.spec.ts | 1014 | browser_dashboard.md#36 | keep-browser | MutationObserver proves no disabled attribute writes on the action controls; UI setup: sends an Action to hold a generation | pending | script:scripted-narration+slow-timer | yes |
| dashboard_part2.spec.ts | 24 | browser_dashboard.md#37 | keep-browser | page JS sets #action-area data-state=preview while the preview is open and clears it on Send Original; live DOM state | pending | fresh-default | no |
| dashboard_part2.spec.ts | 39 | browser_dashboard.md#38 | keep-browser | getBoundingClientRect visual order, real Tab key order, focus moves to #autoplay-cycles | pending | fresh-default | no |
| dashboard_part2.spec.ts | 65 | browser_dashboard.md#39 | keep-browser | fake clock, htmx:beforeSwap forced to throw, htmx:onLoadError handling, pointer-events computed style, form unlock | pending | fake-clock | no |
| dashboard_part2.spec.ts | 113 | browser_dashboard.md#40 | keep-browser | held /screen loads and pending state over 6 starters (hx-on handlers, revision stamps), live status morph; UI setup: /options via UI | pending | scripted-options-slow | yes |
| dashboard_part2.spec.ts | 224 | browser_dashboard.md#41 | keep-browser | client endPendingAfterRequest on stubbed 409/500 for retry, retrigger, options; notice in page; UI setup: /options via UI, injected retrigger btn | pending | scripted-options-slow | yes |
| dashboard_part2.spec.ts | 281 | browser_dashboard.md#42 | keep-browser | click of [data-close-notice] hides #notice and moves focus to #main-content; client JS plus focus; UI setup: Worlds tab delete raises the notice | pending | fresh-slow-timer | yes |
| dashboard_part2.spec.ts | 309 | browser_dashboard.md#43 | keep-browser | client routing of stubbed statuses to banner, panel slot, notice or form slot; line-one/details split by page JS; dialogs, abort, focus | pending | fresh-slow-timer | no |
| dashboard_part2.spec.ts | 450 | browser_dashboard.md#44 | keep-browser | notice lifetime driven by client JS across tab switches, dialog open, next request and screen loads; multi-step flow; UI setup: Worlds delete raises the notice | pending | fresh-slow-timer | yes |
| dashboard_part2.spec.ts | 509 | browser_dashboard.md#45 | keep-browser | htmx:beforeRequest listener samples slot.hidden at send time; client clearing of the form's error slot; UI setup: first failing send fills the slot | pending | fresh-slow-timer | yes |
| dashboard_part2.spec.ts | 542 | browser_dashboard.md#46 | keep-browser | aborted requests (status 0) on row button, change-save select, dialog, story edit; unreachable banner; UI setup: 2nd connection via Settings | pending | fresh-slow-timer | yes |
| dashboard_part2.spec.ts | 626 | browser_dashboard.md#47 | keep-browser | forced htmx load error on regen form must not end in-flight check: client state machine data-state=checking; UI setup: /options via UI to get the regen form | pending | scripted-options-slow | yes |
| dashboard_part2.spec.ts | 662 | browser_dashboard.md#48 | keep-browser | focus returns to the dialog opener (kept by id across morphs) or to body when the opener is gone; Idiomorph + dialog | pending | fresh-slow-timer | no |
| dashboard_part2.spec.ts | 717 | browser_dashboard.md#49 | keep-browser ? | client sends X-Chronicler-Game from data-draft-game, refuses after game change, keeps typed input; header check partly go-http (server 409 side) | pending | fresh-slow-timer | no |
| dashboard_part2.spec.ts | 764 | browser_dashboard.md#50 | keep-browser | open message edit in the page keeps its draft game after a switch; textarea value kept, save refused with notice | pending | fresh-slow-timer | no |
| dashboard_part2.spec.ts | 797 | browser_dashboard.md#51 | keep-browser | focus stays on #command-input through a held send and the following morphs; fake clock | pending | fake-clock | no |
| dashboard_part2.spec.ts | 824 | browser_dashboard.md#52 | keep-browser | option click reads the current game into X-Chronicler-Game header after a game change; client JS on live dock; UI setup: /options in both games via UI | pending | scripted-options-slow | yes |
| dashboard_part2.spec.ts | 868 | browser_dashboard.md#53 | merge ? | same assertion as dashboard_part2.spec.ts:824 (header names new game), same setup; only Edit-before-send differs; UI setup: /options in both games | pending | scripted-options-slow | yes |
| dashboard_part2.spec.ts | 913 | browser_dashboard.md#55 | keep-browser | text typed mid-job must survive failed job's give-back logic in the page input; live input value across morphs | pending | scripted-narration-fast-poll | no |
| dashboard_part2.spec.ts | 928 | browser_dashboard.md#57 | keep-browser | checkVisibility, disabled state and input give-back after Stop in a live page; client restores the action text | pending | scripted-narration-fast-poll | no |
| dashboard_part2.spec.ts | 970 | browser_dashboard.md#58 | keep-browser | client puts /impersonate back into the input after a failed job; pending row absent; live DOM and input value | pending | scripted-narration-fast-poll | no |
| dashboard_part2.spec.ts | 983 | browser_dashboard.md#59 | merge | merge into dashboard_part2.spec.ts:1397: send/continue title, aria-label, icon toggling is asserted there; hrefs are server HTML in dashboard_controls_test.go | pending | fresh-default | no |
| dashboard_part2.spec.ts | 1036 | browser_dashboard.md#60 | keep-browser | per-game unsaved action memory in client JS across game switches with held /screen; multi-step flow | pending | scripted-narration-slow-timer | no |
| dashboard_part2.spec.ts | 1088 | browser_dashboard.md#61 | keep-browser | held Stop request vs an arriving screen load; client give-back timing on the in-flight request | pending | scripted-narration-slow-timer | no |
| dashboard_part2.spec.ts | 1119 | browser_dashboard.md#62 | keep-browser | second Retry refused while first pending; client keeps Thinking state across a held screen load; in-flight timing | pending | scripted-narration-slow-timer | no |
| dashboard_part2.spec.ts | 1143 | browser_dashboard.md#63 | keep-browser | preview Send Original names its draft game (client header) after switch with emptied input; refusal notice in page; UI setup: opens the preview via UI | pending | fresh-slow-timer | yes |
| dashboard_part2.spec.ts | 1182 | browser_dashboard.md#64 | keep-browser | per-game announcer memories (aria-live), MutationObserver on #status-announcer, across switch and reload; UI setup: /options and a turn in both games | pending | scripted-options-slow | yes |
| dashboard_part2.spec.ts | 1269 | browser_dashboard.md#65 | keep-browser | per-role dismissed failure ids persisted client-side across reload, tab switch, game delete; intercepted /screen banner fragments | pending | fresh-slow-timer | no |
| dashboard_part2.spec.ts | 1361 | browser_dashboard.md#66 | keep-browser | unreachable banner after aborted requests: role=alert, no dismiss control, degraded part hidden; UI setup: failing send, role banner dismissed | pending | scripted-narration-slow-timer | yes |
| dashboard_part2.spec.ts | 1397 | browser_dashboard.md#67 | keep-browser | menu item click prefixes slash command, checks caret selection and focus, no request sent; fake clock; partly go-http: menu names/cmds HTML | pending | fake-clock | no |
| dashboard_part2.spec.ts | 1495 | browser_dashboard.md#68 | keep-browser | keyboard navigation (Arrow/Home/End/Escape) of a menu, focus, aria-expanded, outside-click dismiss | pending | fresh-default | no |
| dashboard_part2.spec.ts | 1545 | browser_dashboard.md#69 | go-http ? | server-rendered busy fragment (stop-btn, #i-square, title, disabled more btn) covered in dashboard_controls_test.go (dashboard.md#12); disabled-click is a no-op | pending | scripted-narration-fast-poll | no |
| dashboard_part2.spec.ts | 1565 | browser_dashboard.md#70 | keep-browser | client restores the sent action into the input when a screen load returns Ready without a failure line; live page input | pending | scripted-narration-slow-timer | no |
| dashboard_part2.spec.ts | 1589 | browser_dashboard.md#71 | keep-browser | client give-back after Stop only if input is empty; typed text must be kept; live input value | pending | scripted-narration-fast-poll | no |
| dashboard_part2.spec.ts | 1606 | browser_dashboard.md#72 | keep-browser | client give-back of /options on failed job, failed options call, not on success; intercepted /screen status fragment, timers | pending | scripted-options-slow | no |
| games.spec.ts | 268 | browser_games.md#1 | keep-browser | Rename: dialog focus plus select-all selection range on Display name, saved row morph, screen:loaded count of 1 | pending | seeded-2nd-game | no |
| games.spec.ts | 308 | browser_games.md#2 | keep-browser | Dialog close via data-close-dialog, body emptied, form selectedIndex reset on reopen; client dialog JS | pending | fresh-default | no |
| games.spec.ts | 337 | browser_games.md#3 | keep-browser | Pager Next/Previous clicks, aria-disabled, page kept across a live screen refresh of a renamed Game; screen.js | pending | seeded-50-saved | no |
| games.spec.ts | 394 | browser_games.md#4 | keep-browser | Page number kept in sessionStorage (dashboard-screen.js rememberGamesPage) across tab switch and page.reload | pending | seeded-50-saved | no |
| games.spec.ts | 426 | browser_games.md#5 | keep-browser | In-flight /screen held by page.route, Next click must drop stale answer; screen:loaded count of 1 | pending | seeded-50-saved | no |
| games.spec.ts | 481 | browser_games.md#6 | keep-browser | Keyboard Enter on disabled Next keeps focus; no /changes request or screen load fires; UI: Enter on Next to reach last page | pending | seeded-50-saved | yes |
| games.spec.ts | 522 | browser_games.md#7 | keep-browser ? | Mostly form render and save (partly go-http: games_life_test.go form 753 and save 376 exist); also dialog open/close, details closed, header morph | pending | prepareData:custom-presets | no |
| games.spec.ts | 593 | browser_games.md#8 | keep-browser | New Game flow: world select JS fills defaults from data-settings, fills form, submits, header name morph; reopens dialog | pending | prepareData:custom-presets | no |
| games.spec.ts | 649 | browser_games.md#9 | keep-browser | World change runs fillWorldDefaults/showPresetsOf in dashboard-game-settings.js; hidden options; typed fields kept | pending | prepareData:mode-presets | no |
| games.spec.ts | 724 | browser_games.md#10 | keep-browser | Narrator Mode change runs switchMode in dashboard-game-settings.js: preset swap, option hidden flags, perspective, description | pending | prepareData:mode-presets | no |
| games.spec.ts | 798 | browser_games.md#11 | keep-browser | Browser form validation (checkValidity, blocked submit event) with no request sent; dialog stays open | pending | seeded-2nd-game | no |
| games.spec.ts | 834 | browser_games.md#12 | keep-browser | Switch/Reset/New Game click flows with confirm() dialog and tab switch to Game tab after 200; client JS | pending | seeded-2nd-game | no |
| games.spec.ts | 866 | browser_games.md#13 | keep-browser | page.route fakes 409 and 400 answers; checks the client notice, in-dialog error slot and that the tab stays open | pending | seeded-2nd-game | no |
| games.spec.ts | 913 | browser_games.md#14 | keep-browser | Saved sign is CSS ::before content on the row flag (getComputedStyle) after save; refused Save via route 409 | pending | seeded-2nd-game | no |
| games.spec.ts | 967 | browser_games.md#15 | merge ? | Mode description follows mode/world select (showDescription); same logic as games.spec.ts:724 and :649, fold in by adding the description check | pending | prepareData:extra-world | no |
| games.spec.ts | 1002 | browser_games.md#16 | keep-browser | World and Persona description text follows each select via showDescription JS on live DOM | pending | prepareData:extra-world | no |
| games.spec.ts | 1044 | browser_games.md#17 | keep-browser | filterPersonasForWorld hides options, keeps same select element across the change; free Persona kept | pending | prepareData:trimmed-worlds | no |
| games.spec.ts | 1096 | browser_games.md#18 | keep-browser | World switch toggles picker/empty-state hidden and Start disabled via JS; initial empty state in games_new_game_form_test.go:169 | pending | prepareData:trimmed-worlds | no |
| llm_messages.spec.ts | 43 | browser_llm_messages.md#1 | keep-browser | panel gains a new row via morph without page reload while dialog opens/closes (window marker); Enter keypress; UI setup: plays a turn to create an LLM message | pending | fresh-default | yes |
| llm_messages.spec.ts | 83 | browser_llm_messages.md#2 | keep-browser ? | partly go-http: filter and call kinds in llm_messages_test.go:402; dropdown reset on active Game switch is a live morph | pending | prepareData:second-game+seeded-llm-rows | no |
| options.spec.ts | 16 | browser_options.md#1 | keep-browser | Edit button fills the input via client JS and focuses it without submitting; UI setup: sends /options to populate the dock | pending | script:options-mrs-r | yes |
| options.spec.ts | 38 | browser_options.md#2 | keep-browser ? | click on Use triggers the page POST /action/check; server flow in options_on_demand_test.go; UI setup: /options sent for the dock | pending | script:narration-bartender | yes |
| options.spec.ts | 64 | browser_options.md#3 | keep-browser | disabled option button click during generation must send no request; page JS and DOM state; UI setup: sends /options, then an Action to hold a generation | pending | script:narration-hold-60s | yes |
| options.spec.ts | 90 | browser_options.md#4 | keep-browser ? | client JS sends data-raw-text, not the button text; dock render of raw text is in options_on_demand_test.go; UI setup: sends /options to populate the dock | pending | script:options-mrs-r | yes |
| options.spec.ts | 110 | browser_options.md#5 | keep-browser | More actions menu click prefixes /options into the input, focus, Enter key submit, dock repopulates; UI setup: plays turns before using More actions | pending | fresh-default | yes |
| personas.spec.ts | 24 | browser_personas.md#1 | keep-browser | ARIA tab arrow-key handling and submit with invalid input in a hidden tab (browser validation) | pending | worlds-tab-fresh | no |
| personas.spec.ts | 88 | browser_personas.md#2 | merge ? | same key auto-fill/data-touched/read-only behaviour as characters.spec.ts:106, triggers.spec.ts:88 is a third copy; fold the auto-fill checks together | pending | worlds-tab-fresh | no |
| personas.spec.ts | 135 | browser_personas.md#3 | keep-browser | create/edit/delete flow for two Persona kinds with confirm dialog and tree/preview morphs (partly go-http: active-Game delete refusal notice) | pending | free-persona+active-game-POST | no |
| personas.spec.ts | 245 | browser_personas.md#4 | keep-browser | pane scroll reset, tree node open state, copy dialog opening on the new Persona | pending | prepareData:test_resident-persona | no |
| prompt_presets.spec.ts | 16 | browser_prompt_presets.md#1 | keep-browser ? | dialog edit form flow with HTMX card morph; mostly server-rendered cards, partly go-http (duplicate/save/reload badges) | pending | seed-preset-POST | no |
| prompt_presets.spec.ts | 68 | browser_prompt_presets.md#2 | keep-browser | panel refreshes live when the active Game or its settings change (in-page screen load), multi-step flow (UI setup: duplicate a preset and create a second Game through the new-Game dialog) | pending | presets-tab-fresh | yes |
| rewrite.spec.ts | 62 | browser_rewrite.md#1 | keep-browser | panel opens in place of the sidebar: visibility, focus on #rewrite-request, bounding-box position beside the log | pending | fresh-default | no |
| rewrite.spec.ts | 91 | browser_rewrite.md#2 | keep-browser | close control hides panel and brings sidebar back; reopen shows stored chat; client panel open/close state and visibility; UI setup: opens panel, sends request | pending | scripted-drafts | yes |
| rewrite.spec.ts | 117 | browser_rewrite.md#3 | keep-browser | readOnly/aria-disabled lock while writing, scrollTop and rect placement of request and Draft; layout and scroll; UI setup: opens panel, sends request | pending | scripted-slow-or-failing-drafts | yes |
| rewrite.spec.ts | 258 | browser_rewrite.md#4 | keep-browser | blank request: send aria-disabled, Enter keydown blocked by capture-phase submit handler in dashboard-rewrite.js, no /rewrite request; UI setup: opens panel | pending | fresh-default | yes |
| rewrite.spec.ts | 284 | browser_rewrite.md#5 | keep-browser ? | arrows only on last Draft; partly go-http, rewrite_test.go TestRewritePanelOffersArrows.../ShowSelectsDraft cover it; UI setup: opens panel, 2 requests | pending | scripted-drafts | yes |
| rewrite.spec.ts | 321 | browser_rewrite.md#6 | keep-browser | Stop during a Draft Job, client unlocks request input (readOnly, aria-disabled); server side in rewrite_more_test.go; UI setup: opens panel, sends request | pending | scripted-slow-or-failing-drafts | yes |
| rewrite.spec.ts | 344 | browser_rewrite.md#7 | keep-browser ? | failure line and Try again; partly go-http, rewrite_more_test.go TestRewritePanelShowsFailedLine... covers it; UI setup: opens panel, sends request | pending | scripted-slow-or-failing-drafts | yes |
| rewrite.spec.ts | 376 | browser_rewrite.md#8 | keep-browser | four panel controls show refusal in the panel slot while typed value and chat stay; client error slot; UI setup: opens panel, writes 2 Drafts | pending | scripted-drafts | yes |
| rewrite.spec.ts | 443 | browser_rewrite.md#9 | keep-browser | per-Draft Show changes toggle (aria-pressed) swaps text and del/ins by CSS visibility; client click handler; UI setup: sendAction, panel, 2 Drafts | pending | played-look-turn | yes |
| rewrite.spec.ts | 501 | browser_rewrite.md#10 | keep-browser ? | Use this: Quantifying status, panel stays open and marks used; partly go-http (rewrite_test.go TestUseDraftMakesSwipeActive); UI setup: sendAction, panel, Draft | pending | played-look-turn+quantifier | yes |
| rewrite.spec.ts | 543 | browser_rewrite.md#11 | keep-browser | Retry, Swipe switch and Edit each keep the panel open and update current text; client panel state; UI setup: sendAction, panel, Draft | pending | played-look-turn | yes |
| rewrite.spec.ts | 619 | browser_rewrite.md#12 | keep-browser ? | Action leaves panel open on old Message, next request refused in slot (server side rewrite_more_test.go:368); UI setup: opens panel, writes Draft | pending | scripted-drafts | yes |
| rewrite.spec.ts | 653 | browser_rewrite.md#13 | keep-browser | delete via confirm dialog; panel shows Message-gone line, composer and sidebar hidden, close restores sidebar; UI setup: sendAction, panel, Draft | pending | played-look-turn | yes |
| rewrite.spec.ts | 689 | browser_rewrite.md#14 | keep-browser ? | reload closes panel (client state), reopen shows stored chat (covered by rewrite_more_test.go:234); UI setup: opens panel, writes Draft | pending | scripted-drafts | yes |
| room.spec.ts | 4 | browser_room.md#1 | keep-browser | dashboard-room.js: select change shows description, toggles new-Room fields, required attr and focus | pending | fresh-default | no |
| room.spec.ts | 42 | browser_room.md#2 | keep-browser | multi-step flow: Room dialog while Rewrite panel open, submit, panel stays, then reload; server part in room_test.go; UI setup: opens the Rewrite panel | pending | fresh-default | yes |
| screen.spec.ts | 60 | browser_screen.md#1 | keep-browser | page timer ask via askNow, one GET /screen with asked/written parts recorded in the page, live DOM swap | pending | fresh-default | no |
| screen.spec.ts | 79 | browser_screen.md#2 | keep-browser | page JS asks /changes and sends no /screen when revision is unchanged; request counting in the page | pending | fresh-default | no |
| screen.spec.ts | 97 | browser_screen.md#3 | keep-browser | routes /changes and /screen answers to fake a new server id; checks client dataset.revision and reload logic in dashboard-screen.js | pending | fresh-default | no |
| screen.spec.ts | 131 | browser_screen.md#4 | keep-browser | page notices a new active Game via X-Revision, reloads all Game parts and updates the game id on the page | pending | fresh-default | no |
| screen.spec.ts | 165 | browser_screen.md#5 | keep-browser | aborted fetch shows the Unreachable banner (role alert, visibility) and any answer hides it; client error handling | pending | fresh-default | no |
| screen.spec.ts | 188 | browser_screen.md#6 | keep-browser | stubbed 500 on /changes shows the client notice and a good ask hides it; client JS error display and visibility | pending | fresh-default | no |
| screen.spec.ts | 210 | browser_screen.md#7 | keep-browser | page.clock fake timers and an overridden document.visibilityState; in-page timer gating | pending | real-clock | no |
| screen.spec.ts | 243 | browser_screen.md#8 | keep-browser | visibilitychange event handler makes the page ask at once and load the screen; page JS and live DOM | pending | fresh-default | no |
| screen.spec.ts | 276 | browser_screen.md#9 | keep-browser | open edit textarea keeps node, value, focus across 3 loads (Idiomorph skip); UI setup: opens edit, types | pending | scripted-narration-short | yes |
| screen.spec.ts | 318 | browser_screen.md#10 | keep-browser | /screen held in flight while an edit opens, then released; checks textarea kept with focus; in-flight request timing in the page | pending | scripted-narration-short | no |
| screen.spec.ts | 355 | browser_screen.md#11 | keep-browser | focus on a removed node moves to a surviving row after a load; focus and morph behaviour; UI setup: focuses Edit button | pending | scripted-narration-short | yes |
| screen.spec.ts | 392 | browser_screen.md#12 | keep-browser | node identity, focus, selection, open details and popovers survive 2 loads across 9 parts; UI setup: opens edit, text, popovers, tabs | pending | scripted-options-and-failures | yes |
| screen.spec.ts | 586 | browser_screen.md#13 | keep-browser ? | page start loads exactly one /screen with Game parts; counts page requests. Partly go-http: other-section parts empty in served shell | pending | fresh-default | no |
| screen.spec.ts | 605 | browser_screen.md#14 | keep-browser | page asks /changes at once after Stop, Delete (dialog) and failing Retry end; UI setup: plays turns via sendAction | pending | slow-narration-3 | yes |
| screen.spec.ts | 654 | browser_screen.md#15 | keep-browser | tab clicks empty the closing tab parts and load the opening tab once; multi-step tab flow with per-load part lists | pending | fresh-default | no |
| screen.spec.ts | 684 | browser_screen.md#16 | keep-browser | dialog stays open with form node, focus, drafts after 500, 409, inline 400; UI setup: opens Games dialog, fills draft | pending | prepareData:both-mode-quantifier-preset | yes |
| screen.spec.ts | 793 | browser_screen.md#17 | keep-browser | a select that saves on change reverts to its rendered value after a 500 and shows the notice; client JS revert (dashboard-saves.js) | pending | second-connection-seeded | no |
| screen.spec.ts | 823 | browser_screen.md#18 | keep-browser | notice of a failed save survives a screen load and clears after a good save; UI setup: first failed save raises the notice | pending | second-connection-seeded | yes |
| screen.spec.ts | 859 | browser_screen.md#19 | keep-browser | preset form in dialog keeps node, value, focus across a load; Cancel sends no request; UI setup: opens preset edit dialog, types name | pending | fresh-default | yes |
| screen.spec.ts | 918 | browser_screen.md#20 | keep-browser | a load skips a select whose request is in flight (htmx-request class, held route); in-flight request timing; server stamp check is minor | pending | second-connection-seeded | no |
| screen.spec.ts | 960 | browser_screen.md#21 | keep-browser | after the held save ends, the next load resets the select to the server value; in-flight request end triggers a load | pending | second-connection-seeded | no |
| screen.spec.ts | 994 | browser_screen.md#22 | keep-browser ? | walks six tabs, inspects part DOM for draft controls; partly go-http: static control attributes; UI setup: /options via sendAction | pending | scripted-options-1 | yes |
| screen_more.spec.ts | 34 | browser_screen.md#23 | keep-browser | Page JS skips a select in flight, records the stamp, reloads after the request ends: in-flight timing | pending | second-connection+slow-timer | no |
| screen_more.spec.ts | 78 | browser_screen.md#24 | keep-browser | Tab click during a held screen load: JS drops the stale answer (page-driven abort or ignore) | pending | slow-timer | no |
| screen_more.spec.ts | 100 | browser_screen.md#25 | keep-browser | Tab switch discards an open edit and its lock in the live DOM, then edit works again | pending | slow-timer | no |
| screen_more.spec.ts | 122 | browser_screen.md#26 | keep-browser | Idiomorph keeps node identity and htmx re-processes new or changed hx-post after a load; htmx behavior | pending | slow-timer | no |
| screen_more.spec.ts | 168 | browser_screen.md#27 | keep-browser | Calls Idiomorph.morph directly in the page to check data-keep and data-editing rules (dashboard JS callbacks) | pending | slow-timer | no |
| screen_more.spec.ts | 202 | browser_screen.md#28 | keep-browser | Idiomorph skips a button with an htmx request in flight, then morphs after it ends: htmx plus Idiomorph | pending | slow-timer | no |
| screen_more.spec.ts | 239 | browser_screen.md#29 | keep-browser | Dialog status Saving until the held screen load shows the save, then closes: dialog and load timing (opens Games tab and the settings dialog, types a name) | pending | slow-timer | yes |
| screen_more.spec.ts | 263 | browser_screen.md#30 | keep-browser | Command input clears only when the screen shows the send and still holds the sent text: input state, held loads | pending | scripted-narration+slow-timer | no |
| screen_more.spec.ts | 293 | browser_screen.md#31 | keep-browser | Page reload restores active tab and Settings sub-tab from client state (storage); aria-selected | pending | fresh-default | no |
| screen_more.spec.ts | 316 | browser_screen.md#32 | keep-browser | Late-shown save after Escape must not close a newly opened dialog; dialog, Escape key and form state (opens Games tab and the settings dialog, types a name) | pending | slow-timer | yes |
| screen_more.spec.ts | 351 | browser_screen.md#33 | keep-browser | A second Save click or requestSubmit while Saving sends nothing; counts requests from the page (opens Games tab and the settings dialog, types a name) | pending | slow-timer | yes |
| screen_more.spec.ts | 385 | browser_screen.md#34 | keep-browser | Each revision move loads once while an htmx request runs; button node identity kept; dialog opens after | pending | slow-timer | no |
| screen_more.spec.ts | 423 | browser_screen.md#35 | keep-browser | Calls window.afterScreenShows with a foreign stamp; promise ends only for a later load: page JS promise logic | pending | slow-timer | no |
| screen_more.spec.ts | 473 | browser_screen.md#36 | keep-browser | Non-JSON /changes and a throwing Idiomorph.morph give the notice with GET /changes or /screen; page error path | pending | slow-timer | no |
| screen_more.spec.ts | 511 | browser_screen.md#37 | keep-browser | Server-restart stamp seen by page JS closes the Saving dialog; dialog state plus faked /changes (opens Games tab and the settings dialog, types a name) | pending | slow-timer | yes |
| screen_more.spec.ts | 543 | browser_screen.md#38 | keep-browser | After a 500 screen load the dialog keeps Saving plus the failure; closes on the next good ask (opens Games tab and the settings dialog, types a name) | pending | slow-timer | yes |
| screen_more.spec.ts | 577 | browser_screen.md#39 | keep-browser | Open error Details popover and its node survive repeated failing loads: Idiomorph keep and popover state | pending | slow-timer | no |
| screen_more.spec.ts | 613 | browser_screen.md#40 | keep-browser | In-page ask timeout with page.clock shows the Unreachable banner on /changes; cleared by the next answer | pending | fake-clock+slow-timer | no |
| screen_more.spec.ts | 645 | browser_screen.md#41 | keep-browser | In-page ask timeout on a held /screen load shows the banner; next load recovers; page.clock and abort | pending | fake-clock+slow-timer | no |
| screen_more.spec.ts | 676 | browser_screen.md#42 | keep-browser | Streaming /screen with gaps below the idle timeout (fake clock) loads with no banner: in-page stream reading | pending | fake-clock+slow-timer | no |
| screen_more.spec.ts | 749 | browser_screen.md#43 | keep-browser | A stalled /screen stream aborts at the timeout, banner shows, parts unchanged: fetch abort in page | pending | fake-clock+slow-timer | no |
| screen_more.spec.ts | 810 | browser_screen.md#44 | keep-browser | Failed Save after Escape: requestsInFlight hold released, error shown in the page notice, load follows (opens Games tab and the settings dialog, types a name) | pending | slow-timer | yes |
| settings.spec.ts | 30 | browser_settings.md#1 | keep-browser | Sub-tab switch with aria-selected and visibility, kept across a top-level tab change; client tab state | pending | fresh-default | no |
| settings.spec.ts | 51 | browser_settings.md#2 | keep-browser | Add/Edit open connection form in dialog; Cancel closes, empties body and sends no request | pending | fresh-slow-timer | no |
| settings.spec.ts | 79 | browser_settings.md#3 | keep-browser | Saved sign is CSS ::before content; cleared the moment the next POST starts (held request); in-flight timing | pending | fresh-default | no |
| settings.spec.ts | 129 | browser_settings.md#4 | keep-browser ? | Mostly server text (partly go-http: failure_display_health_test.go:254 covers it); the popover toggle visibility needs JS; UI: sendAction to fail the call | pending | quantifier-failures | yes |
| settings.spec.ts | 160 | browser_settings.md#5 | keep-browser | Role select change posts and the row Saved sign shows via CSS ::before; only the saved row changes | pending | seeded-2nd-connection | no |
| slash_menu.spec.ts | 20 | browser_slash_menu.md#1 | keep-browser | menu is built by JS on typing; ARIA roles and aria-activedescendant on a live input | pending | ready-dashboard-fresh | no |
| slash_menu.spec.ts | 48 | browser_slash_menu.md#2 | node-unit ? | prefix filter is pure slashMatchesFor in assets/dashboard-slash-menu.js; could also fold into test at :20 | pending | ready-dashboard-fresh | no |
| slash_menu.spec.ts | 59 | browser_slash_menu.md#3 | keep-browser | ArrowUp/ArrowDown keyboard handling and active descendant in a live DOM (index math nextMenuIndex is pure but the test checks the DOM) | pending | ready-dashboard-fresh | no |
| slash_menu.spec.ts | 87 | browser_slash_menu.md#4 | keep-browser | Enter key handling, input value change and no submission | pending | ready-dashboard-fresh | no |
| slash_menu.spec.ts | 111 | browser_slash_menu.md#5 | keep-browser | Escape key closes the menu and keeps the input value | pending | ready-dashboard-fresh | no |
| slash_menu.spec.ts | 126 | browser_slash_menu.md#6 | keep-browser | click on a suggestion populates the input | pending | ready-dashboard-fresh | no |
| slash_menu.spec.ts | 139 | browser_slash_menu.md#7 | keep-browser | two popup menus close each other: visibility and click handling | pending | ready-dashboard-fresh | no |
| story_log.spec.ts | 92 | browser_story_log.md#1 | merge | Click Edit shows #edit-textarea; enterEdit in story_log.spec.ts:101 (and most tests here) asserts exactly this | pending | fresh-default | no |
| story_log.spec.ts | 101 | browser_story_log.md#2 | keep-browser | Client JS edit mode: fill textarea, Cancel restores the original text in the live DOM | pending | fresh-default | no |
| story_log.spec.ts | 118 | browser_story_log.md#3 | keep-browser | Idiomorph morph must keep an open editor and its draft while the rest of the log loads; data-editing marks | pending | scripted-narration+slow-timer | no |
| story_log.spec.ts | 138 | browser_story_log.md#4 | keep-browser | Route-faked 500 on save: JS restores entry and unlocks the log; computed pointer-events and opacity (plays a turn via sendAction) | pending | scripted-narration | yes |
| story_log.spec.ts | 183 | browser_story_log.md#5 | keep-browser | Textarea autosize, scrollHeight vs clientHeight, 50 percent viewport cap, and focus: layout and focus | pending | fresh-default | no |
| story_log.spec.ts | 208 | browser_story_log.md#6 | keep-browser | Escape key cancels edit, focus returns to Edit button, then deferred load re-renders log without moving focus | pending | scripted-narration+slow-timer | no |
| story_log.spec.ts | 236 | browser_story_log.md#7 | keep-browser | Ctrl and Cmd+Enter keyboard handling, save body captured from the page, save held while the load is held | pending | slow-timer | no |
| story_log.spec.ts | 278 | browser_story_log.md#8 | keep-browser | Computed pointer-events lock of swipe controls during edit; clicks on locked Retry send no request; instant unlock (plays a turn via sendAction) | pending | scripted-narration | yes |
| story_log.spec.ts | 332 | browser_story_log.md#9 | keep-browser | Window selection range and DOM node identity must survive Idiomorph morphs | pending | slow-timer | no |
| story_log.spec.ts | 370 | browser_story_log.md#10 | keep-browser | document.activeElement and node identity of a focused log control across morphs (plays a turn via sendAction) | pending | slow-timer | yes |
| story_log.spec.ts | 408 | browser_story_log.md#11 | keep-browser | Real ArrowDown scrolls the focused log; overflow geometry. Partly go-http: tabindex and aria-label (story_log_test.go has a name check) | pending | no-images | no |
| story_log.spec.ts | 439 | browser_story_log.md#12 | keep-browser | Morph of a patched /screen answer that drops the oldest entry keeps DOM identity of the survivors (plays a turn via sendAction) | pending | slow-timer | yes |
| story_log.spec.ts | 484 | browser_story_log.md#13 | merge ? | Edit lock (data-editing-entry) and unlock on Cancel, same as story_log.spec.ts:278 (other entries' Edit, not Swipe) (plays a turn via sendAction) | pending | fresh-default | yes |
| story_log.spec.ts | 528 | browser_story_log.md#14 | keep-browser | MutationObserver proves the lock holds between save answer and held load, then releases at re-render (plays a turn via sendAction) | pending | slow-timer | yes |
| story_log.spec.ts | 582 | browser_story_log.md#15 | keep-browser | Scroll follow-bottom after a morph appends an entry: scrollTop, scrollHeight and in-view geometry | pending | scripted-narration | no |
| story_log.spec.ts | 602 | browser_story_log.md#16 | keep-browser | Scrolled-up log keeps scrollTop when an entry is appended: scroll geometry | pending | scripted-narration | no |
| story_log.spec.ts | 623 | browser_story_log.md#17 | keep-browser | Focus lands on the last Edit button after a confirmed delete morph; dialog accept and focus (plays a turn via sendAction) | pending | fresh-default | yes |
| story_log.spec.ts | 641 | browser_story_log.md#18 | keep-browser | First swap leaves the log scrolled to bottom: scroll and viewport geometry | pending | no-images | no |
| story_log.spec.ts | 657 | browser_story_log.md#19 | keep-browser | 400 answer to save shows in the entry's error slot, draft kept, slot hidden after Cancel: JS error placement and visibility | pending | fresh-default | no |
| story_log.spec.ts | 714 | browser_story_log.md#20 | keep-browser | Memory line appears at the log end and the log follows the bottom during a live job: scroll geometry across swaps | pending | memory-line | no |
| story_log.spec.ts | 863 | browser_story_log.md#21 | keep-browser | Late-loading image grows the log; JS re-pins the bottom (image load listener, scroll and heights) | pending | single-opening-picture | no |
| story_log.spec.ts | 914 | browser_story_log.md#22 | keep-browser | Late image must not move an unpinned log in four cases; scrollTop and bottomGap checks on image load (plays a turn via sendAction in case 4) | pending | single-opening-picture | yes |
| story_log.spec.ts | 1019 | browser_story_log.md#23 | keep-browser | Pending input row appended during a job keeps the log following its bottom: scroll geometry | pending | scripted-narration | no |
| swipes.spec.ts | 4 | browser_swipes.md#1 | keep-browser ? | restore-notice announcement is client JS; server state in swipe_switch_test.go; UI setup: turn, Retry, /options, switch | pending | script:narration-2-swipes | yes |
| triggers.spec.ts | 12 | browser_triggers.md#1 | keep-browser | create/edit/reorder/delete flow with dialog error slot, Move up buttons and confirm dialog | pending | worlds-tab-fresh | no |
| triggers.spec.ts | 88 | browser_triggers.md#2 | node-unit ? | key slug rules (accents, leading digits, 63/64 length) are pure slugKeyFromName in assets/dashboard-panels.js; DOM wiring is trivial | pending | worlds-tab-fresh | no |
| worlds.spec.ts | 18 | browser_worlds.md#1 | keep-browser | Cancel sends no request, dialog state reset on reopen, selects posted by form; page-driven | pending | seed-world-POST | no |
| worlds.spec.ts | 101 | browser_worlds.md#2 | keep-browser | tree selection and open nodes persisted across screen load, tab change and reload (morph + client state) | pending | prepareData:no-pk-girl+wanderer-persona | no |
| worlds.spec.ts | 179 | browser_worlds.md#3 | keep-browser | race between a held screen load and a click; stale answer dropped in the page | pending | worlds-tab-fresh | no |
| worlds.spec.ts | 202 | browser_worlds.md#4 | keep-browser | create/edit/delete World flow through dialogs, confirm dialog and live tree/preview update | pending | worlds-tab-fresh | no |

## Setup groups

Labels are per spec file. `UI setup` never counts seeding by `page.request.post`, `prepareData` or sqlite.

### dashboard_part1, dashboard, room, swipes, llm_messages, options

Seeding by `page.request.post`, `bumpRevision`, `createSecondGame` or sqlite is never counted as UI setup. Every test starts from `launch(...)` plus `openDashboard`. Script texts and delays differ slightly inside the loose `script:` groups.

dashboard_part1.spec.ts
- fresh-default: `launch()` with the default mock script, no page routes.
- fresh-default+slow-timer: default engine; `slowTheTimer` (data-poll-ms=600000 via a route on the shell) so loads happen only on `askNow`.
- fresh-default+preview-stub: default engine; `installTextCheckPreview` route makes `/action/check` answer a text-check preview.
- fresh-default+slow-timer+preview-stub: both of the above.
- script:scripted-narration+slow-timer: narration scripted (first reply held 60 s, or failing, or failing then recovering, then a normal one); slow timer.
- script:narration+preview-stub: narration scripted (2 s delay, held, `Done.`, or two replies); preview stub; slow timer only in :54.
- script:quantifier-fails: two failing quantifier replies; default narration.
- script:options-x2+slow-timer: two scripted option sets plus one narration; slow timer.

dashboard.spec.ts
- script:scripted-narration: one scripted narration reply (held 60 s, delayed 1.5 s, or failing); no slow timer.

room.spec.ts
- fresh-default: `launch()` default engine.

swipes.spec.ts
- script:narration-2-swipes: two scripted narrations (First and Second) for Retry.

llm_messages.spec.ts
- fresh-default: default engine.
- prepareData:second-game+seeded-llm-rows: before the page opens, `POST /games` makes a second Game and python sqlite seeds three `llm_messages` rows and sets the active Game; no UI.

options.spec.ts
- script:options-mrs-r: one scripted options reply (the `Mrs. R.` set of three).
- script:narration-bartender: one scripted narration reply.
- script:narration-hold-60s: one narration held 60 s.
- fresh-default: default engine.

### dashboard_part2

All groups run `launch(script, opts)` then `openDashboard` (goto + wait for Ready); the script differs per test inside a group where noted. Games, switches and resets that tests seed with `page.request.post` (`createSecondGame`, `/games/<id>/switch`, `/status/reset-busy`) are NOT counted as UI setup.
- fresh-default: `launch()` with the default script, no timer change, `openDashboard`. The default Game, idle, 1 s poll.
- fresh-slow-timer: `launch()` (a test may pre-queue one narration reply), `slowTheTimer` (poll 600 s), `openDashboard`. The default Game, idle, no background polling.
- fake-clock: `launch()` (65 may queue one narration reply), `page.clock.install()` plus `slowTheTimer`, then `goto` and `waitForScreen`. Time moves only through `clock.runFor`.
- scripted-options-slow: `launch({options: [...]})` (some also queue narration replies or failing option replies), `slowTheTimer`, `openDashboard`. Options come from queued `<Suggestion>` replies.
- scripted-narration-fast-poll: `launch({narration: [...]})` with a failing or held (60 s delay) narration reply, 1 s poll, `openDashboard`.
- scripted-narration-slow-timer: `launch({narration|quantifier: [...]})` with a held or failing reply, `slowTheTimer`, `openDashboard`.

### games, autoplay, settings

Seeding by `page.request.post` and `prepareData` is not UI setup. Every group starts with `launch()` and `openDashboard`.

games.spec.ts
- fresh-default: default engine, default 1 s timer, the one saved Game of the default data, nothing seeded.
- seeded-2nd-game: default data plus one second Game ("Active Game" or "Second Game") created by POST /games and made active. Tests :268 and :798 call `slowTheTimer` (poll 600 s); :834, :866 and :913 keep the 1 s timer.
- seeded-50-saved: default data plus 50 saved Games and one active "Current Active" Game, all by POST /games (51 calls). Tests :337, :426 and :481 call `slowTheTimer`; :394 keeps the 1 s timer.
- prepareData:custom-presets: extra custom prompt-preset sets written into the data dir (First and Second for :522, Chosen for :593). :522 also seeds an interactive-fiction Game using them by POST.
- prepareData:mode-presets: distinct novel and interactive-fiction mode presets (`prepareDistinctModePresets`) plus a "Both" preset set. :649 adds `second_world` (IF) and a free Persona. :724 seeds a Game that uses the Both presets by POST.
- prepareData:extra-world: default Worlds plus one added World written to the data dir (`if_world` and `if_hero` for :967, `second_world` with two Personas for :1002).
- prepareData:trimmed-worlds: `redmist_estate`, `the_pk_girl` and one Persona removed, plus `world_b` added. :1044 gives `world_b` a Persona and adds a free Persona. :1096 gives `world_b` no Persona.

autoplay.spec.ts
- scripted-narration-turn: narration script of one 1-turn narration then a 60 s held narration; `slowTheTimer`; no seeding.
- slow-timer-default: default engine script, `slowTheTimer`, no seeding.
- slow-held-narration: script of a single narration held for 60 s; `slowTheTimer`; no seeding (the run starts by POST /autoplay in :222 and :290, by UI in :373 and :402).
- slow-held-narration-2-games: script of two narrations held 60 s each; `slowTheTimer`; a second Game created by POST /games, then switched back to Game 1 by POST.

settings.spec.ts
- fresh-default: default engine, default timer, nothing seeded.
- fresh-slow-timer: default engine with `slowTheTimer`, nothing seeded.
- quantifier-failures: script where the Quantifier answers 500 twice; default timer.
- seeded-2nd-connection: a second Connection "Second Connection" created by POST /connections/add before `openDashboard`.

### story_log, screen_more

story_log.spec.ts (all tests: one engine per test, default viewport, no seeded POSTs; item "UI setup" counts sendAction and dialogs, not prepareData or page.request):
- fresh-default: launch() with no script or options; openDashboard; the default Game (opening only, 1 entry, images served). Nothing else before the first scenario step.
- slow-timer: as fresh-default plus slowTheTimer(page), so the poll interval is 600 s and loads happen only when the test asks (askNow).
- no-images: as fresh-default plus page.route on data/images/** that never answers, so the log has no image heights.
- scripted-narration: launch({narration: [...]}) only; texts and delays vary per test (a one-text script, a two-text script, or a 2 s delayed narration), default poll timer.
- scripted-narration+slow-timer: launch({narration: [one text]}) plus slowTheTimer.
- memory-line: launch with narration, a quantifier delay and a delayed memory script, and prepareData that sets max_history_tokens to 1500 in settings.json (seeded by file, not UI).
- single-opening-picture: prepareData rewrites death_flag/world.json so the opening has one local picture (data/images/death_flag/game.png); the test holds that image request (holdRoutes). Not UI setup.

screen_more.spec.ts (one engine per test, default viewport):
- fresh-default: launch(); openDashboard; no timer change.
- slow-timer: launch(); slowTheTimer; openDashboard (scenario 40-43 use the fake-clock group instead).
- scripted-narration+slow-timer: launch({narration: [one 1.5 s delayed text]}); slowTheTimer; openDashboard.
- second-connection+slow-timer: launch(); slowTheTimer; a second Connection seeded with page.request.post /connections/add (not UI setup); openDashboard.
- fake-clock+slow-timer: launch(); page.clock.install(); slowTheTimer; page.goto (not openDashboard) and waits for data-revision; sets data-ask-timeout-ms to 300.

### screen, rewrite

Seeding by `page.request.post` or `prepareData` is not counted as UI setup. Tests of one group share the launch options and the pre-step state; where the reply scripts differ in count or text, that is said. All screen.spec.ts groups call slowTheTimer (poll interval 600 s) unless noted. Clicking the tab under test is navigation and does not count as UI setup.
screen.spec.ts:
- fresh-default: launch() with the default script, slowTheTimer, openDashboard on the Game tab. Line 859 seeds a preset by POST /prompt-presets in the body; line 586 reaches the page via page.goto instead of openDashboard, same state; line 131 seeds a second Game by POST in the step.
- real-clock: launch() default, page.clock.install (fake timers), no slowTheTimer; page.goto only (line 210).
- scripted-narration-short: launch({narration: 1 to 3 plain replies}), slowTheTimer, openDashboard (lines 276, 318, 355). Reply count and text differ per test.
- slow-narration-3: launch with three narration replies, the first held 60 s (line 605).
- scripted-options-and-failures: launch with options, quantifier and narration reply scripts that include 500 answers (line 392).
- prepareData:both-mode-quantifier-preset: launch(undefined, prepareData) that writes a Quantifier preset allowed in both modes (line 684).
- second-connection-seeded: launch() default, slowTheTimer, a second Connection seeded by POST /connections/add, openDashboard (lines 793, 823, 918, 960).
- scripted-options-1: launch with one options reply, slowTheTimer, openDashboard (line 994).
rewrite.spec.ts (all call slowTheTimer then openDashboard):
- fresh-default: launch() with the default script (lines 62, 258).
- scripted-drafts: launch with narration replies that serve as Drafts (1 to 3 replies, some a later action narration); no pre-turn (lines 91, 284, 376, 619, 689).
- scripted-slow-or-failing-drafts: launch with narration replies that hold (delay_ms) or answer 500 (lines 117, 321, 344).
- played-look-turn: launch with a narration script, then the body plays sendAction("look") through the UI so the log holds 3 entries (lines 443, 543, 653); the replies after that are Drafts or retries.
- played-look-turn+quantifier: same as played-look-turn plus a valid Quantifier script, second reply delayed 2 s (line 501).

### characters, personas, worlds, slash_menu, prompt_presets, triggers

- worlds-tab-fresh: fresh default engine (no script), slowTheTimer, openDashboard, click the Worlds tab (navigation only; counted as no UI setup). characters.spec.ts:30 also sets a 1280x500 viewport.
- ready-dashboard-fresh: fresh default engine, openDashboard, wait for network idle and story images (slash_menu.spec.ts, all 7 tests).
- free-persona+active-game-POST: prepareData writes a free Persona, then page.request.post starts a Game with it (seeding, not UI), then Worlds tab.
- prepareData:test_resident-persona: a long-description world Persona written by prepareData, viewport 1280x500, Worlds tab.
- seed-world-POST: a World created with page.request.post (seeding), then Worlds tab.
- prepareData:no-pk-girl+wanderer-persona: prepareData removes one World and adds a free Persona, Worlds tab.
- seed-preset-POST: a prompt preset created with page.request.post, then the Prompt presets tab.
- presets-tab-fresh: fresh default engine, Prompt presets tab.

## Unsure

### dashboard_part1, dashboard, room, swipes, llm_messages, options

- dashboard_part1.spec.ts:85 (merge ?): overlaps :490 and :22 (confirm a preview, then Ready); it adds a second normal send, so check that nothing is lost before dropping it.
- dashboard_part1.spec.ts:138: only the static role/aria attributes could be go-http; tab switching is JS.
- dashboard_part1.spec.ts:187: banner text is server HTML (failure_display_health_test.go has it); the popover click is JS.
- dashboard.spec.ts:92 and :106: the server side is covered in Go; the input restore and the row replacement depend on page JS and morph.
- swipes.spec.ts:4: server state is covered in swipe_switch_test.go; the restore notice is client JS.
- llm_messages.spec.ts:83: filter logic covered in Go; the dropdown reset on a Game switch is a live morph.
- options.spec.ts:38 and :90: the client submits the click; server flow and raw-text render are in Go.

### dashboard_part2

- 868 (`merge ?`): shares setup and assertion with 824, but the Edit-before-send path runs different client code (edit button then Enter). Folding means one test must do both clicks, or the edit path loses coverage.
- 717 (`keep-browser ?`): the X-Chronicler-Game header is set by client JS from data-draft-game. The server answer to a stale header ("active Game changed") might already be in a Go scenario. I did not check.
- 1545 (`go-http ?`): every server-rendered assertion is already in dashboard_controls_test.go:88. The one non-server assertion is a JS click on a disabled button, which does nothing natively. I tagged it go-http. If you want the disabled-click behaviour kept, make it keep-browser.

### games, autoplay, settings

- games.spec.ts:522 (#7): about 80% of it is rendered form values and the saved settings, which games_life_test.go (753 form, 376 save) already covers. The dialog open and close, details closed state and header morph are browser. Kept as keep-browser.
- games.spec.ts:967 (#15): foldable into :649 and :724 by adding the `#game-settings-mode-description` check after world and mode changes. I did not check that the if_world fixture adds nothing the second_world fixture lacks.
- settings.spec.ts:129 (#4): the failed-call line is server text and failure_display_health_test.go:254-257 already covers it. The popover toggle is client JS (dashboard-errors.js), so the test stays in the browser.

### story_log, screen_more

- story_log.spec.ts:484 (merge ?): same lock and unlock mechanism as the swipe lock at :278 and the other-entry check inside :138. The two tests probe different controls, so a merge needs both asserts kept in one test.
- story_log.spec.ts:92 (merge): fully subsumed by enterEdit() in :101, :118 and others. I mark it merge, not go-http, because it needs client JS. Drop it only if the scenario text may fold into scenario 2.
- story_log.spec.ts:408: keep-browser holds because of ArrowDown scrolling. The tabindex and aria-label attributes could be a Go assertion (internal/scenarios/story_log_test.go:311 covers accessible names of icon controls, not the log container).

### screen, rewrite

- screen.spec.ts:586 (13): the served shell and the first /screen could be checked over HTTP, but the one-ask-at-start rule is page JS; kept in the browser.
- screen.spec.ts:994 (22): the no-draft-control rule reads static server markup (hx-trigger=change, data-screen-filter) and could be a Go check per tab; the test also drives tab clicks, so kept in the browser.
- rewrite.spec.ts:284 (5), :344 (7), :501 (10), :619 (12): nearly all assertions are server-rendered panel HTML with Go equivalents (rewrite_test.go:320, :356, :541; rewrite_more_test.go:368, :597). They also click through the live panel swap, so I kept them as keep-browser ?. If one browser test keeps the panel flow end to end (rewrite.spec.ts:543 or :117), these four could become go-http.
- rewrite.spec.ts:689 (14): chat storage is covered in Go. Only "panel closed after reload" is client state, and a Go check of the served shell may cover it.

### characters, personas, worlds, slash_menu, prompt_presets, triggers

- characters.spec.ts:106 and triggers.spec.ts:88: slug logic is pure but the touched/auto-fill wiring is DOM events.
- personas.spec.ts:88: merge with characters.spec.ts:106 because both check the same auto-fill/read-only rules.
- slash_menu.spec.ts:48: node-unit or fold into :20.
- prompt_presets.spec.ts:16: server-rendered, but driven through dialog and HTMX morph.

## Notes from the readers

### dashboard_part1, dashboard, room, swipes, llm_messages, options

- Count: 33 + 5 + 2 + 1 + 2 + 5 = 48 tests, 48 rows.
- Almost the whole set drives page JS, morphs, focus, or held in-flight requests; very few tests are pure server checks.
- dashboard_part1.spec.ts:22, :85, :108, :490 and dashboard.spec.ts:7 all assert "Generating narration…" or Ready after a send; only :85 is a merge candidate.
- llm_messages.spec.ts seeds the DB with python3 (sqlite) and flips the active Game in the DB; a Go rig would do that more simply, but the morph assertion keeps it in the browser.
- room.spec.ts:42 and dashboard_part1.spec.ts:412 are long multi-step tests (more than one scenario step chain).

### dashboard_part2

- Four tests tag several mixed concerns in one body: 309 (#43) has 8 sub-cases (4a, 4b, 4c and more), 542 (#46) has 4 sub-cases, 1269 (#65) has about 8 steps, and 1606 (#72) has 3 sub-cases. They could split, but they cannot move to Go.
- Scenarios 54 and 56 are not tagged anywhere in this file.
- Heavy tests use `holdScreenLoads`, `interceptScreen` (rewrites /screen templates) or `page.route` stubs to force client states. The client JS is what these verify, so none can move to Go.
- No node-unit candidate: the client logic is bound to the DOM (htmx events, input, announcer regions).

### games, autoplay, settings

- No test has more than one scenario tag.
- games.spec.ts:394 and :337 share the same seeding of 50 saved Games, which is slow. Seeding is by HTTP POST /games in a loop, so those tests are dominated by setup, not by the assertions.
- autoplay.spec.ts:290 and :323 test the two directions of one function (followTheRunOfTheDialog in dashboard-game-settings.js) and could share one test.
- games.spec.ts:1044 and :1096 build fixtures with the same rmSync lines.
- Server-side parts of games and autoplay (form render, settings save, run lock) already have Go coverage: games_life_test.go, games_new_game_form_test.go, games_panel_test.go, autoplay_test.go and autoplay_more_test.go.

### story_log, screen_more

- Counts: 45 `test(` calls in my files (story_log.spec.ts 23, screen_more.spec.ts 22), 45 rows. No tests sit inside loops or describe blocks; the `for` loops sit inside test bodies.
- story_log.spec.ts:914 (scenario 22) is four sub-cases in one test. Splitting it is possible, but each sub-case needs the same slow-image setup.
- story_log.spec.ts:236 (scenario 7) holds two sub-flows: the Ctrl and Cmd+Enter shortcuts, then Ctrl+Enter held across a load.
- screen_more.spec.ts:78, :168, :202, :423 and :473 call page internals (Idiomorph, htmx, afterScreenShows, requestsInFlight). These are the closest to node-unit, but they need real Idiomorph, htmx or fetch, so they stay keep-browser. A node test could cover afterScreenShows alone (the dashboard JS that defines it) if it were extracted. I did not check that asset file.
- screen_more.spec.ts:613, :645, :676 and :749 use page.clock to simulate the ask timeout and the idle timeout of streaming. That is page timer logic that is hard to test outside a browser.
- Existing Go coverage of the server side of these scenarios is in internal/scenarios/screen_test.go and screen_protocol_test.go (stamps, 400/409/415 answers, parts). I found nothing for what the page does with the answers, so no row is go-http.

### screen, rewrite

- No test tags more than one scenario. No test is in a loop or describe.
- screen.spec.ts:392 (12) is a large helper-driven test: nine parts, two moves each. It is the heaviest browser test in these files and splitting it per part would be possible. screen.spec.ts:276 (9) overlaps its story-log leg but adds three loads and new content, so I did not tag merge.
- rewrite.spec.ts:117 (3) is geometry and scroll heavy (scrollMetrics helper) and must stay in the browser.
- screen.spec.ts:918 (20) and :960 (21) use holdRoutes (held in-flight request) from support/screen.ts.

### characters, personas, worlds, slash_menu, prompt_presets, triggers

- Group 6 was classified by the coordinator (25 tests: characters 6, personas 4, worlds 4, slash_menu 7, prompt_presets 2, triggers 2).
