# What Go needs to catch up with Rust

Research for [ticket 44](../issues/44-research-what-go-needs-to-catch-up-with-rust.md), used by [ticket 28](../issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md).

- Rust range: `0ca44729..8c4dbd92`, without `work/`. Go: `main` at `022fb62`.
- **[K]** = known: I read the code, or ran it. **[I]** = inferred. **?** = I don't know.
- Rust paths are under `src/`. Go paths are under `internal/`.

> **Checked by the coordinator on 2026-12-24.** The sync steps, the `CHECK` constraints, `mock.KindOf`, `!isEvent` and rule R1 match the code. The tickets of [the catch-up](../issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) win where they differ from this report:
>
> - **R1 is a fault that Go has today, not only a risk of slice 4.** Reproduced with a test. It is ticket 45.
> - **How the recordings were made is known.** Five of the scripts were recovered. See ticket 46.
> - **Question 1 is answered: no refusal** (owner, 2026-12-24). An older Go database is converted. So R15 does not hold for Go, and tickets 48 to 51 name each conversion.
> - **Question 2 is answered:** the end is `8c4dbd92` exactly. The scenarios and the scroll fix of section 8 wait until Go owns the files.
> - **Slice 4 is split the other way round:** first the settings and the storage (ticket 51), then the call in the Job (ticket 52), because the call needs the new Role in the storage.
> - **Missed by the report:** The PK Girl no longer has the Objectives `the_card_in_the_plaza`, `the_cafe` and `the_evening_at_monikas`, so a saved Game can point at one of them. And two sentences moved from the shipped System presets into the Worlds, so a stored World would lose them.

## 1. The answer

1. About 2,700 lines of production Go and about 4,000 lines of tests **[I]**: five slices, one of them perhaps two sessions.
2. Slices: story frame; Objectives with `needs`; nudges; Objective check; Room movement and dashboard.
3. Sync the shared files in five steps, one per slice, each to an older Rust commit. I ran the sync at each commit **[K]**.
4. Do not sync to `8c4dbd92` first: `{{story_frame}}` would reach the model as literal text.
5. A green gate proves little after a sync: no old test fails for the 20-odd changed scenarios. Each slice must rewrite their tests.
6. Riskiest: the Objective check runs beside the Quantifier in the Job, in the TLA+ model too.
7. Each step needs new prompt-proof recordings from Rust. Go has no recording script.
8. Owner: may old Go databases be refused, and where does the sync end (section 9).

## 2. Slices for ticket 28

### The sync

`scripts/sync_shared.py --commit <c>` copies all shared files of one commit. Rust history holds one commit per behaviour, and the shared files only grow from one to the next, so `shared.lock` can move in steps.

| Way | How | Result |
|---|---|---|
| **A. Step sync (recommended)** | Each slice syncs to its own commit, then builds it | Each slice ends gate-green, with no skips. Costs: recordings at five commits; `done_when` never completes between slices 2 and 4 |
| B. Sync once first, skip the new scenarios | Sync `8c4dbd92`, add skip entries | Prompt proofs stay red, placeholders reach the model. Not possible to leave green |
| C. One long branch | Sync once, all slices on one branch, one merge | Works. The gate is red until the end, so no slice proves itself. Second choice |

Cumulative test results of the step syncs, with no Go change (**[K]**, `go test ./...`):

| Sync to | Files changed by the step | Untagged scenarios (total) | Other failures |
|---|---|---|---|
| `84049670` | 13 | 1 | prompt proofs |
| `2481a08c` | 8 | 1 | prompt proofs |
| `2a33aaa0` | 4 | 3 | prompt proofs |
| `bb8e6d56` | 23 | 8 | prompt proofs, preset count 8→9, `worlds` DOM parity |
| `654b2b7a` | 24 | 15 | the same as above |

`84049670` is on a side branch and does not descend from `0ca44729`. It still syncs cleanly **[K]**. The last step to `8c4dbd92` changes The PK Girl data and rewords some spec lines; do it at the end of slice 5.

### Prompt-proof recordings (part of slice 1)

The fixtures in `application/prompt/testdata/rust/` are requests that Rust sent (`promptproof/promptproof_test.go`, header) **[K]**. Each slice records them again from Rust at its sync commit. Slice 3 adds a nudge request. The Go repo has no script for it **[K]**; how they were made: **?**. Proposal **[I]**: a script that builds Rust at a commit in a throwaway worktree, points its Connection at a local stub that returns the stored response texts, and copies `llm_messages.raw_request_json`. No model call, no cost.

### The slices

Line guesses are production Go. Basis **[I]**: Rust production lines of the same commit step (`git diff --numstat`, without `*_tests.rs`), times about 0.85 (Go has 34,200 production lines, Rust 40,800), plus the comparable Go code named. Tests: about 1.5 times more, as in `domain/rules` (608 lines, 926 test lines).

**Slice 1. Story frame and Writing style** — sync `84049670`
- Holds: B1, the first half of B5.
- Scenarios: `worlds` 5, 26.
- Packages: `domain/world`, `domain/preset`, `adapters/datafiles`, `adapters/storage/sqlite`, `application/catalogue`, `application/views`, `adapters/http`, `application/prompt`, `application/export`.
- Size: 200–300. Basis: Rust +176.
- Risk: the removal of an empty placeholder must match byte for byte.
- Proof: prompt proofs re-recorded; the two scenarios; a migration test on a database of schema 5.

**Slice 2. Objectives with `needs` and `material`** — sync `2481a08c`
- Holds: B2.
- Scenarios: `objectives` 1–8 (changed), `worlds` 25.
- Packages: `domain/story`, `domain/world`, `domain/rules`, `adapters/datafiles`, `adapters/storage/sqlite`, `application/prompt`, `application/quantifier`, `application/jobsteps`, `application/views`, `application/export`.
- Size: 700–900. Basis: Rust +888; `domain/rules` 608 lines, `prompt/lore_placement.go` 278.
- Risk: the Objective blocks in the history (placement around the history cut). Until slice 4, a `done_when` Objective never ends. Rust was the same between these commits.
- Proof: table tests copied from `objective_progress` and `objective_rules` tests; scenarios; prompt proofs.

**Slice 3. Trigger nudges** — sync `2a33aaa0`
- Holds: B3.
- Scenarios: `triggers` 10, 11.
- Packages: `domain/world`, `domain/rules`, `domain/story`, `application/prompt`, `adapters/http`, `adapters/datafiles`, `application/export`.
- Size: 250–350. Basis: Rust +277; `domain/rules/triggers.go` 304.
- Risk: the schedule counts from the starting state; off-by-one errors are easy.
- Proof: table tests copied from `domain/model/utils/nudge_rules_tests.rs`; the two scenarios.

**Slice 4. Objective check** — sync `bb8e6d56`
- Holds: B4, the second half of B5.
- Scenarios: `objectives` 9, 10, 11 (new), 1, 2, 8 (changed again); `settings` 49; `games` 55; `browser_games` 7–10; `prompt_presets` 17.
- Packages: new `application/objectivecheck`, `application/jobs`, `application/jobsteps`, `application/ports`, `domain/preset`, `domain/settings`, `domain/failure`, `adapters/storage/sqlite`, `testkit/memstore`, `testkit/jobsuite`, `adapters/llm/mock`, `adapters/http`, `application/export`, `models/d1`.
- Size: 900–1,100. Basis: Rust +1,099; `application/quantifier` 261 lines, `modelAdapter.Quantifier` 123.
- Risk: two calls at once in the Job, Stop, and role health. Too big for one session if the settings screens are included: split it into 4a (Job, call, model) and 4b (slot, presets, screens) on one branch with one merge.
- Also at this step: the preset count in `datafiles_test.go` (8 → 9), and the Rust page of the `worlds` DOM parity test.
- Proof: `scripts/tla_verify.sh` with a new role; the scenarios; a jobs test where the two calls finish in both orders; a test where the Quantifier fails and the check succeeds (section 4, R1).

**Slice 5. Room movement, Region, dashboard, memory writer** — sync `654b2b7a`, then `8c4dbd92`
- Holds: B6, B7, B8, B9.
- Scenarios: `actions` 8, 44, 45; `retrigger` 2, 10; `rewrite` 16; `swipe_new` 11, 16, 32; `story_log` 28; `story_memory` 45; `browser_options` 6; `browser_rewrite` 15; `autoplay` 20 (words only).
- Packages: `domain/rules`, `application/quantifier`, `application/jobsteps`, `application/views`, `adapters/http/render`, `models/d1`, `tests/browser`.
- Size: 250–300. Basis: Rust +162 for the step, plus the header template and two browser tests.
- Risk: old Go tests assert the old rule ("moves nobody").
- Also: record the `worlds` DOM parity page again after the last data step.
- Proof: the scenarios; browser tests; `scripts/tla_verify.sh`; the full gate.

If Rust `main` moves past `8c4dbd92` before ticket 28 starts, add one more step at the end.

## 3. The behaviours

### B1. Story frame and Writing style

- **Seen:** the World form has two new texts, "Story frame" and "Writing style". The model gets them in the System, Impersonate and Options prompts and in the memory writer.
- **Rust [K]:** `domain/model/template.rs` (`with_story_frame_and_writing_style`, `render_story_frame_block`, `render_writing_style_block`, `replace_optional_block`); `application/agents/memory/prompt.rs`; DB migration 56.
- **Scenarios:** `worlds` 5, 26.
- **Go to change:** `world.World`; `preset.NewVars`, `Vars.Render`; `prompt.BuildStoryMemoryWriterPrompt`; `datafiles.loadWorld`; world tables, forms, export (`export.exportWorld`).
- **Go today:** nothing. It loads the new World fields and drops them in silence **[K]**.
- **Storage:** two new `worlds` columns. **Prompt:** `{{story_frame}}` becomes "Follow this World's story frame:" plus `<StoryFrame>`; `{{writing_style}}` becomes `<WorldWritingStyle>`. The Quantifier gets neither. **Screen:** World form.

### B2. Objectives with `needs` and `material`

- **Seen:** several Objectives can be current at once. A Scenario names a list of starting Objectives. The debug state lists every Objective.
- **Rust [K]:** `domain/model/state/objective_progress.rs` (`ObjectiveProgress::starting`, `mark_done_and_promote`); `domain/model/utils/objective_rules.rs` (`record_objective_start_loads`, `count_narration`); `domain/model/utils/game_rules.rs::apply`; `application/prompting/builders/objective_stream.rs`; `application/debug/dto.rs::DebugObjectiveView`.
- **Scenarios:** `objectives` 1–8, `worlds` 25.
- **Go to change:** `story.ObjectiveProgress`, `story.StartingObjective`; `world.Objective` (`Needs`, `Material`), `world.Scenario.Objective` → list; `rules.Apply`, `advanceObjective`, `advanceOnQuantifierReading`, `advanceOnDoneByTrigger`; `prompt.objectiveLayer`, `lorePlacer.renderPerKeptBlocks`; `quantifier.Input.Prompt` (remove `<Objective>`); `quantifier.Read` (no `objective_done`); `Reader.DebugState`; `encodeSwipeState`; `export.exportState`.
- **Go today:** the opposite in shape: one current Objective at a time, in list order. The PK Girl has 19 Objectives, all with `needs` and `material` **[K]**.
- **Storage:** the swipe state is JSON, so no column changes. The stored key changes from one record to a map (see question 1).
- **Prompt:** `<Objective>` holds all current directions, joined by a blank line. New history blocks `<ObjectiveStarted>` (with the material) and `<ObjectiveEnded>`.
- **Screen:** `/debug/state` replaces `objective` and `objective_narrations` with `objectives`: each has `key`, `state` (`waiting`, `current`, `done`, `skipped`), `narrations` when current, and `quote`.

### B3. Trigger nudges

- **Seen:** a Trigger can hold a `nudge` in place of an event, once or every N Narrations. The narrator may bring it up. The Trigger editor keeps both fields.
- **Rust [K]:** `domain/model/utils/nudge_rules.rs` (`due_nudges`, `nudge_narration_count`, `nudge_is_due`); `domain/model/trigger.rs` (validation); `domain/model/state/swipe_state.rs` (`narration_count`, `nudge_first_shown`).
- **Scenarios:** `triggers` 10, 11.
- **Go to change:** `world.Trigger`, `world.ValidateTriggerFields`; `story.SwipeState`; `rules.evaluateTriggers`, `applyMatchingTriggers`; `prompt` (new `<Nudge>` layer); Trigger editor; `datafiles.loadTriggers`; export.
- **Go today:** nothing. 16 of the 32 PK Girl Triggers are nudges **[K]**, and `ValidateTriggerFields` refuses a Trigger with no event name, so Go cannot save one **[K]**.
- **Prompt:** `<Nudge>` after `</Objective>`, with a fixed lead-in line. Options get it too. Impersonate, a typed-Input Draft and a Rewrite of an Input do not.

### B4. Objective check

- **Seen:** after each Narration or event Narration a new model call asks which Objectives happened, beside the Quantifier. New Role "Objective check": settings role row, preset kind, Game preset select, failure banner line "keeping the Objectives unchanged".
- **Rust [K]:** `application/pipeline/job.rs` (`analyse`, `run_objective_check`, `update_state`); `application/agents/objective_check/utils/` (`prompt.rs::askable_objectives`, `orchestration.rs::check_objectives`, `parser.rs::read_objective_check`); `application/agents/runner.rs::check_objectives`; `domain/model/settings.rs` (`CONNECTION_SLOTS`: optional, falls back to the Quantifier slot); DB migration 57; `adapters/driving/http/builders/headers.rs` (`SETTINGS_ROLE_ROWS`).
- **Scenarios:** `objectives` 1, 2, 8, 9, 10, 11; `settings` 49; `games` 55; `browser_games` 7–10; `prompt_presets` 17.
- **Go to change:**
  - Job: `Engine.stepQuantify`, `allRoles` (`application/jobs`); `modelAdapter` (new `ObjectiveCheck`), `callKindOf` (`jobsteps`).
  - Settings: `preset.Type`, `settings.ModePresetBundle`, `Settings.SlotConnection`, `failure.Role`, `settings.json` agent `objective_check`.
  - Storage, screens: `sqlite` and `memstore`; `server` (route `/connections/set-objective-check`, the fifth preset field); export.
  - Mock: `mock.KindOf` calls an Objective check request "narration" today **[K]**, so it takes queued Narrator replies. Add the kind `objective_check`.
- **Which Objectives are asked [K]** (`askable_objectives`; `objectives` 11): those with `done_when` and no `done_by` that are current, or that wait on `needs` which have each ended or are current and asked themselves. So one call can end two Objectives of a chain.
- **Go today:** a part, in another place: the Quantifier asks `done_when` for one Objective (`modelAdapter.Quantifier`, `quantifier.Input.Prompt`).
- **Storage:** schema migration 6 or later. SQLite cannot change a `CHECK`, so rebuild two tables: `presets.kind` and `llm_messages.role`/`kind` (`sqlite/sql.go`) **[K]**. New columns `settings.slot_objective_check`, `mode_defaults.objective_check_preset`, `games.preset_objective_check` (default `objective_check_default`). An existing database gets no new seed (`sqlite.assemble` seeds only a new one) **[K]**, so the migration must add the agent and the defaults.
- **Model:** one `Quantify` step with two calls. The status stays "Quantifying…". Add the Role to `models/d1/JobBusy.tla` (`Roles`) and to the spec.
- **Prompt:** the story prompt with the `objective_check` preset, the lore and history, no direction and no nudge, and `<ObjectiveCheck>` last. The answer is a JSON list of `{key, done, quote}`.

### B5. Knowledge boundary in Options and Impersonate, stranger rule in the Quantifier

- **Seen:** Options and Impersonate write only what the Persona has seen or heard.
- **Rust [K]:** `application/prompting/assembler.rs` (`OPTIONS_FALLBACK_SYSTEM_PROMPT`, changed twice); preset files.
- **Scenarios:** none.
- **Go to change:** `optionsFallbackSystemPrompt` in `application/prompt/assemble.go` (copy the text). The presets come with the sync.
- **Go today:** the old text. This is row D4 of ticket 29.

### B6. An event Narration moves the player; an added Room takes a named Region

- **Seen:** event Narrations, a Retrigger, an event Retry and a Draft on an event Narration move the player. The log shows the Room and the event on one Message.
- **Rust [K]:** `game_rules.rs::apply_movement_if_named` (all kinds); `domain/model/quantifier.rs` (`AddedRoomRegion`); `domain/model/utils/added_rooms.rs`; `agents/quantifier/utils/parser.rs` (`added_room_region_of`).
- **Scenarios:** `actions` 8, 44, 45; `retrigger` 2, 10; `rewrite` 16; `swipe_new` 11, 16, 32; `story_log` 28.
- **Go to change:** `rules.Apply` (remove `if !isEvent` around `moveIfNamed`), `addRoom`, `QuantifierResult` (three Region cases); `quantifier.Input.Prompt` (`<AvailableRegions>`, `region` on `<Room>`); `quantifier.Read`; `render/templates/story_log.html` (today the Room header hides the event header **[K]**; Rust adds a hidden "Event: " label); `models/d1/spec.md` R14, R17, G5 and the comment at `RetriggerAccept`.
- **Go today:** the opposite.
- **Region cases [K]:** not named → the current Room's Region; `null` → none; an unknown name → the current Region, with a warning.

### B7. The story memory writer turns reasoning off

- **Seen:** nothing; faster, cheaper calls.
- **Rust [K]:** `pipeline/job.rs::story_memory_call` (`reasoning_effort: Off`).
- **Scenarios:** `story_memory` 45.
- **Go to change:** `modelAdapter.MemoryWriter` (`jobsteps/memory.go`): set effort `settings.EffortOff` on its copy of the Connection.
- **Go today:** nothing **[K]**: it keeps the Connection's effort.

### B8. Dashboard: scroll and layout

- **Seen:** the log stays at its bottom when the options dock or the Rewrite panel changes its box. A hidden label no longer scrolls the page.
- **Rust [K]:** `assets/dashboard-story-log.js`, `assets/styles.css`; `tests/browser/stub/{layout,layout_dialog,options,rewrite}.rs`.
- **Scenarios:** `browser_options` 6, `browser_rewrite` 15.
- **Go to change:** none in Go code; the assets are shared. Add two browser tests in `tests/browser/`. Also port `check_an_event_narration_does_not_scroll_the_page` (no scenario).
- **Go today:** nothing.

### B9. The PK Girl data and other shared text

- **Seen:** new Objectives, nudges, Rooms, Characters and secrets.
- **Rust:** `data/`, `data/schemas/`, `CONTEXT.md`.
- **Scenarios:** none of their own.
- **Go to change:** `datafiles` (`loadObjectives`, `loadTriggers`, Scenario `objectives`); record the Rust page of the `worlds` DOM parity test again (the page has 33 PK Girl Triggers, the new data gives 32; slices 4 and 5).
- **Go today:** the files load, and the new fields are dropped in silence **[K]**. A passing load proves nothing: assert the parsed values.

### Changed scenarios, all rows

| Spec | Scenarios | Slice | Change |
|---|---|---|---|
| `actions` | 8, 44, 45 | 5 | 44, 45 new |
| `autoplay` | 20 | 5 | words only |
| `browser_games` | 7, 8, 9, 10 | 4 | fifth preset |
| `browser_options` | 6 (5) | 5 | 6 new; 5 spacing only |
| `browser_rewrite` | 15 (14) | 5 | 15 new; 14 spacing only |
| `browser_story_log` | (23) | — | spacing only, no work |
| `games` | 55 (54) | 4 | 55 new; 54 spacing only |
| `objectives` | 1–8 | 2 | 1, 2, 8 change again in 4 |
| `objectives` | 9, 10, 11 | 4 | new |
| `prompt_presets` | 17 | 4 | words only |
| `retrigger` | 2, 10 | 5 | turned around |
| `rewrite` | 16 | 5 | turned around |
| `settings` | 49 | 4 | new |
| `story_log` | 28 (27) | 5 | 28 new; 27 spacing only |
| `story_memory` | 45 (44) | 5 | 45 new; 44 spacing only |
| `swipe_new` | 11, 16, 32 | 5 | 32 new; 11 turned around |
| `triggers` | 10, 11 (9) | 3 | 10, 11 new; 9 spacing only |
| `worlds` | 5, 26 | 1 | 26 new |
| `worlds` | 25 | 2 | `needs`, `material`, list |

No scenario was removed.

## 4. Rules that no scenario states

**R1. A failed Quantifier does not lose the Objective check.** Rust applies the fallback reading, so the done Objectives, the Narration count and the Triggers still apply (`runner.rs::after_narration`, `job.rs::update_state`). Go saves nothing when the Quantifier fails (`Engine.stepQuantify`, `if !degraded`) **[K]**. The missing count and Triggers are a difference that Go has today; with the check it would also drop a done Objective. Slice 4 must fix it.
```gherkin
Given a Game with a current done_when Objective and a Quantifier backend that fails
And an Objective check backend that marks the Objective done
When the client POST /action
Then the Objective is done and the Characters present are unchanged
```

**R2. The Objective check never fails the Job.** Failure or an unreadable answer (one retry) marks nothing done (`orchestration.rs`, `job.rs::analyse`).
```gherkin
Given a current done_when Objective and an Objective check backend that answers plain text
When the client POST /action
Then the Job ends with no failure line, the Objective stays current and the Objective check Role is Degraded
```

**R3. Nothing to ask, no call.** (`job.rs::run_objective_check`; also no call when the Agent is off, or when the prompt leaves no room for an answer.)
```gherkin
Given a Game whose current Objectives end only by done_by
When the client POST /action
Then no Objective check call is recorded
```

**R4. Only a true `done` for an asked key counts.** Other keys, repeats and non-boolean values are ignored; a blank quote is no quote; an item without a text `key` refuses the whole answer (`parser.rs`).
```gherkin
Given one asked Objective and an answer that holds done "yes" for it and done true for a key that was not asked
When the client POST /action
Then no Objective is done
```

**R5. Done, then skip, then promote.** Ending an Objective marks every unended Objective it needs, directly or not, as skipped. Then each waiting Objective with all `needs` ended becomes current (`mark_done_and_promote`).
```gherkin
Given C needs B, B needs A, and A is current
When the Objective check marks C done
Then C is done, A and B are skipped
```
One answer that marks both A and C done leaves both `done`, because the done list applies before the skips.

**R6. A `done_by` Trigger with no event ends its Objective in the same apply.** An Objective that became current in this apply holds its `done_by` Trigger back (`game_rules.rs::objectives_done_by_immediate_triggers`).
```gherkin
Given a current Objective whose done_by Trigger only loads lore
When the Trigger matches after a Narration
Then the Objective is done in that Narration's Swipe state
```

**R7. Material lore is not "loaded" at start.** Keyed lore that is `material` shows inside `<ObjectiveStarted>` and not in `<LoadedLore>`; it still counts as sent to the model (`record_objective_start_loads`, `objective_stream.rs`).
```gherkin
Given a starting Objective whose material names a keyed Lore entry that its direction also names
When the client sends the first Action
Then the narrator prompt holds the entry once, inside <ObjectiveStarted>
```

**R8. The history cut moves the Objective blocks.** A start before the first kept Message goes to the opening; with a cut, a current Objective with keyed material is shown again under "Still active from earlier in the story" (`objective_stream.rs::place_start`, `anchor_for`).
```gherkin
Given a long Game whose current Objective started before the history cut
When the client POST /action
Then the narrator prompt holds its material under "Still active from earlier in the story"
```

**R9. A nudge without `every` shows once, even on a repeat Trigger.** With `every`, fired Triggers do not stop it (`nudge_rules.rs::due_nudges`).
```gherkin
Given a matching Trigger with repeat true and a nudge without every
When the client POST /action twice
Then only the first narrator prompt holds <Nudge>
```

**R10. The `every` interval counts the Objective's Narrations, else the Game's.** (`nudge_narration_count`.)
```gherkin
Given a nudge Trigger with every 2 and no Objective
When the client POST /action three times
Then the first and third narrator prompts hold <Nudge>
```

**R11. No direction and no nudge when the player writes.** Impersonate, a typed-Input Draft and a Rewrite of an Input get neither (`job.rs::load_narration` callers). Scenarios cover Impersonate only.
```gherkin
Given a current Objective and a due nudge
When the client asks for a Rewrite of a typed Input
Then the call holds no <Objective> and no <Nudge>
```

**R12. A nudge Trigger has no event.** Not both `narration` and `nudge`; the nudge is not blank; `every` needs a nudge and is 1 or more (`domain/model/trigger.rs`).
```gherkin
Given a Trigger edit that sets every 0 on a nudge
When the client saves the Trigger
Then the response is 400 and nothing changes
```

**R13. An unknown Region name falls back.** (`added_rooms.rs`.)
```gherkin
Given a Quantifier that adds a Room with the Region "nowhere"
When the client POST /action
Then the added Room is in the Region of the Room the player left
```
A Region that is not a text costs neither the Characters nor the movement, and a Region beside an existing Room changes nothing (`parser_tests.rs`, `game_rules_tests.rs`).

**R14. An empty story frame leaves no trace.** The placeholder line and the blank line after it go (`template.rs::replace_optional_block`).
```gherkin
Given a World with no Story frame and no Writing style
When the client POST /action
Then no prompt holds "{{story_frame}}", <StoryFrame> or <WorldWritingStyle>
```

**R15. An old saved state is refused.** A state with the old `objective` field does not load (`swipe_state.rs`, `legacy_objective_present`). For Go see question 1.
```gherkin
Given a stored Swipe state of the old shape
When the client loads the Game
Then the response is the missing-data failure, and no Objective is guessed
```

**R16. Deleting a Connection that only the Objective check uses is allowed, and empties the slot.** The Role then uses the Connection of the Quantifier. The first version of this report said the opposite, by inference. Rust `bb8e6d56` treats the slot as optional, like Options and Impersonate (`settings.rs::connection_delete_index`, and the test at `settings_tests.rs:128`; `settings` 12) **[K]**.
```gherkin
Given a Connection that only the Objective check slot names
When the client POST /connections/{id}/delete
Then the response is 400
```

**R17. A nudge matches the state at the start of the turn.** The move of the same Narration does not count (`game_rules.rs::apply`, `due_on_start`). The `triggers.md` text states it; no scenario does.
```gherkin
Given a nudge Trigger on the hall and a player in the yard
When the client POST /action and the player moves to the hall
Then the narrator prompt holds no <Nudge>, and the next one does
```

**R18. A nudge loads its `loads` when it shows.** With `every`, the entries are held only for the turns on which it is due (`record_trigger_loads`, `nudge_rules_tests.rs`).
```gherkin
Given a nudge Trigger with every 3 that loads a keyed Lore entry
When the client POST /action twice
Then the Lore entry is held by the Trigger after the first and not after the second
```

## 5. The trial sync

Done in a throwaway worktree at `022fb62`, removed afterwards. `python3 scripts/sync_shared.py --commit 8c4dbd92` copied 168 files, 47 new or changed, 0 removed. `go vet` passed. I did not run the gate or the browser tests.

| Failure | Cause | Row |
|---|---|---|
| `datafiles`: `TestLoadsTheShippedData`, `TestLoadShippedLoadsAllSections` | 9 presets, the test expects 8 | B4 |
| `guardrails`: `TestEverySpecScenarioIsCoveredOrSkippedWithAReason` | 15 untagged: `actions` 44, 45; `browser_options` 6; `browser_rewrite` 15; `games` 55; `objectives` 9, 10, 11; `settings` 49; `story_log` 28; `story_memory` 45; `swipe_new` 32; `triggers` 10, 11; `worlds` 26 | section 3 table |
| `promptproof`: 10 tests (15 with sub-tests) | literal `{{story_frame}}` and `{{writing_style}}` | B1 |
| the same tests | new Quantifier preset text | B5, B6 |
| the same tests | new Options and Impersonate preset text, `max_tokens` changes | B5, B1 |
| `scenarios`: `TestScreenPartDOMParityAgainstRust/worlds` | The recorded Rust page is old: it lists 33 PK Girl Triggers, the synced data has 32 | B9 |

One patch, to see past the first failure: the preset count in `datafiles_test.go`, 8 → 9. Then `datafiles` passed. Nothing else was hidden behind a start-up or compile failure.

What did **not** fail: the Go tests of the turned-around scenarios (`retrigger` 2 and 10, `rewrite` 16, `swipe_new` 11), and the `objectives` scenarios. The code did not change, so the old assertions still hold. The guardrail sees tags, not scenario text.

## 6. Parts that cost the most when found late

**Database.** Three `CHECK` constraints block the new Role and preset kind, so migration 6 must rebuild `presets` and `llm_messages`. New columns on `worlds`, `games`, `mode_defaults`, `settings`. Settings rows are seeded only for a new database, so the migration writes the new agent and defaults. Stored Worlds that a user edited keep their old Objectives, which then have no `needs` and are all current at the start **[I]**.

**`ports.Store` and both stores.** No new record kind **[I]**. The changes are fields: preset kind, preset bundle, slot, World texts, swipe state. `testkit/memstore` and `testkit/storesuite` need the same fields, or the two stores drift apart.

**The Job and `models/d1/`.** Two calls in one Step. Both need the job's context, so Stop cancels both. Each call needs its own recorder, and their order in `llm_messages` is free: no test may depend on it. The model gets one more Role. `spec.md` changes at R4, R14, R17, R20, R39 and G5 **[I]**. `models/screen` and `models/game_life` need no change **[I]**.

**Byte-for-byte prompts.** Four recordings (section 2). The hardest parts are the placement of the Objective blocks, the empty-placeholder removal, and the Quantifier's Region lines. Add proofs for a nudge and an Objective check request; today no fixture has either.

**Settings and preset slots.** A fifth preset in the bundle of Narrator Modes and Games, and a connection slot that falls back to the Quantifier slot, not to the Narrator like the other optional slots. A Game settings form that omits the field must keep it (`games` 55).

**`/debug/state`.** Two fields go, one list comes (B2). Trial tools read it **[I]**.

**Export and the Python trial tools.** The Go export writes `objective_progress` with one key (`export.SchemaVersion` = 1). Rust now reads a map named `objectives`, plus `narration_count` and `nudge_first_shown` (`scripts/trial.py::objective_map`). The branch `go-port/18-trial-export` is not merged into Rust `main`. It merges without text conflicts **[K]**, but its `scripts/game_export.py::normalize_swipe_state` still writes the old `objective` shape, so trial reports would show no Objectives **[I]**. Raise the export version to 2 in slice 2, and change the script before the branch merges.

## 7. What Go does not need

| Commits | What | Why not |
|---|---|---|
| `4ca4a912`, `f0643e5a`, `d5f1089f`, `2bfcccae`, `3bc14a10`, `b19d4c2c`, `2eb78bb6`, `b3f014d6`, `0b3e035f` | agent skills, roles, `AGENTS.md` | Rust repo's agent files |
| `cf77b180`, `77ccd38a`, `1056d5f0` | eval and trial scripts | tools that live in Rust |
| `37246db3`, `2fd5a806` | comment clean-up | no behaviour |
| `eeac7fc1` | prose split in docs and specs | no behaviour; the text arrives with the sync |
| Merges `c7b493c8`, `42cdc565`, `84be7a91`, `7f1db994`, `4912a3e9`, `4f2554bf`, `f819c63e`, `3590c543`, `9fe2d5d2`, `be9bfd53`, `437fd687`, `e05f47b4` | merge commits | their content is in the rows of section 8 |

Also not needed: the Rust test layout (`layout.rs` split), `scripts/validate_data.py` (stays in Rust until the switch), `docs/diataxis/`, and Rust's DB migrations 56 and 57 as code.

### Commits by behaviour

| Behaviour | Commits |
|---|---|
| B1 | `31e22434`, `84049670` |
| B2 | `02a4e02e`, `ff7ea76c`, `758dfbb5`, `2481a08c` |
| B3 | `8b3e09ab`, `2a33aaa0` |
| B4 | `3eae8548`, `0129e64e`, `de4418e6`, `293914a1`, `7ce7aeab`, `74b6533e`, `baaf9b64` |
| B5 | `59254c05`, `df56a98f` |
| B6 | `cc4fa410` |
| B7 | `43f201d2` |
| B8 | `37884357`, `3c0a0ab7`, `8f3a3b80` |
| B9 | `4c559bc4`, `bff9cc58`, `035f7460`, `c8c17d35`, `8096daa3`, `ee3ef07c`, `34dbec63`, `85add191`, `d84c631a`, `7034f597`, `e0683615`, `e6f24026`, `188d4cde`, `1679d46f`, `9119fd10` |

`74b6533e` and `baaf9b64` are review fixes across several new-worlds behaviours; they are listed once, under B4.

## 8. Corrections to ticket 28

- The shared change is now 47 files, not 32; 9 presets changed or new, not 6.
- "Changed scenarios" of the turned-around rule: `actions` 44, `swipe_new` 32 and `story_log` 28 are new. Missing there: `swipe_new` 16, `actions` 8 and 45.
- "Sync once" is better as five steps (section 2).
- "A rule turned around" is one of several. A failed Quantifier (R1) also needs work.
- Issue 103 (scroll anchoring) is still pending, and `assets/styles.css` has no `overflow-anchor` rule at `8c4dbd92`. `3c0a0ab7` fixes other scroll faults.
- The scenarios to add first (`story_memory` lore at start, `story_log` new Scenario) are not in Rust at `8c4dbd92`. Nor is ticket 22's `screen` consistency scenario. With step syncs they can land at any time before the last step.
- Row D4 of ticket 29 is in the range (`59254c05`, `df56a98f`); it also needs the Go fallback prompt text (B5).
- Add to the Context: the Go mock needs an `objective_check` kind; the export version and the trial branch need a change.

## 9. Questions for the owner

**1. Old Go databases.** A stored Swipe state holds one Objective; the new one holds a map. Stored edited Worlds have no `needs`.
- a) Refuse old state with a clear message, as Rust does. Start a new database.
- b) Convert old state in a migration.
- **Recommend a.** Go is not in use yet, and the conversion code would be deleted at the switch.

**2. Where does this sync end?** Ticket 28 says "every Rust change at the moment it starts", and Rust still moves.
- a) Freeze at `8c4dbd92` plus the three small Rust items of section 8. Later changes get their own step before the switch.
- b) Follow Rust `main` until ticket 28 ends.
- **Recommend a.** Each new commit changes recordings and slice plans.

## 10. Faults seen in the Rust code

- `needs` with an unknown key or a cycle is checked only by `scripts/validate_data.py`, not by the engine; such an Objective waits for ever **[I]**.
- `adapters/driving/http/builders/headers.rs`: the role rows are a fixed list of 3, apart from `Role::ALL` with 6.

## How this report was checked

- **Commits.** A script compared `git log 0ca44729..8c4dbd92 -- . ':!work'` (merges included) with the hashes in section 7: 64 commits, 64 listed, 0 left over, 0 extra.
- **Scenarios.** A script compared the sync script's list with the table in section 3: 44 rows needed (15 new, 29 changed, 0 removed), 44 present. Of the 29 changed, 20 change their Gherkin, 2 their words and 7 only spacing.
- **Trial failures.** A script matched each failing test with section 5: 14 top-level tests (20 lines with sub-tests), 14 explained.
- **Unit tests.** A script listed the new, changed and removed tests under `src/` and `tests/`. I checked the names of the new and removed ones against this report and read the bodies of some. I did not read every changed test.

Not done: the full gate and the browser tests; a build of Rust at the step commits; how the Go prompt recordings were first made.
