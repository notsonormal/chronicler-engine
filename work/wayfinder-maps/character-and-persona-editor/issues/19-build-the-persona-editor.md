# Build the Persona editor: create, edit and delete

Type: build (AFK)
Status: open
Blocked by: 16, 17, 18

## Question

Let a person create, edit and delete a World Persona from its World in the tree, and a free Persona from the "Free Personas" node.

## Context

- **The dialog** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 2): tabs Card · Inventory · Portrait. A Persona has no relationships and no Triggers. The Portrait tab is the Character's, from [18](18-build-the-character-editor.md). The key is read-only after create, and unique across all Personas (map Notes, "World first" 5).
- **The refusals:** [what the editor refuses](16-grilling-what-the-editor-refuses.md).
- **An edit reaches every Game at its next call,** its name too (map Notes, "One truth for a card"). Each call reads the Persona by `persona_key`, and the Game row holds no copy of the name after [the stored shape](03-task-build-the-stored-shape-and-trigger-ids.md).
- **The delete** ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 2): refused while any Game uses the Persona. The message names those Games, and the person deletes or resets them first. The same holds for a World Persona and a free one. A deleted seeded Persona stays deleted (`DeletedSeedKey::Persona`).
- Reuse the dialog, the form shape and the layers that [18](18-build-the-character-editor.md) chose.

## What already exists

- `Persona { card, world_key }` (`src/domain/model/character.rs`), `personas.world_id`, `seed_persona`, `list_personas`, `get_persona`, `require_persona` (`src/adapters/driven/storage/personas.rs`), `PersonaCatalogue` (`src/application/persona_catalogue.rs`).
- The New Game form lists the chosen World's Personas, then the free Personas ([13](13-build-world-personas.md)). A created Persona must appear there.

## Outside check of the map that this ticket builds

- **Check 1, for a Persona:** browser checks of create, edit and delete.

## Done when

- A person creates, edits and deletes a World Persona and a free Persona, and the New Game form offers a created one.
- A delete of a Persona that a Game uses is refused and names the Game.
- A new spec, `docs/specs/personas.md`, holds the HTTP and browser scenarios, with tests, including outside check 1.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
