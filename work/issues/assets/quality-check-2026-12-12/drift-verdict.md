# Architecture drift verdict: T0 → T1 → T2

T0 `cdc8c590` (2026-10-21) · T1 `06375654` (2026-12-05) · T2 `d86983f3` (2026-12-12). Read-only: `git show`, `git diff` and `git grep` on these three commits. No build was run.

## Overall verdict

1. **T1→T2 (small branches): slightly better, not worse** (known from the diffs). The wave deepened the Game seam: `Game` holds one `GameSettings`, one write replaces 3 partial writes and a rename that bypassed the writer, the active Game is read once per request, and image stripping happens at one chokepoint. No seam widened and no trait changed.
2. **The `#[cfg(feature = "testing")]` jump is not a leak** (known). 15 of the 16 new sites label `pub` fns that already existed and that only tests call (`bd6bea54`, which also deletes a dead fn). The 16th is a per-slot setter that production stopped needing after the one-write refactor (`c9b558f2`). Caveat: `testing` is a default feature, so the marker is a label, not a real narrowing of the binary.
3. **Real drift in T1→T2 is small and local** (known): the Mode-change defaulting rule moved out of the application layer into the HTTP form and browser JS, `AgentSettings` gained 3 fields that only the Options Agent reads, and the "no script writes disabled" rule got one documented exception.
4. **T0→T1 (long branches): mixed** (inferred). It deepened the core (gate, Job, Autoplay, guardrails 143→70 allowlist entries, +6 deny pairs, a no-IO rule for the model). It also created the friction behind 6 of the 8 candidates of 2026-12-05, plus two new module cycles.
5. **None of the 8 candidates got worse in T1→T2** (known): 8 are unchanged and 2 smaller candidates improved partly. The open debt is the debt the long-branch era left; the small-branch era neither paid it down nor added to it.

## Area-by-area table

| Area | Period | Verdict | Key commits | One-sentence reason |
|---|---|---|---|---|
| `Game` / `GameSettings` / `NewGame` | T1→T2 | **Better** | `1c5cd3a3` `6ced0835` `57af9fe1` `c9b558f2` | 8 flat fields became one `GameSettings` value. `ConfigChange` (3 partial-write variants) became one `GameSettingsSave` ("last Save wins"), and `NewGame` went from 13 to 7 fields. |
| Game writes through the writer rule | T1→T2 | **Better** | `57af9fe1` | `rename_game` called `storage.update_game_display_name` past `GameWriter`. That path and `StorageCall::UpdateGameDisplayName` are gone, so every Game-settings write goes through `GameWriter::save_game_settings`. |
| `games` storage row (`DbGame`) | T1→T2 | **Better** | `c9b558f2` | Positional `row.get(0..17)` became reads by name. There is one `DbGame::COLUMNS`, and one `settings_columns` destructure feeds both INSERT and UPDATE, so a new setting fails to compile until it has a column. |
| `GameCatalogue` interface | T1→T2 | **Better** | `57af9fe1` `92d84706` `aa623b09` | `set_posture`, `switch_mode`, `set_preset_selection` and `rename_game` became one `save_game_settings`. Open `pub` items in `application/games` went 37→35. |
| `handlers/games.rs` + routes | T1→T2 | **Better** | `57af9fe1` `92d84706` | 4 config routes (`mode`, `posture`, `presets`, `rename`) became one `/games/:id/settings`, and form parsing moved to `games/forms.rs` (`GameSettingsFields::read`). |
| Mode-change rule (Mode → presets + Perspective) | T1→T2 | **Worse (minor)** | `57af9fe1` `92d84706` | `GameCatalogue::switch_mode` used to apply it in the application layer. Now `ModeDefaultFields` (HTTP) serializes the defaults and `dashboard-game-settings.js` applies them. The preset-hiding and "(missing)" rules now exist in both Rust and JS. |
| Active Game per request | T1→T2 | **Better** | `bad465e2` | `ActiveGameOfRequest` reads the pointer once per request (3 reads in HTTP → 1 + the documented screen read), and a stale reset gets `NotAccepted::GameChanged` under the lock. |
| Author's Note | T1→T2 | **Unchanged** (local mix) | `5981f3e4` `b3ce26a0` | One renderer serves narrator and Options (`render_authors_note`), and the posture rule moved to `TemplateVars::with_perspective_and_tense`. But the shared `AgentSettings` gained 3 fields that only Options reads. |
| LLM messages on Game | T1→T2 | **Better** | `c33a416a` | It reuses the existing `CallSettings.game`. Role health is now one storage query per Role, the reassignment on reset runs inside the delete transaction, and `view_query` no longer imports a storage-adapter constant. |
| World description / images | T1→T2 | **Better** | `65500ed8` | `sanitize_prompt` at the single `LlmCallRecorder` chokepoint, so no reader strips images itself. |
| Screen parts / header | T1→T2 | **Unchanged** | `1154d530` `aa623b09` | The header moved from `AppState`/`view_query` to `games::render_header`. It still reads the Game row on its own, `ScreenView` still has 2 fields, and the add-then-remove of the Game menu left no dead hooks. |
| `Job` | T1→T2 | **Unchanged** | `5981f3e4` `c9b558f2` `c034a831` | It has the same shape. `preset_and_plan` now takes a `PresetSelection` ("one preset lookup") and `NarrationLoad` carries one more field. |
| `WRITES_DISABLED_ALLOWED` | T1→T2 | **Worse (minor, contained)** | `3f37da51` | This is the first exception to "no script writes `disabled`". It has a reason, a used-check test and a line in `dashboard_design.md`, and the server still refuses the Save under Autoplay. |
| Testing-gated seams | T1→T2 | **Better (labelling)** | `bd6bea54` `c9b558f2` | The commits added labels and one deletion, and no new seam. See §1. |
| Select options / labels | T1→T2 | **Better** | `57af9fe1` `92d84706` | The World form's hand-written Perspective/Tense lists became the shared `SelectOptionView::perspectives/tenses` + `NarratorMode::ALL`. |
| `DbCharacter` / `DbPersona` | T0→T1 | **Better** | `c339cb22` | Shared `DbCharacterSheet` (16→7, 13→4 fields). These files did not change in T1→T2, so the brief's T1→T2 attribution does not hold. |
| Core generation (`gate`, `job`, `autoplay`, `story_memory`) | T0→T1 | **Mixed** | (124 commits) | Deep modules (the 2026-12-05 review passed the gate, the Autoplay folder and `Narrator`), but `ReservedCut`, the duplicated record reading and 2 cycles were born here. |
| Guardrails | T0→T1 | **Better** | | 143→70 allowlist entries (78-entry legacy list emptied), +6 deny pairs, `model-has-no-runtime-or-io`. |

## Detailed findings

### 1. The `#[cfg(feature = "testing")]` jump (+16)

- **15 sites come from `bd6bea54`** ("delete Message::set_active_swipe and mark the test seams"). The diff only adds the attribute above existing `pub fn`s: `MockBackend::with_fail/with_prompt_responses`, `Storage::save_settings`, `PauseHandle::wait_paused`, `GameCatalogue::active_game`, `JobTasks::running`, `TokenBudget::fallback`, 6 `Message` getters, `PromptPart::assistant` and `Encounters::is_currently_meeting`. It **deletes** `Message::set_active_swipe`, which nothing in production called. No new function was added.
- **1 site comes from `c9b558f2`**: `PresetSelection::set_preset_id`. At T1, `Game::set_active_preset_id` was ungated and production called it (`ConfigChange::apply_to`, T1 `game.rs:57`). After the one-write refactor production writes whole `GameSettings`, so the per-slot setter only serves tests. The production write interface got narrower.
- **Verification** (known): `git grep` over production `src/` (excluding `*_tests.rs` and `test_support/`) finds no non-test caller of any of the 16. The only hit is `message.rs:111`, which is inside the gated `is_guided`.
- **Caveat** (known): `Cargo.toml` has `default = ["testing"]`, and `build.py` checks with `--all-features`. The shipped binary still contains these fns, and nothing proves the crate builds without `testing`. The marker is a dead-code-search label (as `tests/STRATEGY.md` defines it), not an enforced narrowing. This was already true at T0.
- **Verdict:** no test-only leak was added. 15 pre-existing seams became visible, 1 dead fn was deleted, and 1 production setter left.

### 2. Game / Game settings (`1c5cd3a3` → `c9b558f2`, game-management map tickets 01–11 + issue 71)

- **T1** `game.rs`: `Game` had 18 fields, with 4 `active_*_prompt_preset_id` fields and `active_preset_id`/`set_active_preset_id` matches. `ConfigChange::{Posture, Mode, Presets}` drove `Tx::set_game_config`, which had 3 SQL branches (T1 `transaction.rs:283-330`).
- **T2** `game.rs:24-37,110-126`: `Game.settings: GameSettings` (6 fields) and `GameSettingsSave { display_name, settings }`. `Tx::set_game_settings` is one UPDATE bound from `DbGame::settings_columns` (`models/game.rs:95-148`).
- **Writer rule:** T1 `catalogue.rs:78-87` `rename_game` → `storage.update_game_display_name` (a direct write past `GameWriter`). T2 `catalogue.rs:177-192` `save_game_settings` → `game_writer.save_game_settings` (`gate.rs:501-513`), which also refuses under Autoplay.
- **Merge across branches** (`b3ce26a0`): the `authors-note` branch (`5981f3e4`) had added the flat `Game.authors_note` plus `GameSettings::of_game` converters, while main's `c9b558f2` restructured `Game`. The merge kept main's shape (the note lives only in `GameSettings` and is one more `settings_columns` row), and `git grep of_game` at T2 finds no residue.
- **Small smell:** `GameCatalogue::create_game(.., settings: Option<GameSettings>)` (`catalogue.rs:43-48`) takes `None` from only one caller, `bootstrap/init_game.rs:18`. It is a flag parameter for one caller.

### 3. The Mode-change rule moved into the adapter and the browser (`57af9fe1`, `92d84706`)

- **T1:** `GameCatalogue::switch_mode` (T1 `catalogue.rs:157-189`) picked the Mode's bundle presets and moved the Perspective only when it equalled the other Mode's default.
- **T2:** the application layer has no Mode-change rule. `default_perspective()` has one production call site, `http/games/forms.rs:103` (`ModeDefaultFields`). `assets/dashboard-game-settings.js` `switchMode` applies it, and `catalogue.rs:177` says "The form's values are final".
- **Duplicated in Rust and JS:**
  - hide a preset that the Mode does not allow unless it is selected: `game_settings.rs:28-46` and JS `showPresetsOf`;
  - add a "(missing) id" first option: `game_settings.rs:62-77` and JS `chooseValue`.
- **Mitigation:** the server still checks every changed preset against the Mode (`catalogue.rs:206-232`), and browser stubs cover the dialog.
- **Verdict:** a domain defaulting rule lost locality, and two display rules now have two homes. The cost is small, but it is the one T1→T2 change that moved knowledge outward.

### 4. Author's Note (`5981f3e4`)

- **Good:**
  - `render_non_blank_layer` moved from a private `LayerRenderer` fn into `builders/sections.rs` and is shared;
  - `render_authors_note` (`sections.rs:73`) serves both the assembler (`assembler.rs:514`) and the Options prompt (`options/prompt.rs:51`);
  - `apply_posture` became `TemplateVars::with_perspective_and_tense` (domain), which the Options call now also uses.
- **Shallow:** `AgentSettings` (`domain/model/agent.rs:168-177`) gained `authors_note`, `narrative_perspective` and `narrative_tense`, documented as "Only the Options Agent shows it". `Job::hook_settings` (`job.rs:751-763`) fills them for the Quantifier too, and the Quantifier ignores them. This follows the pre-existing Options-only `option_count` field. It is not a new pattern, but the struct is drifting toward "union of every Agent's inputs".

### 5. LLM messages on Game (`c33a416a`, issue 80)

- **Reuse:** `CallSettings.game` existed since T0→T1, so the recorder only passes `settings.game` into `to_message` (`llm_provider.rs:63`).
- **Better locality:** `view_query.rs` no longer imports `adapters::driven::storage::llm_messages::LLM_MESSAGE_RETENTION_LIMIT` and filters the whole table. `Storage::newest_llm_message_of_role` (`llm_messages.rs:76`) answers it in SQL.
- **Correct seam:** `Tx::give_llm_messages_to` (`transaction.rs:145-154`) runs inside the reset's delete unit (`gate.rs:611-615`).
- **Tax paid to candidate 6:** a new `TxWrite::GiveLlmMessagesTo` and `StorageCall::NewestLlmMessageOfRole` had to be listed in the kinds maps (`changes.rs:156,189`).

### 6. Active Game per request (`bad465e2`)

- T1 read the pointer in `current_game.rs:33`, `request_layers.rs:44` and `screen.rs:72`. T2 has one read in the `read_active_game_once` layer (`current_game.rs:27-35`) plus the screen read, which a comment justifies (`screen.rs:72-74`, S.1).
- `RefusalKind::GameChanged` now takes its sentence from `NotAccepted::GameChanged.line()` (`answer_words.rs:36`), so the sentence has one source.

### 7. Screen / header (`1154d530`, `aa623b09`)

- The Game menu was added and then removed by owner decision. `game_menu.rs` is gone, and `data-shows-game-tab` is still used in 3 places with no orphan hooks.
- The header moved to `games/handlers/games.rs:34-55` + `games/templates/header.rs`. `AppState::render_header` and `GameViewQuery::game_display_name` were deleted, so there is the same number of Game-row reads with one fewer layer.

### 8. Hidden cross-branch drift check

- **Parallel `Game` shapes** (authors-note vs issue 71): reconciled cleanly at `b3ce26a0` (§2).
- **Two "GameChanged" notions** (the HTTP header layer and the gate): they share one sentence since `bad465e2`.
- **Preset-slot knowledge:** production mentions of the impersonate slot went 55→48 lines. `Game` dropped its 4 fields and `PresetSelection` is the one value, but the 4-slot shape now also appears in the HTTP adapter and JS: `GameSettingsFields`, `PresetLibraries`, `GameSettingsFieldsView` and JS `MODE_PRESET_FIELDS`. The total is flat, and the knowledge moved toward the edge.
- **Python copy of the Quantifier reader** (`scripts/eval/quantifier.py`, `0822a2a3`): it copies `sanitize_llm_output` and `quantifier/utils/parser.rs::read_answer`. It is fenced by a shared fixture that both the Rust test (`parser_tests.rs`, +48 lines) and `test_eval_quantifier.py` read. The duplication is real and fenced, and it lives outside `src/`.
- **Comment passes** (`e89bdbce` and in-feature edits): 177 doc-comment lines deleted, 143 added in production `src/`. Mostly what-comments, per `CODING_STANDARDS.md`, but `1154d530` deleted the one line that named candidate 4's overload ("`PresetType` is the slot key"), so the known glossary drift is now undocumented in code.
- **No seam widened unnoticed:** `pub trait`s stay 6 with 11 methods, no new cross-subsystem edge appeared, and `deny-scope-dep` is unchanged.

### 9. T0→T1 versus T1→T2

- **Deep additions in T0→T1** (2026-12-05 review, re-checked): `application/pipeline` has 5 `pub` items over 666 LOC, and the review passed `gate.rs` as a whole, the Autoplay folder, `Tail`/`HistoryCut`/`TokenBudget` and `Narrator` on the deletion test. The guardrails got stricter.
- **Friction born in T0→T1** (first commit, all ancestors of T1 and not of T0):

  | Friction | First commit | Date | Candidate |
  |---|---|---|---|
  | `ANSWER_WORDS` | `fcd76b9f` | 10-29 | 1 |
  | `tail_or_not_accepted` | `fcd76b9f` | 10-29 | 7 |
  | `ScreenView` | `f3eb700e` | 10-27 | 2 |
  | `ReservedCut` | `c6de5ec8` | 11-28 | 3 |
  | `CONNECTION_SLOTS` | `d6daa238` | 11-01 | 4 |
  | `kinds_of_call` | `cc60662e` | 10-25 | 6 |

  Candidates 5 and 8 predate T0 (`d8644394`, 2026-08-11). T0→T1 also added two cycles: `application/errors.rs` ↔ `generation/gate.rs` (`NotAccepted` inside `ApplicationError`) and `pipeline/job.rs:18` → `autoplay::pause` ↔ `autoplay` → `pipeline`.
- **Comparison:** the long-branch era left deeper core seams *and* most of today's debt. The small-branch era added little structure (+579 LOC, 3 files) and mostly consolidated. Its few outward moves (§3, §4, the exception in the table) are an order of magnitude smaller than what T0→T1 introduced.
- **Process note** (inferred): the Game-management work landed as ~12 first-parent commits on `main` with a "branch review fixes" commit (`92d84706`) and a code-review fix commit (`c034a831`). So reviews still happen; they are now per-slice.

## The 8 candidates of 2026-12-05, status at `d86983f3`

| # | Candidate | Status | Evidence |
|---:|---|---|---|
| 1 | One author for the sentence of a failed answer | **Unchanged** (tiny local gains) | It still has two writers. `AnswerPolicy::` sites 35→36, and `display_name_of_game` re-reads after a failure (`games.rs:226-233`). 4 rows became 1 (`/games/:id/settings`), and the GameChanged sentence has one source (`answer_words.rs:36`). |
| 2 | A read model for one screen load | **Unchanged** | `ScreenView` still has 2 fields (`parts.rs:14`). The header and the Games panel each read the Game row, and `autoplay_holds` is still called per row. |
| 3 | The cut plan answers with the writer calls | **Unchanged** | `history_cut.rs` was not touched. `NarrationLoad`/`NarrationValues` gained only `authors_note` (`narrator.rs:44,60`). |
| 4 | The Connection slot as its own value | **Unchanged** (documentation slightly worse) | `CONNECTION_SLOTS` is still keyed by `PresetType` (`settings.rs:526-551`), and `job.rs:521` still calls `connection_for(PresetType::System)` for Story memory. The comment naming the overload was deleted in `1154d530`. |
| 5 | Tx owns which Swipe a write lands on | **Unchanged** | `swipe: 0` at `gate.rs:640,818,923`, `swipes.len()` at `gate.rs:940`, and `tail.rs:41`. |
| 6 | Collapse the change numbers into one revision | **Unchanged** (the tax was paid again) | 3 new write/call kinds had to be mapped (`changes.rs:156,185,189`), and one was removed (`UpdateGameDisplayName`). |
| 7 | One record reader for the accept and the Job | **Unchanged** | `gate.rs:652` `tail_or_not_accepted` and `job.rs:689` `game_row`/`read` were not touched beyond field access. |
| 8 | Composition root builds the HTTP state and activates the boot Game | **Unchanged** | `AppState::from_wired` (`app_state.rs:49`), `GameCatalogue::new` still sets the pointer (`catalogue.rs:27-41`), and `init_game.rs` still exists. |
| s | Smaller: a row's columns named once, read by name | **Better** (`games` table) | `c9b558f2`: `DbGame::COLUMNS`, `from_row` by name and `settings_columns`. Other tables still use a hand-kept `COLUMN_COUNT`, and `stories.rs` `ENTRY_COLUMN_COUNT` went 8→9 in `65500ed8`. |
| s | Smaller: the four preset slots of a Game as one value | **Partly better** | `PresetSelection` is now the one value inside `Game`/`NewGame`/the Save. The 4-slot shape spread into the HTTP form/view types and JS (§8). |

## What actually deserves attention

Ranked. None of these is urgent, and none shows a trend.

1. **Put the Mode-change rule back in one home.** The rule is: a Mode change sets the bundle presets and the default Perspective, hides presets the Mode does not allow, and keeps a missing selection. Today it lives in `games/forms.rs::ModeDefaultFields`, `game_settings.rs::PresetOptionView` and `dashboard-game-settings.js`. One option: a domain fn on `GameSettingsDefaults` (e.g. `settings_after_mode_change(current, mode)`) that both the server-rendered defaults JSON and any test call. JS then only copies values and never decides. This is the only T1→T2 change that moved domain knowledge outward.
2. **Stop `AgentSettings` from becoming a union of all Agents' inputs.** `authors_note`, perspective, tense and `option_count` serve only Options (`agent.rs:168-177`, `job.rs:751-763`). Fold this into the existing "Each part of a Job derives its inputs again" item or into the Options orchestration instead of growing the shared struct further. Do it the next time an Agent needs a new input, not now.
3. **Restore the one-line warning on `CONNECTION_SLOTS`** that `PresetType` doubles as the slot key (deleted in `1154d530`), or pick up candidate 4. A known glossary drift with no marker in code is easy to deepen by accident.

On the owner's worry (inferred): the small-branch process did not make the architecture worse in this week. The risk it carries is that no one attacks the 8 open candidates, because none of them fits a small feature branch; their friction stayed flat. The candidates need their own refactor tickets. They will not get fixed in passing.

## Limits and environment

- Only one week of small-branch history (29 `src/` commits). That is too little to call a trend; this verdict covers one interval.
- Judged from diffs and `git grep` at fixed commits. Nothing was compiled or run, and the claim that the `testing` feature is needed was checked by grep, not by a `--no-default-features` build.
- `assets/*.js` was read only for the Game settings dialog. `tests/` was not reviewed beyond the guardrail allowlist and `STRATEGY.md`. `scripts/eval` was read only enough to identify the Python copy.
- T0→T1 is assessed mainly through the 2026-12-05 review and the commit origin of each candidate, not a full re-read of 124 commits.
- `main` tip is `90b53aac`, 4 commits after `d86983f3`, and it was not examined.
- No tool or environment problems occurred. The working tree had unrelated uncommitted changes from other agents in `work/`; they do not enter any finding.
