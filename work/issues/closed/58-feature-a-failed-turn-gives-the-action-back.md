# A failed turn gives the Action back to the Action input

Type: feature
Source: the owner and the Game tab review, 2026-12-06 ([the Game tab review](../../_closed/game-management/assets/game-tab-review/report.md), P1-1).

## What the player sees (known, at `055aeb3c`)

The player sends a typed Action and the Narrator call fails. The Action stays in the story log as the last Message, with no Narration after it. The failure line ("The language model could not be reached.") names no remedy. The visible Retry asks the model to rewrite the player's own Action as a new Swipe (`docs/specs/swipe_new.md` Scenario 22.2), not to narrate. The only way to get the Narration is Send with an empty Action input, and nothing on screen says so.

## Proposal (owner, 2026-12-06)

A turn saves the Action only together with its Narration. When the Narrator fails, nothing is stored. The Action text goes back into the "Enter an action…" input, and the failure line says that the Action was not sent. The player sees exactly what Send will send, and can change it first.

This was chosen over keeping the Action and making Retry narrate (the SillyTavern way), because the screen then shows plainly what will be sent.

## Rewriting the player's own Action (owner, 2026-12-06)

The owner wants to keep the ability to have the model rewrite a typed Action. It stays, as a clearly named action of its own, not as the default Retry. Its name goes through `/domain-modeling`, and the `CONTEXT.md` entry for Retry changes with it.

## Questions for triage

- Save order (inferred, not read yet): the Job saves the Input before the Narrator call. Remove it on failure, or save it with the Narration? This touches the generation gate, so check with `/verify-gate`.
- A Stop during the Narration: the same as a failure (the text goes back)? Suggested: yes.
- A failure after `/impersonate`: the model wrote the Action; it can still go back into the input for the player to edit.
- A failure in an Autoplay run: no input to fill. The run stops and stores nothing for that Cycle?
- The input already holds new text: do not overwrite it.
- An empty Send means "continue". Does it still need a visible label (review P2-5)?

## Done when (draft)

- A failed or stopped Narration of a typed Action stores no Message, and puts the Action text back into the Action input unless the input holds new text.
- The failure line says the Action was not sent.
- The rewrite of a typed Action is a separate, named action, and Retry no longer offers it.
- `docs/specs/swipe_new.md`, the failure display spec, `CONTEXT.md` (Retry) and the gate model agree with the change.

## Comments

- 2026-12-12, closed: consolidated into [the turn-flow map](../../wayfinder-maps/turn-flow/map.md), ticket [Decide the turn lifecycle: atomic save, Stop and early Send](../../wayfinder-maps/turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md). The question and the "Done when" above carry over there.
