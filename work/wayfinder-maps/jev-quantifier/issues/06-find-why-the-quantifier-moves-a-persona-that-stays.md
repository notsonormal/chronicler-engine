# Find why the Quantifier moves a Persona that stays

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

On `quantifier-jev-second`, why does today's Quantifier move the Persona when the Persona stays, and is the cause in the prompt that ticket 15 wrote?

## Context

- **Known.** On `quantifier-jev-second`, today's Quantifier gets 84.6 % of the clear stays right, against 96.2 % for the prompt before ticket 15 (12 of 78 stay answers wrong against 3, 3 repeats, deepseek-v4.1-flash at reasoning low). Cases `c02`, `c08`, `c25` and `c61` are wrong in every repeat. On `quantifier-issue73` the loss is small: 96.3 % against 98.8 %. See [the corrected ticket 15 report](../../../_closed/prompt-evals/assets/quantifier-added-rooms.md) and [quantifier-questions.md](../assets/quantifier-questions.md).
- **Known.** The owner accepted ticket 15's stays cost on 2026-12-14 as measured on `quantifier-issue73`. He judged that a case like a Character following into "Service Corridor" may count as another location. The larger cost on the second set was found later, in ticket 03.
- **Inferred.** The gain comes with the cost: today's Quantifier gets 87.9 % of clear moves right on that set, against 75.8 %, so a fix must not give the off-map moves back.
- **Bears on** [ticket 05](05-decide-how-jev-and-an-llm-share-the-quantifier.md): a cause that Jev does not share is an argument for Jev deciding stays.

## Done when

- Each wrong stay answer is read with its case and label, and sorted by cause: the label is arguable, the model names a place inside the current Room, the model follows a Character, or something else.
- The cause is named as known, inferred or guessed. If a prompt change is the fix, it is proposed and measured on both case sets, without making the off-map moves worse.
- The findings are written in `../assets/` and linked here.

## Answer

Resolved. Report: [quantifier-stay-misses.md](../assets/quantifier-stay-misses.md). Cost in `list_cost`: $0.3592 (the reading of the wrong answers reused ticket 15's stored answers). Raw files: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-06/`.

- **9 of the 12 wrong stay answers are one family (known).** `c08`, `c25` and `c61` have a `<CurrentRoom>` that is not a map Room (`yellow_door`, `harbour_merchant_bank`, `chandler_loft`); the Narration steps inside or arrives, and the model names that place again. Base and today give the same reading ("entering" with the CurrentRoom's own id, 17 of 18 answers) and the scorer reads it as a stay; shipped writes it as plain words, which does not match the id.
- **Cause by case (known, quoted in the report).** `c02` (a) the label is arguable and base is wrong too (3 of 3); `c08` and `c61` (b) a place inside the current Room, a doorway crossed; `c25` (e) a CurrentRoom ahead of the story (inferred from `c60`, the Cycle before). No wrong answer follows a Character (c). `issue73`'s `c25` is (a), the label the owner already accepted.
- **The invitation is the "plain words" off-map bullet and the format line (inferred).** An unlisted CurrentRoom is "a place that is not one of the Rooms", so the model names it. The second set holds 8 such clear stays against 1 on `issue73`, which is why its stays loss is larger there.
- **One-sentence fix `stay1`, measured at 3 repeats on both sets: not worth shipping.** It fixes `c61` only; stays 88.5 % against 80.8 % and 84.6 % for shipped (inside the repeat spread, mostly single answers); off-map moves do not fall (63 of 63, 24 of 24).
- **Most of the loss is a property of the stored requests, not of today's engine (inferred, coordinator check 2026-12-15).** The cases were recorded before ticket 15. Today `orchestration.rs` lists added Rooms in `<available_rooms>` with their names (known, code), and an added Room takes the name the Quantifier wrote. In `c25` and `c61` the stored CurrentRoom is the old id, and shipped's answer differs from it only by a possessive "s": `name_key` gives "harbour merchants bank" against "harbour merchant bank" and "chandlers loft" against "chandler loft" (known). In today's engine the Room would carry the Quantifier's own name, so the same answer would match it and read as a stay. That covers 6 of the 9 answers. `c08` stays a real miss: the stored Room is a door, `yellow_door`.
- **Bears on ticket 05 (inferred).** The cause is a request property (the current place is not in `<available_rooms>`), not a model weakness Jev lacks, so it does not argue for Jev deciding stays. Not tested: a request that lists the current place.
