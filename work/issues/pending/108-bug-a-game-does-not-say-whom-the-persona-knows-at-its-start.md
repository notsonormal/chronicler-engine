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
