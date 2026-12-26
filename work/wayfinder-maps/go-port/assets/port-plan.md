# Port plan: Chronicler Engine from Rust to Go

Status: approved by the owner on 2026-12-19. Written for [ticket 09](../../../_closed/language-port/issues/09-task-write-the-port-plan.md) on 2026-12-19. Reviewed by the coordinator with `/improve-ai-plan` and `/sharpen` on 2026-12-19: slice T and risk 15 added (the trial and eval tools read the database), and Questions 1 and 3 changed (Autoplay is on the Keep list; the prompt bytes are fixed by ticket 07).

Labels: **[K]** known (a path or URL is named), **[I]** inferred (follows from known facts), **[G]** guessed (an estimate or a proposal that no run has tested). Paths that start with `LP/` mean `work/_closed/language-port/`. The [go-port map](../map.md) runs this plan, one ticket per slice. Words follow `CONTEXT.md`.

## 0. What the plan follows

These decisions are settled. The plan does not reopen them.

- **Port, one switch at full parity, shared files, stop rule, `harper-ls`:** `LP/issues/04-grilling-decide-whether-to-port-to-go.md`, Answer, decisions 1 to 6 [K].
- **The inside is redesigned, what the player sees is fixed, two clean-room designs, the test strategy, the TLA+ models with trace validation, the tools, the small Go repo:** `LP/issues/07-grilling-decide-the-go-native-design-and-test-strategy.md`, Answer, decisions 1 to 12 [K].
- **New owner direction, 2026-12-19:** the `work/` folder and a large part of the workflow skills in `.agents/skills/` never move into the Go repo. The Go repo will become public. The long-term home of the work records and the skills (a separate private repo, this repo as the archive, or a shared repo) is not decided. The plan does not decide it [K, owner message of 2026-12-19].

Three rules of the plan follow from these decisions:

1. A slice reads the tickets that belong to it. It does not copy them. The Go repo holds no ticket, no work record and no workflow skill.
2. The Go repo has its own words only through the copy of `CONTEXT.md`. A comment, a doc or a test name in the Go repo never cites a `work/` path, a Rust ticket number or a Rust source path.
3. The Rust repo stays playable until the switch. A Game does not move from one version to the other [K, ticket 04, decision 3].

## 1. The parity list

**This is a proposal for the owner to approve.** The default is that everything in `docs/specs/` is before the switch. The specs hold 42 files and 813 scenarios: 597 in 25 server files and 216 in 17 browser files [K, `grep -c '^#### Scenario' docs/specs/*.md`]. Each scenario is covered at least once or skipped with a written reason [K, ticket 07, decision 4].

Slice 1 covers 97 server scenarios and 10 browser scenarios today. The rest is on the skip list of the Go repo [K, `/workspace/chronicler-engine-go/internal/guardrails/skips.go`, `tests/browser/`].

| # | Part (tab or feature) | Spec files (scenarios) | Total | Switch | Reason |
|---|---|---|--:|---|---|
| 1 | Game tab: the turn (Send, Continue, Impersonate, Guide, the other commands) | `actions` 43 (8 of them are the text check, row 10) | 43 | before | The player plays with it every session. |
| 2 | Game tab: Retry and Swipes | `swipe_new` 30, `swipe_switch` 6, `browser_swipes` 1 | 37 | before | Retry is the main way to fix a Narration. |
| 3 | Game tab: story log, history edit, visual sidebar | `story_log` 25, `browser_story_log` 23, `visual_sidebar` 5 | 53 | before | The player reads and edits it every session. |
| 4 | Game tab: failure line, status display, Stop, dock states | `failure_display` 25, `dashboard` 27, `browser_dashboard` 69 | 121 | before | It holds the busy state that the clean-room design (a) covers. |
| 5 | Game tab: Options, the dock, the slash menu | `options` 30, `browser_options` 5, `browser_slash_menu` 7 | 42 | before | The dock is part of the Action area. |
| 6 | Game tab: story memory and the keyed Lorebook | `story_memory` 43 | 43 | before | It changes the prompt of each Narration. |
| 7 | Game tab: Triggers that fire, Retrigger, Room change | `retrigger` 9, `room` 10, `browser_room` 2 | 21 | before | A World file can hold Triggers, so a Game can fire them. |
| 8 | Game tab: Rewrite and Drafts | `rewrite` 44, `browser_rewrite` 14 | 58 | before | Draft is in the clean-room design (a). |
| 9 | Game tab: Autoplay | `autoplay` 32, `browser_autoplay` 8 | 40 | before | Autoplay is in the clean-room design (a), and it is on the Keep list of the friction summary [K, `LP/assets/friction/summary.md`]. |
| 10 | Text check (Harper) | `actions` 36 to 43 (counted in row 1) | 0 new | before | Ticket 04, decision 6, fixes it with the `.exe` on Windows. |
| 11 | Games tab, narrator mode, Reset | `games` 53, `narrator_mode` 3, `reset` 7, `browser_games` 18 | 81 | before | The player cannot play a second Game without it. |
| 12 | Settings tab: Connections, roles, text-check mode | `settings` 48, `browser_settings` 5 | 53 | before | The player picks the model with it. |
| 13 | LLM messages tab | `llm_messages` 13, `browser_llm_messages` 2 | 15 | before | The tab is the main debug view of a prompt. |
| 14 | Prompt Presets tab | `prompt_presets` 43, `browser_prompt_presets` 2 | 45 | before | The prompts of a Game come from presets. |
| 15 | Worlds tab: World, Character, Persona and Trigger editors, portraits | `worlds` 24, `characters` 18, `personas` 14, `triggers` 8, `browser_worlds` 4, `browser_characters` 6, `browser_personas` 4, `browser_triggers` 2 | 80 | before | The default. The owner may edit data files only: Question 1. |
| 16 | Screen, revision and the dashboard shell | `screen` 29, `changes` 8, `browser_screen` 44 | 81 | before | Every part of the screen depends on it. |
| 17 | Start-up, data seeding, `--seed-dir`, the Windows `.exe` with `harper-ls.exe` | none (bootstrap tests) | 0 | before | The owner plays from a binary. |
| 18 | The trial and eval tools: `scripts/trial.py`, `scripts/blind_playtest.py` (on `new-worlds/integration`), `scripts/eval/` | none (their own Python tests) | 0 | before | The new-worlds work runs trials with them. They read the Rust database tables directly (slice T). |
| | **Sum of spec scenarios** | | **813** | | |

Counts [K, computed from the spec files; the 16 rows with scenarios add to 813]. Server scenarios: 597. Browser scenarios: 216.

**Before the switch:** 16 parts with 813 scenarios, plus rows 17 and 18 (no scenarios). **After the switch:** 0 spec scenarios.

**After the switch, by design** (new features, not parity): server-pushed updates and the streaming of the Narration, two Games in two tabs, and everything in group (ii) of section 5. The Go code leaves room for streaming and two tabs now: the Game id in each route, and a draft slot in the busy state [K, ticket 07, decision 1].

**A part that the owner may not use.** I do not decide it. I ask in Question 1 about the editors (row 15). The editors are the largest single cost: 80 scenarios and about 1,420 Go lines [G] (slice 13 in section 2).

## 2. The slices in order

### 2.1 The method of the sizes

- **Rust surface [K].** `src/` holds 35,770 production lines in `.rs` files (not `*_tests.rs`, not `src/test_support/`), counted with `wc -l`. `schema.sql` adds 204 lines. The ticket description says about 38k.
- **Slice 1 is done [K].** It has 9,836 production lines in the Go repo, with the test kit and the guardrails (`LP/assets/first-slice-measure/packages.md`). Without the test kit it has 8,076 lines (`LP/assets/first-slice-fit-report.md`, section 6).
- **Ratio [K for slice 1].** Go lines divided by Rust lines on the slice path: 9,836 / 23,386 = 0.42 (fit report, section 6). The fit report gives 0.35 (low) to 0.50 (high).
- **What is left [I].** The slice-1 surface counts whole Rust files on the slice path: 23,386 of 34,114 lines (`LP/assets/first-slice-surface.md`, section 7). So 10,728 Rust lines are left.
- **The own areas of the slices below add to 17,724 Rust lines [K, wc on the paths named in each slice].** That is more than 10,728, because slice 1 already ported a part of the areas of the Games, Settings, screen and Room routes [I].
- **Correction [G].** I scale each own area by 10,728 / 17,724 = 0.605. The size of a slice is its own Rust area × 0.605 × 0.42 = **× 0.254**. If the own areas were all new, the factor would be 0.42 and the total would be about 18.8k lines [I]. I say so in the range of section 4.
- **Fixed allowances [G].** Setup, the rework of slice 1, the trace observers, the fixes that the browser scenarios force and the parity close have no Rust area. I give each a guess. Slice 1 needed 10 such production fixes, at about 20 to 60 lines each [K, `LP/assets/first-slice-fit-report.md`, section 5; the line figure is [G]].

### 2.2 The order and why

1. **Setup (P).** The checks and the copy of the shared files come first. Every later slice depends on them.
2. **Two clean-room designs (D1, D2).** Ticket 07, decision 2, says the designs come before the code that depends on them. The Job and busy state come first, then storage. Storage needs the list of what a Job saves in one step.
3. **The rework of slice 1 (S1).** The first slice's Job, busy state, failure line and storage are rewritten to the designs where they differ [K, ticket 09 brief].
4. **Screen sync (S2).** It is model 2 of three. It is next because slice 1 already built the screen protocol and the revision. Models come in the order Job, screen sync, Game life [K, ticket 07, decision 11].
5. **What lets the owner play soonest [I].** The owner plays a Game with real models in this order: Retry and Swipes (S3), Settings and providers (S4), the Games tab (S5), Options (S6). S7 then proves the browser shell against everything built so far.
6. **The rest by how much it changes a prompt and how much it costs.** Story memory (S8), Triggers and Rooms (S9), Prompt Presets (S10), Rewrite (S11), Autoplay (S12), the editors (S13), the text check (S14). The two most costly and most uncertain parts come last, so a stop at a checkpoint loses the least.
7. **The parity close (S15).** It proves what the first slice did not prove (fit report, section 7).

### 2.3 What every slice must show (the common done-when)

A slice is done when all of these hold. A slice names only what is extra.

- **The shared files are synced at the slice start** (section 6.1). Any change in `docs/specs/` since the last sync is part of the slice: its new or changed scenarios join the slice's list.
- **Each scenario of the slice is covered by one test at least, or it is skipped with a written reason** on the skip list [K, ticket 07, decision 4]. The tag in the test names the spec file and scenario number [K, `/workspace/chronicler-engine-go/tests/browser/run.py` and AGENTS.md of the Go repo].
- **Where a prompt is involved, the prompt is proved byte for byte.** The proof compares the bytes that the Go server sends with a request that the Rust build recorded for the same Game, the same history and the scripted model. The method and the test package are those of slice 1 (`internal/promptproof`, commit `cda24dd`) [K, `/workspace/chronicler-engine-go`, `git log`].
- **The browser scenarios of the slice pass** under the browser slot (section 6.3), on Playwright's virtual clock.
- **The gate is green** (section 6.2): vet, `golangci-lint`, `go test -race ./...`, the drift check, and trace validation when the slice reaches a model.
- **A `rapid` sequence test covers the state that the slice adds**, against the in-memory store and the scripted model [K, ticket 07, decision 4].
- **The package budgets and the six levers hold** (section 4.3).
- **`docs/fit-notes.md` lists each place where the spec and the Rust build disagree**, and says which one the slice followed. The owner sees each new row once [K, `LP/assets/first-slice-fit-report.md`, section 5, 14 rows today].

### 2.4 The slices

The table lists the counts. "F" is the first slice, also called "slice 1" in this plan. "S1" is the rework of it. The blocks below the table give the paths and the extra done-when.

"Server" and "browser" are scenario counts that the slice must add to the covered list. "Own Rust" is the Rust production area of the slice [K, wc]. "Go lines" is **guessed [G]**: own Rust × 0.254, or a fixed allowance.

| Slice | Name | Server | Browser | Own Rust | Go lines [G] | Cumulative | % of 15.9k | Depends on |
|---|---|--:|--:|--:|--:|--:|--:|---|
| F | First slice (done) | 97 | 10 | 23,386 on the slice path | 9,836 [K] | 9,836 | 62 | — |
| P | Setup | 0 | 0 | — | 250 (fixed) | 10,086 | 63 | F |
| D1 | Design (a): Job, busy state, failure messages, Autoplay, Draft | 0 | 0 | — | 0 (docs and a TLA+ model) | 10,086 | 63 | P |
| D2 | Design (b): storage shape | 0 | 0 | — | 0 (docs) | 10,086 | 63 | D1 |
| S1 | Rework of the first slice to D1 and D2 | 3 | 0 | — | 600 (fixed) | 10,686 | 67 | D1, D2 |
| S2 | Screen sync (model 2) and the server scenarios of the shell | 43 | 0 | 703 | 380 (180 + 200 observer) | 11,066 | 70 | S1 |
| S3 | Retry, Swipes, Impersonate, story edits | 67 | 1 | 592 | 150 | 11,216 | 71 | S1 |
| S4 | Settings, providers, LLM messages | 61 | 7 | 2,783 | 710 | 11,926 | 75 | S1, S3 |
| S5 | Games, narrator mode, Reset, Game life (model 3) | 45 | 18 | 1,879 | 480 | 12,406 | 78 | S2, S4 |
| S6 | Options and the dock | 30 | 12 | 358 | 90 | 12,496 | 79 | S3 |
| S7 | Browser shell parity | 0 | 126 | — | 300 (fixed) | 12,796 | 80 | S2, S5, S6 |
| S8 | Story memory and the Lorebook | 43 | 0 | 1,578 | 400 | 13,196 | 83 | S3 |
| S9 | Triggers and Rooms | 19 | 2 | 1,565 | 400 | 13,596 | 86 | S3 |
| S10 | Prompt Presets | 43 | 2 | 1,306 | 330 | 13,926 | 88 | S4 |
| S11 | Rewrite and Drafts | 44 | 14 | 721 | 180 | 14,106 | 89 | S3, S10 |
| S12 | Autoplay | 32 | 8 | 322 | 80 | 14,186 | 89 | S3, S11 |
| S13 | World editors | 64 | 16 | 5,575 | 1,420 | 15,606 | 98 | S1, S4 |
| S14 | Text check (Harper) and the Windows `.exe` | 6 | 0 | 342 | 90 | 15,696 | 99 | S3 |
| T | Trial and eval tools read a Game through the export | 0 | 0 | — | 150 (fixed) | 15,846 | 100 | D2, S8 |
| S15 | Parity close | 0 | 0 | — | 200 (fixed) | 16,046 | 100 | all |
| | **Sum** | **597** | **216** | | **16,046** (9,836 known + 6,210 guessed) | | | |

Check [K]: the server column adds to 597 and the browser column to 216; both add to the 813 of section 1. The guessed lines add to 6,210: 250 + 600 + 380 + 150 + 710 + 480 + 90 + 300 + 400 + 400 + 330 + 180 + 80 + 1,420 + 90 + 150 + 200. The percent column uses 15.9k, as section 4.1 does; slice T adds about 1 %.

**Range [G].** With the ratio 0.35 on the scaled areas the total is about 15.1k. With 0.50 it is about 16.8k. If the own areas are all new (no correction), it is about 18.8k. The fit report guessed 13k to 19k with 16k most likely (`LP/assets/first-slice-fit-report.md`, section 6). This sum agrees with the middle of that guess [I]. Tests are 25k to 35k lines and templates 1,000 to 1,500 lines [G, same section]; the plan does not size them.

Paths use `src/` of the Rust repo. "http" is `src/adapters/driving/http/`.

#### P — Setup

- **Replaces:** the Rust-era tools that ticket 07 decision 8 drops or keeps: `build.py` (dropped), the browser slot (kept, script moved), the TLA+ skill (rewritten).
- **Work:** the shared-file copy and its check, the gate script, the edit-loop commands, `mise.toml` with TLC and the JDK, the copy of the browser-slot script, `golangci-lint` with the recommended config, the short `AGENTS.md`, the pre-public check (section 6.7). Section 6 gives each.
- **Done when:** a clean clone runs the gate green on the first slice; the drift check fails when one byte of a shared file changes; `tests/browser/run.py` no longer reads a path in `/workspace/chronicler-engine`; the Go repo holds no `work/` path (the pre-public check passes).
- **Go lines [G]:** 250 (the drift check, the observer interface stubs, the guardrails that the slice needs).

#### D1 — Design (a): the Job, the busy state, the failure messages

- **What:** the clean-room design of section 3. It covers the Job, the busy state, the failure line and the failure messages, Autoplay and Draft. Model 1 (Job and busy state) is part of the result.
- **Spec files that feed it:** `actions`, `failure_display`, `dashboard`, `autoplay`, `rewrite` (the Draft Job), `changes`, `screen` (the busy refusal, the stale Game header) [K, the endpoints of each file].
- **Open tickets that feed it** (section 5, group i): invariant-audit 03, 10, 13; fable-audit 03; nuance-audit 05.
- **Done when:** the steps of section 3.2 are done and judged by section 3.4 ([go-port ticket 02](../issues/02-task-design-the-job-and-busy-state.md)).

#### D2 — Design (b): the storage shape

- **What:** the clean-room design of the storage. The Go version builds a database from an empty one by fixed migration steps that never change once shipped. The stored structs are separate from the domain types. The shipped Worlds and presets are read-only resources, and the person's edits are copies [K, ticket 07, decision 3].
- **Open tickets that feed it** (group i): invariant-audit 07, 08, 11, 12; nuance-audit 02.
- **It also fixes the format of `chronicler export`** (slice T), because the export is a view of the storage shape.
- **Done when:** the steps of section 3.3 are done and judged by section 3.4 ([go-port ticket 03](../issues/03-task-design-the-storage-shape.md)).

#### S1 — Rework of the first slice

- **Replaces in Go:** `internal/application/busy`, `job`, `calls`, `games`, `internal/adapters/storage/*`, `internal/domain/failure` as far as D1 and D2 differ [I, from `LP/assets/first-slice-measure/packages.md`: 315 + 420 + 306 + 238 + 379 + 379 + 168 + 158 lines].
- **Done when:** the 107 covered scenarios of slice 1 and the 3 open scenarios of `failure_display` (2, 4, 23) pass; model 1 and trace validation run in the gate on every scenario test and every `rapid` sequence; the draft slot exists in the busy state; every route carries the Game id; the one-switch storage tests pass on SQLite and the in-memory store with the same suite (`storecontract`); the prompt proofs of slice 1 pass again.
- **Open tickets read** (group i): invariant-audit 17 and 18 (Quantifier and sanitize); pending 52 (the domain reads the clock).
- **Go lines [G]:** +600 net. The observer and the new migrations add lines. The rework removes some.

#### S2 — Screen sync and the shell (server side)

- **Specs:** `screen` 25 left of 29, `changes` 2 left of 8, `dashboard` 16 left of 27 (server) = 43.
- **Rust areas (703 lines):** http `screen/`, `layout/`, `debug/`, `bootstrap/`; `src/application/debug/`.
- **Done when:** model 2 (screen sync: revision, the screen load, the stale header, the dialog Saving state as far as the server sees it) passes TLC; trace validation of the revision and the `GET /changes` answers runs in the gate; the 43 scenarios are covered.
- **Open tickets read:** fable-audit 02 (group A, the screen and the forms); invariant-audit 15 (HTTP and JS contract); nuance-audit 03 (a value that is absent or does not parse); retro-issue-bucket 225.
- **Go lines [G]:** 180 (703 × 0.254) + 200 for the observer = 380.

#### S3 — Retry, Swipes, Impersonate, story edits

- **Specs:** `actions` 16 left (3, 5, 7, 8, 9, 10, 11, 21, 28 to 35), `swipe_new` 30, `swipe_switch` 6, `story_log` 15 left, `browser_swipes` 1 = 67 server + 1 browser.
- **Rust areas (592 lines):** http `history/`; `src/application/generation/gate/game_writer/story_edits.rs`; the Retry, Swipe and Impersonate branches of `src/application/pipeline/job.rs` (1,207 lines whole; the branch share is guessed at 400).
- **Done when:** prompt proofs for Retry, Impersonate and Guide; the Swipe rules of `CONTEXT.md` (one Swipe per Scenario, the active Swipe) hold in a `rapid` sequence.
- **Open tickets read:** invariant-audit 09 (empty Message text).
- **Go lines [G]:** 150.

#### S4 — Settings, providers, LLM messages

- **Specs:** `settings` 48, `llm_messages` 13, `browser_settings` 5, `browser_llm_messages` 2.
- **Rust areas (2,783 lines):** http `settings/`; `src/application/settings_service.rs`, `connection_test_service.rs`, `llm_recorder.rs`; `src/adapters/driven/storage/{settings,llm_messages}.rs` and their models and mappers; `src/domain/model/{settings,llm_backend,llm_message}.rs`. The Rust LLM adapter (864 lines) is left out because slice 1 has `internal/adapters/llm` [K, Go repo layout].
- **Done when:** a Connection test and a real model answer work for each provider family that the Rust build supports; the model workarounds are ported with their own tests; the payload shapes that the providers receive are proved byte for byte against recorded Rust requests; the `.env` loading is proved on Linux and by a unit test of the path rules on Windows.
- **Open tickets read:** pending 101 (Ollama cuts the prompt); retro-issue-bucket 232 (a model workaround cites a recorded answer); fable-audit 06 (group A, the model call).
- **Go lines [G]:** 710.

#### S5 — Games, narrator mode, Reset, Game life

- **Specs:** `games` 35 left of 53, `narrator_mode` 3, `reset` 7, `browser_games` 18.
- **Rust areas (1,879 lines):** http `games/`; `src/application/games/`; `src/adapters/driven/storage/games.rs`; `src/domain/model/{saved_games_page,scenario}.rs` and `utils/{game_name,name_uniqueness,scenario_defaults}.rs`.
- **Done when:** model 3 (the life of a Game: create, switch, delete, reset, in every order with a running Job) passes TLC; trace validation of it runs in the gate; the prompt proofs for an Interactive Fiction Game (preset and Narrator Mode inheritance) pass.
- **Open tickets read:** none beyond group (i) rows that already name D1 and D2.
- **Go lines [G]:** 480.

#### S6 — Options and the dock

- **Specs:** `options` 30, `browser_options` 5, `browser_slash_menu` 7.
- **Rust areas (358 lines):** `src/application/agents/options/`, `src/domain/model/dock.rs`, `src/adapters/driven/storage/docks.rs`.
- **Done when:** the Options Agent prompt is proved byte for byte; the Options that arrive after Send is free are covered by trace validation (model 1 already has this state).
- **Open tickets read:** pending 86 (sequence tests of the dock record).
- **Go lines [G]:** 90.

#### S7 — Browser shell parity

- **Specs:** `browser_dashboard` 64 left of 69, `browser_screen` 41 left of 44, `browser_story_log` 21 left of 23 = 126 browser scenarios.
- **Rust areas:** none (the dashboard JS is copied and does not change).
- **Done when:** the 126 scenarios pass on the virtual clock, with the text checker behind a scripted fake (the real Harper comes in S14); the DOM of both servers matches part by part for each of the 16 screen parts on one Game [the fit report lists that this was not done, section 7]; the markdown parity (`goldmark` against `pulldown-cmark`) is proved on a story longer than the opening.
- **Go lines [G]:** 300 (the fixes that the scenarios force; slice 1 needed 10 fixes for 107 scenarios).

#### S8 — Story memory and the Lorebook

- **Specs:** `story_memory` 43.
- **Rust areas (1,578 lines):** `src/application/agents/memory/`; `src/application/prompting/builders/{lore_placement,story_memory}.rs`; `src/domain/model/{lorebook,memory_entry,history_cut}.rs`.
- **Done when:** prompt proofs for the memory writer, the keyed Lorebook placement, the Author's Note and the history cut when the budget overflows; `rapid` property tests for the history cut, the token budget and the sanitizing of `{{...}}`: these are the gaps that `gremlins` found (72 surviving mutants in prompt assembly) [K, `LP/assets/go-tooling-results.md`].
- **Open tickets read:** invariant-audit 04 (size limits of agent calls), 19 (the writer call limit); retro-issue-bucket 212 (prompt and output sanitizing).
- **Go lines [G]:** 400.

#### S9 — Triggers and Rooms

- **Specs:** `retrigger` 9, `room` 10, `browser_room` 2.
- **Rust areas (1,565 lines):** http `chat_window/`; `src/application/trigger_catalogue.rs`; `src/domain/model/{trigger,card_change}.rs`, `utils/added_rooms.rs`; `src/application/agents/room_context.rs`; `src/domain/model/state/{event_record,movement}.rs`.
- **Done when:** a Trigger fires in the Job that writes the Input, and the event Narration prompt is proved byte for byte; the card changes are covered; a Retrigger does not roll back state; the Room change runs no model call.
- **Open tickets read:** invariant-audit 01 (game rules); pending 86 (a walk back into added Rooms).
- **Go lines [G]:** 400.

#### S10 — Prompt Presets

- **Specs:** `prompt_presets` 43, `browser_prompt_presets` 2.
- **Rust areas (1,306 lines):** http `prompt_presets/` and `builders/presets.rs`; `src/application/prompt_preset_service.rs`; `src/adapters/driven/storage/presets.rs`; `src/domain/model/{prompt_preset,prompt_part}.rs`.
- **Done when:** each shipped preset renders the same bytes as the Rust build for one Game of each Narrator Mode; the presets are read-only resources and an edit is a copy (D2).
- **Open tickets read:** invariant-audit 08 (the deleted-preset race, with D2).
- **Go lines [G]:** 330.

#### S11 — Rewrite and Drafts

- **Specs:** `rewrite` 44, `browser_rewrite` 14.
- **Rust areas (721 lines):** http `rewrite/`; `src/adapters/driven/storage/rewrite.rs`; `src/domain/model/rewrite.rs`.
- **Done when:** the Draft Job uses the draft slot of the busy state; the Rewrite prompt is proved byte for byte; trace validation covers a Draft Job that is stopped at each model call; the owner has used the panel to refit one Narration (the map `rewrite` asks for this use check) [K, `work/wayfinder-maps/rewrite/map.md`, Destination].
- **Open tickets read:** pending 94 (a browser check that flakes under load; the virtual clock should remove it).
- **Go lines [G]:** 180.

#### S12 — Autoplay

- **Specs:** `autoplay` 32, `browser_autoplay` 8.
- **Rust areas (322 lines):** `src/application/autoplay/`; http `autoplay/`.
- **Done when:** the run holds its Game between two Jobs (trace validation); the Stop of a run, the budget and the accept that cannot read a record are covered.
- **Open tickets read:** none. Pending 03 (history of runs) is after the switch.
- **Go lines [G]:** 80. The size is small because the run logic is mostly in D1's busy state [I].

#### S13 — World editors

- **Specs:** `worlds` 24, `characters` 18, `personas` 14, `triggers` 8, and the four browser files (16).
- **Rust areas (5,575 lines):** http `{worlds,characters,personas,triggers,images}/`, `builders/{card_submission,copy_dialog,trigger_view}.rs`; `src/application/{character,persona,world,image}_catalogue.rs`, `portrait_upload.rs`, `utils/card_copy.rs`; `src/adapters/driven/storage/{characters,personas,worlds,images,deleted_seeds}.rs`; `src/domain/model/utils/card_validation.rs`.
- **Done when:** each editor saves as a copy of the shipped data (D2); the portrait upload and the image route pass the path scenarios; a World file that a Rust-era author wrote loads.
- **Open tickets read:** invariant-audit 02 (runtime World validation).
- **Go lines [G]:** 1,420. **If the owner does not use the editors, this slice moves after the switch** (Question 1).

#### S14 — Text check and the Windows `.exe`

- **Specs:** `actions` 36, 37, 38, 39, 40, 43 (6 server scenarios).
- **Rust areas (342 lines):** `src/adapters/driven/text_check/`, `adapters/driven/utils/harper.rs`, `src/application/action_check.rs`, `ports/text_checker.rs`.
- **Done when:** `harper-ls` 3.4.0 runs as a supervised stdio helper behind the `TextChecker` port (section 6.4); the six scenarios pass with the real helper; the helper starts with a warm-up check; a missing or crashed helper gives the failure line that the spec words; the Windows `.exe` starts with `harper-ls.exe` beside it, serves the dashboard and answers a check.
- **Go lines [G]:** 90 plus the supervisor, which the 0.254 ratio may not cover; I keep 90 because the Harper spike's throwaway client was small [I, `LP/assets/harper-spike/results.md`, section 2].

#### T — Trial and eval tools

- **Why [K, coordinator review of 2026-12-19].** `scripts/trial.py` (2,390 lines) opens the server's database with `sqlite3` and reads the Rust tables `games`, `messages`, `message_swipes`, the memory entries, `personas`, `characters`, `card_changes`, `llm_messages` and `settings`, and it writes `settings.connections` (lines 251 to 709). `scripts/eval/case_builders.py` reads `llm_messages` and `games` the same way (line 190). D2 redesigns storage [K, ticket 07, decision 3], so both break on the Go database. The new-worlds trials depend on them.
- **Work [G, a proposal for the owner, Question 3]:** the Go binary gets one read-only export: `chronicler export --db <path> --game <id>` writes the Game, its story with the Swipes, its memory entries, its card changes and its LLM messages as JSON in the words of `CONTEXT.md`. The trial and eval tools read that JSON instead of the tables. They set the Connections through the Settings routes instead of an SQL write. The same export is the one-time export of saves that ticket 07, decision 3 allows.
- **Done when:** `trial.py run`, `resume`, `rebuild` and `compare`, `blind_playtest.py` and the eval case builders run against the Go server and give the same pack for one recorded Game as against the Rust server; their Python tests pass.
- **Go lines [G]:** 150 for the export. The Python changes are not counted.
- **Where the tools live** follows the owner's open decision on the work records and skills (section 6.6). Until then they stay in this repo.

#### S15 — Parity close

- **Done when:** the skip list holds no scenario of `docs/specs/`, except skips with a reason that the owner has approved; each item of "What the slice did not test" in the fit report (section 7) has a proof or a named skip; the Windows `.exe` has run a Game with the mock model; the coordinator drives a real-model session in Chrome and records the evidence (as in ticket 03, stage 5); the pre-public check (section 6.7) passes; the owner plays one agreed session.
- **Go lines [G]:** 200.

## 3. The clean-room designs

Ticket 07 sets two clean-room designs: **(a)** the Job, the busy state and the failure messages, including Autoplay and Draft; **(b)** the storage shape. The method is that of `work/_closed/turn-state-model/` tickets 15 to 25 [K, ticket 07, decision 2]. The spec of (a) is a TLA+ model in spec words plus the spec scenarios. TLC checks the model first, and then trace validation judges the code of each blind design [K, ticket 07, decisions 5, 10, 11 and 12].

### 3.1 Where each design runs

The order is P, then D1, then D2, then S1. D2 follows D1 because the storage design needs the list of what a Job saves in one step [I]. D1 and D2 do not run at the same time as a slice that writes Job or storage code. The slices S3 to S14 start after S1.

### 3.2 The steps of design (a), the Job and busy state (D1)

1. **Spec words.** A `strong-implementer` writes the clean spec: one requirement for each observable rule of the scenarios of `actions`, `failure_display`, `dashboard`, `autoplay`, `rewrite`, `changes` and `screen` (the lists in section 2.4, D1), in the words of `CONTEXT.md`. No code, no Rust name, no Rust path. The October spec had 81 requirements and 17 open questions [K, `work/_closed/turn-state-model/issues/19-review-clean-spec.md`, Answer].
2. **The model in spec words.** The same agent writes the TLA+ model: states are what a scenario can observe, actions are what a person or the model does, and each rule names its spec scenario [K, ticket 07, decision 5]. It has a draft slot for the Draft Job and a place for the Options that arrive after Send is free. TLC checks it. A TLC counterexample is a gap in the specs: the coordinator takes it to the owner.
3. **The leak check.** `work/_closed/turn-state-model/assets/research-15-leakcheck.py` runs on the spec, the model and the prompt. It must find 0 `src/` names, paths and `.rs` names [K, same ticket 20 Answer]. **The existing model `.agents/skills/verify-gate/model/VerifyGate.tla` is not given to a blind designer.** It came from the Rust code [I]. The coordinator reads it after the blind designs, only to compare [G].
4. **Review of the spec.** A `reviewer` role checks the spec for leaks and for conflicts inside it, as `judge-glm` did in October [K, ticket 19 Answer]. The owner signs off the requirements.
5. **Walled blind designs.** Each designer gets the spec, the model and a fixed interface (the ports `Store`, `Model`, `Clock` and the observer of trace validation), and nothing else. It writes (i) a design with a requirement trace, (ii) the Go source of the busy-state and Job packages against that interface, and (iii) its open questions. The command is the one that worked in October: `pi --no-session --no-context-files --no-skills --no-extensions --no-prompt-templates --no-mcp --no-approve --no-tools` with one provider extension and the prompt in one `-p` argument [K, `work/_closed/turn-state-model/issues/20-run-walled-clean-designs.md`, Answer]. A canary run first shows that the seat has no tool and no project text [K, same Answer].
6. **Owner answers.** The coordinator merges the open questions of the designs into one gap list. The owner answers them in one `/lplan` round, as in tickets 20 and 21 [K]. The answers go into the spec and the model. TLC runs again.
7. **Judging by trace validation** (section 3.4).
8. **The target design.** The coordinator writes the target design from the judged designs and the owner's answers (October ticket 22). It goes to `docs/design.md` of the Go repo as one section, without ticket numbers.
9. **The compare step.** The coordinator compares the target design with the code of slice 1 and lists the differences. This list is the work of S1 (October ticket 23, with slice 1 in place of the Rust code) [I].

### 3.3 The steps of design (b), storage (D2)

Steps 1, 3, 4, 5 and 6 are as in 3.2, with these differences.

- **The spec** is a list of storage facts in the words of `CONTEXT.md`: what a Game, a Message, a Swipe, a Scenario, a Draft and a Connection keep; what one Job saves in one step (from D1); what never changes once shipped; what is a copy of a shipped World or preset.
- **No model.** The rules are not about the order of parallel steps. The judge is a test suite instead (3.4).
- **A designer never reads a Rust save database or `src/adapters/driven/storage/`** [K, ticket 07, decision 3]. The spec says what is saved. It does not say how Rust names its columns.

### 3.4 How the designs are judged

**Design (a), by trace validation [K, ticket 07, decisions 10 and 12; precedent etcd-io/raft PR #113, https://github.com/etcd-io/raft/pull/113].**

1. The coordinator, not an agent, puts the Go source of one design in a scratch worktree of the Go repo. A compile-fix pass is allowed by an `implementer`: it may change only what stops the build, and its diff is kept [G].
2. Run `go vet`, `golangci-lint`, `go test -race` on the Job and busy-state packages with the existing scenario tests of slice 1, and the `rapid` sequences.
3. The busy state reports each step to an observer, in spec words, under the lock of its Game. Each test writes a log of its steps.
4. TLC checks that each log is a run that the model allows. A log that the model does not allow fails the check.
5. The score of a design: the count of scenarios that pass, the count of logs that TLC rejects, the count of `-race` failures, the lines of code. A design with a TLC-rejected log is not chosen, unless the model is wrong. In that case the coordinator and the owner fix the model, and all designs run again.
6. A reader (`judge-sonnet`, blind to the designer names) lists the differences that the tests do not show (naming, the shape of the packages, the open questions that the designers answered differently).

**Design (b), by contract and sequence tests [G].** The `storecontract` suite runs on SQLite and on the in-memory store. A migration test builds the database from empty and checks the shape at each step. A `rapid` sequence of saves, edits and deletes runs on both stores and compares them. A design whose stored structs leak into the domain types fails a guardrail.

### 3.5 Which models write and judge [K, owner 2026-12-19]

The October run used `opencode-go/glm-5.3-flash`, `opencode-go/kimi-k2.7-code` and, added by the owner, `anthropic/claude-opus-5-5 --thinking xhigh` [K, ticket 20 Answer].

Available now [K, `~/.pi/agent/models-store.json`, `/workspace/chronicler-engine/.pi/agents/*.md`, `.agents/agents/*.md`]:

- **Provider `opencode-go`:** `glm-5.3`, `glm-5.3-flash`, `kimi-k3`, `kimi-k3.1-pro`, `deepseek-v4-pro`, `deepseek-v4.1-flash`, `qwen3.8-max`, `minimax-m4` and others. `kimi-k2.7-code` is no longer in the list of this provider; it is only in the `openrouter` list.
- **Provider `anthropic`:** `claude-opus-5-5` (role `strong-reviewer`), `claude-sonnet-5-5` (roles `reviewer`, `strong-implementer`, `judge-sonnet`), `claude-haiku-5-5`, `claude-fable-5-2` (role `special-agent`).
- **Roles for judges:** `judge-glm`, `judge-deepseek`, `judge-hy4-flash`, `judge-haiku`, `judge-sonnet`.

Proposal:

| Seat | Model | Why |
|---|---|---|
| Designer 1 | `opencode-go/glm-5.3-flash` | The same model as October, so a difference between runs shows in the gap lists [I]. |
| Designer 2 | `opencode-go/deepseek-v4.1-flash` (the model of `judge-deepseek`) | Owner, 2026-12-19: not `kimi-k3.1-pro`, which costs too much; use a model of a `judge-*` role. A third family beside GLM and Claude. |
| Designer 3 | `anthropic/claude-opus-5-5`, thinking `xhigh` | The owner added it in October. It found two conflicts inside the October spec that the other two missed [K, ticket 20 Answer]. |
| Spec and model writer | `strong-implementer` (`claude-sonnet-5-5`) | The spec is the base of the whole port, so a wrong judgement is expensive. |
| Spec reviewer | `reviewer` and `judge-hy4-flash` | Two families read the spec before the blind run. Neither is a designer. |
| Judge of the designs | The tests and TLC first; `judge-sonnet` for the reading step | A judge that is not a designer. |
| Compile-fix pass | `implementer` | The brief names the files and the single permitted change. |

The command needs a provider extension for each seat. I did not check which extensions are installed now [G]. The coordinator runs the canary first.

### 3.6 What the owner answers

1. **Approval of the proposal in 3.5** (Question 5).
2. **Sign-off of each spec** (D1 and D2): the requirements, and the leak check result.
3. **The gap list of each design**, in one `/lplan` round for each design. In October this was 17 open questions and 38 gap rows [K, ticket 20 Answer].
4. **The choice of the target design**, on a one-page comparison of the judged designs.
5. **The model, when TLC finds a gap in the specs.** The owner says which side is right.

## 4. The checkpoints

### 4.1 The size of 100 %

**Original pre-S1 estimate [G]:** 15,900 production lines in the Go repo, counted as the `prod lines` total of `packages.md` (which included `internal/testkit/*` and `internal/guardrails`). Slice 1 had 9,836 of them (8,076 without `internal/testkit/`) [K].

**Re-baselined after Checkpoint 1 (owner approved 2026-12-20, [checkpoint-1-s1.md](checkpoint-1-s1.md)) [K for S1 counts, I for 100 % projection]:** D1 and D2 front-loaded full storage (`internal/adapters/storage/sqlite/*`, 4,872 lines), the full Job engine (`jobs`/`jobspec`/`jobbridge`/`observe`, 4,340 lines), and permanent contract testkits + pure-Go `memstore` (`internal/testkit/*`, 14,017 lines) for all 15 slices. Counting `internal/testkit/*` inside production lines obscured real application growth, so Checkpoint 2 onward tracks the two totals separately:

- **Real production + guardrails (excluding `internal/testkit/`):** **17,048 lines** after S1 (`1113144`) [K], **21,525 lines** after S4 + consolidation (`5905ab6`/`c7f8324`) [K].
- **Re-baselined after Checkpoint 2 (owner approved 2026-12-20, [checkpoint-2-s4.md](checkpoint-2-s4.md)) [K for S4 counts, I for 100 % projection]:** Observed growth across S2, S3, S6, and S4 was `~0.82×` of Rust lines (vs the original `0.254×` guess). Projected 100 % real production + guardrails is **~32.5k lines** (range **31.0k–33.7k** with S13 World editors, or **~28.4k** / **27.3k–28.9k** if S13 moves after the switch).
- **Testkits (`internal/testkit/*`, non-`_test.go`):** **14,017 lines** after S1 [K], **14,130 lines** after S4 [K] — flat as expected (projected ~14k–15.5k at 100 %) [I].

### 4.2 The checkpoints and the stop numbers

The stop numbers come from ticket 04, decision 5 [K]. The port pauses for the owner if:

- **25 % or 50 %:** the all-tests median at 3 copies is over **25 s**;
- **50 %:** the slowest run after a change to a shared type is over **40 s**;
- **75 %:** the median is over **30 s**.

| Point | Lines | Where | Status |
|---|--:|---|---|
| 25 % | 3,974 (orig.) | inside slice 1 | **Met by the first measurement, I.** Slice 1 had 8,076 lines (no test kit) and was measured at 3 copies: median 17.2 s, p90 29.0 s, max 32.4 s [K, `LP/assets/first-slice-results.md`]. |
| 50 % | 7,948 (orig.) | inside slice 1 | **Met, K.** The same measurement: median 17.2 s (under 25 s). Shared-type edit (`ident`) at 3 copies: median 24.84 s, max 32.39 s (under 40 s). |
| 50 % again (Checkpoint 1) | 17,048 prod (+14,017 testkit) | **after S1** | **Met at `1113144`, K** ([checkpoint-1-s1.md](checkpoint-1-s1.md)). Initial run at `376ca0a` tripped (56.15 s / 86.73 s) because TLC ran inside `go test ./...` and broke Go's test cache; moving TLC and full SQLite `TestRapid` to dedicated `scripts/gate.sh` steps brought 3-copy median to **24.86 s** (<= 25 s) and `ident` max to **38.10 s** (<= 40 s). |
| 75 % (Checkpoint 2) | 21,525 prod (+14,130 testkit) | **after S4** | **Met at `c7f8324`, K** ([checkpoint-2-s4.md](checkpoint-2-s4.md)). Initial run at `a252fda` tripped (`37.88 s`, 5 retries) due to 13 separate scenario binaries, HTTP `rapid` inside `server`, and a mock queue race. [Ticket 20](../issues/20-build-consolidate-go-packages-and-tests.md) consolidated packages (73 -> 41), test binaries (48 -> 33), `render` fan-out (23 -> 4), fixed the mock race (`5905ab6`: `31.82 s`, 0 retries), and gated the four heavy 100-run `rapid` suites behind `CHRONICLER_FULL_RAPID=1` in `scripts/gate.sh` (`c7f8324`), bringing 3-copy `all` median to **28.58 s** (<= 30 s) and `http-handler` targeted median to **3.46 s** (<= 5 s). |
| 100 % | ~32.5k prod (~28.4k excl. S13) + ~15k testkit | after S15 | Pass number of the fit report: median at or under 30 s [K, `LP/assets/first-slice-fit-report.md`, section 6]. |

**Ticket 21 note (2026-12-21) [K]:** the 3-copy simultaneous full-suite `all` target (25 s, 30 s at 75 % and 100 %) is **retired** for the Go repo. At 100 % parity it measured 68.86 s, and after the gate hardening 61.23 s (p90 89.39 s), because three copies compile and link 39 test binaries on 4 vCPUs; memory is no longer the limit (3-copy anon growth 1.287 GiB, was 3.485 GiB). `scripts/gate_slot.py` allows one full gate at a time on a machine, so three simultaneous full suites no longer happen. The kept KPIs: 3-copy **targeted** median <= 5 s (3.04 s), the 1-copy `all` median (21.32 s), uncached `go test -count=1 ./...` (11.1-11.5 s), 3-copy anon growth <= 6 GiB, and the full gate (252-333 s, was 560 s). Playwright runs on two workers (164 s against 395 s). Details: [ticket 21](../issues/21-build-harden-go-gate-speed-and-slots.md).

If a stop number fires, the port pauses and the coordinator tells the owner. It brings the measurement, the slowest packages and the levers not yet used.

### 4.3 The six levers, used from the start

From `LP/assets/first-slice-fit-report.md`, section 6 [K]:

1. Few test binaries that link SQLite. Four link it today. The scenarios run on `memstore`. `storecontract` is the only proof of SQLite.
2. Keep `ident`, `world`, `story` and `ports` tiny and stable.
3. Fewer, larger scenario test binaries, when the line budget allows.
4. A "test what changed" step: `go list -deps` selects the dependents of the edit; the full `./...` runs once before the commit [G].
5. `-vet=off` in the repeated run. `go vet` runs once in the gate. Use `-ldflags=-s -w` for test binaries [G, not measured].
6. Keep fakes and the harness out of the dependency path of domain tests. A guardrail forbids it today [K].

Each slice also records the number of test binaries and the number of binaries that link SQLite in the checkpoint table [I; the fit report asks for this].

### 4.4 The measurement protocol

The protocol is stage 7 of ticket 03 [K, `LP/issues/03-prototype-build-the-first-go-slice-and-measure-it.md`, "Stages" and "Measurement"]:

- Scripts: `LP/assets/first-slice-measure/quick_check.py` and `stats.py`.
- Three git worktrees of the Go repo at the same commit. A warm cache. A noise check before each batch (both slots free, no `rustc` process).
- Four kinds of edit in the slice's own code, each with a unique marker, restored byte for byte, checked with `git diff --exit-code`: a small domain type; an HTTP handler; a template; a type that most packages use.
- Marker: `var quickCheckSink string` with an `init` that sets it. A plain exported `var` is removed by the linker and the test answers `(cached)` [K, `LP/assets/first-slice-results.md`].
- Two commands for each edit: the targeted `go test` of the edited package, and `go vet ./... && go test ./...`. Add `golangci-lint run ./...`, which ticket 06 measured at 4.8 to 7.5 s [K, `LP/assets/go-tooling-results.md`].
- Three runs for each edit, at 1 copy and then at 3 copies at once. Memory is sampled every 0.2 s as anon memory from `memory.stat`.
- Record the production and test line counts, each package's lines and test time (`go test -json`), the slowest packages, the number of test binaries and the number that link SQLite.
- Keep the measurement under about 30 minutes.
- Add the trace-validation step to the "all" command when it exists: TLC time is part of the gate, and the plan records it separately [G].

## 5. The sort of the open work

**New owner direction, 2026-12-19:** no ticket is migrated into the Go repo. The tickets stay in this private tracker. The groups:

- **(i) Input to a slice.** The slice reads the ticket as an input. When the slice is done, the ticket is closed or gets a note here.
- **(ii) A Go feature after the switch.** The ticket stays in the private tracker. It is rewritten for Go when it starts.
- **(iii) Closes with the port.** It is about Rust code, Rust tooling or this repo's process.

The owner said on 2026-12-19 that he works on no other map now, apart from [new-worlds](../../new-worlds/map.md). The sort skips `language-port` and `new-worlds` [K, ticket 09 brief]. The sort adds no note to any ticket [K, ticket 04, decision 2].

**Sources [K]:** `work/wayfinder-maps/*/map.md` with `Status: open` (25 maps; 23 after the two skips); each ticket's `Status:` line (open, claimed or resolved); `work/issues/pending/*.md` (18 files).

**Counts.** 169 items: 151 open or claimed map tickets and 18 pending issues.

| Group | Map tickets | Pending issues | Total |
|---|--:|--:|--:|
| (i) Input to a slice | 24 | 4 | **28** |
| (ii) Go feature after the switch | 38 | 11 | **49** |
| (iii) Closes with the port | 89 | 3 | **92** |
| Total | 151 | 18 | **169** |

Four more maps have `Status: open` but no open ticket (all tickets resolved): `agnesse-and-tear`, `character-and-persona-editor`, `rewrite`, `turn-flow`. Each goes to (iii): the map has no work left except to close it. `rewrite` has one condition: the owner's use check of the panel is in S11.

### 5.1 The table: maps

| Map | Open or claimed | Group | Slice | Reason |
|---|--:|---|---|---|
| `character-art-from-code` | 8 | (ii) | — | New feature (art from code). It changes what the player sees. |
| `comment-audit` | 8 | (iii) | — | The rules and guardrails for comments in Rust code. The Go repo adds a rule after a measured miss [K, ticket 07, decision 9]. |
| `comparison-research` | 1 | (iii) | — | Ticket 32 is about how an agent decides reversible choices: this repo's process. |
| `conceptual-integrity` | 5 | (iii) | — | A framework note about agent sessions with no shared memory: this repo's process. |
| `dashboard-design` | 11 | (ii) | — | A new dashboard direction. The dashboard JS and screens are fixed until the switch. |
| `fable-audit` 02, 03, 06 | 3 | (i) | 02 → S2; 03 → D1; 06 → S4 | Engine fixes with a product rule: a failing part renders its own error (S2); a cut Narration says so (D1, a failure message); the prompt and model-call group (S4) [inferred from the ticket groups]. |
| `fable-audit` 04, 05, 07 | 3 | (iii) | — | Trial-script checks, README text, and pins for Rust mutation misses. |
| `future-states` | 2 | (ii) | — | Multiplayer and what a mode is: new features. |
| `game-rules` | 3 | (ii) | — | Optional game rules are new; the game rules stay fixed during the port [K, ticket 07, decision 1]. |
| `invariant-audit` 03, 10, 13 | 3 | (i) | D1 | Small product rules, the failure line after a panic, and the gate locks: all input to the Job and busy-state design. |
| `invariant-audit` 07, 08, 11, 12 | 4 | (i) | D2 | All-or-nothing writes, create and delete races, story-record writes and the schema group: input to the storage design. |
| `invariant-audit` 17, 18 | 2 | (i) | S1 | The Quantifier and sanitize code that slice 1 holds. |
| `invariant-audit` 15 | 1 | (i) | S2 | The HTTP and JS contract. |
| `invariant-audit` 09 | 1 | (i) | S3 | An empty Message text is a story-edit rule. |
| `invariant-audit` 04, 19 | 2 | (i) | S8 | Size limits of agent calls and the writer call limit: the token budget and the history cut. |
| `invariant-audit` 01 | 1 | (i) | S9 | Game rules invariants, read with Triggers [G; the ticket title only]. |
| `invariant-audit` 02 | 1 | (i) | S13 | Runtime World validation is a World editor and loader rule. |
| `invariant-audit` 14, 16 | 2 | (iii) | — | Rust wiring and config, and an outside check of the Rust audit. |
| `jev-quantifier` | 2 | (ii) | — | A decision-model Connection: a new feature that changes the Quantifier. |
| `marinara-expressions` | 5 | (ii) | — | New ways to show Expressions. |
| `nuance-audit` 02 | 1 | (i) | D2 | Old stored data, seeds at boot: storage rules. |
| `nuance-audit` 03 | 1 | (i) | S2 | A value that is absent or does not parse, and the error answers. |
| `nuance-audit` 05 | 1 | (i) | D1 | What a failed or empty model answer becomes. |
| `nuance-audit` 01, 04, 06, 07, 08 | 5 | (iii) | — | Agent rules, Rust test lists, and probes of the Rust audit. |
| `pi-explain` | 10 | (iii) | — | A tool for the `pi` agent: this repo's tooling. It is not engine code. |
| `reframe` | 7 | (iii) | — | A concept pass that edits Rust names and agent docs. The words reach Go through `CONTEXT.md` (section 6.1). |
| `retro-issue-bucket` 212, 225, 232 | 3 | (i) | 212 → S8; 225 → S2; 232 → S4 | Prompt sanitizing, a route that a static route shadows, a model workaround. |
| `retro-issue-bucket` (other 44) | 44 | (iii) | — | Findings about `build.py`, `vale`, the gate, review bundles, sub-agent roles and other Rust-era tools. |
| `rooms-and-transitions` | 2 | (ii) | — | Scene transition and time skip: new. |
| `story-log` | 5 | (ii) | — | Loading older Messages in place changes the dashboard JS. |
| `uncomplect-audit` | 1 | (iii) | — | An outside check of the audit of Rust code. |
| `weekly-retro-2026-11-04` | 3 | (iii) | — | Agent effort and review, trial-harness target dirs, and fault routing: this repo's process. |
| `agnesse-and-tear`, `character-and-persona-editor`, `rewrite`, `turn-flow` | 0 | (iii) | — | Every ticket is resolved. The map only needs closing. |

### 5.2 The table: pending issues

| Issue | Group | Slice | Reason |
|---|---|---|---|
| 01 per-tab games | (ii) | — | The first project after the port; the Game id in each route leaves room for it. |
| 03 autoplay runs history table | (ii) | — | A new feature. |
| 30 stream the Narration | (ii) | — | The first project after the port [K, ticket 07, decision 1]. |
| 34 lib tests need dev-dependencies that Windows does not get | (iii) | — | A Cargo problem. |
| 37 run only the tests a change can reach | (iii) | — | Rust tooling. The Go version is lever 4 in 4.3. |
| 40 keep the audit properties and proofs as checks | (iii) | — | Rust `proptest`. `rapid` replaces it [K, ticket 07, decision 8]. |
| 52 the domain code reads the clock | (i) | S1 | Slice 1 puts the clock behind a port and uses `synctest`. |
| 60 merge global rules into the World description | (ii) | — | It changes a prompt. |
| 61 build the memory view | (ii) | — | A new dashboard part. |
| 62 the memory type a person chooses | (ii) | — | A new decision on a new part. |
| 82 retry from any opening Swipe | (ii) | — | A new control in the dashboard. |
| 84 validate allowed modes of a preset | (ii) | — | A new validation. |
| 86 sequence tests of the dock record, and a walk back into added Rooms | (i) | S6 and S9 | The `rapid` sequences cover the tests. The walk back is read with Rooms. |
| 87 Action input history with the arrow keys | (ii) | — | A change of the dashboard JS. |
| 93 a Narration writes XML speaker tags | (ii) | — | It changes the prompt bytes, which stay fixed during the port [K, ticket 07, decision 1]. |
| 94 a browser check that flakes under load | (i) | S11 | Playwright's virtual clock should remove the flake. |
| 101 Ollama cuts the prompt to its own window | (i) | S4 | A provider behaviour. |
| 102 one answer format (JSON) for every Agent | (ii) | — | It changes the prompts. |

Group counts [K]: pending (i) 4 (52, 86, 94, 101); (ii) 11 (01, 03, 30, 60, 61, 62, 82, 84, 87, 93, 102); (iii) 3 (34, 37, 40).

**After the sort.** A slice reads its (i) tickets in its brief. When a slice is done, the coordinator closes or notes each (i) ticket here. A (ii) ticket gets a fresh Go brief when it starts. This repo's tickets are not edited by the port.

## 6. The repo setup

### 6.1 The shared files and their check

- **What is shared [K, ticket 04, decision 4]:** `data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md` and the dashboard `assets/`. The Rust repo owns them until the switch. The Go repo has copies today: `docs/specs/` (42 files), `assets/`, `data/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md` [K, `ls /workspace/chronicler-engine-go`].
- **The copy.** One script, `scripts/sync_shared.py`, copies the six paths from a Rust checkout at a named commit. It writes `shared.lock` in the Go repo with the Rust commit and the sha256 of each copied file. [G]
- **The check.** A guardrail test in `go test` hashes each shared file and compares it with `shared.lock`. It fails on any difference, and it needs no Rust checkout. A second mode, `scripts/sync_shared.py --check-against-rust`, runs when the Rust repo is on disk. It compares the lock with `git ls-tree` at the recorded commit, and warns when the Rust `main` is ahead. [G]
- **When it runs.** The sync runs at the start of each slice [K, ticket 04, decision 4]. The check runs in every gate.
- **The spec drift.** After a sync, the script lists the scenarios that are new or changed since the last lock. They join the slice's list (2.3).
- **The public check.** The Rust specs, `CONTEXT.md`, `VISION.md` and `PRODUCT.md` hold no `work/` path and no `/workspace` or `/home` path [K, `grep` of 2026-12-19 on this repo]. A sync could bring one in later, so the pre-public check (6.7) also reads the shared files.
- **At the switch** the files move to the Go repo for good, and the lock and the script are removed [K, ticket 04, decision 4].

### 6.2 The full gate and the edit loop

Ticket 07 drops `build.py`: `go test`, `golangci-lint` and one short script [K, decision 8]. The commands [G]:

**The full gate, `scripts/gate.sh`**

1. The drift check of 6.1.
2. `gofmt -l .` and `go vet ./...`.
3. `golangci-lint run ./...` with the recommended config of ticket 06 (`LP/assets/go-tooling/golangci.recommended.yml`) [K]. `nilaway` is not used [K, ticket 07, decision 6].
4. `go test -race ./...`. The guardrails (imports and layers, package size budget, test hygiene, spec coverage, templates) run inside it [K, AGENTS.md of the Go repo].
5. Trace validation: the tests write step logs, and `scripts/tlc_check.sh` runs TLC on each log against the models [K, ticket 07, decision 10]. It runs in the full gate and when a change reaches the busy-state packages. It does not run in the edit loop.
6. The browser tests: `python3 tests/browser/run.py` under the browser slot (6.3).

**The edit loop**

- `go test ./internal/<package>/...` for the edited package. Add `-vet=off` in repeated runs.
- `golangci-lint run ./internal/<package>/...`: 1 to 3 s [K, ticket 06 results].
- A "test what changed" run for the dependents of an edit: `go list -deps` selects the packages (lever 4) [G].
- One `rapid` test: `go test ./internal/<package> -run <Name> -rapid.checks=100`.

**On request, never a gate:** `gremlins` on the changed packages (4.5 min for the whole first slice) [K, ticket 06 results].

**Memory [K].** One TLC run takes up to 2 GiB [K, `.agents/skills/verify-gate/SKILL.md`]. The gate does not run TLC and a build at the same time on the same host.

### 6.3 The browser slot

Ticket 07 keeps the browser slot, with its script moved into the Go repo [K, decision 8]. Today `tests/browser/run.py` borrows `scripts/machine_slot.py` of the Rust repo by an absolute path [K, `/workspace/chronicler-engine-go/tests/browser/run.py`, lines 4 to 6 and 19]. That script has 700 lines with its waiting line, and most of them serve the build slot and the machine profiles [K, `scripts/machine_slot.py`, `scripts/machine_slot_line.py`]. The browser slot has 1 place on both hosts: a `flock` on `<tempdir>/chronicler-engine-browser-slot-<uid>.lock`, or the path in `CHRONICLER_BROWSER_SLOT_LOCK` [K, `scripts/machine_slot.py` lines 113 to 151, `scripts/machine_profile.py`]. So P writes a small `scripts/browser_slot.py` in the Go repo that takes the same `flock` on the same path, and `run.py` uses it. A Rust agent and a Go agent then never hold the browser at the same time [I]. (Coordinator change of 2026-12-19, when the go-port tickets were written: the first draft copied the 700 lines.)

First run on a host: `cd tests/browser && npm ci && npx playwright install chromium-headless-shell` [K, AGENTS.md of the Go repo].

### 6.4 `harper-ls` on Linux and Windows

- **Version and source [K, `LP/assets/harper-spike/results.md`, section 2]:** `harper-ls` 3.4.0 from release `v3.4.0`. The Linux asset is `harper-ls-x86_64-unknown-linux-gnu.tar.gz` (68.4 MB binary, 16.8 MB archive). The musl asset is 16.9 MB. The Windows asset is `x86_64-pc-windows-msvc.zip` (15.8 MB).
- **How it ships [K for the sizes, I for the layout].** The `harper-ls` executable ships beside the Go binary: `chronicler` and `harper-ls` on Linux, `chronicler.exe` and `harper-ls.exe` on Windows. It has no data files. The user dictionary is a path option [K, spike results, section 5 table]. The server looks first in the folder of `os.Executable()`, then in `PATH`.
- **The Windows zip was never opened [K, spike results, section 7].** I infer that it holds one `harper-ls.exe`. S14 downloads and unpacks it first, records the sha256 of each archive in the release script, and checks it at each download.
- **A release script, `scripts/release.sh`,** builds both binaries, fetches the pinned `harper-ls` archives, checks their sha256, and writes a folder per platform [G].
- **Process design [K, spike results, section 6]:** a supervised stdio child behind the `TextChecker` port. Warm it at server start with one check (the cold start is about 0.7 to 0.8 s). It costs about 175 MB of RSS per process. The Harper client uses one document URI for each mode, because `harper-ls` rebuilds a linter only when its dictionary changes [K, spike results, section 2].
- **What changes for the player [K, ticket 04, decision 6]:** nothing. The pop-up before Send and the dashboard stay the same.
- **Not proved [K]:** a packaged Go release with the helper, and the musl build. The helper can later be embedded in the Go binary [I].

### 6.5 TLC and the JDK, through `mise`

The Rust repo pins `java = "temurin-25"` and `tla2tools` 1.7.4 with a sha256 checksum in `.agents/skills/verify-gate/mise.toml` [K]. The Go repo gets its own `mise.toml` with the same two pins, plus the Go toolchain, `golangci-lint` 2.16.0 [K, ticket 06], `gremlins` and Node 24 for Playwright [K, AGENTS.md and design.md of the Go repo]. `scripts/tlc_check.sh` runs TLC through `mise exec`. The models are in `models/` in the Go repo, one file for each of the three models. The TLC logs go to `tmp/`.

### 6.6 The agent docs of the Go repo

**The Go repo holds no work records and no workflow skills.** It holds product-facing agent docs only:

- a **short `AGENTS.md`**: what the repo is; the gate and the edit-loop commands; the words come from `CONTEXT.md`; the rule that the shared files are not edited in this repo (they are copies); the rule that a comment, doc or test name does not cite a ticket or a path outside the repo; where `harper-ls` is looked for; the browser-slot rule. It is the file that `/workspace/chronicler-engine-go/AGENTS.md` is today, shortened [I];
- `docs/design.md`, the design of the Go code, with the target designs of D1 and D2 [K, ticket 07, decision 9];
- `docs/fit-notes.md` (the places where the spec and the Rust build disagree), until the switch;
- the copied specs, `CONTEXT.md`, `VISION.md` and `PRODUCT.md`.

The audits, work records, the issue tracker of the port and the archive of skills stay in this repo for now. The long-term home is the owner's decision and is not made here.

**Skills that the Go repo may need.** A skill is not copied. I name each, with a reason, as a **candidate for a shared skill** [G]:

| Candidate | Reason | Today |
|---|---|---|
| Trace validation with TLC and the models | The three models need a procedure to run TLC through `mise` and read the logs. | `.agents/skills/verify-gate/` (Rust-specific; rewritten, not copied). |
| Driving the running dashboard through Chrome DevTools | The self-check against a real model in S15, and a later UI check. | `.agents/skills/chronicler-ui-investigator/`. |
| Review against the specs and the coding rules | The review step of a slice. | `.agents/skills/code-review/`. |

Until the owner decides, the Go `AGENTS.md` does not name a skill. An agent that needs one asks the owner. A skill enters the Go repo only after a measured miss [K, ticket 07, decision 9].

### 6.7 The pre-public check

This follows the owner direction of 2026-12-19 that the Go repo becomes public. `scripts/public_check.sh` runs in the gate (the cheap part) and in S15 (the full part). It fails on:

- a path such as `/workspace`, `/home/`, `work/`, `.pi/`, `.agents/` or the Rust repo's folder name in any tracked file;
- a Rust ticket number, `ticket`, `issue <n>`, `wayfinder` or `language-port` in a comment, a doc, a test name or a commit message;
- the name `agent-extensions`, `pi-` extension names or settings files of the agents;
- a secret: a key pattern, a `.env` file, an email address (a scan with a secret scanner such as `gitleaks`, run on the full history) [G on the tool];
- a file in `tmp/` that is tracked.

The result of the first run is in the risk list (section 7, risk 12).

## 7. Risks

Each risk says how it shows and what the port does.

| # | Risk | How it shows | What the port does |
|---|---|---|---|
| 1 | **Test time grows past the stop numbers.** [I: cost grows with the number of test binaries, fit report section 6.] | The 3-copy "all" median is over 25 s at 50 %, over 40 s after a shared-type edit at 50 %, or over 30 s at 75 %. | Use the six levers from P. Measure at the points of 4.2. Pause and tell the owner when a number fires. |
| 2 | **The size guess is wrong.** The plan sums to 15.9k lines. The range is 15.1k to 18.8k [G]. | The ratio of Go lines to Rust lines after a slice differs from 0.254 by more than 15 %. | Recount at each checkpoint (4.1). Tell the owner when the total moves more than 15 %. Move S13 after the switch if the owner agrees (Question 1). |
| 3 | **A clean-room design fails trace validation, or the three designs diverge.** The `go test` step cannot compile a design that no tool checked. | TLC rejects a log, or a design does not build after the compile-fix pass, or no design passes. | Fix the model or the spec with the owner, and run all designs again. If two rounds fail, the coordinator writes the design with the owner from the best parts. The cost of a design run is small compared with a rework later [I]. |
| 4 | **A prompt differs by one byte.** The proof of slice 1 covers one Game [K, fit report, section 7]. | A `promptproof` test fails, or the Python eval harness shows a different prompt. | Each slice with a prompt adds recorded Rust requests as test data (2.3). A byte difference stops the slice. The owner decides when the Rust bytes look wrong. |
| 5 | **Spec and Rust disagree.** 14 rows today [K, fit report, section 5]. | A scenario cannot pass without breaking the Rust bytes, or the reverse. | List it in `docs/fit-notes.md`. Follow Rust bytes for prompts and the spec for the rest, as slice 1 did [K]. The owner sees each new row. |
| 6 | **New-worlds work in Rust changes data, specs or the engine during the port.** [K, ticket 04, decision 2.] The branch `new-worlds/integration` already holds engine work that is not on `main`, for example Objectives and the blind playtests [K, `work/wayfinder-maps/new-worlds/map.md`, Decisions so far]. | The drift check fails after a sync, or a changed scenario appears in the drift list. | Sync at each slice start. A changed scenario joins the slice. An engine change that new-worlds needs in Rust, and that changes a spec, is ported in the next slice that owns the area. |
| 7 | **Concurrency bugs that a test does not see.** Go does not control the order of goroutines (Tear's R3) [K, ticket 07, decision 4]. | A flaky test; a data race; a busy state that the model forbids. | The lock for each Game, `-race` in every gate, and trace validation of every scenario and every `rapid` sequence [K, ticket 07, decision 4]. |
| 8 | **The Windows build fails when it first runs.** It was built (23.4 MB) and never run [K, fit report, section 7]. | Path, `.env`, SQLite locking, or the `data/` folder next to the binary fail on Windows. | S14 and S15 run the `.exe` with `harper-ls.exe` beside it. The owner tries it on Windows, as ticket 04 decision 6 says. |
| 9 | **`harper-ls` costs more than the spike showed.** 68 MB binary, about 175 MB RSS, and a Windows zip never opened [K]. | A big archive; a slow first check; a crash of the helper. | Warm-up at start; supervised restart; sha256 pins. Embedding the helper is a later option [I]. |
| 10 | **Differences that the first slice did not look at:** the DOM part by part, markdown parity, long stories, the real model over a long play [K, fit report, section 7]. | A browser scenario fails, or the owner sees a visible difference. | S7 compares the DOM and markdown. S15 runs a real-model session in Chrome. The owner plays one agreed session before the switch. |
| 11 | **The port stalls half-way** (the owner's time, a usage limit, a long wait) and two code bases live on. | No slice is done in a long time. | The order puts what the owner can play first. The slices are independent after S1. The rate-limit extension continues a run [K, AGENTS.md of this repo]. The Rust version stays playable [K]. |
| 12 | **Personal information or private paths leak into the public Go repo.** For example: copied docs, comments that cite `work/` paths or Rust ticket numbers, the settings of the agent extensions. [K for the first two: today `docs/design.md` cites ticket 03 of the `language-port` map, and `tests/browser/run.py` holds `/workspace/chronicler-engine/scripts`; `git log` of the Go repo is not yet scanned.] | `scripts/public_check.sh` finds a hit; a reader finds a hit by hand. | P adds the check (6.7) and clears the two known hits (`docs/design.md`, `tests/browser/run.py`). The gate runs the cheap part in every run. S15 runs the full part, on the files and the history, before the repo goes public. Question 4 asks about the history. |
| 13 | **A skill or a record is needed in the Go repo before the owner decides where they live.** | An agent in the Go repo cannot do a step, or a slice brief cites a skill. | The three candidates of 6.6 stay in this repo. A slice brief names the steps in words and does not cite a skill. The owner decides the home when a measured miss happens. |
| 15 | **The tools that read the database break.** `scripts/trial.py` and `scripts/eval/case_builders.py` read the Rust tables directly [K]. | A trial or an eval run fails on a Go database, or reads a wrong column without an error. | Slice T moves them to the export. Until then, trials run on Rust. |
| 14 | **No Rust Game moves to Go.** A Game cannot move [K, ticket 04, decision 3]. | The owner loses a Game at the switch. | The owner finishes or abandons Games on Rust. A one-time export of chosen saves is built only if he asks [K, ticket 07, decision 3]. |

## 8. Questions for the owner

The owner answered on 2026-12-19: every recommended answer is accepted, except that Designer 2 is `deepseek-v4.1-flash` instead of `kimi-k3.1-pro` (section 3.5). The order of the slices (section 2) and the export for the trial tools (slice T) are accepted as proposed.

1. **Do you use the editors for Worlds, Characters, Personas and Triggers in the dashboard?** The plan puts them before the switch (section 1, row 15). They are 80 scenarios and about 1,420 Go lines (9 % of the total). If you or your agents edit the data files only, slice 13 moves after the switch. *Recommended:* keep them before the switch unless you say you do not use them.
2. **Slice 1 is already 62 % of the plan's 100 %.** The 25 % and 50 % checkpoints lie inside it. Do you accept the first measurement as those two points (median 17.2 s, max after a shared-type edit 32.4 s, both under the stop numbers), plus one new measurement after S1 and the 75 % measurement after S4 (4.2)? *Recommended:* yes. It keeps all three stop numbers of ticket 04 and adds one cheap measure where the code changes most.
3. **How do the trial and eval tools read a Game after storage is redesigned?** They read the Rust tables directly today (slice T). *Recommended:* one read-only `chronicler export` command that writes a Game as JSON; the tools read it, and it is also the one-time export of saves. *Alternatives:* D2 keeps the tables that the tools read, which constrains the clean-room design; or the tools' SQL is rewritten for the new tables, which ties them to storage again.
4. **The history of the Go repo before it goes public.** *Recommended:* run the history scan of 6.7 in S15. If it finds any private string, publish a new history, starting with one clean first commit. Do not rewrite the history of the private clone.
5. **The models of the blind designs (3.5).** *Recommended:* `glm-5.3-flash`, `kimi-k3.1-pro` (owner: replaced by `deepseek-v4.1-flash`) and `claude-opus-5-5` as designers; `strong-implementer` for the spec; `judge-sonnet` for the reading step. The cost is three runs of about 10 minutes for each of the two designs [I, from the October times].
6. **Is Windows part of parity?** The plan runs the Windows `.exe` with `harper-ls.exe` and the mock model in S14 and S15. It does not run a full session on Windows. *Recommended:* yes to this scope. A full Windows play session is after the switch.
7. **What is the last test before the switch?** *Recommended:* the skip list holds no spec scenario without an approved reason, the full gate is green, the coordinator's real-model session has evidence, and you play one session of about 30 minutes on Go. After it, the switch.
