# Images in the story text

Type: feature
Source: the owner, 2026-12-06 (chat), after the UI check of the World `death_flag`. Plan review the same day.

## What the owner wants

The source card of `death_flag` showed pictures between the paragraphs of its Introduction and its Greeting: the sitting room, each family member, the Academy, Fiona, Alec in the dungeon, the game console. With text only, the opening is much less readable. The owner's screenshots of the source site are in `~/.local/share/chronicler-evidence/issues/64/`. The Character and Room images are already in `data/images/death_flag/`. The three scene pictures (Scholarship, Game, Protagonists) are not stored yet.

## What happens today (known, at `38b9b4bf`)

A test server with the opening Swipe edited to hold two image lines showed (`~/.local/share/chronicler-evidence/issues/64/probe-image-in-opening.png`):

- **Any Message renders Markdown images.** `markdown_to_html` (`src/adapters/driving/http/utils/view_models.rs`) turns raw HTML into text, but lets the Markdown image syntax through. The router serves `/data` (`src/adapters/driving/http/builders/router.rs`). The local image showed.
- **At full size.** No style limits an image in the story log: the 1216 px image filled and overflowed the story column.
- **Remote images load.** An image line with an https address loaded from that host. No Content-Security-Policy is set. The story log renders model Narrations and player Actions with the same function, so a model that writes an image line with a remote address today makes the browser fetch it.
- **The opening reaches the prompt word for word**, in the history until the first cut, then in the `<Opening>` block (`docs/specs/story_memory.md`). Image lines would reach the model.

## What already exists

- **Who made the text.** Each Swipe stores its `Maker` (`WorldOpening`, `Player`, `Narrator`; `src/domain/model/message.rs`, the `message_swipes.maker` column). `opening_message` makes the opening with `Maker::WorldOpening`. `StoryRow` (`src/domain/model/state/message_types.rs`) does not carry the maker yet.
- **The reader of the World description for prompts** (known, by search): only `render_world_info_layer` (`<WorldLore>`, `src/application/prompting/assembler.rs`). Its image lines must come out there too.
- **The readers of story text for prompts** (known, by search): `render_history_entry` and `opening_text` (narrator), `room_context.rs` (Options and Quantifier), `agents/memory/prompt.rs` (memory entries), `narration/narrator.rs` (two reads), `pipeline/job.rs` (the stand-in Action).
- **The model output seam.** `sanitize_llm_output` (`src/application/prompting/sanitize.rs`) runs on every model answer before it is saved. [Issue 21](../pending/21-narration-line-break-tags.md) plans to remove line-break tags there.
- **Asset checks.** `check_asset` in `scripts/validate_data.py` already checks that Room and World image paths exist.

## Decided (plan review, 2026-12-06)

- **Only author text shows images:** a Swipe made by `Maker::WorldOpening`, and the World description once [issue 63](../closed/63-feature-show-the-world-description-when-a-game-starts.md) shows it. A Retry of the opening makes a `Maker::Narrator` Swipe, which shows none.
- **Author text shows every image it holds,** a local path or a remote address (owner, 2026-12-06: see Comments). There is no folder rule and no rule on `..` parts.
- **Event Narrations are out of scope.** The model writes them from a Trigger's `narration_prompt`, so an image there needs its own Trigger field.
- **`validate-data` checks the image lines** of Scenario texts and World descriptions with `check_asset`.

## Decided (owner, plan review answers, 2026-12-06)

1. **Image lines live inline**, as Markdown image lines inside the Scenario text and the World description, so a card's text stays as the card wrote it. They are taken out before the text reaches a prompt. Chosen over a separate list of images beside the text.
2. **Images show at full column width, with a height limit**, as on the source site. Chosen over a small picture that opens larger on a click.
3. **The image lines come out in one place**, so that all seven prompt readers listed above (six for story text, one for the World description) get text without images, and a new reader cannot forget the step. The owner's reason: the model cannot see the pictures, so the lines are no use to it. Chosen over leaving them in, and over a step in each reader.
4. **The remote image fetch from model text is fixed in this issue**, not as a separate bug first. The story log shows images only for a Swipe made by `Maker::WorldOpening`; every other Message shows none.

## Failure modes

- **A missing image file:** the browser shows the alt text. `validate-data` catches it for shipped data. An edit in the World edit form is not checked (inferred: that form does not run `check_asset`).
- **An image line written by the model or the player:** shows as nothing (Decided).
- **An image line that leaks into a prompt:** the model may copy it and invent paths. The tier 1 tests below guard it.

## Not in scope

- Event Narrations (Decided).
- Images in the Character cards or Persona text.
- A Content-Security-Policy for the whole dashboard. It would block remote images everywhere, but it is a larger change of its own.

## Tests (`tests/STRATEGY.md`)

- Tier 1 (`tests/http/story_log.rs`): the opening shows its image; a Narration that holds an image line shows none; a local image and a remote image of the author both show. Tier 1 also reads the request that `ScriptedModel` receives: no image line in the history, the `<Opening>` block, `<WorldLore>`, the Options call or the memory call.
- Tier 2 (`tests/browser/stub/`): the size limit, because it is DOM layout.
- New spec scenarios in `docs/specs/story_log.md` and `docs/specs/story_memory.md` tag them.

## Done when (draft)

- The `death_flag` opening shows its pictures between its paragraphs, and its Introduction shows its sofa picture.
- No image line reaches a prompt.
- An image in model or player text does not render. An image in author text renders, local or remote.
- `data/schemas/world.schema.json` (the descriptions of the `description` and Scenario `text` fields) and `docs/diataxis/reference/frontend/dashboard.md` describe the syntax. No other document describes the World data format.

## Comments

- 2026-12-06: The owner widened the rule: author text shows any image, remote ones too.
