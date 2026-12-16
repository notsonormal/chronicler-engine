# System Prompt Preset response length setting

Source: [ticket 09's length trial](../../_closed/prompt-evals/assets/trial-results.md#length-length--cost-0937) and [criteria.md](../../_closed/prompt-evals/assets/criteria.md#length) (owner, 2026-12-13). Plan reviewed and re-scoped from Game settings to System Prompt Presets on 2026-12-15 (owner decision; filename kept stable for existing `prompt-evals` links).

## Problem

Today, Narration length is hard-coded inside each built-in System Prompt Preset's `output_format` as a single fixed paragraph (a Flexible rule). Different Games and writing styles want different Narration lengths, and players currently have to hand-edit the `output_format` prose of a duplicated Prompt Preset to change it.

Ticket 09's length trial (`narration-issue73`, 60 answers per option at reasoning effort `low`) showed that plain word-range instructions produce reliable, distinct Narration lengths:

- **Short** (`under 150 words`): **60 / 60** in range, median **116** words, AI prose `0.9`.
- **Moderate** (`between 150–300 words`): **60 / 60** in range, median **192** words, AI prose `1.1`.
- **Flexible** (today's shipped 35-word `base` text): median **132** words, AI prose `0.9` (Marinara `df849ad2` 97-word variant: median **122** words, AI prose `1.0`).
- **Long** (`above 300 words`): median **296** words, missed target in ~51.7% of answers, AI prose `1.2`, higher latency/reasoning tokens — included as an explicit player choice despite the trade-off.
- **One Sentence** missed target in ~51.7% of answers (median 53 words) and is excluded.

## Goal

Add a structured `response_length` field on System `PromptPreset`s (`PresetType::System` only, mirroring `option_count` on `PresetType::Options`), editable in the Prompt Presets Add/Edit forms and shown in View, and rendered into Narrator prompts via `{{response_length}}` in the built-in System presets' `output_format`.

## Settled decisions (owner, 2026-12-15)

1. **Ownership:** Lives on `PromptPreset` (`PresetType::System` only), not on `GameSettings` or `WorldCard`. Built-in System presets (`system_default`, `system_if_default`) remain strictly read-only (`is_default = true`); players click **Duplicate** to create an editable copy, select its response length from a dropdown, and assign that preset to their Game(s). Prompt Preset edits have no mid-Job hold lock; they save immediately and take effect on the next Narrator call.
2. **Options and exact prompt text** (substituted into `Response Length:\n{{response_length}}` in `data/prompt_presets/system/{default,if_default}.json`):
   - **Flexible** (default / when `response_length` is `None`): today's shipped 35-word text verbatim — `"flexible, based on the current scene. During a conversation, keep it concise (under 150 words) to allow back-and-forth. For scene transitions, travel, or plot developments, build content (above 150 words), but allow the player to react."`
   - **Short**: `"Keep your response length under 150 words."`
   - **Moderate**: `"Keep your response length between 150–300 words."`
   - **Long**: `"Keep your response length above 300 words."`
3. **Template variable and missing placeholder:** Use `{{response_length}}` in `TemplateVars`. If a user-edited System preset omits `{{response_length}}`, treat it as a silent no-op (matching `{{narrative_perspective}}`, `{{narrative_tense}}`, and `{{option_count}}`).
4. **Prompt Presets UI:** Render a Response Length `<select>` in `PresetAddFormTemplate` and `PresetEditFormTemplate`, and a read-only field in `PresetViewFormTemplate`, shown only when `preset_type == PresetType::System`.

## Implementation plan

1. **Domain model (`ResponseLength` & `PromptPreset`):**
   - Add `ResponseLength` enum (`Flexible` [default], `Short`, `Moderate`, `Long`) in `src/domain/model/settings.rs` following `NarrativePerspective` / `NarrativeTense` (`ALL`, `as_str()`, `display_label()`, `prompt_text()`, `FromStr`, `parse_or_default()`).
   - Add `#[serde(default)] pub response_length: Option<ResponseLength>` to `PromptPreset` (`src/domain/model/prompt_preset.rs:65-98`).
   - Extend `PromptPreset::validate` (`src/domain/model/prompt_preset.rs:101-121`) to reject `response_length.is_some()` when `self.preset_type != PresetType::System` (matching `option_count` for `PresetType::Options`).
   - Add `pub response_length: String` (defaulting to `ResponseLength::Flexible.prompt_text()`), `.with_response_length(ResponseLength)`, and `.replace("{{response_length}}", &self.response_length)` to `TemplateVars` (`src/domain/model/template.rs:8-64`).
2. **Seed files & SQLite migration (v46):**
   - Update `data/prompt_presets/system/default.json` and `data/prompt_presets/system/if_default.json` (`output_format` line 7) to replace the hardcoded paragraph with `Response Length:\n{{response_length}}`.
   - Add `response_length TEXT` to `prompt_presets` in `src/adapters/driven/storage/utils/schema.sql` and a v46 migration (a new `MigrationStep { version: 46, .. }` at the end of `MIGRATION_STEPS` in `plumbing.rs`; `LATEST_VERSION` follows from the list; if another branch takes 46 first, use the next free version) that adds the column (nullable; existing rows stay `NULL` = `Flexible`) and calls `update_built_in_default_seeds(conn, SYSTEM_DEFAULT_SEEDS, ...)` to refresh `is_default = 1` System presets while leaving user-edited presets untouched.
   - Update `DbPromptPreset` (`src/adapters/driven/storage/models/prompt_preset.rs`), `Storage::{list_presets, get_preset, write_preset}` (`src/adapters/driven/storage/presets.rs`), `insert_built_in_default_when_defaults_exist` (`src/adapters/driven/storage/utils/built_in_default_seeds.rs:105-118`), and `process_preset_file` (`src/bootstrap/run.rs:245-269`) to read, validate, and persist `response_length`.
3. **Prompt assembly:**
   - In `PromptAssembler::renderer` (`src/application/prompting/assembler.rs:106-135`), set `.with_response_length(preset.response_length.unwrap_or_default())` on `template_vars` (applies to both `PromptAssembler::assemble` and `PromptAssembler::reserve_cut`, so token-budget reservation matches rendered prompts).
4. **Application service & HTTP/HTMX UI:**
   - Add `pub response_length: Option<ResponseLength>` to `PresetEdit` (`src/application/prompt_preset_service.rs:13-21`); in `PromptPresetService::edit_preset`, update `preset.response_length` when `edit.response_length.is_some()` (preserving stored value if omitted, matching `allowed_modes` and Scenario 21.14).
   - Add `#[serde(default)] pub response_length: Option<String>` to `PresetForm` (`src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:109-121`), parsing non-empty strings via `ResponseLength::from_str` and rejecting unknown values with `400 Bad Request` (`invalid_answer`).
   - Add a server-rendered Response Length `<select>` (using `SelectOptionView`) to `PresetAddFormTemplate` (`src/adapters/driving/http/prompt_presets/templates/prompt_presets.rs:93-149`) and `PresetEditFormTemplate` (`src/adapters/driving/http/builders/presets.rs:62-143`), and a read-only display field to `PresetViewFormTemplate` (`src/adapters/driving/http/builders/presets.rs:14-58`), gated on `preset_type == PresetType::System`.
   - `duplicate_preset_handler` (`prompt_presets.rs:241`) already clones `PromptPreset`, so duplicated System presets inherit `response_length` automatically.

## What already exists

- **Preset-owned option pattern:** `PromptPreset.option_count` (`src/domain/model/prompt_preset.rs:79,108-119`), `DbPromptPreset.option_count` (`src/adapters/driven/storage/models/prompt_preset.rs:21`), and `TemplateVars::with_option_count` (`src/domain/model/template.rs:51-64`) already model a preset-type-gated structured setting substituted via `{{...}}`.
- **Template substitution and injection guard:** `TemplateVars::render` (`src/domain/model/template.rs:56-64`) and `PromptAssembler::renderer` (`src/application/prompting/assembler.rs:106-135`) substitute `{{...}}` into `build_system_prompt` and `build_post_history_prompt` (`src/application/prompting/builders/sections.rs:44-86`). `sanitize_for_prompt` (`sections.rs:10-42`) strips `{{...}}` from `<PlayerInput>` and `<Request>`.
- **Server-rendered per-type forms:** `PresetAddFormTemplate` already receives a fixed `preset_type` via `GET /fragment/prompt-presets/new?type=<type>` (`handlers/prompt_presets.rs:87-99`) and gates fields server-side (`has_writing_style`), with no client-side field-toggling JS. `PresetEditFormTemplate` already carries `preset_type` (`builders/presets.rs:91`).
- **Built-in preset protection and refresh:** `PromptPresetService::ensure_editable` (`src/application/prompt_preset_service.rs:71-76`) enforces read-only built-in presets, `duplicate_preset_handler` clones `PromptPreset` directly, and `update_built_in_default_seeds` (`built_in_default_seeds.rs:54-64`) refreshes `is_default = 1` System presets in migrations without touching user-edited presets.
- **Fresh preset reload per Narrator call:** `Job::{narrate, narrate_draft, write_ahead_of_the_next_cut}` (`src/application/pipeline/job.rs:379-383,449-450,637-638,906-916`) reload the active `PromptPreset` fresh from SQLite on every call.

## Wiring and blast radius

- **End-to-end wiring:**
  - Create/Edit: `PresetAddFormTemplate` / `PresetEditFormTemplate` -> `POST /prompt-presets` (`save_preset_handler`) or `PUT /prompt-presets/{id}` (`update_preset_handler` in `handlers/prompt_presets.rs`) -> `PresetForm` parse -> `PromptPresetService::{save_preset, edit_preset}` (`prompt_preset_service.rs`) -> `PromptPreset::validate` (`prompt_preset.rs`) -> `Storage::write_preset` (`presets.rs`).
  - Render: `Job::{narrate, narrate_draft, write_ahead_of_the_next_cut}` (`job.rs`) -> `Job::preset_and_plan` -> `Narrator::{reserve_cut, narrate}` (`narrator.rs`) -> `PromptAssembler::{reserve_cut, assemble}` -> `PromptAssembler::renderer` (`assembler.rs`) -> `TemplateVars::render` (`template.rs`) -> `build_post_history_prompt` (`sections.rs`) -> `LlmCallRecorder::complete_judged` (`narrator.rs`).
- **Callers and files affected:**
  - `PromptPreset` struct literals in `src/` and `tests/` (note `PromptPreset::default()` covers most test fixtures; check explicit struct literals in `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`, `src/adapters/driven/storage/models/prompt_preset.rs`, `src/bootstrap/run.rs`, and unit/storage tests).
  - `PresetEdit` struct literals in `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs` and `src/application/prompt_preset_service_tests.rs`.
  - `src/adapters/driving/http/builders/presets.rs` and `docs/specs/prompt_presets.md`: minor file-level overlap with `ui-review-fixes` ticket 02 (which touches card `"Active"` badges, not the Add/Edit/View dialog forms).
  - `POST /games` and `scripts/trial.py:562-578` are **unaffected** (`setup_snapshot` at `trial.py:668-671` queries `select * from prompt_presets` and captures the new column automatically).
  - No changes to `gate.rs` or `GameSettings`, so no `verify-gate` TLA+ model run is needed.

## Not in scope

- Storing `response_length` on `GameSettings`, `WorldCard`, or `AppSettings`.
- Making built-in (`is_default = true`) Prompt Presets editable in place.
- `One Sentence`, `Chapter`, or custom free-text response lengths.
- Exposing `option_count` in the Prompt Presets UI (separate work).
- Applying response length to Impersonate (`impersonate_if_default` keeps its `<60 words` limit), Quantifier, Options, or Story memory writer calls.
- Changing `max_tokens` (`DEFAULT_MAX_TOKENS = 6_144` stays unchanged).

## Failure modes

- **Unknown `response_length` value submitted in `POST /prompt-presets` or `PUT /prompt-presets/{id}`:** `PresetForm` parsing rejects unknown strings via `ResponseLength::from_str` and returns `400 Bad Request` (`invalid_answer`) without modifying storage.
- **`response_length` sent for a non-System preset (Quantifier, Impersonate, Options):** `PromptPreset::validate` rejects `response_length.is_some()` when `preset_type != PresetType::System` with `EngineError::Validation`, returning `400 Bad Request` via `answer_for_error`.
- **Attempt to edit `response_length` on a built-in System preset (`is_default = true`):** `PromptPresetService::ensure_editable` rejects with `400 Bad Request` (`"Cannot edit default presets"`).
- **Unrecognized or hand-edited `response_length` value in SQLite `prompt_presets`:** `DbPromptPreset::into_preset` uses `ResponseLength::parse_or_default`, logging `tracing::warn!` and falling back to `Flexible` so loading presets never fails.
- **Storage error during migration or save:** Migration v46 runs inside `run_migrations`' transaction (`plumbing.rs:102-122`) and rolls back cleanly; `Storage::write_preset` errors return `500` via `answer_for_error`.
- **Non-Narrator prompt contamination:** `PromptPreset::validate` forbids `response_length` on non-System presets, and built-in Impersonate/Quantifier/Options presets do not include `{{response_length}}`, keeping Impersonate's `<60 words` rule intact.
- **Player-input template injection:** `sanitize_for_prompt` strips `{{...}}` from `<PlayerInput>` and `<Request>` before preset rendering runs.

## Done when

- `ResponseLength` domain enum (`Flexible`, `Short`, `Moderate`, `Long`), `PromptPreset.response_length` (validated for `PresetType::System` only), DB migration v46 (`prompt_presets` column + `update_built_in_default_seeds` refresh of built-in System presets), and `TemplateVars` `{{response_length}}` substitution are implemented.
- Prompt Presets Add, Edit, and View dialogs show Response Length for System presets only, and Duplicate preserves it.
- Scenarios are added in `docs/specs/` and tested per `tests/STRATEGY.md`:
  - Unit tests (`src/domain/model/{prompt_preset_tests,template_tests}.rs`, `src/application/prompt_preset_service_tests.rs`) and storage tests (`tests/storage/preset_storage.rs`).
  - Tier 1 HTTP E2E tests (`tests/http/prompt_presets.rs` + `docs/specs/prompt_presets.md`) covering Add/Edit/View form HTML, System-only validation, Duplicate preservation, and rendered Narrator prompt content (including missing-placeholder no-op).
  - Tier 3 full-stack browser roundtrip (`tests/browser/prompt_presets.rs` + `docs/specs/browser_prompt_presets.md`) covering duplicating a System preset and changing its response length in the dialog. (No Tier 2 stub browser test needed because field gating is server-rendered with no new JS.)
- Docs are updated in `docs/diataxis/reference/narrative/prompt_system.md` ("Context Templates") following `docs/AGENTS.md` (no column/field/migration lists in Diátaxis docs).
