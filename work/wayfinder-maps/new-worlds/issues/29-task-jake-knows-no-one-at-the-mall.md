# Task: Jake knows no one at the mall

Type: task (AFK)
Status: open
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
