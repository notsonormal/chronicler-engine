# Task: Jake knows no one at the mall

Type: task (AFK)
Status: resolved
Blocked by: none

## Question

Make The PK Girl's first Scenario say that Jake Calloway knows none of the people at the mall. Today no text in a prompt says so, and Options offered "Greet Monika warmly and ask what brings her to the mall tonight" when Monika was a stranger (owner, 2026-12-20). This is a data change for the demo. The general question, where a World says whom the Persona knows at the start, stays in issue 108.

## Context

- **Issue 108** (`work/issues/pending/108-bug-a-game-does-not-say-whom-the-persona-knows-at-its-start.md`) records what the owner saw and the open questions.
- **Why not the Persona card (known, `main` at `30231fd3`).** Jake's card `data/personas/the_pk_girl/jake_calloway.json` serves all three Scenarios of the World. In `the_second_morning` and `laurie_is_gone`, Jake already knows Laurie, Cassie and Monika, and the opening text of each says so. A line "Jake has met none of them" on the card would be false there. The same holds for the Character cards.
- **Why the opening text (known).** A Scenario's `text` in `data/worlds/the_pk_girl/world.json` becomes the first Narration of the Game. Every call that reads the history reads it until a history cut leaves it out, which happens long after the first meetings (the first cut came at calls 79 to 102 of the ticket 19 runs). The Scenario's `description` reaches no prompt (no reader in `src/application/prompting`, `src/application/agents` or `src/application/narration`).
- **The rule of 19 December (reworded 2026-12-20).** A data change runs when a decided design or a build needs it. The demo needs this one (owner, 2026-12-20).

## The task

1. Add one or two sentences to the `text` of the Scenario `an_evening_at_the_mall`, in its second-person voice. The sentences say that Jake came alone and knows nobody at the mall tonight. A proposal: "You came alone, and you know nobody here." Put it where it reads naturally, for example after "Your particular reason for stopping in tonight…". Change nothing else of the text: it is the source's own opening.
2. `python build.py validate-data`.

## Checks

- `python build.py validate-data` passes, and the seed tests pass: `python build.py test-pattern seed --test-target lib` (or the target that holds the seed tests, and say which).
- **The outside check.** Start a probe server on its own port and a new database, never the dashboard's. Start the mall Scenario, send two Actions that bring Jake to the fountain bench, and run `/options`. It costs under $0.01 (inferred). Show the first Narration of the Game with the new sentences, and the three Options. Say whether an Option treats a woman at the mall as someone Jake knows.

## Not in scope

- The other two Scenarios.
- A field or an engine rule for whom the Persona knows (issue 108).
- Relationship lines on the Character cards.

## Failure modes

- **An old database.** A database that already holds The PK Girl keeps the old opening text, because the seed skips a World that the database has. The report says in its first lines that the owner deletes his database, or starts a new one, before he plays the demo.

## Answer

**Delete the old database or start a new database before playing the demo.** An existing database that already holds The PK Girl keeps the old opening text, because seeding skips a World already in the database.

### Edit to `data/worlds/the_pk_girl/world.json`

In Scenario `an_evening_at_the_mall` (`scenarios[0]`), appended `" You came alone, and you know nobody here."` to the end of `text`, right after `"Your particular reason for stopping in tonight is to sample again the ice cream served by the best ice cream parlor in town."` and leaving the rest of the text unchanged.

### Validation and tests

- `python build.py validate-data`: passed (`0.12s`, log `logs/build_20261220_123105_311731.log`).
- `python build.py test-pattern seed --test-target lib` (the `lib` target holds `src/bootstrap/load_tests.rs` and the unit seed tests): `37 passed, 0 failed, 598 skipped` (log `logs/build_20261220_123107_311771.log`).
- `python build.py --no-browser`: passed (`296` guardrail tests passed, `1293` integration tests across `lib`, `http`, `storage`, `bootstrap` passed, `2` LLM tests skipped, browser tier skipped; log `logs/build_20261220_123406_313081.log`).

### Outside check (probe server on port `3062`, fresh `db/chronicler_3062.db`)

Started a Game (`game_id=2`) in `the_pk_girl` with `jake_calloway` (`interactive_fiction`, `second`, `present`) on Scenario `an_evening_at_the_mall`, sent two Actions (`"I walk north into the mall entrance."` and `"I walk north into the center of the mall and sit down on the bench by the fountain."`), and ran `/options`.

First Narration of the Game:

> The tires of your motorcycle roll to a halt on pavement. As you switch off the engine, the hum decreases to a terminal choke that is replaced without interval by the sound of conversation and carefree laughter. Around you people are moving to and from an open double doorway up a ways to the north: the inviting entrance to Majesty Mall.
>
> It is relatively early in the evening; the air is cool but not cold, and the night is not yet dark. This is that time when friends are wont to meet together and pursue wholesome recreation in and around the grounds of the mall. Having an atmosphere conducive to pleasant joviality, Majesty Mall has always been a popular hangout, especially among the youth of Rittersburg City. Your particular reason for stopping in tonight is to sample again the ice cream served by the best ice cream parlor in town. You came alone, and you know nobody here.

Three generated Options (`GET /screen?parts=options-dock`):

1. `Introduce yourself to Cassie with a grin`
2. `Ask Laurie what she is watching for in the crowd`
3. `Offer to walk everyone over to the ice cream parlor`

Assessment: None of the three Options treats any woman at the mall as someone Jake already knows. Option 1 explicitly introduces Jake to Cassie. Option 2 refers to Laurie by name only after another character called `"Laurie!"` aloud in the scene and asks what she is watching for rather than treating her as an acquaintance. Option 3 is socially forward toward strangers, without treating them as people Jake already knows.
