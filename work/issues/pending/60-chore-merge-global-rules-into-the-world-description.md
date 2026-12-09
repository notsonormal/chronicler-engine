# Merge the World's global rules into its description

Type: chore
Source: the owner, 2026-12-06 (chat).

## The problem

The World field `global_rules` holds lore, not rules. Known (at `d74d8d9e`): the six lines of `data/worlds/redmist_estate/world.json` are facts. They describe the starting situation (Bernard's death and will), the Characters (Gabriella, Carla, Jezebel, the staff) and the city (Islaport). The field came from the conversion of the original SillyTavern cards: their lorebooks became the World `description` and these always-on lines (`work/wayfinder-maps/prompt-flexibility/assets/card-and-world-format.md`).

The name "rules" also puts the lines in the system message, beside the narrator's real rules (`docs/diataxis/reference/narrative/prompt_system.md`, Layer 0). SillyTavern has no such field.

## Decision (owner, 2026-12-06)

Facts that are always true go into the World `description`, which renders in `<WorldLore>` (Layer 3). The `global_rules` field leaves the World. After this change, each kind of text has one clear place: the system preset holds the narrator's rules, the World holds the facts, and the Author's Note ([issue 59](../closed/59-feature-an-authors-note-for-each-game.md)) holds the change for one Game.

A lorebook (entries that a keyword switches on, as SillyTavern's World Info) is out of scope. It is a separate feature for when the lore no longer fits in every prompt.

## Where the field is (known, at `d74d8d9e`)

- Domain and prompt: `src/domain/model/world.rs`, `src/domain/model/prompt_preset.rs` (renders `<global_rules>`), `src/application/prompting/assembler.rs`, `src/application/prompting/builders/sections.rs`, `src/application/narration/narrator.rs`.
- Storage: `src/adapters/driven/storage/models/world.rs`, `src/adapters/driven/storage/worlds.rs`, `src/adapters/driven/storage/utils/plumbing.rs`, the `worlds.global_rules` column.
- Dashboard: the "Global Rules (one per line)" field of the World edit form (`src/adapters/driving/http/worlds/templates/worlds.rs`, `src/adapters/driving/http/worlds/handlers/worlds.rs`).
- Data: `data/worlds/redmist_estate/world.json`, `data/worlds/test/world.json`, `data/schemas/world.schema.json`.
- Tests and fixtures: `src/test_support/fixtures.rs`, `tests/http/worlds.rs`, `tests/http/support/http_fixtures.rs`, `tests/storage/world_storage.rs`, `tests/http/requires_migration/worlds_fragment_handlers.rs`, and the `_tests.rs` files beside the sources above.

## Questions for triage

- Stored Worlds: a migration step appends each stored World's rules to its description and drops the column. Check whether the seed overwrites a stored World or only adds an absent one. The owner's own databases hold edited Worlds.
- The new text of the Redmist description: rewrite the six lines into its prose, or append them as a short list? Some facts are already in the description (Bernard's will).
- Cache (inferred): `<WorldLore>` sits in the first `user` part and does not change inside a Game, so the provider cache keeps the same prefix.

## Done when (draft)

- No World has `global_rules`, and no prompt renders `<global_rules>`.
- The Redmist facts reach the model in `<WorldLore>`.
- Stored Worlds keep their facts after the migration.
- `prompt_system.md`, the World schema, the World edit form and the tests agree with the change.

## Comments

- 2026-12-06: The owner asked whether a hidden part of the World (a kept `global_rules`) is needed once the player can read the description. Decided no for now: [issue 63](../closed/63-feature-show-the-world-description-when-a-game-starts.md) records why. This issue stays as decided.
