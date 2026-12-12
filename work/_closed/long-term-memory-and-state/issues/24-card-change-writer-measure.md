# Measure the card change writer on a stored story

Type: prototype (HITL)
Status: resolved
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

## Answer

**The owner's go (2026-12-05).** Build the card changes inside the memory writer's call, as recommended. The runs, their reports and the summary are in [the card change writer](../assets/card-change-writer/README.md), section "The paid runs (2026-12-05)".

**What the writer changed (known).** Two rounds of 3 runs for each candidate, 12 runs of 5 cuts of story A on `deepseek-v4.1-flash`. All 39 applied changes add or revise a relationship line toward Julian: Jezebel in 11 of 12 runs, Carla in 9, Gabriella in 5 of 6 joint runs and 0 of 6 separate runs, Louise in 4 and Lisette in 1. No run changed a role, a situation, a goal, a secret, a line between two Characters or Julian's own card. The runs used about 484,000 tokens.

**The joint call (known).** The memory writer's call can write the card changes too. Its memory entries passed every form check of ticket 16 in all 6 runs. It adds about 14,600 prompt tokens per run of 5 cuts, against about 36,000 for a separate call, and it wrote Gabriella's line, which the separate call never wrote.

**False and missed changes.** The owner marked no change false. I checked each line against the Messages it cites, and each one agrees. The crew found three faults:
- The lines also tell the events behind the stance, even with a rule against it in round 2. Carla's line grows a clause at each cut, to 83 words.
- Gabriella's line once said she "intends to charm and seduce him", which moves her secret goal into a text that is not secret.
- The writer never fixed a passage that turned false. Louise's "doesn't know a lot about Julian" stayed in all 12 runs, beside her new line toward him.

**The owner's two questions on the card (2026-12-05).**
- *Do lines between other Characters change too?* Yes, the design of ticket 07 covers how she stands toward each person. In these runs the writer changed none of them (known). Inferred: Julian takes part in every scene of story A, so few scenes change how two other Characters stand.
- *The cache.* A change lands at a history cut, where the memory block and the start of the history change anyway. Today the full cards of the Characters present sit after the history, in the last part, so a change there costs no cache. Once [the card structure build](../../../wayfinder-maps/character-and-persona-editor/issues/10-task-build-card-structure.md) puts the cards before the history, the cut's cache break starts at the changed card, at most a few thousand tokens earlier, once per cut (inferred from the layer order of `prompt_system.md`).

**The facts the build needs beyond ticket 07** (crew, shown to the owner and left as proposed):
- A change applies where its passage is, even when the writer names the wrong field. Round 1 lost Louise's goal this way.
- The writer rewrites a whole line to a set length instead of appending to it.
- Text from `secrets` stays out of the other fields.
- In the joint call, a refused card change fails only the changes. The memory entries of the same answer stay.
- A change shows only from the call that makes its cut, by the hold-back rule of the memory entries ([21](21-write-the-story-memory-after-the-response.md), Answer): it shows once its Message has left the history. So the cards before the history change only at a cut.
- The build's check trial reads the cards after each cut for these faults.

**Next.** [Build the card changes](../../../wayfinder-maps/character-and-persona-editor/issues/11-task-build-card-changes.md), after the card structure build.
