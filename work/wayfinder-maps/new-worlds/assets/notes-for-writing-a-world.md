# Notes for writing a World

- Date: 2026-12-16
- Code and schema commit inspected: `7b24ee88` (`7b24ee881e4a0d3aba16471d961f9d8b0eb90951`, `git rev-parse HEAD`)
- Domain terms follow [CONTEXT.md](../../../../CONTEXT.md).

This document has two parts:

1. **Part 1: How Chronicler uses each part of a World** — verified facts from the Rust code and JSON schemas at the commit above. Every factual claim is marked `known`.
2. **Part 2: When a World plays badly** — a post-play troubleshooting reference drawn from community research packs (`untested in Chronicler`). Use it only after play to diagnose problems, never as a checklist before writing.

---

## Part 1: How Chronicler uses each part of a World

### Model calls and Narrator Modes at a glance

Chronicler makes five kinds of LLM call (`known`, `src/domain/model/agent.rs`: `Role`, `Kind`, `src/application/narration/narrator.rs`, `src/application/agents/`, `src/application/connection_test_service.rs`):

- **Narrator** (`Role::Narrator` via `PromptAssembler`): covers `Kind::Narration` (player Actions and Retries), `Kind::Impersonate` (`/impersonate` and its Retries), and `Kind::Draft` (Rewrite drafts). `Kind::Impersonate` and `DraftOf::Input` use the Game's Impersonate preset and omit `<Persona>` (`PromptContext::impersonate = true`). `Kind::Draft` replaces `<PlayerInput>` and `<Guide>` with `<Rewrite>`. `known`
- **Event Narration** (`Role::Trigger` via `Narrator::narrate` with `Kind::Event`): uses the **same `PromptAssembler` stack, Narration Connection, and System preset** as a normal Narration. It places the previous Message and the Trigger's direction in `<PlayerInput>` (`Narrator::continuation_user_message`). `known`
- **Quantifier** (`Role::Quantifier` via `QuantifierPromptBuilder`): runs after `Narration`, `Event`, `Impersonate`, and `UsedDraft` of those three (`GenerationOrder::is_analysed()` in `generation.rs:73-75`). It does not run after a `Draft` or a `UsedDraft` of a `TypedInput` (`generation.rs:523-533`). `known`
- **Options** (`Role::Options` via `OptionsPromptBuilder`): runs at the end of a Job after a Narration or Event Narration when `options_always_on` is true, or on `/options` (`Job::options_step`). `known`
- **Story memory writer** (`Role::StoryMemory` via `StoryMemoryPrompt` and `StoryMemoryWriter`): runs before a Narrator or Event call when Messages leave the kept history. It also runs during `write_ahead` at the end of a Job (`Job::narrate_over_one_cut`, `Job::write_ahead`). It is always enabled and uses the Narration Connection (`Job::story_memory_call`). `known`
- **Trigger evaluation** is **not** an LLM call: `game_rules::evaluate_triggers` (`src/domain/model/utils/game_rules.rs`) runs deterministically in Rust after Quantifier. `known`
- **Connection test** (`ConnectionTestService::test_connection`) sends a fixed ping and reads no World data. `known`

**Narrator Mode (`novel` vs `interactive_fiction`)**: `known` — both modes run the exact same prompt-assembly code (`PromptAssembler`, `QuantifierPromptBuilder`, `OptionsPromptBuilder`, `StoryMemoryPrompt`). Narrator Mode only selects the Game's Mode default presets at Game creation (`GameSettingsDefaults::of_world` in `src/domain/model/game.rs`, `src/domain/model/utils/settings_defaults.rs`) and which presets are allowed (`PromptPreset::allows`). The built-in `Quantifier` default (`quantifier_default`) is shared by both modes (`settings_defaults.rs:39`). `System`, `Impersonate`, and `Options` have separate built-in defaults per mode (`data/prompt_presets/`).

---

### Quick-reference matrix

Every authored field across `data/schemas/world.schema.json`, `data/schemas/character.schema.json`, and `data/schemas/map.schema.json`:

| World part & field | Narrator & Event (`PromptAssembler`) | Quantifier (`QuantifierPromptBuilder`) | Options (`OptionsPromptBuilder`) | Story memory writer (`StoryMemoryPrompt`) | When & how long it appears |
|---|---|---|---|---|---|
| **World `id`** | Never | Never | Never | Never | Storage key & default character dir (`bootstrap/load.rs`). `known` |
| **World `name`** | Layer 3 `<WorldLore>` | Never | Never | Never | Every Narrator call, never cut. `known` |
| **World `description`** | Layer 3 `<WorldLore>` (images stripped) | Never | Never | Never | Every Narrator call, never cut. Also shown in Worlds panel preview (`worlds.rs:33,57`), New Game form (`games.rs:167`), and above Message 0 in the 50-Message story window (`view_query.rs`). `known` |
| **World `global_rules`** | Layer 0 `<global_rules>` (`system`) | **Never** | **Never** | **Never** | Every Narrator call, never cut. `known` |
| **World `map_file`, `characters_dir`** | Never | Never | Never | Never | Seed-time file pointers only (`bootstrap/load.rs`). `known` |
| **World `default_room_image`** | Never | Never | Never | Never | UI sidebar fallback when Room `image_path` is `None`. `known` |
| **World `default_scenario_id`** | Never | Never | Never | Never | Picks default active Swipe index on Message 0 at Game creation (`WorldCard::default_scenario_index`). `known` |
| **World `narrator_mode`, `narrative_perspective`, `narrative_tense`, `options_always_on`** | Inherited as initial `GameSettings`, perspective/tense fill `{{...}}` in Narrator | Inherited, perspective/tense **not** filled (fixed `third`/`past`) | Inherited, perspective/tense fill `{{...}}`, `options_always_on` gates auto-run | Never | Copied once when a Game is created. Player can change them per Game (`game.rs`). `known` |
| **Scenario `id`** | Never | Never | Never | Never | Matched against `default_scenario_id` at Game creation. `known` |
| **Scenario `name`, `description`** | **Never** | **Never** | **Never** | **Never** | Parsed and stored in `worlds.scenarios`. Never shown in gameplay UI or prompts (`worlds.rs` form JSON only). `known` |
| **Scenario `starting_room_id`** | Indirect (`<GameState>`) | Indirect (`<CurrentRoom>`) | Indirect (`<CurrentRoom>`) | Never | Initial `current_room_id` on Message 0's Swipe until movement or edit. `known` |
| **Scenario `text`** | Layer 4 History, then `<StoryMemory><Opening>` | `<RecentHistory>` (last 4 msgs before latest) | `<RecentHistory>` (last 4 msgs) | First cut batch (`<Messages>`) | Message 0's active Swipe text. Stays whole in `<Opening>` for the entire Game (`story_memory.rs`). `known` |
| **Scenario `characters`** | Indirect (`<CharactersPresent>`) | Indirect (`<PreviousCharactersPresent>`) | Indirect (`<CharactersPresent>`) | Never | Initializes `characters_present`, `times_met = 1`, `currently_meeting = true` on Message 0's Swipe (`swipe_state.rs`). `known` |
| **Character `id`** | Sorts `<KnownCharacters>` & `<CharactersPresent>`, resolves `relationships[].with` | `<available_character_ids>` + `<PreviousCharactersPresent>` | `<CharactersPresent>` | Sorts `Cast` names (`agent.rs`) | Every call via ID-sorted lists or XML `id` attribute. `known` |
| **Character `name`** | `<KnownCharacters>`, `<CharactersPresent>` & relationships when present | `<available_character_ids>`, `<PreviousCharactersPresent>` when present | `<CharactersPresent>` when present | `The cast:` list | Always in `<KnownCharacters>` & Quantifier, in `<CharactersPresent>` only while present. `known` |
| **Character `summary`** | `<KnownCharacters>` (if non-empty) | Never | Never | Never | Every Narrator call, never cut (`sections.rs`). `known` |
| **Character `description`** | `<KnownCharacters>` (first 3 lines **only if** `summary` empty), full in `<CharactersPresent>` | `<PreviousCharactersPresent>` (only if previously present) | `<CharactersPresent>` (only if present) | Never | Condensed always (if no `summary`), full only while Character is present. `known` |
| **Character `personality`** | `<CharactersPresent>` | Never | Never | Never | Only while Character is present (`assembler.rs`). `known` |
| **Character `scenario` (card field)** | `<CharactersPresent>` under `Scenario:` | Never | Never | Never | Only while Character is present (`assembler.rs`). `known` |
| **Character `example_dialogue`** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in SQLite, never read by any prompt or UI (`character.rs`, `assembler.rs`). `known` |
| **Character `relationships` (`with`, `static`, `dynamic`)** | `<CharactersPresent>` under `Relationships:` | Never | Never | Never | Only when **both** Character and `with` partner are present. If `dynamic` is non-empty, `static` is **hidden** (`character.rs:15`). `known` |
| **Character `inventory`** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in SQLite, never read by any prompt, rule, or UI. `known` |
| **Character `profile_image`, `headshot_image`** | Never | Never | Never | Never | UI sidebar portrait while Character is present (`view_query.rs`). `known` |
| **Trigger (`requirement`, `narration`, `repeat`, `room_id`)** | Event Narration receives `narration_prompt` in `<PlayerInput>` once | Sees resulting Event Narration text afterwards | Sees resulting Event Narration if enabled | Sees resulting Event Narration when cut | Evaluated in Rust (`game_rules.rs`). Fires at most 1 per Job. Non-repeat fired state persists on `SwipeState`. `known` |
| **Overworld `id`, `name`** | **Never** | **Never** | **Never** | **Never** | Parsed and stored in `maps`, never read by prompts or rules. `known` |
| **Region `id`, `name`** | **Never** | **Never** | **Never** | **Never** | Flattened by `MapDef::rooms()` (`map.rs`), no runtime behaviour. `known` |
| **Room `id`** | Never | `<available_rooms>` | Never | Never | Used by `SwipeState`, `Scenario.starting_room_id`, `Trigger.room_id`, movement. `known` |
| **Room `name`** | Layer 5 `<GameState>` | `<CurrentRoom>` & `<available_rooms>` | `<CurrentRoom>` | Never | Every call while active. Quantifier sees all Room names on every call. `known` |
| **Room `description`** | Layer 5 `<GameState>` (with `TemplateVars`) | `<CurrentRoom>` (raw, no `TemplateVars`) | `<CurrentRoom>` (raw, no `TemplateVars`) | Never | Every call while it is the active Room (`assembler.rs`, `room_context.rs`). `known` |
| **Room `navigation_description`** | **Never** | `<CurrentRoom><Navigation>` | `<CurrentRoom><Navigation>` | Never | Every Quantifier & Options call while active (`room_context.rs`), hidden from Narrator. `known` |
| **Room `exits`** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in `maps`, movement ignores exits completely. `known` |
| **Room `items`** | **Never** | **Never** | **Never** | **Never** | **Unused**: parsed and stored in `maps`, never read by prompts, rules, or UI. `known` |
| **Room `image_path`** | Never | Never | Never | Never | UI sidebar image while active (`view_query.rs`). `known` |

---

### 1. World definition (`world.json`)

Schema: `data/schemas/world.schema.json`. Models: `WorldManifest`, `WorldCard` (`src/domain/model/world.rs`). Seeding: `process_world_dir` (`src/bootstrap/load.rs`).

**Which model calls see it** (`known`):
- `name` and `description`: Seen **only by Narrator calls** (Narration, Event Narration, Impersonate, Draft) in Layer 3 (`<WorldLore>\nWorld: {name}\n\n{description}\n\n</WorldLore>`) inside the first `user` prompt part (`src/application/prompting/assembler.rs`: `render_world_info_layer`, `render_named_description_layer`). `description` runs `TemplateVars::render` (`{{user}}`, `{{persona_description}}`, `{{persona_personality}}`, `{{persona_background}}`, `{{narrative_perspective}}`, `{{narrative_tense}}`, `{{option_count}}`). Quantifier, Options, and Story memory writer never see `name` or `description`.
- `global_rules`: Seen **only by Narrator calls** (Narration, Event Narration, Impersonate, Draft) in Layer 0 (`system` part) inside `<global_rules>` as bullet lines (`- {rule}`), with `TemplateVars::render` applied (`PromptAssembler::renderer`, `sections.rs`: `build_system_prompt`, `prompt_preset.rs`: `render_field_parts`). Quantifier, Options, and Story memory writer never receive `global_rules` (`job.rs:955` passes `&[]`, and `QuantifierPromptBuilder`, `OptionsPromptBuilder`, and `StoryMemoryPrompt` have no `global_rules` input).
- `narrator_mode`, `narrative_perspective`, `narrative_tense`, `options_always_on`: Copied onto the Game's initial `GameSettings` at creation (`GameSettingsDefaults::of_world` in `src/domain/model/game.rs`). Thereafter, `narrative_perspective` and `narrative_tense` fill `{{narrative_perspective}}` and `{{narrative_tense}}` in Narrator and Options calls (`PromptAssembler::renderer`, `OptionsPromptBuilder::build`), **not** in Quantifier (where `TemplateVars::from_persona` defaults to `"third"` and `"past"`).
- `id`, `map_file`, `characters_dir`, `default_room_image`, `default_scenario_id`: Never enter any prompt (`load.rs`, `view_query.rs`, `opening.rs`).
- Markdown images (`![alt](url)`): Stripped from all prompt parts before every LLM call (`LlmCallRecorder::complete_judged` -> `sanitize_prompt` -> `without_images` in `src/application/prompting/sanitize.rs`), while `description` images still render in the dashboard story header (`view_query.rs:231`, `templates.rs:46`).

**When it enters a prompt** (`known`):
- `name`, `description`, and `global_rules` enter **every** Narrator, Event, Impersonate, and Draft prompt.

**How long it stays** (`known`):
- Never dropped or summarized by history cuts (`PromptAssembler::cut_of` treats Layer 0 and Layers 1–3 as fixed tokens outside history cutting).
- If `system` tokens (`role` + `instructions` + `global_rules`) plus `SAFETY_MARGIN_TOKENS` (256) and `MIN_INPUT_BUDGET_TOKENS` (512) exceed `max_context_tokens`, generation fails with `EngineError::ContextOverflow` (`token_budget.rs:69-74`).
- In the UI, `shown_world_description` appears above Message 0 only while Message 0 is inside `STORY_WINDOW_SIZE` (50 Messages) (`view_query.rs:25,229-232`).

**What it cannot do today** (`known`):
- `global_rules` cannot steer Quantifier, Options, or Story memory writer.
- Cannot conditionally include or exclude lore or rules (no lorebook or keyword gating). Every word of `description` and `global_rules` is paid on every Narrator call.
- Changing `world.json` on disk after initial database seeding does not update an already-seeded World in SQLite (`load.rs:108-111` skips seeding if `storage.get_world(&world_key)` already exists).
- Cannot enforce mechanical constraints in code. `global_rules` are plain prompt text.

---

### 2. Scenarios (`world.json` -> `scenarios[]`)

Schema: `data/schemas/world.schema.json`. Model: `StartingScenario` (`src/domain/model/scenario.rs`). Initialization: `opening_message` (`src/domain/model/utils/opening.rs`), `SwipeState::starting` (`src/domain/model/state/swipe_state.rs`).

**Which model calls see it** (`known`):
- `text`: Becomes a `Swipe` (`Maker::WorldOpening`) on Message 0 (the opening Narration Message). Seen by:
  - **Narrator, Event, Impersonate, and Draft**: Yes, on every call.
  - **Quantifier and Options**: Only while Message 0 is within the last `AGENT_HISTORY_WINDOW` (4) Messages (`job.rs:728,767`, `agent.rs:89`).
  - **Story memory writer**: Sees Message 0 once when Message 0 is in the first batch of Messages cut from history (`LeavingMessages::writer_calls` in `history_cut.rs:128`).
- `starting_room_id` and `characters`: Seen indirectly via Message 0's `SwipeState` (the starting Room appears in `<GameState>` and `<CurrentRoom>`, and starting Characters appear in `<CharactersPresent>` and `<PreviousCharactersPresent>`).
- `id`: Used only at Game creation to match `world.default_scenario_id` (`WorldCard::default_scenario_index`).
- `name` and `description`: **Never** seen by any model call and **never** shown in gameplay UI. Code search across `src/adapters/driving/http/` shows them only in the World editor's raw `scenarios_json` textarea (`worlds.rs`).

**When it enters a prompt** (`known`):
- `text` is rendered **once at Game creation** via `TemplateVars::new(persona_name).render(&scenario.text)` (`opening.rs:45`). `TemplateVars::new` sets ONLY `{{user}}`. Any `{{persona_description}}`, `{{persona_personality}}`, `{{persona_background}}`, `{{narrative_perspective}}`, `{{narrative_tense}}`, or `{{option_count}}` in `scenario.text` resolves to empty string or `"third"`, `"past"`, or `"3"`.
- Multiple Scenarios become multiple Swipes on Message 0, with `default_scenario_index` active (`opening.rs:27-37`). Before Message 1 exists, switching Message 0's active Swipe switches Scenario text and starting `SwipeState`. Once Message 1 exists, Message 0's Swipe is fixed (`GameWriter::switch_swipe` requires `last.last.id == message`).

**How long it stays** (`known`):
- **Opening `text` retention**:
  - While no Message has been dropped by `HistoryCut`, Message 0 sits in **Layer 4 (History)** as an `assistant` part, and `<StoryMemory>` is **omitted** (`MemorySpace::NoBlock`, `assembler.rs:271`).
  - Once history passes its space and cuts at least once, Message 0 leaves Layer 4. It moves **word for word** into **`<StoryMemory><Opening>...</Opening></StoryMemory>`** inside the first `user` prompt part (`story_memory.rs:48-73`).
  - `<Opening>` stays whole for the rest of the Game (unless the player edits Message 0 or retries it and picks another Swipe). Even if `<Opening>` alone exceeds `MemorySpace` (half the unreserved history space), `<Opening>` stays whole and `<MemoryEntries>` are dropped (`story_memory.rs:62-65`, `story_memory_tests.rs:36`).
- `starting_room_id` stays until the Quantifier moves the Persona or the player uses the Room picker (`job.rs:747`, `gate.rs:1001`).
- `characters` stays in `characters_present` until the Quantifier changes who is present. Each starting Character's `Encounter` begins with `times_met = 1` and `currently_meeting = true` (`swipe_state.rs:111-127`).

**What it cannot do today** (`known`):
- Cannot set `times_met` to `0` or `> 1`, cannot pre-mark any Trigger as fired, and cannot attach Scenario-specific Triggers.
- Cannot alter Character fields (`description`, `personality`, `scenario`, `relationships`), World `global_rules`, `GameSettings` (mode, perspective, tense), or `Author's Note`.
- Cannot switch Scenarios mid-Game (only Message 0's Swipe can switch before Message 1 exists).
- Unknown IDs in `characters` are silently ignored (`swipe_state.rs:112`). Missing `starting_room_id` is not checked at Game creation, and later fails `Job::room_check` with an invalid-room error (`job.rs:365-372`).

---

### 3. Character files (`data/characters/<dir>/*.json`)

Schema: `data/schemas/character.schema.json`. Models: `CharacterCard`, `CharacterSheet`, `Relationship` (`src/domain/model/character.rs`).

Every Character list in prompts (`<KnownCharacters>`, `<CharactersPresent>`, `<PreviousCharactersPresent>`, and `Cast`) is sorted by `CharacterCard::id` ascending (`CharacterCard::in_id_order` in `character.rs:75-81`).

**Which model calls see each field** (`known`):
- **Narrator & Event Narration** (`assembler.rs:470-535`, `sections.rs:110-169`):
  - `<KnownCharacters>` (always): every Character's `name` plus `summary` (if `Some` and non-empty), or else **the first 3 lines of `description`**. Template variables are rendered (`sections.rs:130`).
  - `<CharactersPresent>` (only while in `characters_present`): `name`, full `description`, full `personality`, `scenario` (only if non-empty, labelled `Scenario:`), and `Relationships:` (only for `relationships` whose `with` ID is also in `characters_present`). All text fields render `TemplateVars`.
- **Quantifier** (`quantifier/prompt.rs:37-44`, `room_context.rs:46-61`):
  - `<available_character_ids>` (every call): every Character's `id` and `name`.
  - `<PreviousCharactersPresent>` (only Characters present before the latest Message): `id`, `name`, and full `description` (with `TemplateVars::from_persona`, so perspective/tense are `"third"`/`"past"`). Does **not** see `summary`, `personality`, `scenario`, `relationships`, `example_dialogue`, or `inventory`.
- **Options** (`options/prompt.rs:56`, `room_context.rs:46-61`):
  - `<CharactersPresent>` (only Characters currently present): `id`, `name`, and full `description` (with `TemplateVars` including perspective, tense, and `option_count`). Does **not** see `KnownCharacters`, `summary`, `personality`, `scenario`, `relationships`, `example_dialogue`, or `inventory`.
- **Story memory writer** (`memory/prompt.rs:32-35`, `agent.rs:104-119`):
  - `The cast:` (when summarizing cut Messages): Persona name followed by every World Character's `name` in `id` order. Sees no other Character field.
- **Unused fields**:
  - `example_dialogue`: **Never enters any prompt or UI** (`character.rs:31`, parsed and stored in SQLite, unread anywhere in prompt builders).
  - `inventory`: **Never enters any prompt, game rule, or UI** (`character.rs:64`, parsed and stored in SQLite, unread).
  - `profile_image` / `headshot_image`: UI sidebar portraits only while present (`view_query.rs:144`, preferring `headshot_image`).

**When it enters a prompt** (`known`):
- `<KnownCharacters>` (`name` + `summary` or first 3 lines of `description`) and Quantifier's `<available_character_ids>` (`id` + `name`) enter **every** call of their respective roles.
- Full `description`, `personality`, card `scenario`, and `relationships` enter **only while the Character is in `characters_present`** (`SwipeState.scene.characters_present`).
- Each `Relationship` enters **only while both** the Character and the partner `rel.with` are in `characters_present` (`assembler.rs:490-495`, `sections.rs:145-149`).

**How long it stays** (`known`):
- `<KnownCharacters>` is never cut.
- `<CharactersPresent>` reflects `SwipeState` on the current active Swipe (`start` state for Narrator/Quantifier, `current` state for Options). It disappears immediately on any Swipe where the Character leaves the Room or scene.

**What it cannot do today** (`known`):
- `example_dialogue` and `inventory` do nothing in prompts or play.
- **In `relationships`, setting `dynamic` hides `static`**: `Relationship::display_text` (`character.rs:14-22`) returns `dynamic` alone whenever `dynamic` is non-empty, and returns `static_text` only when `dynamic` is empty. Nothing in the engine updates `dynamic` during play.
- Relationships targeting the Persona (such as `with: "user"` or a Persona key) are never rendered because `present_ids` only contains Character IDs in `characters_present` (`assembler.rs:490-495`).
- The card's `scenario` field is static per Character and cannot change per World Scenario.

---

### 4. Triggers (`CharacterCard.triggers[]`)

Schema: `data/schemas/character.schema.json`. Models: `Trigger`, `TriggerRequirement`, `TriggerNarration`, `Encounter`, `Encounters` (`src/domain/model/trigger.rs`), `EventRecord` (`src/domain/model/state/event_record.rs`). Evaluation: `game_rules::apply`, `evaluate_triggers` (`src/domain/model/utils/game_rules.rs`).

**Which model calls see it** (`known`):
- **Trigger evaluation is deterministic Rust code, not an LLM call** (`game_rules::evaluate_triggers`).
- When a Trigger fires, the Job immediately runs a second Narrator call (`Kind::Event`, `Role::Trigger`, Narration Connection, System preset) in whichever `NarratorMode` the Game uses (`job.rs:750-752`, `narrator.rs:324-347`).
- That Event Narration call sees `trigger.narration.narration_prompt` (rendered with `TemplateVars::new(persona_name)` — only `{{user}}` is substituted — and passed through `sanitize_for_prompt`) inside `<PlayerInput>` alongside the triggering Message's text (`narrator.rs:337-346`, `assembler.rs:593-595`).
- `trigger.narration.name` becomes `swipe.event_header` (shown in the story UI header) and is **not** sent to prompts.
- Quantifier, Options, and Story memory writer see only the **resulting Event Narration text** in story history (`order.is_analysed()` is `true` for `Kind::Event`), never `narration_prompt` or `requirement`.

**When it enters a prompt and firing mechanics** (`known`):
- Checked after `Narration`, `Impersonate`, and `UsedDraft` of a `Narration` or `ImpersonateInput` (`job.rs:340-348`, `generation.rs:73-75`). Never checked after `Event`, `Draft`, `UsedDraft` of an `EventNarration` (`game_rules.rs:80-84`), or `UsedDraft` of a `TypedInput` (`generation.rs:523-533`).
- Evaluation order in `game_rules::apply`:
  1. Movement resolves (`current_room_id` updates).
  2. `characters_present` updates from `QuantifierResult.present`.
  3. **Triggers are checked BEFORE `times_met` is incremented** for newly entered Characters (`game_rules.rs:41-42,80-88`). So a Character entering for the first time still has `times_met == 0` during Trigger evaluation. Characters present at Scenario start already have `times_met == 1` (`swipe_state.rs:118`).
  4. `evaluate_triggers` loops over **all World Characters in `id` order**, then each Character's `triggers` in file array order (`game_rules.rs:154-155`). It does **not** require the Trigger's Character to be in `characters_present`.
  5. A Trigger matches when all three hold: (a) `room_id` is `None` or equals `current_room_id`, (b) `encounters.check_condition` (`times_met` `Eq`, `Lt`, or `Gte` `threshold`) is true, and (c) `repeat == true` or `trigger_fired` does not contain `(character_id, trigger_idx)`.
  6. **At most one Trigger fires per generation**: the first match (`into_iter().next()`) wins (`game_rules.rs:95-97`).

**How long it stays** (`known`):
- `narration_prompt` is transient (sent in `<PlayerInput>` only for that single Event Narration call).
- The resulting Event Narration is a normal `Assistant` Message in story history (and later summarized by Story memory writer when cut).
- For `repeat: false`, `GenerationOrder::write` marks `(character_id, trigger_idx)` in `SwipeState.encounters.trigger_fired` (`generation.rs:116-121`), which clones forward onto all subsequent Swipes in that branch. Deleting or swiping back before the Event Narration reverts `trigger_fired` with that Swipe. Retrigger is also available on the triggering Swipe's `event_record` (`tail.rs:71-80`).

**What it cannot do today** (`known`):
- Conditions can test **only** `times_met` (`Eq`/`Lt`/`Gte` an integer `>= 0`) of the owning Character and an optional exact `room_id`. They cannot test keywords or text, inventory or items, relationships, elapsed Messages or Cycles, other Characters' presence, other Triggers, or which Scenario started the Game.
- Cannot chain-fire another Trigger from an Event Narration (`is_event` skips evaluation, `game_rules.rs:80`).
- Cannot inject silent facts into an ordinary Narration without generating an extra Event Narration Message.
- Does not check `characters_present`. A Trigger with `Eq 0` and `room_id: "x"` fires as soon as the Persona enters Room `"x"`, even if the Character is not present. A Trigger with `Eq 0` and `room_id: null` fires on the very first analysed Message anywhere.
- If `Guide` was active on the triggering Narration, `Generation::Event` has no `<Guide>` (`narrator.rs:313`).
- `trigger_fired` is keyed by array index (`trigger_idx: usize`), so reordering Triggers in an active Game's Character file shifts indices (`trigger.rs:43`).

---

### 5. Rooms, Regions, and Overworld/Map (`map.json`)

Schema: `data/schemas/map.schema.json`. Models: `MapDef`, `Overworld`, `Region`, `Room`, `Direction` (`src/domain/model/map.rs`). Movement & dynamic Rooms: `game_rules::attempt_movement` (`src/domain/model/utils/game_rules.rs`), `added_rooms.rs` (`src/domain/model/utils/added_rooms.rs`).

**Which model calls see each part** (`known`):
- **Overworld (`id`, `name`) and Regions (`id`, `name`)**: **Never** seen by any LLM call. `MapDef::rooms()` flattens all Regions into one Room iterator (`map.rs:20-25`).
- **Room `id`**: Seen by **Quantifier** (`<available_rooms><Room id="..." name="..."/></available_rooms>`, `quantifier/prompt.rs:48`). Not sent to Narrator, Options, or Story memory writer.
- **Room `name`**: Seen on every call (for the active Room) by **Narrator / Event / Impersonate / Draft** in Layer 5 (`<GameState>\nCurrent Room: {name}...`, `assembler.rs:444-457`), **Quantifier** in `<CurrentRoom><Name>` and `<available_rooms>`, and **Options** in `<CurrentRoom><Name>` (`room_context.rs:32`).
- **Room `description`**: Seen when non-empty (for the active Room) by **Narrator / Event / Impersonate / Draft** in `<GameState>` (**with `TemplateVars::render`**, `assembler.rs:466`), and by **Quantifier** and **Options** in `<CurrentRoom><Description>` (**without `TemplateVars::render`**, `room_context.rs:36`).
- **Room `navigation_description`**: Seen when `Some` (for the active Room) **only by Quantifier and Options** in `<CurrentRoom><Navigation>` (`room_context.rs:39-41`, raw without `TemplateVars`). **Narrator never sees `navigation_description`.**
- **Room `exits` and `items`**: **Never** seen by any LLM call, game rule, or UI view.
- **Room `image_path`**: UI visual sidebar only (`view_query.rs:101`).

**When it enters a prompt and how long it stays** (`known`):
- Only the **active Room** (`SwipeState.movement.current_room_id`) enters `<GameState>` / `<CurrentRoom>` on every call while the Persona is in that Room.
- Quantifier sees `<available_rooms>` (all `map.json` Rooms plus all `added_rooms` on the current `SwipeState`) on every Quantifier call (`orchestration.rs:38-46`).
- Story memory writer never receives Room data. It extracts a `place` string from story Messages.

**How Quantifier creates Rooms dynamically** (`known`):
- When Quantifier returns a non-empty `movement.destination` (and the call is not `Kind::Event`, which skips movement):
  1. `room_id_named` (`added_rooms.rs:35-52`) checks for an exact `id` match in `map.json` or `added_rooms`, then a normalized `name_key` match (lowercased, apostrophes/marks stripped, non-alphanumeric split, leading `"the"` dropped if >1 word), checking `map.json` Rooms before `added_rooms`.
  2. If no match exists, `add_room` (`added_rooms.rs:60-84`) creates a new `Room` in `SwipeState.movement.added_rooms` (stored JSON key `dynamic_rooms`):
     - `id`: `added_` + slug (`added_room` if empty, `_2`, `_3`, ... on collision).
     - `name`: `destination.trim()`.
     - `description`: `movement.new_room_description` (trimmed if non-empty), else `"A place you have never seen before."` (`game_rules.rs:21,118-122`).
     - `exits`: empty, `items`: empty, `image_path`: `None`, `navigation_description`: `None`.
  3. Added Rooms persist on that `SwipeState` and all later Swipes cloned from it. They appear in `<available_rooms>` and the UI Room picker (`view_query.rs:270`), and can be revisited by name or `id`.

**What it cannot do today** (`known`):
- `Region` and `Overworld` have zero runtime behaviour (no region-level lore, rules, containment, or travel time).
- `exits` are never checked or enforced. The Persona can move directly between any two Rooms (or to an invented place) in a single Message regardless of `exits`.
- `items` are never shown to the Narrator, Quantifier, Options, or player.
- Added Rooms created by Quantifier have no `navigation_description` and no `image_path` (they fall back to `default_room_image` in the UI).
- If Quantifier fails or returns `Low` character confidence (failed JSON parse and no Character ID found in text), `read_room_report` rejects the response and keeps the previous Room (`quantifier/utils/parser.rs:95-105`, `orchestration.rs:105-110`).

---

### Doc-vs-code and schema-vs-code mismatches

Every place where `docs/diataxis/reference/narrative/prompt_system.md` or `data/schemas/*.json` disagrees with the Rust code at `7b24ee88` (`known`):

1. **`world.schema.json` line 22 (`global_rules`)** (`known`):
   - *Schema says*: `"Global prompt rules applied to all LLM requests"`.
   - *Code does*: `global_rules` is sent **only to Narrator calls** (Narration, Event Narration, Impersonate, Draft) via Layer 0 (`assembler.rs:116`, `sections.rs:44-61`). Quantifier, Options, and Story memory writer **never** receive `global_rules` (`job.rs:955`, `quantifier/prompt.rs`, `options/prompt.rs`, `memory/prompt.rs`).
2. **`prompt_system.md` line 92 (`Context Templates`)** (`known`):
   - *Doc says*: `"The template engine substitutes template variables into author-controlled text at render time: the player persona's fields, the Game's Perspective and Tense, and the option count. In the Narrator call, the text is the preset fields, the Author's Note and the World, Room, Persona, Character and rule text. In the Quantifier call, it is the preset text and the card descriptions, and the Perspective and Tense are always third person and past tense. In the Options call, it is the preset text, the card descriptions and the Author's Note."`
   - *Code does*:
     - **Room descriptions in Quantifier and Options**: `AgentRoomContext::render_current_room` (`room_context.rs:29-44`) does **not** run `TemplateVars::render` on `room.description` or `room.navigation_description` (only Narrator's `render_game_state_layer` does).
     - **Scenario `text`, World `description` in UI, and Trigger `narration_prompt`**: use `TemplateVars::new(persona_name)` (`opening.rs:45,53`, `game_rules.rs:106`). Only `{{user}}` is replaced. `{{persona_description}}`, `{{persona_personality}}`, `{{persona_background}}`, `{{narrative_perspective}}`, `{{narrative_tense}}`, and `{{option_count}}` resolve to empty or `"third"`/`"past"`/`"3"`. `scenario.text` is rendered once at Game creation, not at prompt render time.
     - **Option count in Narrator calls**: `PromptAssembler::renderer` does not call `.with_option_count(...)`, so `{{option_count}}` stays `"3"` in Narrator prompts (`template.rs:28`, `assembler.rs:111-114`).
3. **`prompt_system.md` line 37 (`Characters Present`)** (`known`):
   - *Doc says*: `"<CharactersPresent> full cards for the Characters in the current room"`.
   - *Code does*: Renders only `name`, `description`, `personality`, `scenario`, and `relationships` (only when partner is also present, and `dynamic` hides `static` when non-empty). `example_dialogue`, `inventory`, `summary`, and `triggers` are omitted (`assembler.rs:488-535`, `character.rs:15-21`).
4. **`prompt_system.md` line 68 (`Story memory`)** (`known`):
   - *Doc says*: `"<Opening> holds the first Message of the story, and <MemoryEntries> holds the memory entries of the Messages that left the history. Once the history passes its space, a share of the history space holds the block."`
   - *Code details*: While no Message has been cut (`unreserved.cut.blocks().is_empty()`), `<StoryMemory>` is **omitted completely** (`MemorySpace::NoBlock`, `assembler.rs:271`). Once a cut occurs, `<Opening>` always stays whole even if it exceeds the allocated `MemorySpace` (`story_memory.rs:62-65`). Message 0 is **both** kept word-for-word in `<Opening>` **and** included in the first cut batch sent to `StoryMemoryWriter` (`history_cut.rs:128`).
5. **`world.schema.json` lines 17 & 46 (Markdown image stripping)** (`known`):
   - *Schema says*: `"A line that holds only ![alt](<path or https address>) shows that image to the player and never reaches a prompt."`
   - *Code does*: `without_images` (`sanitize.rs:25-30`) strips any `![alt](url)` match (with no spaces or parentheses in `url`) from every prompt part — even inline within a line, not only standalone lines.
6. **Fields required or documented in schemas that never enter prompts or game rules** (`known`):
   - `world.schema.json`: `scenarios[].name`, `scenarios[].description` (never in prompts or gameplay UI).
   - `character.schema.json`: `example_dialogue`, `inventory` (never in prompts, rules, or UI), and `relationships[].static` (hidden whenever `dynamic` is non-empty, `character.rs:15`).
   - `map.schema.json`: `overworld.{id,name}`, `regions[].{id,name}`, `rooms[].exits`, `rooms[].items` (never in prompts, rules, or UI), and `rooms[].navigation_description` (seen by Quantifier and Options, never by Narrator).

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
  - Check `Scenario.characters` and how many Characters the Quantifier keeps in `characters_present` (all present cards are joined into Layer 6 `<CharactersPresent>`).
  - Check whether a Character's voice relied on `example_dialogue` — **Chronicler never sends `example_dialogue` to any prompt**, so voice cues must live in `description`, `personality`, card `scenario`, or the opening Narration.
  - Check `summary` (or the first 3 lines of `description` when `summary` is empty), because `<KnownCharacters>` always shows those lines even when a Character is absent.

### Symptom 2: Nothing happens unless the player pushes

- **Possible causes (`untested in Chronicler`)**:
  - Opening text describes background history rather than a live situation with an immediate direction, tension, or task (`research-what-makes-a-world-work.md` §1 Direction and the opening — *pixiguide*, *NG_Context2RAGs*, *Sukino-Guides*).
  - Characters only serve or agree with the Persona instead of having agendas or boundaries of their own (`research-what-makes-a-world-work.md` §1 Pressure, conflict and secrets — *lunarFrogs*, *LLMAdventurersGuide*).
  - No pacing mechanism (clock, goal, or staged escalation) moves the situation forward (`research-what-makes-a-world-work.md` §1 Pressure, conflict and secrets — *AdvancedCardWritingTricks*, `research-scenarios-and-objectives-in-the-family.md` §Objectives).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check the Scenario's `text` and `global_rules`. Chronicler has no built-in objective tracker or clock today, so pacing must come from the Scenario or Character text or from `Trigger` events.
  - Check Character `triggers`. Triggers only fire on `times_met` (`Eq`, `Lt`, `Gte`) and optional `room_id`, and **never** fire on an Event Narration itself. Verify `times_met` math: Characters in `Scenario.characters` start at `times_met = 1`, while unvisited Characters start at `0` and `times_met` is checked **before** entering increments it.

### Symptom 3: A secret comes out too early or is missed

- **Possible causes (`untested in Chronicler`)**:
  - Putting secret facts directly in permanent fields tells the model about them on every reply, and models tend to use every detail in context (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*, §1 Pressure, conflict and secrets — *pixiguide*).
  - Negative instructions like "Do not reveal X" still put the concept and keywords in context (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*, *LLMAdventurersGuide*, *NG_CharCard*).
  - Waiting on a keyword or conditional entry that cannot trigger mid-generation (`research-what-makes-a-world-work.md` §4 Places — *AdvancedCardWritingTricks*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `world.json` `description`, `global_rules`, Scenario `text`, and Character `description`, `personality`, and `scenario`. Chronicler has **no lorebook** yet, so anything in `world.description`, `global_rules`, or `<KnownCharacters>` (`summary` or first 3 lines of `description`) is present on **every** Narrator call.
  - Check `Character.triggers`. If a secret was placed in `trigger.narration.narration_prompt`, verify its `requirement` and `room_id` (a Trigger with `Eq 0` and `room_id: null` fires on the first analysed Message anywhere, and a Trigger tied to a Room fires even if the owning Character was not in `characters_present`).

### Symptom 4: Story drifts back to a source book's canon (or flanderizes Characters)

- **Possible causes (`untested in Chronicler`)**:
  - Naming a famous source or Character imports the model's pretraining and fanon expectations, so without explicit local overrides the model reverts to canon (`research-what-makes-a-world-work.md` §3 Adapting existing fiction — *pixiguide*, *NG_CharCard*).
  - Pasting long wiki dumps dilutes key differences and leaves the model flattening or contradicting details (`research-what-makes-a-world-work.md` §3, §5 — *NG_CharCard*, *Sukino-Guides*).
  - Naming an obscure source the model does not actually know leaves thin Character cards under-specified (`research-what-makes-a-world-work.md` §3 — *NG_CharCard* on *The Craft*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `world.description`, `global_rules`, and each Character's `summary`, `description`, and `scenario` to see whether departures from canon are stated clearly where the Narrator always sees them (`<WorldLore>`, `<global_rules>`, `<KnownCharacters>`).
  - Remember `Scenario.name` and `Scenario.description` are **never** sent to any prompt, so canon overrides written there do nothing.

### Symptom 5: Characters act out of character or ignore relationships/standing

- **Possible causes (`untested in Chronicler`)**:
  - Overdefining or listing contradictory traits makes the model ignore rules or produce inconsistencies (`research-what-makes-a-world-work.md` §5 Misconceptions — *NG_CharCard* KISS section, *LLMAdventurersGuide*).
  - Shared Scenario or Character definitions do not match a specific starting Scenario's standing (`research-scenarios-and-objectives-in-the-family.md` §Several starting scenarios — *AdvancedCardWritingTricks*, Chub multi-greeting cards).
  - Missing concrete speech and manner cues (`research-what-makes-a-world-work.md` §3 — *Trappu Ali:Chat*, *Sukino-Guides*).
- **Where to look in Chronicler (Part 1 facts)**:
  - **Check `relationships` (`dynamic` vs `static`)**: if `dynamic` is non-empty, Chronicler sends **only `dynamic`** and completely hides `static` (`character.rs:15-21`).
  - **Check who is present**: Chronicler only renders a Relationship when **both** Characters are in `characters_present`, and never renders relationships targeting the Persona.
  - Check `example_dialogue`: it is **never sent** to the model.
  - Check `Scenario.text`: a Scenario cannot override Character cards or `relationships`, so standing specific to one Scenario only reaches the Narrator through Message 0's text (and later `<StoryMemory><Opening>`).

### Symptom 6: Repetitive prose, echoing the opening, or speaking for the Persona

- **Possible causes (`untested in Chronicler`)**:
  - Putting temporary scene state in permanent Character or Scenario fields makes the model snap back to the opening situation (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*).
  - Including Persona dialogue or actions in the opening or greeting teaches the model to write for the Persona (`research-what-makes-a-world-work.md` §2 What breaks — *NG_CharCard*, *pixiguide*).
  - System wording like "narrate the story" increases the chance of the model speaking for the Persona (`research-what-makes-a-world-work.md` §2 What changes — *AdvancedCardWritingTricks*).
  - Leaving a flawed early message in history causes later replies to imitate it (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Guides*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check Character `scenario` (rendered inside `<CharactersPresent>` on every Narrator call while that Character is present) for one-time opening events that belong in `Scenario.text` instead.
  - Message 0 (`Scenario.text`) stays in **`<StoryMemory><Opening>` word for word for the entire Game**. Any phrasing, Persona action, or style quirk in Message 0 remains in every Narrator prompt forever.

### Symptom 7: Crowded scenes or Room and movement confusion

- **Possible causes (`untested in Chronicler`)**:
  - Generic rooms with no distinguishing facts add noise and give the model little reason to move or treat places differently (`research-what-makes-a-world-work.md` §4 Places — *NG lorebook guide*).
  - Missing current-Room tracking keeps scenes stuck in one place instead of producing place changes (`research-what-makes-a-world-work.md` §4 Places — *AdvancedCardWritingTricks*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `map.json` `exits` and `regions`: **Chronicler ignores `exits` and `regions` completely**. The Quantifier can move the Persona from any Room to any other Room in `<available_rooms>` or invent an added Room.
  - Check `room.navigation_description`: **Narrator never sees `navigation_description`**, only Quantifier and Options do. If the Narrator needs to know what connects where, it must be in `room.description` (or `world.description` / `global_rules`).
  - Check Quantifier inputs: Quantifier sees `<CurrentRoom>` (`name`, `description`, `navigation_description`), `<available_rooms>` (`id`, `name`), `<available_character_ids>`, and the last 4 Messages before the latest Message (`AGENT_HISTORY_WINDOW`). Quantifier does **not** see `global_rules`, `world.description`, or `Character.personality`.

### Symptom 8: Context crowding or early facts dropping out

- **Possible causes (`untested in Chronicler`)**:
  - Long static lore, wiki dumps, or verbose descriptions waste attention and degrade model focus even before hard context limits (`research-what-makes-a-world-work.md` §5 Misconceptions — *Sukino-Findings*, *NG_CharCard*).
  - In chat engines without opening pinning, facts placed only in the opening fade out once that opening leaves the context window (`research-scenarios-and-objectives-in-the-family.md` §Author practice — *AdvancedCardWritingTricks*).
- **Where to look in Chronicler (Part 1 facts)**:
  - Check `world.description`, `global_rules`, `KnownCharacters` (`summary` or first 3 lines of `description`), and `Scenario.text` (`known`). All four stay in every Narrator call permanently. Unlike chat engines where greetings drop out, Chronicler keeps `Scenario.text` (Message 0) word for word inside `<StoryMemory><Opening>` forever, even if `<Opening>` alone exceeds `MemorySpace` and crowds out `<MemoryEntries>`.
  - Check `TokenBudget` (`src/application/prompting/token_budget.rs`, `known`): once history exceeds `history_space`, Story memory writer summarizes dropped Messages (after Message 0's pinned `<Opening>`) into `<MemoryEntries>`. When `<StoryMemory>` exceeds `MemorySpace`, the **oldest `<MemoryEntries>` drop out first** (`story_memory.rs:46-65`).

---

### Observed in Chronicler play

_(Placeholder for causes discovered in future Chronicler playtests. None recorded yet.)_
