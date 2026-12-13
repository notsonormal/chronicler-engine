# Find the server changes for New Game, the Options setting and Reset

Type: research
Status: resolved
Blocked by: —

## Question

What must change in `src/application/` and the routes so that a Game is created with a name and its Game settings, can change "Generate options after each narration" after create, and keeps its name and Game settings through Reset?

## Context

- The review's findings P1-2 and P2-1 name the places: `create_game` takes two keys, `NewGame` has no name, `options_always_on` has no setter or route, `set_preset_selection` checks the preset against the Narrator Mode only after create, and `reset` builds `NewGame` from `new_game_request` ([the Game tab review](../assets/game-tab-review/report.md)). The Scenario choice is out of scope (owner, 2026-12-06; map, Out of scope).
- The plan review of 2026-12-06 already found the main code facts: see the map's "What already exists". Start from them, and do not repeat them.
- Still unknown: the route and handler layer for a create with settings and for the settings Save (`src/adapters/driving/http/games/`); what a create does today with a missing or stale preset; which specs and integration tests cover `create_game`, `reset` and `save_config`; and whether one `ConfigChange` for the whole form fits the `GameKind` changes the screen loop listens to.
- An AFK finding. Change no production code.

Done when the answer lists, for each of the four changes, the functions and routes it touches, the specs and tests that cover them, and any rule that a Game setting must satisfy at create (for example the preset and Narrator Mode check).

## Answer

2026-12-06, at `3eb07c01`. The facts below are **known** (read in the code at that commit, with the file and line) or **inferred** (a conclusion that no test proved). The map's "What already exists" is correct; the places where it needed detail or a correction are in "Surprises" at the end.

### The one value the form needs

**Known.** Nothing today carries a Game's whole settings as one value. `ConfigChange` (`src/domain/model/game.rs:103`) has three variants: `Posture`, `Mode`, `Presets`. None names `display_name` or `options_always_on`, and `apply_to` (`game.rs:124`) sets no such field.

Add **one** command on `GameCatalogue`, e.g. `set_game_settings(id, GameSettings)`, and **one** `ConfigChange` variant that holds the whole form:

- `display_name: String`
- `mode: NarratorMode`
- `perspective: NarrativePerspective`
- `tense: NarrativeTense`
- `presets: PresetSelection`
- `options_always_on: bool`

**Known, and it answers the question about the change kinds.** A config write is already the **engine-wide** `games` number: `TxWrite::SetGameConfig` raises `ChangeKind::GAMES` (`src/adapters/driven/storage/changes.rs:193`). `GameKind` has only `Story`, `Options`, `BusyState` (`src/domain/model/change.rs:11`), and none of them names a config. A rename raises `EngineKind::Games` on the same number through `StorageCall::UpdateGameDisplayName` (`changes.rs:147`). The page asks `GET /changes` and reloads every visible part when `server:revision` moves (`assets/dashboard-screen.js:330-345`), and the `header` and `games` are parts (`src/adapters/driving/http/screen/handlers/parts.rs:27-42`). So one new `ConfigChange` variant needs **no new `GameKind`, no screen-loop change**, and the header shows the new Display name after the Save. This consequence matters: the dialog closes only when the screen shows the stamp of the save (`docs/diataxis/reference/frontend/dashboard.md:31`), so the variant **must** raise a number. `SetGameConfig` does.

**Known.** Reuse `TxWrite::SetGameConfig`; do not add a `TxWrite`. A new one also needs an arm in `kinds_of_write` (`changes.rs:181`), an entry in `ALL_WRITES` (13 items) and a `write_case` arm in `tests/storage/changes.rs:33-73`, and none of that is needed.

### 1. A create with a Display name and the Game settings

**Functions (`src/application/`).**
- `GameCatalogue::create_game` (`catalogue.rs:41`) takes more than two keys. It takes the World, the Persona, an optional Display name and the Game settings.
- `GameCatalogue::new_game_request` (`catalogue.rs:268`) is the one builder. It merges the World's values and the given settings into a `NewGame`. Create and Reset both call it, so the merge and the checks live in one place.
- `NewGame` (`src/domain/model/game.rs:154`) gains the Display name. **Known:** `NewGame::display_name()` (`game.rs:175`) always derives the name from the stable name, and `write_game_row` (`src/adapters/driven/storage/transaction.rs:77-80`) is its only reader. Make the field `display_name: Option<String>`, and keep the derived name for `None`. There is one storage backend (`Backend::Sqlite`, `src/adapters/driven/storage/core.rs:23`), so this is one write, not one per backend.
- The settings checks of change 2 run on the merged value, so a create cannot write a preset that the Mode does not allow.
- Other production caller: `src/bootstrap/init_game.rs:18`. It passes no settings, so the World's values stay the default and the auto-made first Game does not change.

**Routes and handlers (`src/adapters/driving/http/games/`).**
- `POST /games` (`src/adapters/driving/http/builders/router.rs:100`) keeps its path. `CreateGameForm` (`handlers/games.rs:117`) gains the fields. Serde ignores unknown fields, so an old form still posts.
- `GET /fragment/games/new` (`router.rs:126`, `new_game_form_handler`, `handlers/games.rs:105`) renders the new fields. The World's defaults are in hand: `WorldCard` carries the Mode, the Perspective, the Tense and `options_always_on` (`src/domain/model/world.rs:22-31`, and `world_catalogue.list_worlds` is already called at `handlers/games.rs:106`). **Inferred:** the fragment renders the four World defaults as data on each World option, and a script fills the fields when the player changes the World. The alternative is a second route that answers the form for one World, which costs one more round trip per World change.
- `/games` is **not** Game-bound (`router.rs:100`, outside `game_bound_routes` at `router.rs:27`), so it reads no `X-Chronicler-Game` header.

**Specs and tests to edit.**

| File | What changes |
|---|---|
| `docs/specs/games.md` 17.1 | the create carries the settings; a new scenario for a create with a name, a Mode and `options_always_on` |
| `docs/specs/narrator_mode.md` 23.1 | the World's values stay the default when the form names none |
| `docs/specs/games.md` 20.39, 20.40 | the New Game dialog body |
| `docs/specs/browser_games.md` 27.6, 27.7 | the New Game dialog keeps its choice and cancels |
| `docs/specs/changes.md` 43.5 | `POST /games` moves `games` only (unchanged), but the row says "the new Game" |
| `tests/http/games_create.rs` | 17.1–17.3; add the named create |
| `tests/http/support/http_fixtures.rs:43` (`create_game_from`) | the body it posts |
| `tests/http/options.rs:50` (`create_game`) | the body it posts |
| `tests/http/requires_migration/fragment.rs:451,492` | the old form body |
| `src/test_support/fixtures.rs:440` (`test_new_game`, 24 callers) | the new `NewGame` field |
| `tests/browser/stub/dialog.rs:609,622` | the dialog of 27.6 and 27.7 |
| `docs/diataxis/reference/frontend/dashboard.md:111-118` | the list of forms in the edit dialog |
| `docs/diataxis/reference/frontend/http_routes.md` | regenerate |

### 2. One Save of the whole form

**Functions.** `GameCatalogue::set_posture` (`catalogue.rs:148`), `switch_mode` (`catalogue.rs:158`) and `set_preset_selection` (`catalogue.rs:192`) become **one** command that builds the one `ConfigChange` and calls `GameCatalogue::save_config` (`catalogue.rs:217`) once. `ConfigChange::apply_to` (`game.rs:124`) sets every field, so the answer renders the new Game. `Storage::set_game_config` (`transaction.rs:283`) writes one `UPDATE games SET …` and returns `GameNotFound` when no row matches.

The three rules those three commands hold today are kept, in the order of "The order of the rules" below. Which of the three commands remains public is a design choice for the build ticket; the tests of all three must keep their behaviour through the merged command.

**Routes and handlers.**

| Today | After |
|---|---|
| `GET /fragment/games/:id/rename` (`router.rs:130`) with `GameRenameFormTemplate` | one dialog fragment, e.g. `GET /fragment/games/:id/edit`, that holds the Display name **and** the settings |
| `POST /games/:id/rename` (`router.rs:106`) | the new Save route, or kept for the Games-tab Rename button |
| `POST /games/:id/mode` (`router.rs:114`, `:197`) | replaced by the Save (the Mode is one field of the form) |
| `POST /games/:id/posture` (`router.rs:118`, `:210`) | replaced by the Save |
| `POST /games/:id/presets` (`router.rs:122`, `:224`) | replaced by the Save |

- **Known.** The three config routes take the id from the **path** and are not Game-bound. The new Save route should follow them, so it needs no `X-Chronicler-Game` and no change to `refuse_stale_game`. A Save that names a Game that is gone answers `GameNotFound` (`transaction.rs:305`).
- **Known.** The old auto-save strip renders inside the `games` part (`GamePostureTemplate`, `src/adapters/driving/http/games/templates/games.rs:195-247`). A form that waits for a Save must not stay inside a part (`docs/diataxis/reference/frontend/dashboard.md:19`). So the strip leaves the `games` part when the dialog lands. The Games tab then keeps only Rename, Switch, Delete and Reset.
- **Inferred:** the remove of the strip and the three routes changes about 12 scenarios and 6 test files. It is a build-ticket decision whether the strip stays beside the dialog. If it stays, the server still needs the merged command, because the dialog must save in one write.

**Specs and tests to edit.**

| Command | Specs | Tests |
|---|---|---|
| `set_posture` | `games.md` 20.4, 20.7, 20.8; `narrator_mode.md` 23.4; `changes.md` 43.4; `browser_games.md` 27.1, 27.2 | `tests/http/games_config.rs:24,99`; `tests/browser/games.rs:8,52`; `tests/http/narrator_mode.rs:173` |
| `switch_mode` | `games.md` 20.6, 20.8, 20.61, 20.12; `narrator_mode.md` 23.2, 23.3; `changes.md` 43.4 | `tests/http/games_config.rs:72`; `tests/http/narrator_mode.rs:88,134`; `src/application/games/catalogue_tests.rs:153` |
| `set_preset_selection` | `games.md` 20.5, 20.11, 20.61; `changes.md` 43.4 | `tests/http/games_config.rs:48,134,178`; `src/application/games/catalogue_tests.rs:153,192` |
| `rename_game` | `games.md` 17.4, 17.5, 20.37, 20.38, 20.13; `changes.md` 43.4; `browser_games.md` 27.4, 27.5 | `tests/http/games_rename.rs`; `tests/browser/stub/dialog.rs:561,574`; `tests/http/changes.rs:245` |
| `save_config` (gate) | `changes.md` 43.4, and the failure rows 20.4–20.6 | `tests/storage/changes.rs:33-73`; `tests/http/changes.rs:245` |
| `options_always_on` | no Game-level scenario exists; only `worlds.md` for the World | none |

`docs/specs/games.md` 20.13 says the `games` fragment "holds no form that waits for a Save and no disclosure". **Known:** `tests/http/games_fragment.rs` checks it. The dialog is outside the fragment, so 20.13 stays true and needs no edit.

### 3. Reset keeps the Display name and the Game settings

**Known.** `GameCatalogue::reset` (`catalogue.rs:229`) builds `NewGame` from `new_game_request`, which reads the World. Reset must instead pass the old Game's Display name, Mode, Perspective, Tense, the four presets and `options_always_on` to the same builder, with a **new** generated stable name (`generate_game_name`, `catalogue.rs:253`). The Persona and the World stay. The Scenario is not kept (out of scope).

**Known.** No new route and no handler change: `POST /reset` (`router.rs:34`, `reset_handler` at `src/adapters/driving/http/chat_window/handlers/chat_window.rs:22`) is Game-bound and takes the active Game. `GameWriter::replace` (`gate.rs:602`) creates the new Game and deletes the old one, so the Game id changes.

**What a create does today with a missing or stale preset id — known: nothing checks it.** `new_game_request` (`catalogue.rs:268-296`) copies `settings.mode_preset_registry.bundle_for(mode)` (`catalogue.rs:277-282`) and `settings.active_options_prompt_preset_id` (`catalogue.rs:293`) into `NewGame` with no read of the preset table. `bundle_for` falls back to constructed defaults only when the registry holds no bundle for the Mode (`src/domain/model/settings.rs:199-203`). A missing preset shows later: the picker renders `(missing) {id}` (`games.md` 20.61), and a model call fails in `preset_and_plan` (`src/application/pipeline/job.rs:740`).

**So the rule for Reset is: keep the ids as they are and do not refuse.** This matches the rule `set_preset_selection` already holds: an id that equals the stored one skips the check (`catalogue.rs:199-201`, test `catalogue_tests.rs:192`). **Known, and it makes the case rare:** `delete_preset` refuses a preset that any Game uses (`src/application/prompt_preset_service.rs:120-126`), so a Game's presets cannot dangle through the dashboard; a stale id comes only from a hand-edited or migrated database.

**Specs and tests to edit:** `docs/specs/reset.md` 7.1–7.5 (add one scenario: the new Game keeps the name and the settings; another: a stale preset id is kept and not refused), property I.1 stays; `tests/http/reset.rs`; `src/application/games/catalogue_tests.rs:34,76`; `src/adapters/driving/http/chat_window/handlers/chat_window_tests.rs:11`; `docs/specs/changes.md` 43.5 (`POST /reset` moves `games` only — unchanged).

### The rules a Game setting must satisfy

1. **Display name.** Trim it. Empty is refused for an existing Game (`rename_game`, `catalogue.rs:79-81`), and at create it means the generated name.
2. **Narrator Mode.** A change of the Mode refills the three mode-tagged presets with the new Mode's bundle and may move the Perspective (`switch_mode`, `catalogue.rs:163-180`). A Save that sends the same Mode must **not** refill them, and `switch_mode` returns early for that case (`catalogue.rs:159-161`).
3. **Perspective and Tense.** Any accepted value. The nudge rule of `switch_mode` is: when the stored Perspective equals the **other** Mode's default, take the new Mode's default (`catalogue.rs:166-176`). A deliberately chosen Perspective survives (spec 23.4).
4. **Presets.** An unchanged id skips the check. A changed id must exist, and a mode-tagged one (System, Quantifier, Impersonate) must allow the **new** Mode (`catalogue.rs:199-209`). The Options preset is mode-agnostic (`PresetType::is_mode_tagged`), and `catalogue_tests.rs:153` pins that.
5. **`options_always_on`.** A bool with no rule. The World's value is the default; the reader is `JobWriter::options_enabled` (`src/application/pipeline/job.rs:753`), so the next Job obeys it with no other change.
6. **The write.** One `ConfigChange` and one `save_config`. It refuses only when an **Autoplay run** holds the Game (`gate.rs:501-507`). A single Job does **not** block a settings save — **known**, and it is what lets a player tune the settings during a Job.

### The order of the rules for one Save

Apply them in this order, and refuse the whole Save before the write if one fails:

1. **Trim and check the Display name.** A refusal writes nothing.
2. **Read the stored Game and compare every field with it.** The Mode, the presets and the Perspective need the stored values (rules 2–4).
3. **Mode.** If it changed, resolve the Mode's bundle for the three mode-tagged presets (`settings.mode_preset_registry.bundle_for`).
4. **Perspective.** If the form's Perspective differs from the stored one, it is a deliberate choice and wins. Else apply the nudge of rule 3. Tense as given.
5. **Presets.** For each of the four slots, if the id differs from the stored id, require it to exist and, for a mode-tagged type, to allow the **Mode of step 3** (`preset.allows(mode)`).
6. **`options_always_on`.** Set it.
7. **Write once** with `save_config`, which does the busy check and the write in one hold (`gate.rs:501-509`).

The reason for the order: the preset check needs the new Mode (5 after 3), a deliberate Perspective must not be overwritten by the nudge (4 after 3 and before the write), and the busy refusal must come before any write. **Inferred:** a form that changes the Mode and a preset together and picks a preset that the new Mode does not allow is a `400` with the reason "Preset not allowed for … mode" — the same line `set_preset_selection` answers today (`catalogue.rs:205-209`).

### The gate: does the change touch it?

- **Create.** `GameWriter::create` (`gate.rs:596`) takes the busy registry hold but checks no holder, and it moves no pointer (`catalogue.rs:55-60`: the pointer moves after the create lands). A create with settings passes more fields and touches no gate rule. **Known.**
- **Save.** `save_config` (`gate.rs:501`) already refuses an Autoplay holder and allows a Job holder. A whole-form variant is a new `ConfigChange` arm only. **Known.**
- **Reset.** `replace` (`gate.rs:602-611`) creates first, then removes the old holder and deletes the old Game. Nothing checks busy, so a reset ends a running Job by design (spec 7.3). **Known.**

**So no change needs a gate edit, and `verify-gate` does not have to run.** If ticket 03 decides that Save must be disabled while a single Job runs, or that a create must be refused while any holder exists, `gate.rs` changes and `verify-gate` must run.

### Open questions for ticket 03 (product decisions, not facts)

1. Does the settings dialog **replace** the auto-save strip on the Games tab, or stand beside it? This decides whether `POST /games/:id/mode`, `/posture` and `/presets` stay and whether spec 20.4–20.12 and 20.61 are rewritten.
2. Does the dialog **replace** the Rename dialog too (one dialog for the name and the settings)? The map says yes; the ticket must say whether `POST /games/:id/rename` stays as a second route.
3. An **empty Display name** in the edit dialog: refuse it, as `rename_game` does today, or set the generated name back?
4. Is Save **disabled** during an Autoplay run (the busy refusal is honest but late), or does the form keep its values and show the reason, as `docs/diataxis/reference/frontend/dashboard.md` says for a failed save?
5. When the form changes the World before the create, do the four settings follow the new World's values (the World's values as defaults), or stay as the player typed them?
6. Is a **changed preset that the new Mode forbids** a refusal of the whole Save (my proposal), or does the server quietly swap in the Mode's bundle default?
7. Which fields the dialog **shows** at create: the four presets under a disclosure or always (that is the form-contents ticket).

### Surprises against the map's "What already exists"

- **There is no `GameKind` for a config.** The map asks whether one `ConfigChange` fits the `GameKind` kinds the screen loop listens to. The screen loop listens to `revision`, and a config write raises the **engine-wide** `games` number (`changes.rs:193`). A config change therefore needs no `GameKind`, and no new `TxWrite`.
- **A settings Save is allowed while a single Job runs.** Only an **Autoplay run** blocks it (`gate.rs:505`). The map's failure mode says "while an Autoplay run holds the Game", which is right, but the rule is narrower than "busy".
- **The map says "each storage backend writes it" for the Display name.** There is one backend, `Backend::Sqlite` (`core.rs:23`); the `Test` wrapper is the same backend with failure injection. So the Display name at create is one `INSERT`, not one per backend.
- **A Game's presets cannot dangle through the dashboard.** `delete_preset` refuses a preset that a Game uses (`prompt_preset_service.rs:120-126`), so the map's "a preset that was deleted since" needs a hand-edited or migrated database. Reset should still not refuse.
- **`create_game` has a second production caller.** `src/bootstrap/init_game.rs:18` makes the first-run Game, so the new signature must accept "no settings" from it.
