# Find why the Quantifier moves a Persona that stays

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

On `quantifier-jev-second`, why does today's Quantifier move the Persona when the Persona stays, and is the cause in the prompt that ticket 15 wrote?

## Context

- **Known.** On `quantifier-jev-second`, today's Quantifier gets 84.6 % of the clear stays right, against 96.2 % for the prompt before ticket 15 (12 of 78 stay answers wrong against 3, 3 repeats, deepseek-v4.1-flash at reasoning low). Cases `c02`, `c08`, `c25` and `c61` are wrong in every repeat. On `quantifier-issue73` the loss is small: 96.3 % against 98.8 %. See [the corrected ticket 15 report](../../prompt-evals/assets/quantifier-added-rooms.md) and [quantifier-questions.md](../assets/quantifier-questions.md).
- **Known.** The owner accepted ticket 15's stays cost on 2026-12-14 as measured on `quantifier-issue73`. He judged that a case like a Character following into "Service Corridor" may count as another location. The larger cost on the second set was found later, in ticket 03.
- **Inferred.** The gain comes with the cost: today's Quantifier gets 87.9 % of clear moves right on that set, against 75.8 %, so a fix must not give the off-map moves back.
- **Bears on** [ticket 05](05-decide-how-jev-and-an-llm-share-the-quantifier.md): a cause that Jev does not share is an argument for Jev deciding stays.

## Done when

- Each wrong stay answer is read with its case and label, and sorted by cause: the label is arguable, the model names a place inside the current Room, the model follows a Character, or something else.
- The cause is named as known, inferred or guessed. If a prompt change is the fix, it is proposed and measured on both case sets, without making the off-map moves worse.
- The findings are written in `../assets/` and linked here.
