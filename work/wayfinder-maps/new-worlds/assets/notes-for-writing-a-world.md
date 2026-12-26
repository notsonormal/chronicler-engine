# Notes for writing a World

- Date: 2026-12-21
- Code and schema branch inspected: `new-worlds/integration@2f6517c9`
- Domain terms follow [CONTEXT.md](../../../../CONTEXT.md).

This document has two parts:

1. **Part 1: How Chronicler uses each part of a World** — verified facts from the Rust code and JSON schemas at the commit above. Every factual claim is marked `known`.
2. **Part 2: When a World plays badly** — a post-play troubleshooting reference drawn from community research packs (`untested in Chronicler`). Use it only after play to diagnose problems, never as a checklist before writing.

---

## Part 1: How Chronicler uses each part of a World

### Model calls and Narrator Modes at a glance

Chronicler makes six kinds of LLM call (`known`, `src/domain/model/agent.rs`: `Role`, `Kind`, `src/application/narration/narrator.rs`, `src/application/agents/`, `src/application/connection_test_service.rs`):

- **Narrator** (`Role::Narrator` via `PromptAssembler`): covers `Kind::Narration` (player Actions and Retries), `Kind::Impersonate` (`/impersonate` and its Retries), and `Kind::Draft` (Rewrite drafts). `Kind::Impersonate` and `DraftOf::Input` use the Game's Impersonate preset and replace `<Persona>` profile fields with non-empty `secrets`, `relationships`, and `example_dialogue` (`PromptContext::impersonate = true`). They still read `<GlobalRules>`, `<CharacterCards>`, `<WorldLore>`, `<LoadedLore>`, `Secrets (dramatic irony):`, and the dramatic-irony closing line. `Kind::Impersonate` and `DraftOf::Input` omit `<Guide>`, `<Objective>`, and `<Nudge>`, while `DraftOf::Narration` keeps `<Objective>` and `<Nudge>`. `Kind::Draft` replaces `<PlayerInput>` and `<Guide>` with `<Rewrite>`. For `Kind::Narration` and `Kind::Event`, `Narrator` scans the completion text against `Lorebook` whole-word keys and records unprompted entries in `llm_messages.unprompted_entries`. Other calls record no unprompted entries. `known`
- **Event Narration** (`Role::Trigger` via `Narrator::narrate` with `Kind::Event`): uses the same `PromptAssembler` stack, Narration Connection, and System preset as a normal Narration. It places the previous Message and the Trigger's direction in `<PlayerInput>` (`Narrator::continuation_user_message`), and records any unprompted keyed entries named in its completion text. `known`
- **Quantifier** (`Role::Quantifier` via `QuantifierPromptBuilder`): runs after `Narration`, `Event`, `Impersonate`, and `UsedDraft` of those three (`GenerationOrder::is_analysed()` in `generation.rs`). It does not run after a `Draft` or a `UsedDraft` of a `TypedInput`. After `Narration` or `Event` (or `UsedDraft` of either), it runs concurrently with **Objective check** (`Job::analyse`). It reads `<AvailableCharacterIds>`, `<AvailableRooms>`, `<CurrentRoom>`, `<PreviousCharactersPresent>`, `<RecentHistory>`, and `<LatestMessage>`. It no longer asks `objective_done`. `known`
- **Objective check** (`Role::ObjectiveCheck` via `check_objectives` and `PromptAssembler`): runs concurrently with Quantifier after `Narration`, `Event`, or `UsedDraft` of those two (`kind.saves_a_narration()`). It is skipped when no active-frontier Objective has an askable `done_when`. It uses the Objective check Connection slot (falling back to the Quantifier Connection when empty) and the `ObjectiveCheck` preset. It reads the narrator's story via `PromptAssembler` (`assemble_story_prompt` with `reserve_cut_within`, capped within story memory coverage), omitting `<Objective>` and `<Nudge>`. It appends `<ObjectiveCheck>` listing active-frontier `current` and immediate-next `waiting` Objectives with `done_when` and no `done_by`. `known`
- **Options** (`Role::Options` via `generate_options` and `PromptAssembler`): runs at the end of a Job after `Narration` or `Event` when `options_always_on` is true, or on `/options` (`Job::options_step`). It uses the Options Connection slot (falling back to the Narration Connection when empty) and the `Options` preset. It reads the narrator's story via `PromptAssembler` (`assemble_story_prompt` with `reserve_cut_within`). It sees `<GlobalRules>`, `<CharacterCards>`, `<Persona>`, `<WorldLore>`, `<LoadedLore>`, `<StoryMemory>`, `<ObjectiveStarted>`, `<ObjectiveEnded>`, `<ConversationHistory>`, `<LatestMessage>`, `<GameState>`, `<CharactersPresent>`, `<AuthorsNote>`, `<Objective>`, `<Nudge>`, `<Direction>`, the dramatic-irony closing line, and the Options closing line. It asks for `<Suggestion>` blocks and never sees `<RecentHistory>` or `Room.navigation_description`. `known`
- **Story memory writer** (`Role::StoryMemory` via `StoryMemoryPrompt` and `StoryMemoryWriter`): runs before a Narrator, Event, Impersonate, or Draft call when Messages leave kept history, and during `write_ahead` at the end of a Job (`Job::reserve_cut_and_write_memory`, `Job::write_ahead`). It is always enabled and uses the Narration Connection (`Job::story_memory_call`). It reads `<CharacterCards>` for every World Character unfiltered by Lorebook mode, `story_frame` (`<StoryFrame>`), and `writing_style` (`<WorldWritingStyle>`) when non-empty. It also reads `<PreviousEntry>`, `<Messages>`, and `<Cards>`. `known`
- **Trigger evaluation** is not an LLM call: `game_rules::evaluate_triggers` (`src/domain/model/utils/game_rules.rs`) runs deterministically in Rust after Quantifier and Objective check. `known`
- **Connection test** (`ConnectionTestService::test_connection`) sends a fixed ping and reads no World data. `known`

**Narrator Mode (`novel` vs `interactive_fiction`)**: `known` — both modes run the same prompt-assembly code (`PromptAssembler`, `QuantifierPromptBuilder`, `StoryMemoryPrompt`). Narrator Mode selects the Game's Mode defaults at Game creation (`GameSettingsDefaults::of_world` in `src/domain/model/game.rs`, `src/domain/model/utils/settings_defaults.rs`) and which presets are allowed (`PromptPreset::allows`). The built-in `Quantifier` (`quantifier_default`) and `ObjectiveCheck` (`objective_check_default`) defaults are shared by both modes (`settings_defaults.rs`). `System`, `Impersonate`, and `Options` have separate built-in defaults per mode (`data/prompt_presets/`).

---

### Quick-reference matrix

Every authored field across `data/schemas/world.schema.json`, `data/schemas/character.schema.json`, `data/schemas/lorebook.schema.json`, `data/schemas/triggers.schema.json`, `data/schemas/objectives.schema.json`, and `data/schemas/map.schema.json`:

| World part & field | Narrator, Event, Impersonate & Draft (`PromptAssembler`) | Quantifier (`QuantifierPromptBuilder`) | Objective check (`PromptAssembler`) | Options (`PromptAssembler`) | Story memory writer (`StoryMemoryPrompt`) | When & how long it appears |
|---|---|---|---|---|---|---|
| **World `id`** | Never | Never | Never | Never | Never | Storage key & default character dir (`bootstrap/load.rs`). `known` |
| **World `name`** | Layer 3 `<WorldLore>` | Never | `<WorldLore>` | `<WorldLore>` | Never | Every Narrator, Event, Impersonate, Draft, Objective check, and Options call, never cut. `known` |
| **World `description`** | Layer 3 `<WorldLore>` (images stripped) | Never | `<WorldLore>` (images stripped) | `<WorldLore>` (images stripped) | Never | Every call using `PromptAssembler`, never cut. Also shown in Worlds UI and above Message 0 in the 50-Message story window (`view_query.rs`). `known` |
| **World `global_rules`** | Layer 0 `<GlobalRules>` (`system`) | **Never** | `<GlobalRules>` (`system`) | `<GlobalRules>` (`system`) | **Never** | Every Narrator, Event, Impersonate, Draft, Objective check, and Options call, never cut. `known` |
| **World `story_frame`** | Fills `{{story_frame}}` (`<StoryFrame>`) in preset | **Never** | Fills `{{story_frame}}` (`<StoryFrame>`) in preset | Fills `{{story_frame}}` (`<StoryFrame>`) in preset | `<StoryFrame>` when non-empty | Every `PromptAssembler` call and Story memory call when non-empty (`template.rs`, `memory/prompt.rs`). `known` |
| **World `writing_style`** | Fills `{{writing_style}}` (`<WorldWritingStyle>`) in preset | **Never** | Fills `{{writing_style}}` (`<WorldWritingStyle>`) in preset | Fills `{{writing_style}}` (`<WorldWritingStyle>`) in preset | `<WorldWritingStyle>` when non-empty | Every `PromptAssembler` call and Story memory call when non-empty (`template.rs`, `memory/prompt.rs`). `known` |
| **World `map_file`, `characters_dir`** | Never | Never | Never | Never | Never | Seed-time file pointers only (`bootstrap/load.rs`). `known` |
| **World `default_room_image`** | Never | Never | Never | Never | Never | UI sidebar fallback when Room `image_path` is `None`. `known` |
| **World `default_scenario_id`** | Never | Never | Never | Never | Never | Picks default active Swipe index on Message 0 at Game creation (`WorldCard::default_scenario_index`). `known` |
| **World `narrator_mode`, `narrative_perspective`, `narrative_tense`, `options_always_on`** | Inherited as initial `GameSettings`, perspective/tense fill `{{...}}` | Inherited, perspective/tense **not** filled (fixed `third`/`past`) | Inherited, perspective/tense fill `{{...}}` | Inherited, perspective/tense fill `{{...}}`, `options_always_on` gates auto-run | Never | Copied once when a Game is created. Player can change them per Game (`game.rs`). `known` |
| **Scenario `id`** | Never | Never | Never | Never | Never | Matched against `default_scenario_id` at Game creation. `known` |
| **Scenario `name`, `description`** | **Never** | **Never** | **Never** | **Never** | **Never** | Parsed and stored in `worlds.scenarios`. Never shown in gameplay UI or prompts (`worlds.rs` form JSON only). `known` |
| **Scenario `starting_room_id`** | Indirect (`<GameState>`) | Indirect (`<CurrentRoom>`) | Indirect (`<GameState>`) | Indirect (`<GameState>`) | Never | Initial `current_room_id` on Message 0's Swipe until movement or edit. `known` |
| **Scenario `text`** | Layer 4 History, then `<StoryMemory><Opening>` (also scanned for keyed entries at Message 0) | `<RecentHistory>` (last 4 Messages before `<LatestMessage>`) | History, then `<StoryMemory><Opening>` | History, then `<StoryMemory><Opening>` | First cut batch (`<Messages>`) | Message 0's active Swipe text. Stays whole in `<Opening>` for the entire Game (`story_memory.rs`), and re-triggers `<Opening>`-matched keyed entries after a cut. `known` |
| **Scenario `characters`** | Indirect (`<CharactersPresent>`, and pre-loads keyed Characters at Message 0) | Indirect (`<PreviousCharactersPresent>`) | Indirect (`<CharactersPresent>`, `<LoadedLore>` if keyed) | Indirect (`<CharactersPresent>`, `<LoadedLore>` if keyed) | Never | Initializes `characters_present`, `times_met = 1`, `currently_meeting = true`, and Message 0 `loaded_entries` for keyed Characters (`swipe_state.rs`). `known` |
| **Scenario `objectives`** | Indirect (`<Objective>`, `<ObjectiveStarted>`, and start loads) | Never | Indirect (`<ObjectiveStarted>`, sets initial askable frontier) | Indirect (`<Objective>`, `<ObjectiveStarted>`) | Never | Keys of Objectives starting `current` at Message 0 (their transitive `needs` start `done`). Empty/omitted starts every Objective without `needs` (`ObjectiveProgress::starting`). `known` |
| **Scenario `fired_triggers`** | Never | Never | Never | Never | Never | Seeds `SwipeState.fired_triggers` on Message 0 so listed one-time Triggers do not fire (`swipe_state.rs`). `known` |
| **Lorebook `character_modes[]` (`character_id`, `mode`, `keys`)** | Routes card to Layer 1 `<CharacterCards>` (`always_on`) or `<LoadedLore>` (`keyed`) | Never (`<AvailableCharacterIds>` always lists all) | Same as Narrator | Same as Narrator | **Never** (always sees all World Characters) | Characters omitted from `character_modes` default to `always_on`. Keyed Characters with empty `keys` default to `[first_name, full_name]`. `known` |
| **Lorebook `entries[]` (`key`, `name`, `text`, `mode`, `keys`)** | `always_on` in `<WorldLore>`. `keyed` in `<LoadedLore>` or `<ObjectiveStarted>` | **Never** | Same as Narrator | Same as Narrator | **Never** | `always_on` stays in Layer 3 forever. `keyed` loads by whole-word key match, `Trigger.loads`, or `Objective.material`. `known` |
| **Character `id`** | Sorts `<CharacterCards>`, `<LoadedLore>`, `<CharactersPresent>`, resolves `relationships[].with` | `<AvailableCharacterIds>` + `<PreviousCharactersPresent>` | Same as Narrator | Same as Narrator | Sorts `Cast` names and `<CharacterCards>` | Every call via ID-sorted lists or XML `id` attribute. `known` |
| **Character `name`** | `<CharacterCards>`, `<LoadedLore>`, `<CharactersPresent>`, relationships, default keyed key words | `<AvailableCharacterIds>`, `<PreviousCharactersPresent>` when present | Same as Narrator | Same as Narrator | `The cast:` list + `<CharacterCards>` | In `<CharacterCards>` (`always_on`) or `<LoadedLore>` (when loaded). In `<CharactersPresent>` only while present. `known` |
| **Character `description`, `personality`, `scenario`, `secrets`, `example_dialogue`** | In `<CharacterCards>` (`always_on`) or `<LoadedLore>` (loaded `keyed`) | `description` only in `<PreviousCharactersPresent>` (when previously present) | Same as Narrator | Same as Narrator | Full cards in `<CharacterCards>` | `always_on` on every call. `keyed` while loaded in the prompt. `known` |
| **Character `relationships` (`with`, `static`)** | `<CharacterCards>` / `<LoadedLore>` under `Relationships:` | Never | Same as Narrator | Same as Narrator | `<CharacterCards>` (all partners) | `always_on` cards show `always_on` and non-World-Character partners. Loaded `keyed` cards also show earlier/same-block loaded `keyed` partners (`sections.rs`). `known` |
| **Character `inventory`** | **Never** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in SQLite, never read by any prompt, rule, or UI. `known` |
| **Character `profile_image`, `headshot_image`** | Never | Never | Never | Never | Never | UI sidebar portrait while Character is present (`view_query.rs`). `known` |
| **Trigger (`key`, `character_id`, `requirement`, `narration`, `nudge`, `every`, `repeat`, `room_id`, `region_id`, `loads`, `objective`, `after`)** | Event `narration_prompt` in `<PlayerInput>` once. Due `nudge` in `<Nudge>`. `loads` in `<LoadedLore>` | Sees resulting Event Narration text afterwards | Sees `loads` in `<LoadedLore>` and Event Narration in story history | Sees `loads` in `<LoadedLore>`, due `nudge` in `<Nudge>`, and Event Narration in story history | Sees resulting Event Narration when cut | Evaluated in Rust (`game_rules.rs`, `nudge_rules.rs`). `nudge` and `narration` are mutually exclusive. `every` repeats a `nudge` every N Narrations. `objective` and `after` gate by current Objective and Narration count. `known` |
| **Objective `key`** | `<ObjectiveStarted>`, `<ObjectiveEnded>` | Never | `<ObjectiveStarted>`, `<ObjectiveEnded>`, `<ObjectiveCheck>` | `<ObjectiveStarted>`, `<ObjectiveEnded>` | Never | Names the Objective for `Trigger.objective`, `done_by`, `needs`, and `Scenario.objectives`. `known` |
| **Objective `needs`** | Never | Never | Gates askable frontier (`waiting` Objectives whose `needs` ended or are `current` with `done_when`) | Never | Never | Keys of Objectives that must end before this Objective becomes `current`. Unended `needs` become `skipped` when it ends `done`. `known` |
| **Objective `material`** | `<ObjectiveStarted>` when promoted, and post-cut while `current` | Never | Same as Narrator | Same as Narrator | Never | Keys of keyed lore entries loaded as background while that Objective is `current`. `known` |
| **Objective `direction`** | `<Objective>` after `<AuthorsNote>` while `current` (Narration, Event, Rewrite of Narration) | Never | **Never** | `<Objective>` after `<AuthorsNote>` while `current` | **Never** | Active while `current` only. Renders `TemplateVars`. Scanned for keyed entries when promoted. `known` |
| **Objective `done_when`** | **Never** | **Never** | `<ObjectiveCheck>` (`done_when` list) after Narration, Event, or UsedDraft of either | **Never** | **Never** | Checked for active-frontier `current` and immediate-next `waiting` Objectives without `done_by` (`askable_objectives`). `known` |
| **Objective `done_by`** | Never | Never | Never (excludes Objective from `askable_objectives`) | Never | Never | Names the Trigger whose match ends the Objective (`narration: null` immediately, event Trigger after its Event Narration). `known` |
| **Overworld `id`, `name`** | **Never** | **Never** | **Never** | **Never** | **Never** | Parsed and stored in `maps`, never read by prompts or rules. `known` |
| **Region `id`, `name`** | Never in prompt text (`Trigger.region_id` can load entries or fire events) | Never (sees Rooms only) | Never | Never | Never | Evaluated in `game_rules.rs`. Added Rooms inherit the `region_id` of the Room moved from (`game_rules.rs`, `swipe_state.rs`). `known` |
| **Room `id`** | Never | `<AvailableRooms>` | Never | Never | Never | Used by `SwipeState`, `Scenario.starting_room_id`, `Trigger.room_id`, movement. `known` |
| **Room `name`** | Layer 5 `<GameState>` | `<CurrentRoom>` & `<AvailableRooms>` | `<GameState>` | `<GameState>` | Never | Every call while active. Quantifier sees all Room names on every call. `known` |
| **Room `description`** | Layer 5 `<GameState>` (with `TemplateVars`) | `<CurrentRoom>` (raw, no `TemplateVars`) | `<GameState>` (with `TemplateVars`) | `<GameState>` (with `TemplateVars`) | Never | Every call while it is the active Room (`assembler.rs`, `room_context.rs`). `known` |
| **Room `navigation_description`** | **Never** | `<CurrentRoom><Navigation>` (raw) | **Never** | **Never** | **Never** | Every Quantifier call while active (`room_context.rs`), hidden from all `PromptAssembler` calls. `known` |
| **Room `exits`** | **Never** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in `maps`, movement ignores exits completely. `known` |
| **Room `items`** | **Never** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in `maps`, never read by prompts, rules, or UI. `known` |
| **Room `image_path`** | Never | Never | Never | Never | Never | UI sidebar image while active (`view_query.rs`). `known` |

---

### 1. World definition (`world.json`)

Schema: `data/schemas/world.schema.json`. Models: `WorldManifest`, `WorldCard` (`src/domain/model/world.rs`). Seeding: `process_world_dir` (`src/bootstrap/load.rs`).

**Which model calls see it** (`known`):
- `name` and `description`: Seen by **Narrator, Event, Impersonate, Draft, Objective check, and Options calls** in `<WorldLore>` (`<WorldLore>\nWorld: {name}\n\n{description}...`) inside the first `user` prompt part alongside always-on lore entries (`assembler.rs`, `sections.rs`: `render_world_lore_layer`). `description` runs `TemplateVars::render` (`{{user}}`, `{{persona_description}}`, `{{persona_personality}}`, `{{persona_background}}`, `{{narrative_perspective}}`, `{{narrative_tense}}`, `{{option_count}}`, `{{response_length}}`, `{{story_frame}}`, `{{writing_style}}`). Quantifier and Story memory writer never see `name` or `description`.
- `global_rules`: Seen by **Narrator, Event, Impersonate, Draft, Objective check, and Options calls** in the `system` prompt inside `<GlobalRules>` as bullet lines (`- {rule}`), with `TemplateVars::render` applied (`PromptAssembler::renderer`, `sections.rs`: `build_system_prompt`, `xml.rs`: `render_global_rules_xml`). Quantifier and Story memory writer never receive `global_rules` (`quantifier/prompt.rs`, `memory/prompt.rs`).
- `story_frame` and `writing_style`: Optional strings defaulting to `""`. When non-empty, `TemplateVars::render` expands `{{story_frame}}` to `Follow this World's story frame:\n<StoryFrame>\n...\n</StoryFrame>` and `{{writing_style}}` to `<WorldWritingStyle>\n...\n</WorldWritingStyle>` (`template.rs`). The built-in `System`, `Impersonate`, `ObjectiveCheck`, and `Options` presets place `{{story_frame}}` in `<Instructions>` and `{{writing_style}}` in `<WritingStyle>` (`data/prompt_presets/`). **Story memory writer** also receives non-empty `<StoryFrame>` and `<WorldWritingStyle>` in its user prompt (`memory/prompt.rs`). When empty, standalone placeholder lines are dropped so nothing is added. Quantifier never sees them.
- `narrator_mode`, `narrative_perspective`, `narrative_tense`, `options_always_on`: Copied onto the Game's initial `GameSettings` at creation (`GameSettingsDefaults::of_world` in `src/domain/model/game.rs`). Thereafter, `narrative_perspective` and `narrative_tense` fill `{{narrative_perspective}}` and `{{narrative_tense}}` in `PromptAssembler` calls (Narrator, Event, Impersonate, Draft, Objective check, and Options), **not** in Quantifier (where `TemplateVars::from_persona` defaults to `"third"` and `"past"`).
- `id`, `map_file`, `characters_dir`, `default_room_image`, `default_scenario_id`: Never enter any prompt (`load.rs`, `view_query.rs`, `opening.rs`).
- Markdown images (`![alt](url)`): Stripped from all prompt parts before every LLM call (`LlmCallRecorder::complete_judged_with` -> `sanitize_prompt` -> `without_images` in `src/application/prompting/sanitize.rs`), while `description` images still render in the dashboard story header (`view_query.rs`, `templates.rs`).

**When it enters a prompt** (`known`):
- `name`, `description`, `global_rules`, and non-empty `story_frame` and `writing_style` enter **every** Narrator, Event, Impersonate, Draft, Objective check, and Options prompt. Non-empty `story_frame` and `writing_style` also enter every Story memory writer prompt.

**How long it stays** (`known`):
- Never dropped or summarized by history cuts (`PromptAssembler::cut_of` treats Layer 0 and Layers 1–3 as fixed tokens outside history cutting).
- If `system` tokens (`<Role>`, `<Instructions>`, `<GlobalRules>`) plus `SAFETY_MARGIN_TOKENS` (256) and `MIN_INPUT_BUDGET_TOKENS` (512) exceed `max_context_tokens`, generation fails with `EngineError::ContextOverflow` (`token_budget.rs`).
- In the UI, `shown_world_description` appears above Message 0 only while Message 0 is inside `STORY_WINDOW_SIZE` (50 Messages) (`view_query.rs`).

**What it cannot do today** (`known`):
- `global_rules` cannot steer Quantifier or Story memory writer.
- `world.json` itself has no conditional lore gating, because conditional entries live in `lorebook.json` instead (`lorebook.rs`). Every word of `world.description`, `global_rules`, `story_frame`, and `writing_style` is paid on every `PromptAssembler` call.
- Changing `world.json`, `triggers.json`, `objectives.json`, or `lorebook.json` on disk after initial database seeding does not update an already-seeded World in SQLite (`load.rs` skips seeding if `storage.get_world(&world_key)` already exists).
- Cannot enforce mechanical constraints in code, because `global_rules` and `story_frame` are plain prompt text.

---

### 2. Scenarios (`world.json` -> `scenarios[]`)

Schema: `data/schemas/world.schema.json`. Model: `StartingScenario` (`src/domain/model/scenario.rs`). Initialization: `opening_message` (`src/domain/model/utils/opening.rs`), `SwipeState::starting` (`src/domain/model/state/swipe_state.rs`).

**Which model calls see it** (`known`):
- `text`: Becomes a `Swipe` (`Maker::WorldOpening`) on Message 0 (the opening Narration Message). Also scanned at Game creation (`opening_message` in `opening.rs`) to anchor any matched keyed Lorebook entries at Message `0`. Seen by:
  - **Narrator, Event, Impersonate, Draft, Objective check, and Options**: Yes, on every call.
  - **Quantifier**: Only while Message 0 is within the last `AGENT_HISTORY_WINDOW` (4) Messages before `<LatestMessage>` (`job.rs`, `agent.rs`).
  - **Story memory writer**: Sees Message 0 once when Message 0 is in the first batch of Messages cut from history (`LeavingMessages::writer_calls` in `history_cut.rs`).
- `starting_room_id` and `characters`: Seen indirectly via Message 0's `SwipeState` (the starting Room appears in `<GameState>` and `<CurrentRoom>`, and starting Characters appear in `<CharactersPresent>` and `<PreviousCharactersPresent>`). Any **keyed** Character listed in `Scenario.characters` is pre-loaded into `SwipeState.loaded_entries` at Message `0` (`SwipeState::init_scenario_characters` in `swipe_state.rs`).
- `fired_triggers`: Array of Trigger keys pre-marked as already fired in `SwipeState.fired_triggers` on Message 0 (`SwipeState::init_scenario_fired_triggers` in `swipe_state.rs`). Never sent to prompts directly. It prevents one-time Triggers from earlier parts of the story from firing again. Unknown Trigger keys warn and skip at runtime (`validate_data.py` fails on unknown keys and warns if `repeat: true`).
- `objectives`: Optional array of Objective keys that start `current` at Message 0 (`ObjectiveProgress::starting`). Every Objective they transitively need starts `done` with no `started_at`, `ended_at`, or `quote`. When empty or omitted, every Objective without `needs` starts `current`. An unknown key warns and is ignored at runtime (`validate_data.py` fails unknown keys). Opening text is not steered by it, though `<Objective>`, `<ObjectiveStarted>`, and key words in starting directions take effect from Message 0.
- `id`: Used only at Game creation to match `world.default_scenario_id` (`WorldCard::default_scenario_index`).
- `name` and `description`: **Never** seen by any model call and **never** shown in gameplay UI. Code search across `src/adapters/driving/http/` shows them only in the World editor's raw `scenarios_json` textarea (`worlds.rs`).

**When it enters a prompt** (`known`):
- `text` is rendered **once at Game creation** via `TemplateVars::new(persona_name).render(&scenario.text)` (`opening.rs`). `TemplateVars::new` sets ONLY `{{user}}`. Other placeholders in `scenario.text` resolve to empty string or `"third"`, `"past"`, `"3"`, and `"flexible"`.
- Multiple Scenarios become multiple Swipes on Message 0, with `default_scenario_index` active (`opening.rs`). Before Message 1 exists, switching Message 0's active Swipe switches Scenario text and starting `SwipeState` (including starting `fired_triggers`, `objectives`, and Message 0 `loaded_entries`). Once Message 1 exists, Message 0's Swipe is fixed (`GameWriter::switch_swipe` requires `last.last.id == message`).

**How long it stays** (`known`):
- **Opening `text` retention**:
  - While no Message has been dropped by `HistoryCut`, Message 0 sits in **Layer 4 (`<ConversationHistory>`)** as an `assistant` part, and `<StoryMemory>` is **omitted** (`MemorySpace::NoBlock`, `assembler.rs`).
  - Once history passes its space and cuts at least once, Message 0 leaves Layer 4. It moves **word for word** into **`<StoryMemory><Opening>...</Opening></StoryMemory>`** inside the first `user` prompt part (`story_memory.rs`), and continues to re-trigger any keyed entries named in `<Opening>` inside the post-cut `<LoadedLore>` block.
  - `<Opening>` stays whole for the rest of the Game (unless the player edits Message 0 or retries it and picks another Swipe). Even if `<Opening>` alone exceeds `MemorySpace` (half the unreserved history space), `<Opening>` stays whole and `<MemoryEntries>` are dropped (`story_memory.rs`).
- `starting_room_id` stays until the Quantifier moves the Persona or the player uses the Room picker (`job.rs`, `gate.rs`).
- `characters` stays in `characters_present` until the Quantifier changes who is present. Each starting Character's `Encounter` begins with `times_met = 1` and `currently_meeting = true` (`swipe_state.rs`).

**What it cannot do today** (`known`):
- Cannot set `times_met` to `0` or `> 1` for Characters in `Scenario.characters`, cannot set `times_met >= 1` for off-screen Characters not in `Scenario.characters`, and cannot attach Scenario-specific Triggers.
- Cannot alter Character fields (`description`, `personality`, `scenario`, `secrets`, `example_dialogue`, `relationships`), World `global_rules`, `story_frame`, `writing_style`, `GameSettings`, or `Author's Note`.
- Cannot switch Scenarios mid-Game (only Message 0's Swipe can switch before Message 1 exists).
- Unknown IDs in `characters` or `fired_triggers` are silently skipped with a `tracing::warn!` (`swipe_state.rs`). Missing `starting_room_id` is not checked at Game creation, and later fails `Job::room_check` with an invalid-room error (`job.rs`).

---

### 3. Character files (`data/characters/<dir>/*.json`)

Schema: `data/schemas/character.schema.json`. Models: `CharacterCard`, `CharacterSheet`, `Relationship` (`src/domain/model/character.rs`).

Every Character list in prompts (`<CharacterCards>`, `<LoadedLore>`, `<CharactersPresent>`, `<PreviousCharactersPresent>`, and `Cast`) is sorted by `CharacterCard::id` ascending (`CharacterCard::in_id_order` in `character.rs`).

**Which model calls see each field** (`known`):
- **Narrator, Event, Impersonate, Draft, Objective check, and Options** (`sections.rs`: `render_world_knowledge_layers`, `render_character_card_with_partners`, `assembler.rs`):
  - Full card renders `name`, `description`, `personality`, `scenario` (if non-empty, labelled `Scenario:`), `secrets` (if non-empty, labelled `Secrets (dramatic irony):`), `Relationships:` (filtered to visible partners), and `example_dialogue` (if non-empty, labelled `Example dialogue (an example of her voice, not an event of the story):`). All text fields render `TemplateVars`.
  - **Always-on Characters** appear in `<CharacterCards>` (`"No Characters in this World."` when the World has zero Characters, and omitted if all Characters are keyed). Their `Relationships:` list includes `always_on` World Characters and non-World-Character targets (such as a Persona relationship or Card change).
  - **Keyed Characters** appear in `<LoadedLore>` only when loaded (and in `PromptAssembler`, only while anchored in kept history, resurfaced post-cut, or matched in steering). On a keyed card inside `<LoadedLore>`, `Relationships:` lists `always_on` partners, non-World-Character targets, and keyed partners loaded before or in the same `<LoadedLore>` block.
  - The closing line `DRAMATIC_IRONY_CLOSING_LINE` follows on Narrator, Event, Impersonate, Draft, and Options (not Objective check).
  - `<CharactersPresent>` (`render_characters_present_names`): comma-separated names only (or `nobody`) of Characters in `characters_present`, separate from card loading.
- **Quantifier** (`quantifier/prompt.rs`, `room_context.rs`):
  - `<AvailableCharacterIds>` (every call): every Character's `id` and `name`.
  - `<PreviousCharactersPresent>` (only Characters present before `<LatestMessage>`): `id`, `name`, and full `description` (with `TemplateVars::from_persona`, so perspective/tense are `"third"`/`"past"`). Does **not** see `personality`, `scenario`, `secrets`, `relationships`, `example_dialogue`, or `inventory`.
- **Story memory writer** (`memory/prompt.rs`, `agent.rs`):
  - `The cast:` (Persona name followed by every World Character's `name` in `id` order) plus full `<CharacterCards>` for **every** Character in the World, unfiltered by Lorebook mode or loaded state (`sections.rs`: `render_character_cards_block`, all relationships included), plus `<Cards>` listing editable fields for Card changes (`role`, `scenario`, `secrets`, `relationship`).
- **Unused fields**:
  - `inventory`: **Never enters any prompt, game rule, or UI** (`character.rs`, parsed and stored in SQLite, unread).
  - `profile_image` / `headshot_image`: UI sidebar portraits only while present (`view_query.rs`, preferring `headshot_image`).

**When it enters a prompt and how long it stays** (`known`):
- `always_on` Characters (including any Character omitted from `lorebook.json`'s `character_modes`) stay in Layer 1 `<CharacterCards>` on every `PromptAssembler` call and are never cut.
- `keyed` Characters enter `<LoadedLore>` when loaded by `Scenario.characters` (Message 0), `Scenario.text` / Input / `/guide` / `/impersonate` direction / Narration / Event / promoted Objective `direction`, or `Trigger.loads`, following the Lorebook anchor rules below.
- `<CharactersPresent>` reflects `SwipeState.scene.characters_present` (`start` state for Narrator/Quantifier, `current` state for Objective check and Options) and clears immediately when a Character leaves the scene.

**What it cannot do today** (`known`):
- `inventory` does nothing in prompts or play.
- Always-on cards cannot gain new relationship lines to keyed Characters mid-story (Layer 1 filters out unloaded World Characters to keep the prefix cache stable, though Story memory writer's Card changes can add or update relationships toward the Persona or loaded partners).
- The card's authored `scenario` field is static per Character and cannot change per World Scenario.

---

### 4. Lorebook (`worlds/<id>/lorebook.json`)

Schema: `data/schemas/lorebook.schema.json`. Model: `Lorebook`, `CharacterMode`, `LoreEntry`, `EntryMode`, `LoadedEntries`, `LoadedEntryKey`, `LoreScanner`, `UnpromptedEntry` (`src/domain/model/lorebook.rs`). Optional file (`worlds.lorebook` defaults to `'{}'`). Omitted Characters default to `always_on`.

**Whole-word matching rules** (`Lorebook::matching_keyed_entries` in `lorebook.rs`, `known`):
- Normalizes both text and key: lowercases Unicode characters and collapses runs of whitespace to single ASCII spaces (`normalize_for_match`).
- Checks Unicode scalar boundaries around the match: the scalar before the match must be absent or `!ch.is_alphanumeric()`, and the scalar after must be absent or `!ch.is_alphanumeric()`. Thus `"R.O.S.A."` matches `"R.O.S.A. complex"` and `"At R.O.S.A.'s gate"`, `"Laurie"` matches `"Laurie's"` / `"(LAURIE!)"`, and `"arc"` does **not** match `"arcade"` or `"arc2"`.
- A keyed Character with empty/omitted `keys` defaults to `[first_name, full_name]` (or `[full_name]` if single-word).
- **No recursion / no chaining**: `always_on` lore entries and already-loaded Character/lore texts are **never** scanned to trigger other keyed entries.

**Which model calls see Lorebook entries** (`known`):
- **Narrator, Event, Impersonate, Draft, Objective check, and Options**:
  - `always_on` lore entries render inside Layer 3 `<WorldLore>` after `world.description` (`--- {name} ---\n{text}` with `TemplateVars::render`).
  - `keyed` Characters and `keyed` lore entries render inside `<LoadedLore>` blocks (Characters first in `id` order, then lore entries in `key` order as `--- {name} ---\n{text}` with `TemplateVars::render`).
  - Keyed entries in an Objective's `material` render inside `<ObjectiveStarted>` rather than `<LoadedLore>` (`sections.rs`: `render_objective_started`, `objective_stream.rs`).
- **Quantifier and Story memory writer**: Never see lore entries (`<WorldLore>`, `<LoadedLore>`, or `<ObjectiveStarted>`). Story memory writer still sees all World Character cards regardless of `character_modes`.

**When keyed entries enter a prompt and anchor lifecycle** (`known`):
- **Sources that record anchors into `SwipeState.loaded_entries`** (keeping any existing earlier anchor via `record_if_absent`):
  1. `Scenario.characters` (keyed Characters), `Scenario.text` key-word matches, and starting Objectives' `direction` key-word matches -> anchored at Message `0` (`opening.rs`, `swipe_state.rs`).
  2. Typed Input / pending Input -> scanned before the call (`Narrator::loaded_for_call`) and saved at the real SQLite `input_msg_id` inside `JobWriter::save_text` (`job_writer.rs`).
  3. `/guide` direction or `/impersonate` direction -> scanned before the call and anchored at `order.start.message` inside `JobWriter::build_order_swipe` (`job_writer.rs`).
  4. Newly saved `Narration`, `Event`, `Impersonate`, or `UsedDraft` text -> scanned when saved and anchored at the saved `at.message` (`job_writer.rs:write_scanned_swipe`, available for the **next** call, or the Event Narration call that follows an Action).
  5. Newly promoted Objective's `direction` -> scanned at promotion (`objective_rules.rs:record_objective_start_loads`, excluding entries in `objective.material`) and anchored at `current_message` (re-anchoring if an older anchor fell below `kept_history_floor`).
  6. Matching Triggers (`Trigger.loads`) -> anchored at `at.message` inside `game_rules::apply`, and added to `held_by_repeating_triggers` if `repeat: true` or `every.is_some()`. Keeps an existing anchor unchanged when it is still inside kept history (`>= kept_history_floor`) or already held across a cut. Re-anchors at `at.message` when the old anchor lies outside kept history.
- **Placement inside `PromptAssembler`** (`assembler.rs`, `lore_placement.rs`, `objective_stream.rs`):
  - **Before any history cut (`kept_from == 0`)**: entries with `at_message < first_kept` (e.g. Message 0) render in `<LoadedLore>` (`Added to the story here:`) before `<StoryMemory>` (with no `<StoryMemory>` block when no cut has run). Entries with `at_message >= first_kept` render in `<LoadedLore>` (`Added to the story here:`) right after their anchor Message. `<ObjectiveStarted>` blocks render at Message 0 or after their `started_at` Message.
  - **After a history cut (`kept_from > 0`)**:
    - Pre-cut entries (`at_message < first_kept`) render in one post-cut `<LoadedLore>` block (`Still active from earlier in the story:`) right after `<StoryMemory>` **only if** named in `<Opening>`, named in a visible `<MemoryEntries>` item, or currently in `held_by_repeating_triggers`.
    - Keyed `material` on a pre-cut Objective that is still `current` re-renders in a post-cut `<ObjectiveStarted>` block (`Still active from earlier in the story (background material; it has not happened unless the story shows it):`) right after post-cut `<LoadedLore>`.
    - Pre-cut entries not in the post-cut block are scanned against kept Messages. If matched, they re-anchor into `<LoadedLore>` (`Added to the story here:`) right after the first matching kept Message (or the last kept Message if matched by `/guide` or `/impersonate` direction). Otherwise they stay out of the prompt until named again.
  - **Token budgeting (`HistoryCut` / `MemorySpace`)**: `render_story_memory_fit` budgets `<StoryMemory>` plus the post-cut `<LoadedLore>` block plus any relationship-line delta added to later in-history keyed Characters inside `MemorySpace`, dropping oldest `<MemoryEntries>` first (`story_memory.rs`, `assembler.rs`).
- **Rollback**: Because `loaded_entries` and `held_by_repeating_triggers` live on `SwipeState`, Retry, Swipe switch, and Message delete undo loads from the replaced/deleted Swipe automatically.

**Unprompted-entry logging (Ticket 09)** (`known`):
- When `Kind::Narration` or `Kind::Event` finishes without error, `Narrator` compares `Lorebook::unprompted_entries` on the completion text against `AssembledPrompt.prompted_entries` (which includes both `<LoadedLore>` and `<ObjectiveStarted>` material).
- Any keyed Character or keyed lore entry named in the reply that was absent from that call's prompt is saved in `llm_messages.unprompted_entries`, emitted as a structured `tracing::info!` event, and shown in the LLM Messages list and record dialog with a non-error `UNPROMPTED: N` badge.
- `error_message` and Role health stay untouched. Non-narration calls (`Impersonate`, `Draft`, `Quantifier`, `ObjectiveCheck`, `Options`, `StoryMemory`) and failed calls record nothing.

**What it cannot do today** (`known`):
- No dashboard UI editor for `lorebook.json` or `triggers.json` yet (`WorldForm` preserves stored `lorebook` and `triggers` on edit, `worlds.rs`).
- No chaining/recursion across lore entries or Character cards (`always_on` text naming a keyed entry does not load it).
- `validate_data.py` warns on keyed lore entries with empty `keys` and no loading `Trigger` or `Objective.material`, and warns if an `always_on` entry appears in `Trigger.loads` or `Objective.material`.

---

### 5. Triggers (`worlds/<id>/triggers.json`)

Schema: `data/schemas/triggers.schema.json`. Models: `Trigger`, `TriggerRequirement`, `TriggerNarration`, `TriggerLoads`, `Encounter`, `Encounters` (`src/domain/model/trigger.rs`), `EventRecord` (`src/domain/model/state/event_record.rs`). Evaluation: `game_rules::apply`, `evaluate_triggers` (`src/domain/model/utils/game_rules.rs`), `due_nudges` (`src/domain/model/utils/nudge_rules.rs`).

**Optional `nudge` and `every`** (`known`): a Trigger can carry `nudge` (a short note to the narrator) and an optional `every` (a whole number at least 1), instead of an event `narration`. `Trigger::validate_fields` and `validate_data.py` refuse a Trigger with both `narration` and `nudge`, or `every` without `nudge`. A nudge Trigger can also carry `loads`, `objective`, and `after`.

`due_nudges` checks nudges against the starting `SwipeState` before Narration (so Retry keeps the same nudges). It renders them in `<Nudge>` after `<Objective>` and before `<WritingStyle>` on Narration, event Narration, Options, and Rewrite of a Narration (never on Impersonate, Draft of an Input, Quantifier, Objective check, or Story memory writer). Without `every`, a nudge shows once and records its key in `fired_triggers` on `game_rules::apply`. With `every` N, it shows on the first matching Narration and every Nth Narration of its `objective` (or of the Game when `objective` is absent) while its condition holds. It records its first-shown count in `nudge_first_shown`.

**Optional `objective` and `after`** (`known`): `objective` is the key of an Objective, and the Trigger matches only while that Objective is `current`. `after` is a count of Narrations, and the Trigger matches only once that Objective has been `current` for at least that many (`Trigger::validate_fields` refuses `after` without `objective`). `validate_data.py` fails an `objective` that the World lacks and warns when a repeating Trigger has `after`. The count adds one for each `Kind::Narration`, and not for an Event Narration, an Impersonate, or a Draft. A Trigger without them works as before. A load-only Trigger with an `objective` loads entries when that Objective is `current` (though `Objective.material` is preferred for Objective background).

**A timed Trigger assumes no place** (`known`): a Trigger with `objective` and `after` and no `room_id` or `region_id` fires wherever the Persona is. Its `narration_prompt` must cover each place where the player can be, and tell the narrator not to move him. Every timed Trigger of a World is checked against this.

**Which model calls see it** (`known`):
- **Trigger evaluation is deterministic Rust code, not an LLM call** (`game_rules::evaluate_triggers`).
- Every matching Trigger loads its keyed `loads.characters` and `loads.lore` into `SwipeState.loaded_entries` (and `held_by_repeating_triggers` when `repeat: true`) **before** any Event Narration call runs.
- When a matching Trigger has `narration: Some(...)` (and wins first-match), the Job immediately runs a second Narrator call (`Kind::Event`, `Role::Trigger`, Narration Connection, System preset) in whichever `NarratorMode` the Game uses (`job.rs`, `narrator.rs`).
- That Event Narration call sees `trigger.narration.narration_prompt` (rendered with `TemplateVars::new(persona_name)`, where only `{{user}}` is substituted) inside `<PlayerInput>` alongside the triggering Message's text (`narrator.rs`), plus any keyed entries loaded by matching Triggers in `<LoadedLore>`.
- `trigger.narration.name` becomes `swipe.event_header` (shown in the story UI header) and is **not** sent to prompts.
- Triggers with `narration: null` and `nudge: null` are **load-only**: they update `loaded_entries` (and `fired_triggers` if `repeat: false`) silently with no Event Narration Message.
- Quantifier, Objective check, Options, and Story memory writer see only the **resulting Event Narration text** in story history (`order.is_analysed()` is `true` for `Kind::Event`) and the resulting `loaded_entries` on `SwipeState`, never `narration_prompt` or `requirement`. Options also sees due `nudge` texts in `<Nudge>`.

**When it enters a prompt and firing mechanics** (`known`):
- Checked after `Narration`, `Impersonate`, and `UsedDraft` of a `Narration` or `ImpersonateInput` (`job.rs`, `generation.rs`). Never checked after `Event`, `Draft`, `UsedDraft` of an `EventNarration` (`game_rules.rs`), or `UsedDraft` of a `TypedInput`.
- Evaluation order in `game_rules::apply`:
  1. Due nudges from the starting state are captured (`kind == Kind::Narration` only) so their `loads`, `fired_triggers`, and `nudge_first_shown` apply below.
  2. Movement resolves (`current_room_id` updates when `kind != Kind::Event`. Added Rooms inherit `region_id` from the Room moved from).
  3. `characters_present` updates from `QuantifierResult.present`.
  4. Narration counts increment (`narration_count` and every `current` Objective's `narrations` on `Kind::Narration` only), then `ObjectiveCheckResult.done` Objectives are marked `done`, unended transitive `needs` become `skipped`, and ready Objectives promote to `current` (`objective_rules::mark_done_and_promote`). Newly promoted Objectives' `done_by` keys are held back for the next Narration.
  5. **Triggers are checked BEFORE `times_met` is incremented** for newly entered Characters (`game_rules.rs`). So a Character entering for the first time still has `times_met == 0` during Trigger evaluation. Characters present at Scenario start already have `times_met == 1` (`swipe_state.rs`).
  6. `evaluate_triggers` loops over **all non-nudge World Triggers in `triggers.json` array order** (excluding `held_back_done_by`).
  7. A Trigger matches when all hold: (a) `repeat == true` or `fired_triggers` does not contain `trigger.key`, (b) `room_id` and `region_id` are not both set, (c) `character_id` and `requirement` are both `None`, or `encounters.check_condition` (`times_met` `Eq`, `Lt`, or `Gte` `threshold`) is true, (d) `room_id` is `None` or equals `current_room_id`, (e) `region_id` is `None` or equals the current Room's `region_id` (including inherited `region_id` on added Rooms), and (f) `objective` is `None`, or names a `current` Objective with at least `after` Narrations counted.
  8. **All matching Triggers (and due nudges) load their `loads`**: keeping anchors inside kept history (`>= kept_history_floor`) unchanged, and re-anchoring at `current_message` when an old anchor lies outside kept history. Repeating Triggers (and `every` nudges) write their loads into `held_by_repeating_triggers` (clearing entries whose repeating Triggers no longer match), and keep anchors already held across a cut unchanged. Non-repeating load-only Triggers mark `trigger.key` in `fired_triggers` immediately.
  9. **At most one Event Narration fires per generation**: the first matching Trigger with `narration.is_some()` emits `EventRecord`. `GenerationOrder::write` marks `trigger.key` in `fired_triggers` only when `Generation::Event` commits (so `Retrigger` stays available if the Event Narration fails). Other matching event Triggers still apply their `loads` on this Cycle, and wait for a later Cycle to write their Event Narration.
  10. Load-only `done_by` Triggers (`narration.is_none()`) that matched end their Objective immediately in this `apply` (`objectives_done_by_immediate_triggers`), promoting any newly ready Objectives. Event `done_by` Triggers end their Objective when the Event Narration saves its state update (`objectives_done_by` in `job.rs`).

**How long it stays** (`known`):
- `narration_prompt` is transient (sent in `<PlayerInput>` only for that single Event Narration call).
- The resulting Event Narration is a normal `Assistant` Message in story history (and later recorded in `<MemoryEntries>` by Story memory writer when cut).
- `fired_triggers`, `nudge_first_shown`, and `loaded_entries` live on `SwipeState`, cloning forward onto subsequent Swipes in that branch. Deleting or swiping back before the Event Narration or load-only Trigger reverts them with that Swipe.

**What it cannot do today** (`known`):
- Conditions can test **only** optional `times_met` (`Eq`/`Lt`/`Gte` an integer `>= 0`) of one Character, an optional exact `room_id` OR `region_id` (never both on one Trigger), and a `current` Objective with a count of its Narrations. They cannot test keywords or text, inventory or items, relationships, elapsed Messages or Cycles, other Characters' presence, or other Triggers directly (except via `Scenario.fired_triggers`).
- Cannot chain-fire another Trigger from an Event Narration (`is_event` skips evaluation, `game_rules.rs`).
- Does not check `characters_present`. A Trigger with `Eq 0` and `room_id: "x"` fires as soon as the Persona enters Room `"x"`, even if the Character is not present. A Trigger with `character_id: null` and `region_id: "rosa"` fires in any Room of `"rosa"` (including added Rooms inheriting `"rosa"`).
- If `Guide` was active on the triggering Narration, `Generation::Event` has no `<Guide>` (`narrator.rs`).

---

### 6. Rooms, Regions, and Overworld/Map (`map.json`)

Schema: `data/schemas/map.schema.json`. Models: `MapDef`, `Overworld`, `Region`, `Room`, `Direction` (`src/domain/model/map.rs`). Movement & dynamic Rooms: `game_rules::attempt_movement` (`src/domain/model/utils/game_rules.rs`), `added_rooms.rs` (`src/domain/model/utils/added_rooms.rs`).

**Which model calls see each part** (`known`):
- **Overworld (`id`, `name`) and Regions (`id`, `name`)**: **Never** seen by any LLM call. At runtime, `MapDef::region_of_room` and `MapDef::region_by_id` resolve Regions for `Trigger.region_id` and added-Room inheritance (`map.rs`, `swipe_state.rs`).
- **Room `id`**: Seen by **Quantifier** (`<AvailableRooms><Room id="..." name="..."/></AvailableRooms>`, `quantifier/prompt.rs`). Not sent to Narrator, Objective check, Options, or Story memory writer.
- **Room `name`**: Seen on every call (for the active Room) by **Narrator / Event / Impersonate / Draft / Objective check / Options** in Layer 5 (`<GameState>\nCurrent Room: {name}...`, `assembler.rs`), and by **Quantifier** in `<CurrentRoom><Name>` and `<AvailableRooms>` (`room_context.rs`).
- **Room `description`**: Seen when non-empty (for the active Room) by **Narrator / Event / Impersonate / Draft / Objective check / Options** in `<GameState>` (**with `TemplateVars::render`**, `assembler.rs`), and by **Quantifier** in `<CurrentRoom><Description>` (**without `TemplateVars::render`**, `room_context.rs`).
- **Room `navigation_description`**: Seen when `Some` (for the active Room) **only by Quantifier** in `<CurrentRoom><Navigation>` (`room_context.rs`, raw without `TemplateVars`). **Narrator, Objective check, Options, and Story memory writer never see `navigation_description`.**
- **Room `exits` and `items`**: **Never** seen by any LLM call, game rule, or UI view.
- **Room `image_path`**: UI visual sidebar only (`view_query.rs`).

**When it enters a prompt and how long it stays** (`known`):
- Only the **active Room** (`SwipeState.movement.current_room_id`) enters `<GameState>` / `<CurrentRoom>` on every call while the Persona is in that Room.
- Quantifier sees `<AvailableRooms>` (all `map.json` Rooms plus all `added_rooms` on the current `SwipeState`) on every Quantifier call (`orchestration.rs`).
- Story memory writer never receives Room data. It extracts a `place` string from story Messages.

**How Quantifier (and the player) create Rooms dynamically** (`known`):
- When Quantifier returns a non-empty `movement.destination` (and the call is not `Kind::Event`, which skips movement):
  1. `room_id_named` (`added_rooms.rs`) checks for an exact `id` match in `map.json` or `added_rooms`, then a normalized `name_key` match (lowercased, apostrophes/marks stripped, non-alphanumeric split, leading `"the"` dropped if >1 word), checking `map.json` Rooms before `added_rooms`.
  2. If no match exists, `add_room` (`added_rooms.rs`) creates a new `Room` in `SwipeState.movement.added_rooms` (stored JSON key `dynamic_rooms`):
     - `id`: `added_` + slug (`added_room` if empty, `_2`, `_3`, ... on collision).
     - `name`: `destination.trim()`.
     - `description`: `movement.new_room_description` (trimmed if non-empty), else `"A place you have never seen before."` (`game_rules.rs`).
     - `region_id`: inherited deterministically from `state.current_region_id(map)` — the Region of the Room the Persona moved from (`game_rules::attempt_movement` and `SwipeState::apply_room_choice` for player-added Rooms).
     - `exits`: empty, `items`: empty, `image_path`: `None`, `navigation_description`: `None`.
  3. Added Rooms persist on that `SwipeState` and all later Swipes cloned from it. They appear in `<AvailableRooms>` and the UI Room picker (`view_query.rs`), and can be revisited by name or `id`.

**What it cannot do today** (`known`):
- `Overworld` has zero runtime behaviour. `Region` has no lore or rules of its own (it works purely through `Trigger.region_id` and added-Room inheritance) and no nested sub-regions.
- `exits` are never checked or enforced. The Persona can move directly between any two Rooms (or to an invented place) in a single Message regardless of `exits`.
- `items` are never shown to the Narrator, Quantifier, Objective check, Options, or player.
- Added Rooms created by Quantifier have no `navigation_description` and no `image_path` (they fall back to `default_room_image` in the UI).
- If Quantifier fails or returns `Low` character confidence (failed JSON parse and no Character ID found in text), `read_room_report` rejects the response and keeps the previous Room (`quantifier/utils/parser.rs`, `orchestration.rs`).

---

### 7. Objectives (`worlds/<id>/objectives.json`)

Schema: `data/schemas/objectives.schema.json`. Models: `Objective`, `CompletedObjective`, `ObjectiveCheckResult` (`src/domain/model/objective.rs`), `ObjectiveProgress`, `ObjectiveState` (`src/domain/model/state/objective_progress.rs`). Rules: `game_rules::apply`, `objective_rules.rs` (`src/domain/model/utils/`). Optional file (`worlds.objectives` defaults to `'[]'`). A World without it plays as before. Seeding reads it only when the World is not yet in the database. An edit never reaches a World that a database already holds (`known`).

**The file** (`known`, `data/schemas/objectives.schema.json`): an ordered array of `{ "key", "direction", "done_when" | "done_by", "needs", "material" }`. Both `needs` and `material` default to `[]`. By default, every Objective without `needs` starts `current`. When the Scenario lists `objectives`, those start `current` and their transitive `needs` start `done`. Several Objectives can be `current` at once. Each Objective has at most one of `done_when` or `done_by`, and only the last may have neither.

`validate_data.py` checks keys, blank directions, `done_when`/`done_by` pairing, `done_by` Trigger targets, `needs` cycles or unknown keys, and unknown `material` keys. It also fails a Trigger or Scenario `objective`/`objectives` entry that the World lacks, and an `after` without `objective`.

**Which model calls see it** (`known`):
- **Narrator** (a Narration, an event Narration, a Rewrite of a Narration) and **Options** see the `direction` of every `current` Objective (in World list order) inside `<Objective>` after `<AuthorsNote>`, in the last `user` part (`sections.rs`: `render_objective`). **Impersonate, Draft of an Input, Objective check, and Story memory writer see no `<Objective>` block.**
- **Narrator, Event, Impersonate, Draft, Objective check, and Options** see `<ObjectiveStarted>` (including keyed `material` lore entries) and `<ObjectiveEnded>` (`Status: done` or `Status: skipped`) inline in the history stream (`objective_stream.rs`, `sections.rs`).
- **Objective check** (`Role::ObjectiveCheck`, `check_objectives`) reads `<ObjectiveCheck>` after a Narration, an event Narration, or a UsedDraft of either (`kind.saves_a_narration()`), when any active-frontier Objective is askable. An Objective is askable when it has a non-blank `done_when`, no `done_by`, and is `current` or `waiting` with ready `needs`. A `waiting` Objective's `needs` are ready when each one is ended or `current` and askable (`askable_objectives` in `objective_check/utils/prompt.rs`). Objective check returns `[{"key", "done", "quote"}]`. Only `done: true` counts. Valid keys mark the Objective `done` (storing non-blank `quote`), skip unended transitive `needs`, and promote `waiting` Objectives whose `needs` have ended (`ObjectiveProgress::mark_done_and_promote`).
- **Quantifier** never sees Objectives (`done_when`, `direction`, `<ObjectiveStarted>`, or `<ObjectiveEnded>`).
- A load-only `done_by` Trigger (`narration: null`) ends its Objective in the same `game_rules::apply` where it fires. An event `done_by` Trigger (`narration: Some(...)`) fires its Event Narration while the Objective is still `current`, and ends its Objective when that Event Narration saves its state update (`objectives_done_by` in `job.rs` and `game_rules.rs`). A `done_by` event Trigger that matches behind another event Trigger waits, and the Objective stays `current`. The `done_by` Trigger of an Objective promoted in the current `apply` waits for the next Narration.

**Authoring rules for Objectives, nudges, and hidden powers** (decisions 10, 27, 32, 35, 44, 52, and 54, applied in [ticket 36](../issues/36-build-the-pk-girl-data-for-the-new-design.md)):

- **`needs` and Scenario `objectives`.** Link each Objective with `needs` to the Objectives that must be `done` or `skipped` before it becomes `current`. Have each Scenario list the Objectives `current` at its start in `objectives`.
- **Material on the Objective.** List the keyed lore entries for a part of the story in that Objective's `material` array instead of creating a load-only Trigger. Write material entries as static background — available places, people, facts, mannerisms, and signature dialogue lines — not as play-by-play scenes that read as if they already happened.
- **One plain `done_when`.** Write one plain sentence stating the outcome as the author means it. Drop `"or ... already ..."` tails, because the skip rule handles later outcomes reached early. When an `"and"` joins two outcomes that can happen far apart, split the Objective into two Objectives and verify that every Trigger referencing the split Objective points to the exact right half. Unless the World gates on a requirement, avoid extra conditions in `done_when`. For example, do not name a companion when the Persona can split from them, and do not require `"got away from guards"` when capture is plausible. Leave room for hard or earned Objectives instead of forcing `direction` to push every clause of `done_when`.
- **Directions as situation and pressure.** Write each `direction` as the standing situation and what presses the Characters forward for that whole part of the story. Never write tasks for the Persona or step-by-step beats.
- **Beats as nudges.** Move a single beat that should appear once or return periodically into a `nudge` Trigger (with optional `every` for repeats). Keep event `narration` Triggers for scenes that must happen, including backstops (such as ending a night when the player declines bedtime nudges). Note that `done_when` and `done_by` are mutually exclusive. A backstop event Narration that explicitly narrates the outcome lets the Objective check end a `done_when` Objective naturally.
- **Secret powers: reveal beat and aftermath.** When a World includes hidden powers, make three rules clear across `global_rules`, the power lore entry, Character cards, and the reveal/aftermath Objectives or nudges:
  1. Bearers actively avoid using the power openly in front of `{{user}}` or strangers (at most subtle, ambiguous slips escape before a forced reveal).
  2. An obvious use in front of `{{user}}` carries clear narrative weight, shock, and fear of exposure rather than reading as ordinary.
  3. After an obvious use in front of `{{user}}`, a bearer initiates an explanation, an apology, or a request for silence afterward even if `{{user}}` does not confront her directly.
- **Hidden abilities live in the bearer's `secrets`.** Write each bearer's ability and stance on concealing it (what she can do, when she uses it, what exposure costs her, what she does afterward) in her Character `secrets`, and keep it out of the public `description`, `personality` and `scenario`. A bearer who hides nothing (such as a villain who flaunts the power) still records the ability in `secrets`, so the Narrator sees the whole cast's powers in one place. Such a bearer may also name it in public fields. `secrets` hides nothing (decision 53): every call that has the Character in its prompt (always-on, or while a keyed Character is loaded), Options included, reads it. Write each aftermath Nudge conditionally ("If Laurie or Cassie used PK openly in front of {{user}}, clearly and not as a slip he could write off as chance, ...") and end it with a line that says what to do otherwise ("If PK stayed hidden, say nothing about it."), so a hidden power never forces a confession.

**When it enters a prompt and how long it stays** (`known`):
- Only `current` Objectives' directions show in `<Objective>`. When all Objectives have ended, none is `current` and `<Objective>` is omitted.
- `ObjectiveStarted` enters at the Message where the Objective became `current` (Message 0 for starting Objectives) and returns post-cut only while the Objective remains `current` and has keyed `material`. `ObjectiveEnded` enters at the Message where the Objective became `done` or `skipped` and drops out once that Message leaves kept history.
- `SwipeState.objectives` stores each Objective's state (`waiting`, `current` with `narrations` and `started_at`, `done` with `started_at`/`ended_at`/`quote`, or `skipped` with `started_at`/`ended_at`). Each Swipe stores its own copy, so a Retry or Swipe switch undoes an advance.
- The debug view (`GET /debug/state`) shows the `SwipeState` JSON, including `objectives` (`ObjectiveProgress`).

**What it cannot do today** (`known`):
- No dashboard editor. The World and Trigger editors keep `objectives`, `objective`, and `after` on save, but none edits them (`story_frame` and `writing_style` are editable in the World editor).
- A `done_when` Objective never ends if Objective check fails or skips (for example, when its Connection fails). A `done_by` Objective whose Trigger was deleted never ends.
- No on-screen Objective hint for the player.

---

### Doc-vs-code and schema-vs-code mismatches

Remaining quirks or nuances verified across schemas, docs, and Rust code (`known`):

1. **`prompt_system.md` (`Context Templates`) vs code** (`known`):
   - **Room descriptions in Quantifier**: `AgentRoomContext::render_current_room` (`room_context.rs`) does **not** run `TemplateVars::render` on `room.description` or `room.navigation_description` (`PromptAssembler::render_game_state_layer` does render `TemplateVars` on `room.description`).
   - **Scenario `text`, World `description` in UI, and Trigger `narration_prompt`**: use `TemplateVars::new(persona_name)` (`opening.rs`, `game_rules.rs`). Only `{{user}}` is replaced, while other template variables resolve to empty or default strings (`"third"`/`"past"`/`"3"`/`"flexible"`). `scenario.text` is rendered once at Game creation, not at prompt render time.
   - **Option count in Narrator and Objective check calls**: `PromptAssembler::renderer` sets `.with_option_count(...)` only when `context.options` is `Some`, so `{{option_count}}` stays `"3"` in Narrator and Objective check prompts (`template.rs`, `assembler.rs`).
2. **Markdown image stripping** (`known`):
   - `without_images` (`sanitize.rs`) strips any `![alt](url)` match (with no spaces or parentheses in `url`) anywhere in every prompt part — even inline within a line, not only standalone lines.
3. **Fields parsed and stored that never enter prompts or game rules** (`known`):
   - `world.schema.json`: `scenarios[].name`, `scenarios[].description` (never in prompts or gameplay UI).
   - `character.schema.json`: `inventory` (never in prompts, rules, or UI).
   - `map.schema.json`: `overworld.{id,name}`, `rooms[].exits`, `rooms[].items` (never in prompts, rules, or UI), and `rooms[].navigation_description` (seen by Quantifier only, never by Narrator, Objective check, or Options).
4. **Story memory writer vs Lorebook** (`known`):
   - `StoryMemoryPrompt` ignores `lorebook.json` modes and sends `<CharacterCards>` for **every** World Character (`job.rs` passes all World Characters to `StoryMemoryHookInput`).

---

## Part 2: When a World plays badly (post-play troubleshooting)

> **Important:** Use this list **only after play** to diagnose observed problems. It is **never** a rule or checklist before writing a World (`work/wayfinder-maps/new-worlds/issues/02-grilling-agree-the-world-checklist.md`).

All possible causes below come from the two community research packs ([research-what-makes-a-world-work.md](research-what-makes-a-world-work.md) and [research-scenarios-and-objectives-in-the-family.md](research-scenarios-and-objectives-in-the-family.md)), which studied chat engines (SillyTavern, Chub, Marinara Engine). Every guide-sourced cause is marked **`untested in Chronicler`**.

### Symptom 1: Model mixes up Characters or loses a Character's voice

- **Possible causes (`untested in Chronicler`)**:
  - Too many active Characters in one scene for the model to keep traits and speakers separate (`research-what-makes-a-world-work.md` §1 Cast size — *LLMAdventurersGuide*, *SillyTavern groupchats docs*).
  - Character cards combined without clear formatting or delimiters (`research-what-makes-a-world-work.md` §2 What breaks — *Sukino-Guides*, *SillyTavern "Join character cards"*).
  - Using `{{user}}` or pronouns ambiguously across multi-Character descriptions so the model blurs who refers to whom (`research-what-makes-a-world-work.md` §2 What breaks — *uncoolreisen/multibot*).
  - A quiet Character drops out of the scene until named directly at the start of a paragraph (`research-what-makes-a-world-work.md` §1 Cast size — *Sukino-Guides*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `Scenario.characters` and how many Characters the Quantifier keeps in `characters_present`, and check how many Characters are marked `always_on` or currently loaded in `<LoadedLore>` (all active cards enter `<CharacterCards>` or `<LoadedLore>`).
  - Check whether a Character's voice has cues in `example_dialogue`, `description`, `personality`, card `scenario`, or the opening Narration (all five reach Narrator, Impersonate, Draft, Objective check, and Options when loaded).
  - Check `lorebook.json` (`always_on` vs `keyed`), because `always_on` Character cards and lore entries stay in every prompt permanently.

### Symptom 2: Nothing happens unless the player pushes

- **Possible causes (`untested in Chronicler`)**:
  - Opening text describes background history rather than a live situation with an immediate direction, tension, or task (`research-what-makes-a-world-work.md` §1 Direction and the opening — *pixiguide*, *NG_Context2RAGs*, *Sukino-Guides*).
  - Characters only serve or agree with the Persona instead of having agendas or boundaries of their own (`research-what-makes-a-world-work.md` §1 Pressure, conflict and secrets — *lunarFrogs*, *LLMAdventurersGuide*).
  - No pacing mechanism (clock, goal, or staged escalation) moves the situation forward (`research-what-makes-a-world-work.md` §1 Pressure, conflict and secrets — *AdvancedCardWritingTricks*, `research-scenarios-and-objectives-in-the-family.md` §Objectives).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check the Scenario's `text`, `global_rules`, and `story_frame`. A World can pace itself with Objectives (section 7) and `nudge` Triggers, or with the Scenario or Character text and `Trigger` events.
  - Check `triggers.json`. Triggers fire on optional `times_met` (`Eq`, `Lt`, `Gte`), optional `room_id` or `region_id`, an optional `current` Objective with a count of Narrations, and `Scenario.fired_triggers`, and **never** fire on an Event Narration itself. Verify `times_met` math: Characters in `Scenario.characters` start at `times_met = 1`, while unvisited Characters start at `0` and `times_met` is checked **before** entering increments it.

### Symptom 3: A secret comes out too early or is missed

- **Possible causes (`untested in Chronicler`)**:
  - Putting secret facts directly in permanent fields tells the model about them on every reply, and models tend to use every detail in context (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*, §1 Pressure, conflict and secrets — *pixiguide*).
  - Negative instructions like "Do not reveal X" still put the concept and keywords in context (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*, *LLMAdventurersGuide*, *NG_CharCard*).
  - An Objective direction or a Trigger narration that points at the secret. The narrator reads these as instructions and tends to act on the secret, and "do not reveal it" does not reliably stop this (`research-what-changes-when-the-story-moves-on.md`, Story Arc ADR-0006, ticket 16). Point at a secret only when the Objective should bring it out or hint at it.
  - Waiting on a keyword or conditional entry that cannot trigger mid-generation (`research-what-makes-a-world-work.md` §4 Places — *AdvancedCardWritingTricks*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `world.json` `description`, `global_rules`, `story_frame`, Scenario `text`, `lorebook.json`, and Character `secrets`, `description`, `personality`, and `scenario`. Anything in `world.description`, `global_rules`, `story_frame`, or `always_on` Lorebook entries stays in every `PromptAssembler` call, while `keyed` entries stay out until matched, listed in `Scenario.characters`, placed in `Objective.material`, or loaded by a `Trigger`. Character `secrets` render under `Secrets (dramatic irony):` when that Character loads.
  - Check `triggers.json`. If a secret was staged in `trigger.narration.narration_prompt` or `trigger.loads`, verify its `requirement`, `room_id`/`region_id`, and `Scenario.fired_triggers` (a Trigger with `character_id: null` or `Eq 0` and no place filter fires on the first analysed Message anywhere, and a Trigger tied to a Room or Region fires even if the target Character is not in `characters_present`).

### Symptom 4: Story drifts back to a source book's canon (or flanderizes Characters)

- **Possible causes (`untested in Chronicler`)**:
  - Naming a famous source or Character imports the model's pretraining and fanon expectations, so without explicit local overrides the model reverts to canon (`research-what-makes-a-world-work.md` §3 Adapting existing fiction — *pixiguide*, *NG_CharCard*).
  - Pasting long wiki dumps dilutes key differences and leaves the model flattening or contradicting details (`research-what-makes-a-world-work.md` §3, §5 — *NG_CharCard*, *Sukino-Guides*).
  - Naming an obscure source the model does not actually know leaves thin Character cards under-specified (`research-what-makes-a-world-work.md` §3 — *NG_CharCard* on *The Craft*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `world.description`, `global_rules`, `always_on` lore entries, and each Character's `description` and `scenario` to see whether departures from canon are stated clearly where the Narrator always sees them (`<WorldLore>`, `<GlobalRules>`, `<CharacterCards>`, `<LoadedLore>`).
  - Remember `Scenario.name` and `Scenario.description` are **never** sent to any prompt, so canon overrides written there do nothing.

### Symptom 5: Characters act out of character or ignore relationships/standing

- **Possible causes (`untested in Chronicler`)**:
  - Overdefining or listing contradictory traits makes the model ignore rules or produce inconsistencies (`research-what-makes-a-world-work.md` §5 Misconceptions — *NG_CharCard* KISS section, *LLMAdventurersGuide*).
  - Shared Scenario or Character definitions do not match a specific starting Scenario's standing (`research-scenarios-and-objectives-in-the-family.md` §Several starting scenarios — *AdvancedCardWritingTricks*, Chub multi-greeting cards).
  - Missing concrete speech and manner cues (`research-what-makes-a-world-work.md` §3 — *Trappu Ali:Chat*, *Sukino-Guides*).
- **Where to look in Chronicler (Part 1 facts)**:
  - **Check `relationships` visibility**: `always_on` cards show `always_on` World Characters and non-World-Character partners, and loaded `keyed` cards also show earlier/same-block loaded `keyed` partners. Relationships toward unloaded keyed World Characters remain hidden until those partners load.
  - Check `example_dialogue`, `personality`, and `secrets`: all reach Narrator, Impersonate, Draft, Objective check, and Options when the Character is loaded.
  - Check `Scenario.text`: a Scenario cannot override Character cards or `relationships`, so standing specific to one Scenario only reaches the Narrator through Message 0's text (and later `<StoryMemory><Opening>`).

### Symptom 6: Repetitive prose, echoing the opening, or speaking for the Persona

- **Possible causes (`untested in Chronicler`)**:
  - Putting temporary scene state in permanent Character or Scenario fields makes the model snap back to the opening situation (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*).
  - Including Persona dialogue or actions in the opening or greeting teaches the model to write for the Persona (`research-what-makes-a-world-work.md` §2 What breaks — *NG_CharCard*, *pixiguide*).
  - System wording like "narrate the story" increases the chance of the model speaking for the Persona (`research-what-makes-a-world-work.md` §2 What changes — *AdvancedCardWritingTricks*).
  - Leaving a flawed early message in history causes later replies to imitate it (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check Character `scenario` (rendered inside `<CharacterCards>` or `<LoadedLore>` while that Character is loaded) for one-time opening events that belong in `Scenario.text` instead.
  - Message 0 (`Scenario.text`) stays in **`<StoryMemory><Opening>` word for word for the entire Game**. Any phrasing, Persona action, or style quirk in Message 0 remains in every `PromptAssembler` prompt forever.

### Symptom 7: Crowded scenes or Room and movement confusion

- **Possible causes (`untested in Chronicler`)**:
  - Generic rooms with no distinguishing facts add noise and give the model little reason to move or treat places differently (`research-what-makes-a-world-work.md` §4 Places — *NG lorebook guide*).
  - Missing current-Room tracking keeps scenes stuck in one place instead of producing place changes (`research-what-makes-a-world-work.md` §4 Places — *AdvancedCardWritingTricks*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `map.json` `exits` and `regions`: **Chronicler ignores `exits`**, while **Regions are active for `Trigger.region_id` and added-Room Region inheritance**. The Quantifier can still move the Persona from any Room to any other Room in `<AvailableRooms>` or invent an added Room (inheriting the Region moved from).
  - Check `room.navigation_description`: **Narrator and Options never see `navigation_description`**, only Quantifier does. If the Narrator needs to know what connects where, it must be in `room.description` (or `world.description` / `global_rules`).
  - Check Quantifier inputs: Quantifier sees `<CurrentRoom>` (`name`, `description`, `navigation_description`), `<AvailableRooms>` (`id`, `name`), `<AvailableCharacterIds>`, and the last 4 Messages before `<LatestMessage>` (`AGENT_HISTORY_WINDOW`). Quantifier does **not** see `global_rules`, `world.description`, or `Character.personality`.

### Symptom 8: Context crowding or early facts dropping out

- **Possible causes (`untested in Chronicler`)**:
  - Long static lore, wiki dumps, or verbose descriptions waste attention and degrade model focus even before hard context limits (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Findings*, *NG_CharCard*).
  - In chat engines without opening pinning, facts placed only in the opening fade out once that opening leaves the context window (`research-scenarios-and-objectives-in-the-family.md` §Author practice — *AdvancedCardWritingTricks*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `world.description`, `global_rules`, `story_frame`, `writing_style`, `always_on` `<CharacterCards>` and `<WorldLore>`, and `Scenario.text` (`known`). They stay in every `PromptAssembler` call permanently (`keyed` Lorebook entries load only when named, triggered, listed in `Scenario.characters`, or in `Objective.material`). Unlike chat engines where greetings drop out, Chronicler keeps `Scenario.text` (Message 0) word for word inside `<StoryMemory><Opening>` forever, even if `<Opening>` alone exceeds `MemorySpace` and crowds out `<MemoryEntries>`.
  - Check `TokenBudget` (`src/application/prompting/token_budget.rs`, `known`): once history exceeds `history_space`, Story memory writer summarizes dropped Messages (after Message 0's pinned `<Opening>`) into `<MemoryEntries>`. When `<StoryMemory>` plus post-cut `<LoadedLore>` (and its kept-history relationship delta) exceeds `MemorySpace`, the **oldest `<MemoryEntries>` drop out first** (`story_memory.rs`, `assembler.rs`).

---

### Observed in Chronicler play

- **2026-12-21 (*The PK Girl*, Scenario 1 live play).** Telling Laurie to wait outside before entering the east window kept `the_small_window` `current` because `done_when` required both `{{user}}` and Laurie. Keeping `the_small_window` `current` stalled `the_run`, `the_alarm_chase`, and `alarm_and_the_shots`. Because `the_grey_building_foyer` also described an alarm on window entry, the narrator improvised the alarm and a dead-end upstairs interrogation instead of moving to the cellar. Ticket 51 removed the duplicate alarm sentence from `the_grey_building_foyer` and relaxed `done_when` on `the_chase`, `the_bridge_lead`, `the_small_window`, and `the_run`. Ticket 51 also updated `the_alarm_chase`, `alarm_and_the_shots`, and `cellar_rescue` to handle solo entry and cellar haul-down ([ticket 51](../issues/51-build-the-pk-girl-grey-building-entry-and-companion-gates.md)).
