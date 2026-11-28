# Uncomplect audit: storage

## Verdict

The storage area is moderately braided. The write mechanism itself is clean: one `Tx` per Game, one guard per write, and one capability (`TxToken`) to open a transaction. The braid that matters most is the change counters. Storage keeps eight kinds of number, two exhaustive maps and a per-Game lifecycle, but the only product reader (the dashboard) reads one number, the `revision`. The policy in those maps has already drifted from the screen that it claims to describe.

## Findings

### F1. The per-kind change counters are a read model with no product reader, and their policy has drifted

**Braid.** Notification policy ("which part of the screen goes stale after which write") is woven into the storage write path. Every new `StorageCall` and every new `TxWrite` must name its screen kinds. But the screen loads on any move of the `revision`, so it never reads the kinds.

**Evidence.**
- `assets/dashboard-screen.js` (the `/changes` poll, ~line 333) reads only two fields: `if (answer.server + ":" + answer.revision === screenRoot.dataset.revision) { ... return; } await loadScreen();`. A grep of `assets/` and `scripts/` finds no other reader of `GET /changes`.
- `src/adapters/driving/http/utils/request_layers.rs:27` and `screen/handlers/screen.rs:72` call `change_versions(None).stamp()`. That is the revision only, with no Game.
- A grep for `.number(`, `engine_number` and `per_game` outside `change.rs` and `changes.rs` finds them only in `tests/storage/changes.rs`. So the per-kind numbers exist for the spec `docs/specs/changes.md` and its test, and for nothing else.
- `docs/diataxis/explanation/dashboard_design.md`, "One revision, one screen load": "The page needs no table from a kind of data to the parts that show it."
- The written reason for the kinds is in `storage_design.md`: "Two exhaustive maps name the kinds of each call and each write. So a new save path that forgets its kinds fails the build. It does not leave a part of the screen stale." The fact that defeats it: a part goes stale only when a write raises nothing. Any raise moves the revision and reloads the whole visible tab. So the build needs only one fact per write ("does it write?"), not a list of kinds.
- The policy has drifted. `changes.rs` `ChangeCounters::kinds_of_write` (line 184) says: "A new or a removed Message also raises the Games list, which orders the Games by their newest Message", with `TxWrite::InsertMessage | TxWrite::DeleteMessage => &[ChangeKind::STORY, ChangeKind::GAMES]`. But `games.rs` `Storage::list_saved_games_page` orders by `ORDER BY updated_at DESC, id DESC`. `docs/specs/games.md` says: "lists 50 Games for each page, newest `updated_at` first". No Message write touches `games.updated_at`. `GameRowView` (games templates) shows no data that comes from a Message. So the reason in `kinds_of_write` and in `changes.md` ("A new or a removed Message raises `games` because the Games list is ordered by the newest Message") is false today. No fence caught this, because nothing reads the kinds.
- The per-Game lifecycle has a hidden order rule across two modules. `gate.rs` `GameWriter::delete` / `replace` call `.inspect(|()| self.storage.changes().forget_game(game))` after `hold` returns. `hold` raises `GameKind::BusyState` for the removed holder at its end (`raise_busy_changes`, gate.rs:209). So the forget must run after the busy raise, or the raise makes the entry again. `changes.rs` `forget_game` documents another hidden invariant: "The Game's own deletion ends its holder, so no later raise names it."

**Behaviour to keep.** The `server` id is new for each process. The `revision` rises after a commit, while the backend lock is still held. A read, a failed call and a rolled-back transaction do not move it. A busy change moves it. `X-Revision` and the screen stamp stay `<server>:<revision>`. The lower bound of the screen load stays: the load reads the revision before it renders.

**Separation move.** Make storage count one thing: "a write committed". Replace `kinds_of_call` with an exhaustive `StorageCall::writes(self) -> bool`. Replace `WriteGuard.changed: Vec<ChangeKind>` with `wrote: bool`. `ChangeCounter` has two methods, `bump()` and `current() -> Revision`. `GameWriter::raise_busy_changes` calls `bump()` when `before != after`. `GET /changes` answers `server`, `game` and `revision`. This changes a written spec (`changes.md`), so it is a product decision for the lead.

**Deletes.** `GameKind`, `EngineKind` and `ChangeKind`, with their `ALL` arrays, `token` functions and `Display`. `GameVersions`, `ActiveGameVersions`, the eight number fields of `ChangeVersions` and its hand-written `Serialize`. The `per_game` map and `Numbers`. `raise_game`, `raise_engine`, `raise_unit` and `forget_game`, with its two `.inspect` calls in `gate.rs` and the order rule they hide. `kinds_of_write`, and the 43-arm body of `kinds_of_call`. The Autoplay run-set comparison in `raise_busy_changes`, because a run-set change is also a busy change. The drifted GAMES-on-Message rule. Most of the per-kind tables in `changes.md` (Scenarios 43.4–43.8, 43.11–43.15) and in `tests/storage/changes.rs`.

**Fence.** Today: `#[deny(clippy::wildcard_enum_match_arm)]` on both maps, and the spec tests. Proposed: the type is the fence. `ChangeCounter` has no kind and no per-Game entry, so no code can raise a wrong kind or forget a Game too early. Keep the exhaustive `StorageCall::writes` match, so a new call must still state whether it writes. The written rule in `dashboard_design.md` already exists.

**Severity.** High. Change amplification: every new save path touches the enum, a kinds map and a spec table. Cognitive load: eight kinds, a per-Game map, two raise paths and an order rule across `gate.rs` and `changes.rs`. Risk of a wrong state is low, because the revision still moves.

**Status.** Known: the two readers, the drift and the order rule. Inferred: no client outside this repository reads the per-kind fields.

### F2. The rules of a Message are left to the callers of `Tx`, and the reads repair or refuse the states that the writes allow

**Braid.** A Message and its Swipes form one record in the domain. The rule "every Message has at least one Swipe, and its active index names one of them" is in no storage write. Callers keep it by convention, and three read paths deal with a broken row in three different ways.

**Evidence.**
- `transaction.rs` `Tx::insert_message(&Message)` (line 141) writes only the `messages` row. It stores `message.active_swipe_index`, set by the caller, and ignores `message.swipes`. Every caller then writes Swipe 0 by hand: `gate.rs:604` (`create_in_tx`: `tx.insert_message(opening)?; tx.insert_swipe(SwipeAt { message: message_id, swipe: 0 }, &opening.swipes[0])?`), `gate.rs:783` (`save_input`), `gate.rs:874` (`write_new_message`), and `test_support/test_app_builder.rs:134`. In `save_input` the same Swipe goes in twice: `Message::new(..., swipe.clone())` and then `tx.insert_swipe(at, &swipe)`.
- `gate.rs` `write_new_swipe` works out the new index itself: `swipe: tail.last.swipes.len()`, from a `Tail` read before the transaction.
- `Tx::set_active_swipe` checks that the Message belongs to the Game (`require_message_of_game`). It does not check that the Swipe exists. `Tx::set_swipe_text` and `Tx::set_swipe_state` (lines 246, 258) run an `UPDATE ... WHERE message_id = ?2 AND swipe_index = ?3` with no affected-row check. A wrong index writes nothing, returns `Ok`, and the guard still counts the write. `set_game_config` has the check (`if affected == 0`), so the write API is not consistent.
- Reads of the same broken state disagree. `mappers/message.rs` `TryFrom<(&DbMessage, &[DbSwipe])> for Message` repairs it without a word: `message.ensure_valid_swipe_index();`, which sets the index to 0 (`message.rs:148`). `stories.rs` `window_entries_of` refuses it: `"message {} has no swipe"`. `stories.rs` `entries_of` hides it: `LEFT JOIN ... COALESCE(s.text, '')` gives an empty text.
- The `messages` row stores the kind of a Message twice. `insert_message` writes `message_type` and `kind` as two JSON columns. `generation.rs` `GenerationOrder::write` always pairs them the same way (`Narration`/`Narration`, `Input`/`ImpersonateInput`, `Input`/`TypedInput`, `Narration`/`EventNarration`). No production code makes `MessageType::System` (grep: it appears only in `match` arms). Storage accepts a row where the two columns disagree.
- The written decision is in `storage_design.md`: "`GameWriter` decides what a transaction holds, because it knows the request and checks the job id in the same hold." That reason holds for the records that change together for one request (dock, failure line, memory entries). It does not hold for the Message and its first Swipe. All four callers write that pair in the same way, whatever the request.

**Behaviour to keep.** Each save is one transaction. `GameWriter` still decides which records change together, and keeps the last-Message-only rule and the job-id check. A Message with no Swipe row is still a load error (`storage.md`, Errors).

**Separation move.** Give `Tx` writes that keep the rule of the record:
- `Tx::append_message(&NewMessage) -> SwipeAt` writes the row and its first Swipe.
- `Tx::add_swipe(message, &Swipe) -> SwipeAt` takes the next index in SQL and makes it active.
- `set_active_swipe`, `set_swipe_text` and `set_swipe_state` refuse a Swipe that does not exist.
- `insert_swipe` becomes private.
- The `message_type` column becomes derived from `kind` (`MessageKind::message_type()`).

**Deletes.** Four hand-written insert-message-then-Swipe-0 pairs. The index arithmetic in `write_new_swipe`. `Message::ensure_valid_swipe_index` and its silent repair. The ignored `swipes` argument of `insert_message`. The stored `message_type` column and the contradictory rows it allows. The three different read behaviours become one defect error.

**Fence.** Today: `UNIQUE(message_id, swipe_index)`, the FK cascades, and guardrail Rule 3 (`walker_rows.rs`: only `gate.rs` and test support call `TxToken::new`). Proposed: the type. With `insert_swipe` private, a Message without a Swipe cannot be written. Add a `walker_rows.rs` row: the text `INSERT INTO messages` and `INSERT INTO message_swipes` appears only in `transaction.rs`.

**Severity.** Medium. Today every writer sits in one file (`gate.rs`), so the risk is latent. The cost is cognitive load (the caller must know the pairing and the index rule) and a read model that guesses.

**Status.** Known: the write API, the four pairs and the three read behaviours. Inferred: no production path writes a broken row today.

### F3. The Swipe state is stored as the serde shape of domain types, including full Character cards, so one domain change can break every saved Game

**Braid.** The persisted format of `message_swipes.state` is the serde derive of `SwipeState` and of the types inside it. The domain vocabulary, the seed-file format of a Character and the stored story are one shape. They cannot change independently. Persisted state is not normalised into a storage-owned form before it is trusted.

**Evidence.**
- `transaction.rs` `Tx::insert_swipe` and `set_swipe_state`: `serde_json::to_string(&swipe.state)?`. `stories.rs` `load_swipe_state` and `window_entries_of`, and `mappers/message.rs`: `serde_json::from_str(&state_json)?`. No version tag and no storage-owned type sits between them.
- The domain types carry the old stored names: `swipe_state.rs` `#[serde(rename = "npc_encounter_log")] pub encounters` and `#[serde(rename = "trigger_context")] pub event_record`; `scene_state.rs` `/// The stored key is npcs_in_area.` `#[serde(rename = "npcs_in_area")]`; `event_record.rs` `#[serde(rename = "npc_id")]` and `#[serde(rename = "name")]`.
- `scene_state.rs`: `pub characters_present: Vec<CharacterCard>`. Every Swipe row stores full copies of World data: description, personality, triggers, relationships and inventory. `game_rules.rs` `apply` copies them from the World (`world.characters.get(id).cloned()`). `assembler.rs` `render_characters_present_layer` renders the stored copy, not the World row. So the World is the identity of a Character, and the Swipe state holds a second copy of its value.
- `CharacterCard` is also the seed-file type: `load.rs` `read_json_file::<CharacterCard>(&path)`. A change to the author file format is therefore a change to the stored format of every Swipe.
- The upgrade route so far has been to delete every Game. `plumbing.rs` v30: "The event record of a Swipe state changed from a Trigger reference to the whole event record, so the Games the older code saved cannot be read." followed by `DELETE FROM games`. v28 did the same.
- The v35 comment admits the cost of copying: "A list that grows cannot live in the Swipe state, which every Swipe copies."

**Behaviour to keep.** A database of today reads back unchanged. Each Swipe keeps the state of its own generation (no ghost state). The prompt shows full cards for the Characters present.

**Separation move.** First, add a storage-owned stored shape, `models/swipe_state.rs::StoredSwipeState`, with an explicit version and today's keys. Convert it to and from the domain `SwipeState` only in `Tx` and the story reads. Second, store the ids of the Characters present, not the cards. The full card comes from `WorldBundle` at use, where `WorldBundle::view` already joins state and World. The second step reaches into `domain/model/state` and the game rules, so it crosses into another area.

**Deletes.** Five serde renames and their "the stored key is" notes in `domain/model/state`. "Delete every Game" as the upgrade route for a Swipe state change: a versioned decode can upgrade the old shape. The copies of every present Character card in every Swipe row. The coupling between the Character seed-file format and the stored story.

**Fence.** Today: one restoration test pins today's JSON (`tests/storage/story_storage.rs`, ~line 969, with `"npcs_in_area"`, `"npc_encounter_log"` and `"trigger_context"`). Proposed: `Tx` takes `&SwipeState` and converts inside, so no caller can store a domain shape. Add a guardrail row: `serde_json::to_string` in `storage/` serialises only `models::` types. Keep and extend the restoration test, one fixture per stored version.

**Severity.** Medium. The risk is the loss of every saved Game on a domain refactor (it has happened twice), and change amplification across seed files, domain and storage.

**Status.** Known: the shape coupling, the copies and the wipes. Inferred: whether a given future change to `CharacterCard` breaks old rows depends on serde defaults that I did not check field by field.

### F4. The seed flow braids file reading, the skip policy and the database writes, and decides idempotence twice

**Braid.** `process_world_dir` and `seed_personas` read a file, decide whether a bad file is skipped or fatal, and write rows, all in one loop body. The skip policy is decided again at each call site, and it is inconsistent. Storage and bootstrap both decide what "already seeded" means.

**Evidence.**
- `load.rs` `process_world_dir`: a bad `world.json` is skipped (`Err(e) => { tracing::warn!(...); return Ok(()); }`). A bad map file aborts: `let map: MapDef = read_json_file(&map_path)?;` (line 122). `seed_worlds` propagates it with `?`, so every later World in the `read_dir` order and every Persona is not seeded. `run.rs` only logs it: `if let Err(e) = seed_game_data(...) { tracing::warn!(...) }`.
- `load.rs` `seed_personas`: a bad file for a new key aborts the loop too (`let persona: PersonaCard = read_json_file(&path)?;`, line 178).
- `startup.md` states the contract: "A malformed world, persona, or preset file is skipped without halting bootstrap." `storage_design.md`: "A typo in one Character's file stops only that Character." This holds for Characters (warn and continue, line 155), not for maps or Personas.
- Idempotence is decided twice. `load.rs` checks `existing_chars` (line 136) and `storage.get_persona(&key)?.is_none()` (line 177). Storage also writes `INSERT OR IGNORE` (`characters.rs:63`, `personas.rs:62`).
- For Worlds the two layers disagree. `worlds.rs` `seed_world` is an upsert: "Upsert a world by key... where replacing an existing world's data is intended". Its only caller, `load.rs:123`, calls it only when `storage.get_world(&world_key)?` is `None`. So the `WorldWriteMode::Upsert` branch never runs.

**Behaviour to keep.** Worlds and maps go before Characters. Seeding is idempotent. A bad file is skipped with a warning. A malformed `settings.json` stops the boot. The runtime World card carries no file pointer.

**Separation move.** Split the flow into two parts. First, a read function `read_seed(data_dir) -> SeedSet { worlds: Vec<(WorldCard, MapDef, Vec<CharacterCard>)>, personas: Vec<(String, PersonaCard)>, skipped: Vec<SeedProblem> }`: it reads every file and applies one skip policy. Second, `apply_seed(&Storage, &SeedSet)`: it writes in order with insert-if-absent, and storage alone owns idempotence.

**Deletes.** Four separate skip-or-abort decisions. The `existing_chars` set and the `get_persona` check, which `INSERT OR IGNORE` already covers. `WorldWriteMode::Upsert` and its SQL builder branch (or the absence check, if a re-seed should replace). The abort that silently drops later Worlds and Personas.

**Fence.** Today: none for the skip policy (`load_tests.rs` tests a bad `world.json`, not a bad map or Persona). Proposed: `read_seed` returns problems as values, so the write step has no file error to propagate. Add a unit test that gives one bad map and one bad Persona and checks that the other Worlds and Personas are still seeded.

**Severity.** Medium. The risk is a wrong state: one typo in one map can leave the boot with no World ("No worlds available in database") or with a missing Persona. Which data is lost depends on the `read_dir` order.

**Status.** Known: the control flow and the dead upsert. Inferred: the order of `read_dir` decides which Worlds are lost.

### F5. Test failure injection is modelled as a variant of the backend, around a one-variant backend enum

**Braid.** "Which database" and "which failures a test planted" are one enum (`BackendKind::Direct | Test { base, .. }`). The test layer must rebuild the backend to add a failure, and its rules leak into production signatures and into the production `StorageCall` enum.

**Evidence.**
- `core.rs` `pub enum Backend { Sqlite { pool: DbPool } }` has one variant. 42 production sites (outside `test_support`) match `Backend::Sqlite { pool } =>`. The written reason is in `architecture.md`: "The `Backend` enum and the `Test` failure layer substitute for a port trait at lower cost." `storage_design.md` defeats the first half: "Every test that uses `Storage` runs on SQLite... a fake would only mimic them." No second backend exists or is planned.
- `core.rs` `Storage::add_failure` turns a `Direct` into a `Test` by cloning the backend: `*backend = BackendKind::Test { base: Box::new(direct), ... }`. `with_overrides` guards a misuse with `debug_assert!(false, "...existing overrides silently dropped")`. `storage.md` must state a "Decorator invariant" ("`Test` wraps a single `Backend`, never another `BackendKind`"), which exists only because of this shape.
- Production carries the test layer. `WriteOverrides::{Direct, Test}` is passed into every `Tx::new`, and `with_backend_writes` has `#[allow(unused_variables)]`.
- `StorageCall::SeedGameRow` is a production variant, mapped in `kinds_of_call` to `EngineKind::Games`. Its only users are `test_support/fixtures.rs` (`seed_game_row`, `set_game_updated_at_row`), which run raw SQL through the crate-visible `with_backend_mut` and `Tx::write_game_row`. That bypasses `Tx`, the one path that `storage.md` names for record writes ("every record write exists only on `Tx`").
- The bypass creates a state that production cannot reach: "a seeded Game holds no opening Narration" (fixtures.rs). `create_in_tx` always writes the opening, and `Tail::can_delete` keeps the last Message (`self.count > 1`). Yet `core.rs` `touch_game_updated_at` gives as its reason "The `updated_at` of a Game orders the Games of a World that hold no Message", and `games.rs` `newest_game_of_world` keeps a `COALESCE(m.last_message, g.updated_at)` fallback for it.

**Behaviour to keep.** A test can fail one `Storage` method by `StorageCall`, and one record write by `TxWrite`, with the production code path running for every other call.

**Separation move.** `Storage { pool: DbPool, changes, #[cfg(feature = "testing")] failures: Failures }`. `with_conn(call, |conn| ...)` hands over `&Connection`. `Tx` gets `Option<&Failures>` under `cfg(feature = "testing")`. Test fixtures create Games through `transaction_new_game` with a `TxToken` from `test_support`.

**Deletes.** The `Backend` and `BackendKind` enums, 42 one-arm matches, `WriteOverrides`, the rebuild in `add_failure`, the `debug_assert` in `with_overrides`, the "Decorator invariant" of `storage.md`, and `backend_layer_info`/`variant_name`. `StorageCall::SeedGameRow`. The crate visibility of `with_backend_mut` and `Tx::write_game_row` for fixtures. Possibly the backend mutex: the counter raise needs only "commit, then raise" in program order, not a second lock beside the connection mutex (inferred).

**Fence.** Today: the `Box<Backend>` type pins one layer. Proposed: a plain field cannot nest. Make `with_conn` `pub(super)`, so `test_support` can reach the database only through `Storage` methods and `Tx`.

**Severity.** Low. The main costs are cognitive load and amplification at every storage method. The test-only state adds code branches that production keeps for no production state.

**Status.** Known: the enum shapes, the uses and the bypass. Inferred: the backend mutex can go.

### F6. Three ways lead from a row to a domain value, and one column is decoded in two ways

**Braid.** The row-to-domain conversion has no one home. Most of it is on the `Db*` structs in `models/`, two record types use `mappers/`, and the newest records (Swipe state, dock, memory entries, story rows) parse JSON inline in the query function.

**Evidence.**
- Conversions on the model: `DbGame::to_game`, `DbWorld::to_card`, `DbCharacter::to_card`, `DbPersona::to_card`, `DbSettings::to_settings`, `DbPromptPreset::into_preset`.
- Conversions in `mappers/`: `TryFrom<&DbLlmMessage> for LlmMessage` and `TryFrom<(&DbMessage, &[DbSwipe])> for Message`.
- Inline parsing: `DbMap` has no conversion, so `worlds.rs` parses `map_data` inline in both `get_world` and `get_world_by_id`, two near-copies. `docks.rs` `DockReads::get` and `stories.rs` `memory_entries_of`, `load_swipe_state` and `window_entries_of` parse their JSON inline, with no model.
- `messages.message_type` and `messages.kind` are decoded in two ways. `mappers/message.rs` has `impl FromSql for MessageType` / `MessageKind` (used by `StoryReads::story_row`). The same file's `TryFrom<(&DbMessage, ..)>` parses `db.message_type_json` with `serde_json::from_str`.

**Behaviour to keep.** The same domain values come out of the same rows. `arch-lint.toml` keeps `storage-models` (models and mappers) internal to storage.

**Separation move.** Keep one path: a `FromSql`/`ToSql` impl for each JSON column type, and one `from_row` per record that returns the domain value. Delete `mappers/` and the string-typed JSON fields of the `Db*` structs.

**Deletes.** The `mappers/` folder. The `*_json: String` fields and their manual parses. The second map-parse copy in `worlds.rs`. The second decoder of `message_type` and `kind`.

**Fence.** Today: `arch-lint.toml` `storage-models` keeps the models internal, but it does not choose a path. Proposed: a guardrail row that allows `serde_json::from_str` in `storage/` only inside `FromSql` impls.

**Severity.** Low. The cost is cognitive load, and an agent copies whichever of the three patterns it finds first.

**Status.** Known.

## Design it twice

The top finding is F1. Both designs keep the commit-then-raise mechanism and the exhaustive match on `StorageCall`.

**Design A: one revision.**

```rust
// domain/model/change.rs
pub struct Revision { pub server: ServerId, pub number: u64 }
impl Revision { pub fn stamp(&self) -> String }

// storage/changes.rs
pub struct ChangeCounter { server: ServerId, number: AtomicU64 }
impl ChangeCounter {
    pub fn current(&self) -> Revision;
    pub fn bump(&self);                 // after a commit, or on a busy change
}

// storage/core.rs
impl StorageCall {
    #[deny(clippy::wildcard_enum_match_arm)]
    pub(crate) const fn writes(self) -> bool;
}
// write_guard.rs: `wrote: bool`; run_transaction bumps once if `wrote` after commit.
```

**Design B: record facts, with each part of the screen declaring what it reads.**

```rust
pub enum Record { GameRow, Message, Swipe, Dock, GameFailure, World, Settings, Preset, LlmMessage }
impl TxWrite     { const fn record(self) -> Record }
impl StorageCall { const fn record(self) -> Option<Record> }
pub struct RecordVersions { engine: EnumMap<Record, u64>, per_game: HashMap<GameId, EnumMap<Record, u64>> }

// screen/handlers/parts.rs
const PARTS: &[(&str, PartRenderer, &[Record])];
// GET /changes answers one number per part, summed from the records the part declares.
```

**Comparison.**

| | A: one revision | B: record facts |
|---|---|---|
| Caller burden | A new write states one bool. | A new write names its record, and a new part names its records. |
| Hidden knowledge | None. "Something changed" is the only fact. | The table from parts to records must match the queries of each part. F1 shows that this table drifts. |
| Failure semantics | A missed `writes = true` leaves the screen stale until the next write. The exhaustive match catches it at build time. | A wrong record list leaves one part stale, and no build check catches it. |
| Deletes | All of F1's list. | The drifted GAMES rule and the screen words in storage. It keeps the per-Game map, `forget_game` and its order rule, and it adds a parts table. |
| Fit with written decisions | Matches `dashboard_design.md` ("The page needs no table from a kind of data to the parts that show it"). | Contradicts it. It earns its place only if the page goes back to loading single parts. |

**Choice: A.** It deletes the most and makes the drift impossible, because no kinds remain to drift. B is the right shape only if the dashboard someday loads single parts. Then the table belongs next to the renderers, not in storage.

## Already separated

- Game scoping of writes: a `Tx` holds one `GameId`, given when it opens (`transaction.rs` `Tx { game }`, `Tx::write` passes `game` to the body). No write takes a Game, so no write can reach another Game.
- The capability to write: `TxToken::new` is `pub(crate)`, and guardrail Rule 3 (`tests/infrastructure/guardrails/walker_rows.rs`) limits its callers to `gate.rs` and test support.
- Failure injection and change recording for one write name the `TxWrite` once (`write_guard.rs` `WriteGuard::write`, fields private to the file).
- Storage does not depend on the application layer (`arch-lint.toml` `[[deny-scope-dep]] from = "storage" to = ["application"]`). DB models stay internal (`storage-models` rules).
- The busy state is not persisted. No column holds a busy mark, and the holders live in `GameWriter`'s registry (`storage.md`, Records of a Game).
- Current truth and history are apart in the story records. Memory entries are written once and tied to their Swipe (`memory_entries.swipe_id`). The current set is chosen by the active Swipes in the query (`stories.rs` `memory_entries_of` joins on `s.swipe_index = m.active_swipe_index`). The dock record holds only the current offered set and the current Options failure (`game_docks`, one row for each Game).
- Seed files stop at the boot boundary: `WorldManifest` becomes `WorldCard` with no file pointers (`load.rs` `manifest.into()`), and runtime code reads only rows.
- A bad settings file is checked before the write: `seed_settings` calls `settings.check_connection_slots()?` before `storage.seed_settings`.

## Rewrite horizon

A new storage adapter with the same public surface could be written in about a week. The contracts exist: `storage.md`, `tests/storage/` (about 4,000 lines) and the HTTP specs. These things block it:
- The persisted JSON shapes are the serde derives of domain types (F3). A rewrite must keep them byte-compatible, or delete every saved Game again. Only one restoration test pins them.
- The 35 ordered migrations in `plumbing.rs` are one function of about 800 lines. A rewrite must keep `user_version` semantics for existing files.
- 19 test files and `test_support` reach in through `StorageCall`, `TxWrite`, `with_backend_mut` and `Tx::write_game_row` (F5). The failure-injection keys are a test-facing API that a new implementation must keep.
- The per-kind change counters (F1) tie storage to a 16-scenario spec. With F1's move, that spec shrinks to the revision rules.

The unit does own its own infrastructure. The schema, the migrations, the pool and the counters all live under `storage/`, so a removal would remove all of them.

## Unknowns

- Whether a client outside this repository reads the per-kind fields or the `game` field of `GET /changes`. I searched `assets/`, `scripts/`, `src/` and `tests/` only.
- Whether a rename or a config change is meant to move a Game to the top of Saved Games. `games.updated_at` has four writers (create, rename, config, activation through `PointerHold::set`) and two readers (the list order, and the fallback of the boot pick). I did not report this as a finding.
- Whether the backend mutex can be removed without breaking the "no raised number with old data" property. My reasoning says commit-then-raise in program order is enough. I did not verify it with a test.
- Whether `write_new_swipe` can produce a gap in Swipe indexes. `UNIQUE(message_id, swipe_index)` catches a collision but not a gap. The job-id check makes it unlikely. Not verified.
- Whether `Swipe.impersonated` and `Swipe.event_header` repeat facts already held in `MessageKind`. I suspect a partial overlap (an Impersonate Retry may differ by Swipe), but I did not trace it.
- The preset seed (`ensure_presets` in `run.rs`) is outside the files I read in full. I did not check its skip policy.

## Coverage

Production files of the scope, read in full:
- `src/adapters/driven/storage/`: `mod.rs`, `core.rs`, `changes.rs`, `write_guard.rs`, `test_support.rs`, `transaction.rs`, `stories.rs`, `docks.rs`, `games.rs`, `worlds.rs`, `characters.rs`, `personas.rs`, `presets.rs`, `settings.rs`, `llm_messages.rs`, `db.rs`
- `src/adapters/driven/storage/utils/`: `mod.rs`, `plumbing.rs`, `records.rs`
- `src/adapters/driven/storage/models/`: `mod.rs`, `character.rs`, `game.rs`, `llm_message.rs`, `map.rs`, `message.rs`, `persona.rs`, `prompt_preset.rs`, `settings.rs`, `swipe.rs`, `world.rs`
- `src/adapters/driven/storage/mappers/`: `mod.rs`, `message.rs`, `llm_message.rs`
- `src/bootstrap/load.rs`, `src/bootstrap/init_game.rs`, `src/domain/model/change.rs`

Every production file of the scope was read. None was skipped.

Read in part, to confirm a claim: `src/application/generation/gate.rs` (`hold`, `raise_busy_changes`, `TxOpener`, `switch_swipe`, `edit`, `delete_last`, `create_in_tx`, `replace`, `delete`, `save_input`, `write_new_message`, `write_new_swipe`, `write_swipe`); `src/domain/model/message.rs`; `src/domain/model/state/{swipe_state,scene_state,event_record,message_types}.rs`; `src/domain/model/character.rs` (`CharacterCard`); `src/domain/model/generation.rs` (`write`); `src/domain/model/utils/game_rules.rs` (`apply`); `src/domain/model/tail.rs` (`can_delete`); `src/application/prompting/assembler.rs` (`render_characters_present_layer`); `src/application/games/{active,catalogue,view_query}.rs`; `src/bootstrap/run.rs` (`prepare_data`); `src/test_support/{fixtures,test_app_builder}.rs`; `assets/dashboard-screen.js`; `src/adapters/driving/http/games/templates/games.rs`; `arch-lint.toml`; `docs/specs/games.md` (Saved Games order).

Test files read: `src/adapters/driven/storage/mappers/llm_message_tests.rs` (in full). `tests/storage/story_storage.rs` was searched with grep only.
