# Show the World description when a Game starts

Type: feature
Source: the owner, 2026-12-06 (chat), after the UI check of the World `death_flag`. Plan review the same day.

## What the player sees today (known, at `38b9b4bf`)

The narrator reads the whole World description in `<WorldLore>` on every call (`render_world_info_layer` in `src/application/prompting/assembler.rs`). The player never reads it during play. It shows only as the `title` tooltip of each World option in the New Game dialog (`src/adapters/driving/http/games/templates/games.rs`), shortened in the Worlds list (`docs/specs/worlds.md` Scenario 25.13), and in full in the World edit form.

For `death_flag` this hides the card's Introduction ("You've got a wonderful family. …"). On the source site the player reads that Introduction first, as the card's front page, and then the Greeting starts. In Chronicler the Game opens on the Greeting, which is the Scenario text.

## Proposal (owner, 2026-12-06)

Every World shows its description to the player when a Game starts, as a collapsible block above the opening Narration.

## Decided (owner, 2026-12-06)

- **No hidden part of the description for now.** The owner asked whether some World facts should reach the narrator without being shown, as a kept `global_rules`. Both shipped Worlds work with everything shown: Redmist's rule lines are facts Julian learns in the first scenes, and the protagonist of `death_flag` remembers the games in the opening. Secrets of one person go into the Character card (the [Characters and Personas map](../../wayfinder-maps/character-and-persona-editor/map.md)). A hidden World field, under a clear name and rendered in `<WorldLore>`, can come when a World needs it.
- [Issue 60](../pending/60-chore-merge-global-rules-into-the-world-description.md) stays as decided: one description, which the narrator reads in full and the player can now read too.

## Decided (plan review, 2026-12-06)

- **The block is not a Message.** It is never a Swipe, a Retry target, a story memory `<Opening>` or a history entry, so the prompt does not change. The description already reaches the prompt in `<WorldLore>`.
- **The block renders the description as the prompt does:** template variables filled with the Game's Persona name (`TemplateVars::new(persona_name).render`, as `opening_message` in `src/domain/model/utils/opening.rs` does), then `markdown_to_html`.
- **A native `<details>` element**, with no new JS. The dashboard already uses it (`llm-message-prompt-details` in `src/adapters/driving/http/templates.rs`).
- **The `death_flag` description gets Markdown list markers** for its "Other characters" lines (see Failure modes). The text of each line stays as written.

## Decided (owner, plan review answers, 2026-12-06)

1. **The block sits at the top of the story log.** It leaves the screen with the opening Narration once the story log holds more than 50 entries (`STORY_WINDOW_SIZE`, `src/application/games/view_query.rs`; [issue 19](../pending/19-story-scroll-back.md)). The Worlds tab keeps the full text. Chosen over a strip that is always there and a control in the Game header.
2. **The block is open by default**, so the player reads it first, as the card's front page.

## What already exists

- `GameViewQuery` already loads the Game's World (`storage.require_world(&game.world_key)`, `src/application/games/view_query.rs`), so the description needs no new storage read.
- `markdown_to_html` (`src/adapters/driving/http/utils/view_models.rs`) renders Markdown and turns raw HTML into text.
- `TemplateVars` (`src/domain/model/template.rs`) fills `{{user}}` and the rest.

## Failure modes

- **A World with an empty description:** no block.
- **Single line breaks:** Markdown joins lines with one line break into one paragraph. The "Other characters" list of `death_flag` (one name per line) would show as one long line. Handled by the list markers above. The Redmist and `test` descriptions are one paragraph each (known).
- **Raw HTML in a description:** shown as text, by the existing filter.
- **A World edited in the Worlds tab after the Game started:** the block shows the new text, because the World is read by key on each view (known). The prompt does the same.
- **A failed World read:** the Game view already fails on it today; no new path.

## Not in scope

- A hidden World field (see Decided).
- Images in the description: [issue 64](64-feature-images-in-the-story-text.md).
- The Scenario's own `description` field.

## Tests (`tests/STRATEGY.md`)

- Tier 1 (`tests/http/`): the Game fragment holds the rendered description with `{{user}}` filled; a World with an empty description shows no block; the prompt of the first turn is unchanged. A new spec scenario in `docs/specs/story_log.md` tags them.
- No browser test: `<details>` opens without JS.

## Done when (draft)

- A new Game of any World shows the World description, rendered as Markdown with its template variables filled.
- The description is not stored as a Message and does not change the prompt.
- `docs/diataxis/reference/frontend/dashboard.md` and `docs/specs/story_log.md` describe the block.

## Comments

- 2026-12-06: Built together with [issue 64](64-feature-images-in-the-story-text.md). The block is as wide as the opening Narration under it (85% of the story log). The owner then took the card's teaser out of the `death_flag` description, because the narrator reads the description on every call, so that block now shows only the World's facts.
