# Measure the card change writer on a stored story

Type: prototype (HITL)
Status: claimed
Blocked by: 07

## Question

Does a writer at each history cut make card changes that the owner accepts? Run the card change writer of [Decide what a card change of one Game holds and who writes it](07-card-change.md) over the cuts of story A, and give the owner the changes to read for a go or a no-go.

## Context

- **The design** (ticket 07, Answer). At each cut, the writer reads the Messages that leave and the current cards, and replaces a passage that is no longer true or adds a relationship line. It changes only who she is and where she stands, only from a scene she took part in, and names the passage it replaces word for word. The Persona card changes too.
- **The tool.** The memory test tool ([`memory_test.py`](../assets/memory_test.py)) already replays the cuts of the stored stories and runs the writer calls of a candidate. The card probe ([`card_probe.py`](../assets/card_probe.py)) holds the minimal cards of ticket 10 ([`card_probe_cards.json`](../assets/card_probe_cards.json)), with `secrets`.
- **What the memory test cannot do.** It scores one text block, so it cannot score a card change ([15](15-story-memory-size.md), Answer). The owner reads the changes, as in ticket 16.
- **Known cases to look for** ([the grilling prep](../assets/07-card-change-grilling.md), "Card text that goes stale in play"): Louise's goal "doesn't know a lot about {{user}}" and Julian's "has arrived at the Redmist Estate" are false by day 1.
- **The research.** Nobody has measured whether a model can tell a durable change from a passing detail. A false change costs more than a missed one (Marinara Engine's auditor prompt).
- **Paid calls.** The runs use the OpenCode Go key, so they need the owner's yes first.

## Output

An asset with the changes of each cut, the cards after the last cut, the failed calls and the cost. The answer says:

- the owner's go or no-go;
- whether the memory writer's call can also write the card changes, or a separate call is needed;
- the false and the missed changes the owner found;
- the facts a build ticket needs that ticket 07 does not already give.
