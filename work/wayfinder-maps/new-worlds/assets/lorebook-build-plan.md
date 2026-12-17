# Build Plan: Lorebook, Keyed Entries, Regions, and Trigger Loads

- **Ticket:** `work/wayfinder-maps/new-worlds/issues/10-build-the-lorebook.md`
- **Design spec:** `work/wayfinder-maps/new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md` (`## Answer`)
- **First consumer:** `work/wayfinder-maps/new-worlds/issues/11-build-write-the-pk-girl-world.md` (and `07-grilling-the-shape-of-the-pk-girl-world.md`)
- **Baseline commit:** `be1cb8b4` on `main` (verified)

## 1. Survey of the code at `be1cb8b4`

### World, Character, Trigger, Scenario, Map, and Schemas

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| World schema & model | `WorldCard` and `WorldManifest` hold `key`, `name`, `description`, `global_rules`, `world_info`, `starting_scenarios`, `map`, `triggers`. `world.schema.json` sets `additionalProperties: false`. | `data/schemas/world.schema.json:39-55, 86`; `src/domain/model/world.rs:11-61, 76-92` |
| World schema stale doc | `global_rules` schema description still claims rules apply to all LLM requests, though selective filtering already exists in code. | `data/schemas/world.schema.json:22` |
| Character schema & model | `CharacterSheet` holds `id`, `name`, `description`, `personality`, `scenario`, `example_dialogue`, `secrets`, images, `inventory`, `relationships[{with, static}]`. `character.schema.json` has `additionalProperties: false`. No `mode` or `keys` field exists. | `data/schemas/character.schema.json:6-36`; `src/domain/model/character.rs:6-26, 67-85` |
| Trigger schema & model | `triggers.json` is an array of `Trigger`. Every field except `room_id` is required: `key`, `character_id`, `requirement{operator, threshold}`, `narration{name, narration_prompt}`, `repeat`, `room_id`. No `region_id`, no `loads`, and no load-only Trigger without `narration` or `character_id`. | `data/schemas/triggers.schema.json:5-39`; `src/domain/model/trigger.rs:28-36, 77-84` |
| Scenario schema & model | `StartingScenario` has `id`, `name`, `description`, `starting_room_id`, `text`, `characters_present` (`characters` in JSON). No `fired_triggers` field exists. | `data/schemas/world.schema.json:39-55`; `src/domain/model/scenario.rs:8-18` |
| Map schema & model | `MapDef` holds `overworld.regions[]` (`id`, `name`, `rooms`). `MapDef::rooms` flattens Regions and drops Region identity. `Room` has no `region_id` field, and `map.schema.json` forbids extra Room fields. | `data/schemas/map.schema.json:12-50`; `src/domain/model/map.rs:20-64` |
| Seed loading | `process_world_dir` reads `world.json`, `triggers.json`, and `map_file`, then skips Worlds already in SQLite. Seeds Characters and Personas after World insert. | `src/bootstrap/load.rs:93-179`; `src/bootstrap/load_tests.rs:618-630` |
| Data validation | `validate_data.py` fails on duplicate Trigger keys and missing `Scenario.characters`; warns on missing Trigger `character_id` or `room_id`. | `scripts/validate_data.py:51-85, 150-292`; `scripts/tests/test_validate_data.py:156-220` |
| World storage & HTTP form | `worlds` table has 12 columns including `triggers TEXT NOT NULL DEFAULT '[]'`. `WorldBundle::view` reads live Characters and skips missing ones with a warning. `WorldForm` preserves `triggers` on edit and exposes no lore/Trigger fields. | `src/adapters/driven/storage/utils/schema.sql:59-75`; `src/adapters/driven/storage/models/world.rs:6-72`; `src/adapters/driven/storage/worlds.rs:27-74, 384-397`; `src/adapters/driving/http/worlds/handlers/worlds.rs:28-205` |

### Swipe state and Migrations

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| `SwipeState` fields | Holds `movement` (`current_room_id`, `added_rooms`, `player_chosen_room`), `scene` (`characters_present`), `encounters`, `fired_triggers`, `event_record`. No loaded-entry state exists. | `src/domain/model/state/swipe_state.rs:18-26`; `src/domain/model/state/movement.rs:11-21`; `src/domain/model/state/scene_state.rs:6-9`; `src/domain/model/state/event_record.rs:6-12` |
| Starting state | `SwipeState::starting` sets `starting_room_id`, copies `Scenario.characters_present`, calls `init_scenario_characters` (`times_met = 1, currently_meeting = true`), and sets `fired_triggers` empty. | `src/domain/model/state/swipe_state.rs:29-45, 103-127`; `src/domain/model/utils/opening.rs:17-53` |
| Reading state from storage | `stories::tail` loads only the last 2 Messages with their `SwipeState`. `stories::entries` loads all story Messages without `SwipeState`. `stories::swipe_state` reads one Message's active `SwipeState`. `insert_message` assigns SQLite `AUTOINCREMENT` ids. | `src/adapters/driven/storage/stories.rs:28-51, 75-117, 177-187, 298-322, 456-472`; `src/adapters/driven/storage/transaction.rs:158-236` |
| Migration baseline | `BASE_VERSION = 38`, `LATEST_VERSION = 51`. Recent steps: `47` `persona.world_id`, `48` `deleted_seeds`, `49` `migrate_swipe_shape_and_triggers` (dropped Games/Messages; moved `characters.triggers` to `worlds.triggers`), `50` `migrate_minimal_card_fields` (dropped `summary`, added `secrets`), `51` `refresh_system_default_perspective`. | `src/adapters/driven/storage/utils/plumbing.rs:24, 33-99`; `src/adapters/driven/storage/utils/swipe_shape_and_triggers_migration.rs:20-183`; `src/adapters/driven/storage/utils/plumbing_tests.rs:554-700` |

### Prompt assembly and Seam cases

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| Prompt structure | `before_layers` merges `System`, `GlobalRules`, `CharacterCards`, `Persona`, `WorldInfo`, and `StoryMemory` into one `PromptPart::user`, extends with `wrap_history(kept)`, and appends `after_layers` (merged onto the last part if `User`). | `src/application/prompting/assembler.rs:36-52, 76-97, 338-429, 470-499` |
| Character card rendering | `render_character_cards_block` emits `"No Characters in this World."` when empty. `render_character_card` prints all `relationships` unconditionally and appends `DRAMATIC_IRONY_CLOSING_LINE`. | `src/application/prompting/builders/sections.rs:108-172` |
| Narration & synthetic id | `Job::narrate` assigns synthetic `load.tail.last.id + 1` to `pending_row` before `JobWriter::save_text` inserts rows into SQLite (`AUTOINCREMENT` id can exceed `tail.last.id + 1` after a Message delete). | `src/application/narration/narrator.rs:35-63, 229-347`; `src/application/pipeline/job.rs:370-410`; `src/application/generation/gate.rs:1330-1399, 1516-1550` |
| Existing seam tests | Unit seam suites verify layer order, role merge, character cards, story memory reserve, and narrator context. | `src/application/prompting/assembler_tests.rs:177-300, 631-675, 900-1426`; `src/application/prompting/builders/sections_tests.rs:28-220`; `src/application/narration/narrator_tests.rs:144-381` |

### History cut and Story memory

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| Cut algorithm | `HistoryCut::of` keeps 75% of budget after cut via `drop_until_fits` (assumes monotonic `fits`). `cut_with_reserve` guards `<Opening>` (`MemorySpace::Block(1)`), calls `drop_until_fits`, then measures `room_tokens` (`MemorySpace::NoBlock`). | `src/domain/model/history_cut.rs:9, 25-75`; `src/application/prompting/assembler.rs:274-315` |
| Story memory rendering | `render_story_memory_layer` places `<Opening>` and fits `MemoryEntries::shown_before` (`entry.from < first_kept`) inside `room_tokens`. | `src/domain/model/memory_entry.rs:55-66`; `src/application/prompting/builders/story_memory.rs:48-91` |
| Story memory writer | `LeavingMessages::writer_calls` batches leaving Messages up to `leaving.newest()`. `memory/prompt.rs` receives all World Character names (`Cast`) and all `<CharacterCards>`. | `src/domain/model/history_cut.rs:116-143`; `src/application/pipeline/job.rs:573-608, 626-683`; `src/application/agents/memory/agent.rs:34-61`; `src/application/agents/memory/prompt.rs:19-77` |

### Quantifier room adds and Game rules

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| Quantifier & Room adds | `RoomContext` and Quantifier prompt list all World Characters and `map.rooms().chain(added_rooms)` ids/names without Regions. `add_room` calls `Room::added` with no Region. | `src/application/agents/room_context.rs:9-81`; `src/application/agents/quantifier/prompt.rs:11-75`; `src/application/agents/quantifier/utils/orchestration.rs:22-63`; `src/domain/model/utils/added_rooms.rs:60-84`; `src/domain/model/map.rs:54-64` |
| `GameRules::apply` | Runs movement -> `characters_present` -> `evaluate_triggers` (only 1st match via `.into_iter().next()`) -> `apply_character_transitions`. Marks `fired_triggers` later in `GenerationOrder::write` on `Generation::Event`. | `src/domain/model/utils/game_rules.rs:39-199`; `src/domain/model/generation.rs:114-118`; `src/application/generation/gate.rs:999-1035` |

### View of each call

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| Call recording & table | `LlmCallRecorder::complete_judged` saves `LlmMessage` to `llm_messages`. Table has no column for unprompted entries. | `src/application/llm_recorder.rs:101-152`; `src/adapters/driven/storage/utils/schema.sql:24-36`; `src/domain/model/llm_message.rs:103-139`; `src/adapters/driven/storage/llm_messages.rs:1-162` |
| Call UI & Debug view | `LlmMessagesTemplate` and `LlmMessageRecordTemplate` show calls, Roles, and errors. `get_debug_state` (`DebugStateView`) and `get_character_headshots` use `WorldBundle::view` (`characters_present`). | `src/adapters/driving/http/view_models.rs:262-344`; `src/adapters/driving/http/templates.rs:135-243`; `src/application/games/view_query.rs:86-194`; `src/application/debug/dto.rs:12-27` |

### Impersonate and Options prompts

| Area | Current state (`be1cb8b4`) | Citations |
| :--- | :--- | :--- |
| Impersonate (`DraftOf::Input`) | Uses `PromptAssembler` with `impersonate = true`: skips `<CharacterCards>`, keeps `Persona`, `WorldInfo`, `StoryMemory`, and `kept` history. | `src/application/prompting/assembler.rs:470-499`; `src/application/narration/narrator.rs:285-347` |
| Options | Reads `Persona`, `WorldLore` (`world_info`), `CurrentRoom`, names-only `CharactersPresent`, `RecentHistory`, `AuthorsNote`, `Direction`, `<global_rules>`. Reads no Character cards. | `src/application/agents/options/prompt.rs:26-101`; `src/application/agents/options/utils/orchestration.rs:17-62` |

### Callers to update

| Struct / Type changed | Callers at `be1cb8b4` |
| :--- | :--- |
| `WorldCard` | Production: `src/domain/model/world.rs:78`, `src/adapters/driven/storage/models/world.rs:46`, `src/adapters/driving/http/worlds/handlers/worlds.rs:83`. Tests/support: `src/test_support/fixtures.rs:43,52,345,409`, `src/test_support/test_data_builder.rs:22`, `src/bootstrap/{load_tests.rs:589,run_tests.rs:16,76,504,510}`, `src/domain/model/{world_tests.rs:128,utils/opening_tests.rs:8}`, `src/adapters/driven/storage/{characters_tests.rs:103,utils/plumbing_tests.rs:381}`, `tests/test_utils/{stub_server.rs:384,390,2032,stub_server/game_views.rs:61,71,78}`, `tests/storage/world_storage.rs:27,53`, `tests/http/{actions.rs:999,answer_words.rs:403,802,autoplay/run.rs:345,changes.rs:75,268,games_create.rs:129,280,285,games_fragment.rs:262,407,700,710,844,932,options.rs:37,races.rs:685,713,reset.rs:130,201,story_memory/mod.rs:1064,story_text.rs:31,support/http_fixtures.rs:157,172,360,worlds.rs:18,58,78,110,147,204,235,471,661}`. |
| `Trigger` | Production: `src/domain/model/utils/game_rules.rs`, `src/adapters/driven/storage/utils/swipe_shape_and_triggers_migration.rs:112`. Tests/support: `src/test_support/fixtures.rs:168`, `src/domain/model/utils/game_rules_tests.rs:146,166,210`, `tests/storage/world_storage.rs:84`, `tests/http/{actions.rs:119,420,options.rs:774,races.rs:1035}`. |
| `StartingScenario` | `src/domain/model/{world_tests.rs:71,132,scenario_tests.rs:43,state/swipe_state_tests.rs:8}`, `src/test_support/{test_data_builder.rs:26,fixtures.rs:413}`, `tests/storage/world_storage.rs:58`, `tests/http/{games_create.rs:30,races.rs:718,support/http_fixtures.rs:362,370,worlds.rs:196}`. |
| `SwipeState` | Production: `src/domain/model/state/swipe_state.rs:34`, `src/domain/model/generation.rs:140`. Tests: `src/application/pipeline/job_tests.rs:40`, `src/domain/model/{tail_tests.rs:8,generation_tests.rs:19,utils/game_rules_tests.rs:70}`, `tests/storage/{story_storage.rs:23,world_storage.rs:584}`. |
| `Room` | Production: `src/domain/model/map.rs:55` (`Room::added`). Tests/support: `src/test_support/{fixtures.rs:189,363,373,383,test_data_builder.rs:38,quantifier.rs:9}`, `src/adapters/driven/storage/characters_tests.rs:117`, `tests/http/actions.rs:1005`. |
| Prompt & Agent contexts | `PromptContext` (`assembler.rs:36,144`, `narrator.rs:290`, `src/test_support/prompt_scene.rs:107`, `assembler_tests.rs:1341`); `NarrationLoad` & `NarrationValues` (`narrator.rs:35,51,73`, `job.rs:389,499,531,649`, `narrator_tests.rs:59`); `CharacterContext` (`prompting/types.rs:7`, `narrator.rs:78`, `prompt_scene.rs:112`, `narrator_tests.rs:64`); `WorldView` (`domain/model/agent.rs:91`, `storage/worlds.rs:65`); `StoryMemoryHookInput` (`domain/model/agent.rs:130`, `job.rs:585`, `agents/memory/{agent.rs,prompt.rs,parser.rs,agent_tests.rs:131,162,315,352,510,592}`); `OptionsPromptContext` (`options/types.rs:8`, `options/utils/orchestration.rs:27`, `options/prompt_tests.rs:20,89`); `NarratedText` (`gate.rs`, `job.rs:405`); `LlmMessage` (`domain/model/llm_message.rs:103-139`, `storage/models/llm_message.rs:3-33`, `storage/mappers/llm_message.rs:10-53`). |

---

## 2. Design mapped onto modules

### Module placement and Refactors needed first

1. **New domain module `src/domain/model/lorebook.rs` (add before touching `assembler.rs`)**:
   - Types: `EntryMode` (`AlwaysOn`, `Keyed`), `LoreEntry` (`key`, `name`, `text`, `mode`, `keys`), `CharacterMode` (`character_id`, `mode`, `keys`), `Lorebook` (`character_modes`, `entries`), `LoadedEntryKey` (`Character(String)` / `Lore(String)`), `LoadedEntries` (ordered map from `LoadedEntryKey` to `at_message: i64`).
   - Helper methods on `Lorebook`: resolve Character mode (`always_on` default with `[first_name, full_name]` when omitted from `character_modes`), partition `always_on` vs `keyed` entries, and whole-word matching.
   - **Word-boundary matching fix:** Do not use naive `\b...\b`. It fails on keys ending in punctuation like `"R.O.S.A."` when followed by a space (`"R.O.S.A. complex"` has two `\W` characters at the seam). Scan Unicode scalar boundaries directly: `!prev.is_alphanumeric()` before the start, `!next.is_alphanumeric()` after the end, case-insensitive, and collapse whitespace runs inside multi-word keys.

2. **Refactor `MapDef` and `Room` for Regions (`src/domain/model/map.rs`, `src/domain/model/utils/added_rooms.rs`)**:
   - Add `MapDef::region_of_room(&self, room_id: &str) -> Option<&Region>` and `MapDef::region_by_id(&self, region_id: &str) -> Option<&Region>`.
   - Add `#[serde(default, skip_serializing_if = "Option::is_none")] pub region_id: Option<String>` on `Room`. Keep `region_id` out of `map.schema.json` `rooms[]` so authored Rooms inherit their Region only from `overworld.regions[]`.
   - Pass the starting Room's Region id into `Room::added` and `added_rooms::add_room` from `game_rules::attempt_movement` (Slice 1) and from `GameWriter::set_room` / `SwipeState::apply_room_choice` (`gate.rs:999-1035`, Slice 2 if `apply_room_choice` can add a Room). Note: `Quantifier` does **not** select a Region; it still proposes only room moves or new Room names/descriptions, and the engine inherits `region_id` deterministically. `MapDef::region_of_room` falls back to `added_rooms.get(room_id).and_then(|r| r.region_id.as_deref())`.

3. **Refactor `Trigger`, `StartingScenario`, and `game_rules` (`trigger.rs`, `scenario.rs`, `swipe_state.rs`, `game_rules.rs`, `generation.rs`)**:
   - `Trigger`: make `character_id: Option<String>` and `requirement: Option<TriggerRequirement>` optional (must both be `Some` or both be `None`), make `narration: Option<TriggerNarration>` optional, add `region_id: Option<String>` (mutually exclusive with `room_id`), and add `#[serde(default)] pub loads: TriggerLoads` (`characters: Vec<String>`, `lore: Vec<String>`).
   - `StartingScenario`: add `#[serde(default)] pub fired_triggers: Vec<String>`. `SwipeState::starting` seeds `fired_triggers` from the Scenario and records any Scenario-loaded entries (see Conflict #2 below).
   - Refactor `game_rules::evaluate_triggers` instead of slicing onto `.into_iter().next()`:
     - Evaluate all Triggers against `(room_after, region_after, encounters_after, fired_triggers)`. Skip missing Character encounter check only when `character_id` is `None`.
     - **Loads:** Every matching Trigger adds its `loads` into `loaded_entries`. If already present AND either `at_message` is still active or repeating Trigger still held on prior state, keep `at_message` unchanged so repeating Triggers do not move anchors and bust the prefix cache. When a repeating Trigger transitions from *not holding* to *holding*, re-anchor at the current message if the entry had fallen behind a prior load.
     - **Fired marks and Event:** Non-repeating load-only Triggers (`narration.is_none()`) add their `key` to `fired_triggers` immediately in `game_rules::apply`. Only the **first** matching Trigger with `narration.is_some()` emits `EventRecord`; `GenerationOrder::write` marks that Trigger fired only when `Generation::Event` commits (preserving `Retrigger` recovery). Other matching Triggers with `narration.is_some()` still load their `loads` on this Turn, without writing a second Event Narration or marking their own Event Trigger fired yet.

4. **Refactor `SwipeState` anchor lifecycle (`job.rs`, `gate.rs`)**:
   - `SwipeState` adds `#[serde(default)] pub loaded_entries: LoadedEntries` plus `#[serde(default)] pub held_by_repeating_triggers: BTreeSet<LoadedEntryKey>` (or derives repeating-trigger transition from prior `SwipeState` in `game_rules::apply`).
   - **Never persist `tail.last.id + 1`:** `Job::narrate` (`job.rs:387`) still uses synthetic `tail.last.id + 1` on `pending_row` so `PromptAssembler` places `PendingInput` key-word matches cleanly. Inside `JobWriter::save_text` (`gate.rs`), resolve pre-narration Trigger and `PendingInput` load anchors to the real SQLite `input_msg_id` (`insert_message`), or `order.start.message` when there is no `PendingInput` (`Continue`), then scan the newly saved `Narration` text and anchor new matches at `narration_msg_id`.
   - Keep `Job` fields compliant with guardrail `JOB_RECORD_TYPES` (`tests/infrastructure/guardrails/walker_rows.rs:101-109`): pass loaded entries via `PromptContext` / `NarrationValues` inside the `narrate` step rather than storing `WorldBundle` or `SwipeState` on `Job`.

5. **Refactor `PromptAssembler`, `sections.rs`, and `story_memory.rs`**:
   - **Layer 1 (always-on):** `render_character_cards_block` renders `always_on` Characters with `relationships` filtered to `always_on` partner ids. `WorldInfo` renders `world_info` plus `always_on` lore entries.
   - **Post-cut block (right after `<StoryMemory>`):** Renders loaded keyed entries that apply before `first_kept`: (a) keyed entries matched in `<Opening>`, (b) keyed entries matched in visible `<MemoryEntries>` (`from < first_kept`), and (c) entries whose `at_message < first_kept` that are currently held by a matching repeating Trigger on `SwipeState`.
   - **In-history anchors (inside `kept`):** Entries with `at_message >= first_kept` render right after `at_message` (ordered deterministically: Characters by id, then lore by key). If an entry has `at_message < first_kept` and is *not* in the post-cut block, `PromptAssembler` scans `kept` Messages for a key-word match; if found at kept message `m_k`, it anchors the entry after `m_k` rather than moving it before `first_kept` (preserves prefix cache `[System, AlwaysOn, StoryMemory, first_kept..m_k]`).
   - **`HistoryCut` & `MemorySpace` budget:** During `cut_with_reserve`, `guard_memory_space` (`MemorySpace::Block(1)`) already includes `<Opening>` + `<Opening>`-unlocked post-cut entries + repeating-Trigger post-cut entries. Next, `render_story_memory_layer` budgets `<MemoryEntries>` **plus** any extra post-cut entries newly unlocked by those `<MemoryEntries>` inside `room_tokens`, keeping `prompt_tokens <= input_limit`.

### Conflicts and subtle interactions found against Ticket 08's `## Answer`

1. **Relationship lines on `always_on` Character cards vs prompt caching (design conflict):**
   - Ticket 08 says both: (a) omit a relationship line to a keyed Character until that Character loads, and (b) keep the prompt prefix before a mid-story load bit-for-bit identical for caching. Adding `- Katryn: ...` into Layer 1 (`<CharacterCards>`) when Katryn loads at Message 12 would mutate Layer 1 and invalidate the entire cache.
   - **Proposed resolution (`known` tradeoff):** Layer 1 `always_on` cards render relationships only to other `always_on` Characters. When a keyed Character (`Katryn`) loads mid-story, her card renders her relationships to `always_on` + earlier/simultaneously loaded Characters. Flagged for awareness — no alternative avoids breaking prefix caching.
2. **Keyed Characters in `Scenario.characters` at Message 0 (gap in Ticket 08 + Ticket 11):**
   - Ticket 07 Scenario 3 (`Laurie gone with Ethan hurt`) places `Ethan` (a `keyed` Character) in `Scenario.characters`. Ticket 08's load-source table lists `always_on`, `Input / last 2 Messages`, `fired Trigger`, and `kept story / Story memory / Opening`, omitting `Scenario.characters`. Without pre-loading `Scenario.characters`, Turn 1 would display `<CharactersPresent>Ethan</CharactersPresent>` without Ethan's card unless `Scenario.text` names him.
   - **Proposed resolution:** `SwipeState::starting` pre-loads any `keyed` Character listed in `Scenario.characters` (anchored at `Opening` / Message 0) so `Characters present` at start always has its card.
   - *Note on Ticket 11 (`11-build-write-the-pk-girl-world.md` line 18):* Ticket 11 notes Scenarios cannot mark Characters already met. At `be1cb8b4`, `init_scenario_characters` already sets `times_met = 1, currently_meeting = true` for `Scenario.characters` (`swipe_state.rs:103-127`), whereas no field sets `times_met >= 1` for off-screen Characters not present in the Room. Confirm if `Scenario.fired_triggers` covers PK Girl's case or if `Scenario` needs an `already_met` list (not requested in Ticket 08 or 10).
3. **Always-on plot outline vs `Impersonate` & `Options`:**
   - Ticket 07 puts the 7-chapter plot outline in `always_on` lore entries. Giving `Impersonate` or `Options` `always_on` lore exposes author spoilers to the `Persona` (see Owner Choice #3).
4. **Superseded 2026-12-05 check:**
   - `work/_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md` proposed warning when `always_on` text names a keyed entry. Ticket 08 removed `always_on` auto-loading, and PK Girl's always-on plot outline names keyed cast intentionally. Do **not** implement that warning.

---

## 3. Open choices left to the build

| # | Choice | Options | Recommendation & Reasons | Owner? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **File layout of lore entries & Character modes** | **A.** `data/worlds/<key>/lorebook.json` (`lorebook.schema.json`) + `worlds.lorebook` JSON column (Migration 52); missing `character_modes` defaults a Character to `always_on` with `[first_name, full_name]`; `lorebook.json` optional for existing simple Worlds.<br>**B.** Embed entries in `world.json` and mode/keys in each `<char>.json`. | **Option A.** Keeps `character.schema.json` card-only so dashboard editing stays clean (`character-and-persona-editor/map.md:78`), mirrors `triggers.json`, preserves `lorebook` in `WorldForm` updates, and needs zero boilerplate for existing Worlds. | No |
| 2 | **Text & Role marking a loaded entry in the story** | **A.** `<LoadedLore>` block with 1-line factual framing (`Added to the story here:` in-history; `Still active from earlier in the story:` post-cut), Character cards via `render_character_card` (filtered relationships), lore entries via `--- <Name> ---\n<text>`, rendered as `PromptRole::User` merged into the adjacent `User` turn (or standalone `PromptPart::user` right after an `Assistant` Message).<br>**B.** Mid-chat `PromptRole::System` message, or raw unframed text. | **Option A.** Avoids mid-chat `System` messages and consecutive `User` messages rejected or mishandled by providers (`prompt_merge.rs`), stays short, and avoids repeating `DRAMATIC_IRONY_CLOSING_LINE` mid-history. | **OWNER** (changes Narrator prompt text and Roles) |
| 3 | **Whether Story memory writer, `Impersonate`, and `Options` read loaded entries** | **A.** **Story memory writer** reads `always_on` + loaded entries active up to `leaving.newest()` (loaded keyed Characters enter `Cast` / `<CharacterCards>`; unloaded Characters stay out). **`Impersonate` (`DraftOf::Input`) and `Options`** receive **no** Character cards and **no** `lorebook` entries (they keep existing `WorldCard.world_info` premise text only).<br>**B.** Expose non-secret `lorebook` entries to `Impersonate`/`Options`, or give Story memory writer all World Characters. | **Option A.** Preserves `character-and-persona-editor/10`'s spoiler/secret firewall around the `Persona` (`DraftOf::Input` and `Options` cannot leak PK Girl's always-on plot outline or lore secrets while keeping existing `world_info` tests intact), and keeps Story memory `took_part` grounded in who actually appeared up to `leaving.newest()`. | **OWNER** (changes Memory entries, `Impersonate` drafts, and `Options`) |
| 4 | **Data checks (`validate_data.py`, schemas, runtime)** | **A.** JSON schemas reject unknown fields, unpaired `Trigger` `character_id`/`requirement`, and `Trigger` setting both `room_id` and `region_id`. `validate_data.py` **FAILs** on invalid `character_modes`, `Scenario.fired_triggers`, or `Trigger.loads` references; **WARN**s on missing `Trigger.region_id` (matching `room_id`), unreachable `keyed` entries (empty `keys` and no loading `Trigger`), `repeat: true` in `Scenario.fired_triggers`, and `always_on` in `Trigger.loads`. Runtime warns and skips missing references. No `always_on`-mention warning.<br>**B.** Warn-only in `validate_data.py`. | **Option A.** Catches World-authoring typos in PK Girl before runtime while matching existing `validate_data.py` conventions (`FAIL` on broken Scenario/lorebook keys, `WARN` on missing map/character refs like `check_world_triggers`). | No |
| 5 | **Log form for ticket 09 (Narration naming unloaded entries)** | **A.** Scan `Kind::Narration` and `Kind::Event` outputs against unloaded `keyed` entries after completion; emit structured `tracing` event AND save `unprompted_entries` JSON column on `llm_messages` (`LlmMessage`), displayed as a non-error badge (`UNPROMPTED: N`) + entry list in `LlmMessagesTemplate` / `LlmMessageRecordTemplate`.<br>**B.** `tracing` log only, or write into `llm_messages.error_message`. | **Option A.** Gives Ticket 09 durable, countable data per PK Girl run on the dashboard without distorting Role error health (`error_message` stays clean). | No |

*(Owner review needed before Slice 2: confirm Choice #2 and Choice #3 above, and confirm the Conflict #2 proposal to pre-load `Scenario.characters` keyed Characters at Turn 0.)*

---

## 4. Proposed slices, order, file overlap, and checks

No paid LLM calls are needed in any slice.

### Slice 1 — Domain model, schemas, Migration 52, seed loader, and callers
- **Files:** `src/domain/model/{lorebook.rs, world.rs, map.rs, trigger.rs, scenario.rs}`, `src/domain/model/state/swipe_state.rs`, `src/domain/model/utils/{added_rooms.rs, game_rules.rs, opening.rs}`, `src/adapters/driven/storage/{utils/schema.sql, utils/plumbing.rs, utils/plumbing_tests.rs, models/world.rs, worlds.rs}`, `src/adapters/driving/http/worlds/handlers/worlds.rs`, `src/bootstrap/load.rs`, `data/schemas/{lorebook,world,triggers}.schema.json`, `scripts/{validate_data.py, tests/test_validate_data.py}`, plus all existing struct-literal callers in `src/test_support/`, `src/**/tests`, and `tests/`. (Migration 52 adds both `worlds.lorebook` and `llm_messages.unprompted_entries` so Slice 3 needs no extra migration.)
- **File overlap:** Does not touch `prompting/`, `job.rs`, `gate.rs`, or `llm_recorder.rs`. (`SwipeState::apply_room_choice` keeps its Slice 1 signature if player room picks cannot add Rooms, or inherits `region_id` via `GameWriter::set_room` in Slice 2 so `gate.rs` stays untouched in Slice 1.)
- **Checks:**
  - Unit tests: boundary scan (`"R.O.S.A. complex"`, `"Laurie's"`, multi-word spaces, substring negatives); Region lookup & added-Room Region inheritance; load-only, Region, and multi-Trigger `game_rules::apply`; `Scenario.fired_triggers` and keyed `Scenario.characters` start state; repeating-Trigger re-anchoring; Migration 52 upgrade test.
  - Data tests: `python scripts/validate_data.py` and `python -m unittest discover scripts/tests`.
  - Gate: `python build.py clippy` and `python build.py integration`.

### Slice 2 — Prompt assembly, `Narrator`, `Job`/`Gate`, Story memory writer, `Options`, and Debug view
- **Files:** `src/application/prompting/{types.rs, assembler.rs, builders/sections.rs, builders/story_memory.rs}`, `src/application/narration/narrator.rs`, `src/application/pipeline/job.rs`, `src/application/generation/gate.rs`, `src/application/agents/memory/{agent.rs, prompt.rs}`, `src/application/agents/options/{prompt.rs, utils/orchestration.rs}`, `src/application/games/view_query.rs`, `src/application/debug/dto.rs`.
- **File overlap with Slice 1:** Reads Slice 1's `Lorebook`, `LoadedEntries`, and `MapDef` methods; edits `job.rs` and `gate.rs` exclusively in this slice.
- **Checks:**
  - Seam unit tests (`python build.py test-pattern <pat> --test-target lib`): always-on vs keyed placement after `at_message`; prefix-cache byte identity across consecutive turns; `AUTOINCREMENT` gap (`input_id > tail.last.id + 1`) resolved in `save_text`; `Continue` (`order.start.message`) vs `Action` anchors; filtered `relationships` (Layer 1 stability); `HistoryCut` post-cut block (`<Opening>`, `<MemoryEntries>`, repeating Trigger); re-load after cut anchored at new kept message; `prompt_tokens <= input_limit` with `<MemoryEntries>` + unlocked post-cut entries; Story memory writer / `Impersonate` / `Options` visibility per Owner Choice #3; `Retrigger` / `Swipe` rollback.
  - HTTP integration tests: `tests/http/{actions, options, races, rewrite/writing, story_memory/mod}.rs`.
  - **`/verify-gate`:** Required here because `src/application/pipeline/job.rs` and `src/application/generation/gate.rs` are modified (`VerifyGate.tla` / `coverage.toml` functions and `JOB_RECORD_TYPES` guardrail).
  - Gate: `python build.py clippy` and `python build.py --no-browser`.

### Slice 3 — Ticket 09 logging, `LlmMessage` inspection UI, and documentation
- **Files:** `src/application/llm_recorder.rs`, `src/application/narration/narrator.rs`, `src/domain/model/llm_message.rs`, `src/adapters/driven/storage/{llm_messages.rs, models/llm_message.rs, mappers/llm_message.rs}`, `src/adapters/driving/http/{view_models.rs, templates.rs}`, plus docs in Section 5.
- **File overlap with Slice 1/2:** Uses the `llm_messages.unprompted_entries` column created in Slice 1's Migration 52; attaches passive metadata alongside `LlmCallRecorder::complete_judged` without altering `PromptAssembler` or `job.rs`/`gate.rs`.
- **Checks:**
  - Unit & HTTP tests: `llm_recorder` + `narrator_tests` verifying `unprompted_entries` capture on `Kind::Narration` and `Kind::Event` (ignored on non-narration kinds); `tests/http/llm_messages.rs` checking non-error badge + entry list rendering.
  - Final full gate: `python build.py` (browser tests included; zero paid LLM calls).

---

## 5. Docs to update

- `CONTEXT.md` — add `Lorebook` / `Lore entry` and `Region` under "Shown in the product" (`CONTEXT.md:251-258`); align `Trigger` and `Scenario` entries.
- `work/wayfinder-maps/new-worlds/assets/notes-for-writing-a-world.md` — update Part 1 verified engine behavior (`lorebook.json`, `Region`, optional Trigger fields and `loads`, `Scenario.fired_triggers`, keyed entry loading).
- `docs/diataxis/reference/narrative/prompt_system.md` and `docs/diataxis/explanation/prompt_system_design.md` — layer layout, `<LoadedLore>`, relationship filtering, post-cut block, `MemorySpace` token budgeting, and `Impersonate`.
- `docs/diataxis/reference/narrative/agent_system.md` and `docs/diataxis/explanation/agent_system_design.md` — Story memory writer loaded-entry visibility, `Options` visibility, and Quantifier Region handling.
- `docs/diataxis/reference/narrative/narration_system.md` and `docs/diataxis/reference/narrative/game_flow.md` — SQLite anchor resolution, load-only and multi-match Triggers, `Scenario.fired_triggers`, and unprompted-entry recording.
- `docs/diataxis/reference/narrative/storage.md` — Migration 52 (`worlds.lorebook`, `llm_messages.unprompted_entries`) and `SwipeState.loaded_entries`.
- `docs/specs/worlds.md`, `docs/specs/llm_messages.md`, `docs/specs/story_memory.md`, `docs/specs/retrigger.md`, `docs/specs/rewrite.md` — spec alignment for schemas, call log UI, memory visibility, and `Retrigger`/`Rewrite` state handling.

---

## 6. Owner decisions (2026-12-17, plan review)

These override Sections 2 to 4 where they differ.

1. **File layout:** a separate optional `data/worlds/<key>/lorebook.json` (`lorebook.schema.json`), stored in a `worlds.lorebook` column. A Character missing from the lorebook is always on. A keyed Character with no key words gets her name as key word. The World form keeps the lorebook on save; no lore editor in this build. (Owner first asked for a block in `world.json`, then chose the separate file.)
2. **Marker of a loaded entry:** Section 3 choice 2, option A — a `<LoadedLore>` block with a one-line header (`Added to the story here:`, or `Still active from earlier in the story:` after a history cut), merged into the adjacent `User` turn.
3. **Story memory writer:** keeps reading every Character card in the World, as today (no filtering by loaded entries).
4. **Impersonate and Options:** read every loaded Character card and every loaded lore entry (always-on and keyed), the same as the Narrator, with the existing `Secrets (dramatic irony):` header and the existing closing line. No new prompt wording. This replaces the own-card view of the card-structure build (character-and-persona-editor ticket 10) for these two calls.
5. **Relationship lines:** an always-on card lists relationships only to other always-on Characters; a keyed card, when loaded, lists them to always-on and earlier-loaded Characters.
6. **Scenario starting Characters:** a keyed Character listed in `Scenario.characters` loads at the Opening.
7. **Data checks:** Section 3 choice 4, option A.
8. **Log for ticket 09:** Section 3 choice 5, option A (`llm_messages.unprompted_entries` plus a badge that is not an error, and a `tracing` event).
9. **Slices:** the three slices of Section 4, in order, on `new-worlds/integration`, with no paid LLM calls.
