# Grilling: a card change from a Trigger

Type: grilling
Status: open
Blocked by: 16 (resolved)

## Question

When a Trigger fires, should it be able to add a sentence to a Character's card for this Game? If so, how does this card change look in the World data, the story, the prompt and the Trigger editor?

This ticket was named "author notes on a Trigger" until 2026-12-20. The owner rejected that name, because it is close to the Author's Note, which is the player's own lasting direction. A card change is the word `CONTEXT.md` already has for a lasting edit of a card in one Game.

## Context

- **Origin (ticket 16, owner, 2026-12-18).** Some facts about a Character change at a point in the story, and the story may not show them. For example, Cassie may be away when Laurie is taken, so the story does not show that she misses her sister. A secret that must not exist before a point in the story is the same case. The owner agreed with the idea and asked for its own ticket, because it is a large feature.
- **The idea, not decided.** A Trigger carries card changes. Each one names a Character, one card field (`scenario`, `secrets` or a relationship) and one sentence. When the Trigger fires, the engine stores it as a card change of this Game at that Message, with a new origin `author`. While that Message is in the history, the change shows at that point of the story. After the history cut it joins her card, as the writer's changes do. Such a change only adds a sentence. It never replaces one, because the author cannot know the card's text after the memory writer has changed it. A secret is a change of `secrets`, so it is in no prompt before its Trigger fires.
- **What exists (known, `chronicler-engine@20e92982`).**
  - Card changes: `src/domain/model/card_change.rs`. A change replaces an exact passage of `role`, `scenario`, `secrets` or one relationship line. Its origin is `Writer` or `Person`, and the `origin` column has a CHECK in storage (`src/adapters/driven/storage/utils/plumbing.rs`).
  - A Game reads the writer's changes of its active Swipes before the call's Message. A change waits until its source Message leaves the history (`CardChanges::shown_before`). A Retry writes its changes against the new Swipe.
  - The memory writer sees every card with the fields it may change, after earlier changes (`src/application/agents/memory/prompt.rs`).
  - A Trigger has a key, a condition, an optional narration, `loads`, `repeat`, and from ticket 14 `objective` and `after` (`src/domain/model/trigger.rs`).
- **Questions to settle.** Which fields such a change may name. How it shows in the story while its Message is in the history, and which calls see it (the narrator, Options, Impersonate, the Draft). What a repeating Trigger does with its card changes. Whether the memory writer may rewrite one. How a Scenario that lists fired Triggers applies their card changes. How the Trigger editor shows them, and what `scripts/validate_data.py` checks.
- Use `/lplan`. Words are from `CONTEXT.md`.

## Output

The decision under `## Answer`, and the build ticket it asks for.
