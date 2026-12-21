# A Game does not say whom the Persona knows at its start

Type: bug
Source: the owner, 2026-12-20, while he played The PK Girl on `main`.

## What the owner saw

He used `/options` early in a Game of The PK Girl. One suggestion was "Greet Monika warmly and ask what brings her to the mall tonight". At that point Monika is a stranger to the Persona, Jake Calloway. The suggestion treats her as a friend.

## Today (known, 2026-12-20, unless marked)

- A Persona card has no relationships. Jake Calloway's card (`data/personas/the_pk_girl/jake_calloway.json`) has the fields `name`, `description`, `personality`, `scenario`, `secrets`, `example_dialogue` and `inventory`.
- A Character card can have relationship lines. Monika's card has lines for Laurie and Cassie, and none for Jake.
- So no text in the prompt says that Jake has never met Monika. The model guessed (inferred).
- Options get the Character cards whole (`docs/diataxis/explanation/prompt_system_design.md`, "Per-call card views").
- The memory writer can add a relationship line to a card as a card change (`CONTEXT.md`, "Card change"). So a relationship can grow during a Game.

## Open questions

- Where the World data says whom the Persona knows at the start: on the Character card, on the Persona card, or on the Scenario.
- Whether a Character with no relationship line to the Persona counts as a stranger, and which call is told so.
- Whether the same gap affects the narrator, Impersonate and the Draft of typed input, and not only Options.

The owner's view (2026-12-20): give each call the information, and make clear what the call may say, instead of hiding information from it.

## Direction recorded after the demo check (owner, 2026-12-20)

Recorded as decision 51 of [ticket 21](../../wayfinder-maps/new-worlds/issues/21-grilling-how-a-story-moves-on.md):

- **Do not strip names from Room descriptions or lore** (such as Gene and Samson in the `bar` Room of The PK Girl), because the narrator needs them as reference.
- **Do not put "does not know X" in static World settings or static cards**, because that creates two competing facts once characters meet in the story. State whom `{{user}}` knows at the start in the **Scenario opening**, which later Messages naturally supersede.
- **Add one shared knowledge-boundary rule to the Options and Impersonate presets:** `<WorldLore>`, `<LoadedLore>`, `<GameState>`, Character cards and `<Objective>` are narrator reference material. Assume `{{user}}` does not know a person, place or hidden fact unless the Scenario opening, `{{user}}`'s Persona card, a relationship line with `{{user}}`, or earlier story Messages establish it. Never use a stranger's name from a card or Room description until the story introduces it.

## Comments

- **2026-12-21 (`new-worlds/integration@2f6517c9`):** Partially implemented. Scenario 1 (`an_evening_at_the_mall`) states whom Jake knows ([ticket 29](../../wayfinder-maps/new-worlds/issues/29-task-jake-knows-no-one-at-the-mall.md)), and the Options and Impersonate presets carry the shared knowledge-boundary rule (`59254c05`, [ticket 39](../../wayfinder-maps/new-worlds/issues/39-build-quantifier-and-options-knowledge-boundaries.md)). Scenarios 2 and 3 still need explicit starting-acquaintance lines (tracked in [ticket 46](../../wayfinder-maps/new-worlds/issues/46-build-the-pk-girl-round-2-data-polish.md)), and Round-2 Options leaks remain under investigation in [ticket 43](../../wayfinder-maps/new-worlds/issues/43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md).
- **2026-12-21 (`new-worlds/integration@ee3ef07c`):** The openings of Scenarios 2 and 3 now state whom Jake knows ([ticket 46](../../wayfinder-maps/new-worlds/issues/46-build-the-pk-girl-round-2-data-polish.md)). This closes the PK Girl data gap. The Round-2 Options leaks remain under [ticket 43](../../wayfinder-maps/new-worlds/issues/43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md).
