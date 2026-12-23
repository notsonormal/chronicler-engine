# Build: The PK Girl cards stop showing later injuries

Type: build (AFK)
Status: open
Blocked by: —

## Question

Three Character cards describe injuries that happen later in the story. Take them out of the `description`, so that the narrator does not show them too early.

## Context

- **What happened (known).** On the morning of day 2, Ethan opened his door with a fresh gash and two bandages. Nobody hurts him before day 3. The Game is `~/.local/share/chronicler-evidence/new-worlds/day-2-night/taken-in-front/`, Message 2.
- **The cause (known).** The `description` of a card holds how the Character looks, and the narrator reads all of it. Three cards in `data/characters/the_pk_girl/` add a later look:
  - `ethan.json`: "After the attack he has a blood-streaked gash on his forehead and another on one shoulder, bandaged".
  - `octal.json`: "After the roof he is bloody, beaten, and humiliated".
  - `dustin.json`: "After the roof, blood and bruises cover much of his face".
- **This does not hide context.** The fact moves to the scene where it is true.

## The build

1. Remove the three sentences from the cards.
2. Make sure that the scene says it. "The Empty Chair" and the opening of Scenario 3 already describe Ethan's wounds. Check the event and the material of `the_roof` and `the_sunset` for Octal and Dustin, and add the look there if it is missing.
3. The `scenario` of `ethan.json` tells the attack as a past event. Reword it so that it is clearly a thing to come, in the same words that the other cards use for that.

## Checks

- `python scripts/validate_data.py` and `python build.py --no-browser`.
- Send the stored Narration call of that Message 2 again, 5 times, with the old and with the new card. **Done when** the new card shows no wound in any answer. Cap `$0.05`.

## Not in scope

- `saffy.json`. Her bruises are already there when {{user}} meets her.
- Other plot facts in the cards ([ticket 43](43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md)).

## Failure modes

- **Later scenes lose the wound,** because only the card kept it. Step 2 is there for this.
