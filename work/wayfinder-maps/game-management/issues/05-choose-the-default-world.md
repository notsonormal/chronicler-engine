# Choose the default World of the New Game dialog

Type: task
Status: resolved
Blocked by: 01

## Question

How does the engine tell a test World from a World for players, and which World does the New Game dialog choose first?

## Context

- The review saw the dialog choose "Test Realm" first ([the Game tab review](../assets/game-tab-review/report.md), P2-2). The owner kept the auto-made Game at first start, and asked only that the default World changes (charting, 2026-12-06).
- Find where the World list and its order come from, and whether test Worlds are shipped data or test fixtures. Propose the rule, and confirm it with the owner before a build.

## Answer

2026-12-06, at `89e9b4a5`. **Known** means read in the code at that commit, with file and line, or measured now. **Inferred** means a conclusion that no test or measurement proved. I changed no production code, test or doc.

### The short answer

The engine has no way to tell a test World from a World for players. The only difference is the key `test` and the name "Test Realm". The New Game dialog chooses its first World by **accident**: the Worlds read has no `ORDER BY`, so the rows come back in insertion order, and insertion order is the order of `fs::read_dir` over `data/worlds`. On this checkout that order starts with `test`.

### Where the dialog's World list comes from, and why Test Realm is first

**Known.** The dialog renders one `<option>` for each World in the order of the vector it is given. There is no `selected` attribute and no script sets the value, so the client marks the first option (`src/adapters/driving/http/games/templates/games.rs:158-160`; no script under `assets/` names `new-game-world`).

**Known.** That vector is `WorldCatalogue::list_worlds()` in `new_game_form_handler` (`src/adapters/driving/http/games/handlers/games.rs:105-108`). The panel's own `worlds` field (`games.rs:57-60`) only decides whether the New Game control shows.

**Known.** The read has no `ORDER BY`: `Storage::world_select_sql("")` builds `SELECT id, …, created_at, updated_at FROM worlds ` and `list_worlds` runs it (`src/adapters/driven/storage/worlds.rs:60-70`). A SQLite table scan returns rowid order, so the list is insertion order.

**Known.** Insertion order is the filesystem order of `data/worlds`. `seed_worlds` walks the folder with `std::fs::read_dir` and does not sort (`src/bootstrap/load.rs:80-88`). Measured: `os.listdir("data/worlds")` answers `['test', 'redmist_estate']`, and the `worlds` rows in a copy of the stable checkout's database are `(1, 'test', 'Test Realm'), (2, 'redmist_estate', 'Redmist Estate')`.

**Inferred.** `read_dir` order is not stored in git and is not the same on every filesystem, so another clone can list `redmist_estate` first and the dialog would already open on Redmist Estate there. Nothing in the code names a default World, so today's default is not a rule at all.

**Known.** The Persona select has the same accident. `Storage::list_personas` has no `ORDER BY` either (`src/adapters/driven/storage/personas.rs:11-14`), and `test_player` is second only because `read_dir` answered `julian.json` first. Worlds and Personas are the only two catalogue reads without an order: the Games reads order by `updated_at`, `id` (`src/adapters/driven/storage/games.rs:17,47,148`) and the Presets read by `updated_at` (`presets.rs:19`).

### Which World the first-start auto-made Game uses

**Known.** The `--world` flag defaults to `redmist_estate` and `--persona` to `julian` (`src/utils/cli.rs:21,24`). The boot resolves that World, then `resolve_boot_game` calls `resolve_game_id`, which reuses the newest Game of that World or creates one (`src/bootstrap/run.rs:76-98`, `src/bootstrap/init_game.rs:12-19`). So the auto-made Game is Redmist Estate with Julian, and today the dialog default does **not** follow that rule.

**Known.** A second place reads the same unordered list: an unknown `--world` falls back to `all_worlds[0]` (`src/bootstrap/run.rs:88-90`), so `--world nosuch` boots on whatever sorts first — Test Realm on this checkout.

**Inferred.** One rule can serve both. "The World the active Game uses" is the World the boot chose, because the boot's Game is either the one `--world` named or the one created for it. So the same rule would pick the dialog default and explain the boot fallback, without a second source of truth.

### Can a World manifest carry "test only" or "hidden"?

**Known.** No, and nothing else distinguishes it either. `WorldCard` (`src/domain/model/world.rs:10-27`) and `WorldManifest` (`world.rs:35-52`) have no such field, and the `worlds` table has no such column (`src/adapters/driven/storage/models/world.rs:6-20`). Seeding treats every directory under `data/worlds` alike (`src/bootstrap/load.rs:80-88`).

**Known.** Such a flag is a clean cross-layer change but a wide one: a new migration step (the pattern is `column_exists` plus `ALTER TABLE` at `src/adapters/driven/storage/utils/plumbing.rs:683-687`), the `DbWorld` row struct and `to_card`, the upsert's column list and binds (`worlds.rs:163-205`, `WORLD_COLUMNS` at `:367`), both domain structs, and a control in the Worlds form, which lets the player edit every other World field (`WorldForm`, `src/adapters/driving/http/worlds/handlers/worlds.rs:30-45`).

**Known, and it is a trap.** `process_world_dir` seeds a World only when it is absent (`src/bootstrap/load.rs:114-125`). A `"test_only": true` added to `data/worlds/test/world.json` would therefore never reach an existing database, and the owner's database and the review's database both already hold the `test` World. A flag needs a migration or a forced re-seed, not just the file.

**Inferred.** "Hidden World" would also be a new product word. `CONTEXT.md` has none, so it is a glossary decision before it is a column.

### Every use of the test World, and what breaks under each rule

**Known: the shipped test World.** `data/worlds/test/world.json` and `map.json`, `data/characters/test/` (bartender, ranger, shopkeeper) and `data/personas/test_player.json`. The map and two Character files name `data/images/…` paths.

**Known: the test suite does not read it.** The integration and unit tests build their own World in code from `src/test_support/fixtures.rs` (`create_test_world` :308, `create_test_world_with_scenario` :372, `TestWorldManifest::minimal` :271), all with key `test`. Scenario 20.39's "a seeded world with key `test`" (`docs/specs/games.md:326`) means that fixture, and the run sets `TEST_WORLD = "test"` / `TEST_PERSONA = "test_player"` (`tests/test_utils/mod.rs:34-35`). The only test that reads `data/` is `tests/bootstrap/run_branches.rs:29-44`, which asks `scan_worlds("data")` for a first World only to have some World for a persona-not-found case; it never needs `test`.

**Known: the browser tests use a stub, with its own order.** The stub builds two Worlds in code, **redmist_estate first and test second** (`tests/test_utils/stub_server.rs:219-231`), its own personas (`:232`), and renders the real dialog template (`:1011-1021`). So the browser tests' "first option" is Redmist Estate today. `open_world_edit` picks the Worlds-tab row by the name "Test Realm" (`tests/test_utils/browser.rs:204`), against that stub list.

**Known: no spec sentence names a default World.** `docs/specs/browser_games.md:63-86` (27.6 and 27.7) says "the first ones in the New Game form" and "their first options"; the test code chooses the World by value (`world.value = 'test'`, `tests/browser/stub/dialog.rs:491-504`) and checks `selectedIndex === 0` (`:522-527`). `docs/specs/games.md:323-333` (20.39) checks that the option `test` is present, not that it is first. `tests/http/games_fragment.rs:256-283` asserts the same.

**Known, a correction to the map.** The line "The test World is shipped data … so moving it out of `data/` breaks tests" is too strong. What breaks is a developer's hands-on use (`--world test`, and checking the test Realm in the UI), not the suite. The suite's `test` World is the fixture in `src/test_support`, and the browser stub's is in code. I did not edit the map.

### Candidate rules

**Rule A — a stable order: sort the list by name.**
Add `ORDER BY name COLLATE NOCASE, key` to the Worlds list. *Changes:* one read, and with it the New Game dialog, the Worlds tab and the unknown-`--world` fallback all become deterministic. "Redmist Estate" sorts before "Test Realm", so the dialog opens on Redmist Estate, the World the first-start Game uses. *Breaks:* nothing in the suite (no test asserts a position, and every fixture has one World). The Worlds tab shows alphabetical order, which is a visible change. *Weakness:* a player-made World whose name sorts first still becomes the default. *Place:* `world_select_sql` is shared with the single-row `read_world_with_map` (`worlds.rs:304-311`), so the order clause is its own argument or is appended in `list_worlds` alone.

**Rule B — the default follows the Game: the active Game's World first, then by name.**
`new_game_form_handler` reads `GameCatalogue::active_game()` (`src/application/games/catalogue.rs:141`) and moves that World to the top. *Changes:* at first start the dialog opens on Redmist Estate; after a switch it opens on the World you are playing. The rule is the one the boot already follows, and a player can say it in one sentence. *Breaks:* nothing; one extra read. *Weakness:* the rest of the list stays accidental unless Rule A also lands. With no active Game it falls back to the list order — a state the review found unreachable because boot always makes a Game.

**Rule C — hide Worlds flagged test-only unless a dev setting is on.**
`data/worlds/test/world.json` gets `"test_only": true` (or `"hidden": true`), and the dialog filters it unless the setting is on. *Changes:* the test Realm leaves the player's list entirely, which is the review's "keep the test World out of the shipped data or out of the list". *Breaks or costs:* the widest change of the three — migration step, storage row struct, both domain structs, the Worlds form control, its template, the Worlds tab and its game counts, and the delete rules; it does not reach an existing database without a migration or a forced re-seed; it hides the World from the Worlds tab, which is where a developer checks it; and it adds a product word that `CONTEXT.md` does not have. It also does not choose a default World when nothing is hidden.

**Rule D — move the test World out of the shipped data.**
`data/worlds/test`, `data/characters/test` and `data/personas/test_player.json` move under `tests/`, and the dialog default becomes whatever Rule A or B makes it. *Changes:* the shipped product holds only player Worlds. *Breaks or costs:* the suite keeps passing (known, above), but a developer loses `--world test` and any hands-on check of the test Realm, because the data root is the fixed const `ENGINE_DATA_DIR = "data"` read from the working copy (`src/utils/cli.rs:61`) and there is no `--data` flag. A clean form of it needs a `--data` (or `--extra-worlds`) flag, which is a real feature and deserves its own ticket. The map files' `data/images/…` paths also need a home.

### Recommendation

**Rule A together with Rule B, and neither C nor D now.** A removes the accident and makes every reader deterministic; B makes the default explicable and matches the boot rule the owner kept, which is exactly the owner's ask, "only the default World of the New Game dialog changes". Both edits sit in one layer and need no schema change. C cannot choose a default and costs a migration that must also repair existing databases; D is the honest long-term home for the test Realm but needs a developer-facing flag first, so it is its own ticket.

The sentence I would write into the docs (a new line in `docs/diataxis/reference/storage.md`, "the World catalogue cluster", next to the Worlds read, and a scenario after `docs/specs/games.md` 20.39) is: "The New Game dialog lists the World of the active Game first, then every other World by name."

### Surprises

1. The default is not a rule with a test-World exception; it is raw `read_dir` order. Two checkouts here agree only by luck, and a third may not.
2. Worlds and Personas are the only two catalogue reads without an `ORDER BY`. The Games and Presets reads have one.
3. No browser scenario can catch this class of bug: every spec sentence is positional, and the stub lists the Worlds in the order the test wants.
4. Seeding never updates a World that exists, so any new World field reaches only a fresh database.
5. The Persona select has the identical accident, and the review's "second Persona is Test Player" is luck too.
6. `--world nosuch` boots on the first row of the same unordered read, so the fallback also lands on Test Realm today.

### Question for the owner

Should the New Game dialog list the World of the Game you are playing first, then every other World by name?

## Comments

- 2026-12-06, the owner chose rule B: the World of the active Game first, then the other Worlds by name. The Persona list is sorted by name, because it has the same fault. Built by [Build the default World and the list order](06-build-the-default-world-and-list-order.md).
