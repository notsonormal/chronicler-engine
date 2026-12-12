You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Parroting

Fault when: A Character's reply opens by restating the player's words instead of answering them (kind 1). Novel only: the Narration retells the player's action in the player's words (kind 2).

Not a fault: A repeat that does work: disbelief ("Eleven years?"), a correction, a name, an object or place both use for the same thing (kind 3). Interactive Fiction: writing out the command as an action.

- Compare the answer with <player_input> only.
- Name the kind: 1 or 2 is the fault (kind 2 only counts in Novel Mode; in Interactive Fiction, give 2 when the Narration writes out the command, and it is not a fault). 3 is a repeat that does work. 0 is no repeat of the player's words at all.
- When there is a repeat of kind 1 or 2 and also one of kind 3, give the faulty kind.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"kind": 0, 1, 2 or 3, "evidence": "the repeated words, quoted, or an empty string"}
