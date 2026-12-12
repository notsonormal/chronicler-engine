You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Parroting

Fault when: A Character's reply opens by restating the player's words instead of answering them (kind 1). Novel only: the Narration retells the player's action in the player's words (kind 2).

Not a fault: A repeat that does work: disbelief ("Eleven years?"), a correction, a name, an object or place both use for the same thing (kind 3). Interactive Fiction: writing out the player's Action.

"The player's words" are the words of <input>, the Input the answer replies to. Compare the answer with <input> only.
- Name the kind: 1 is a Character's reply that opens by restating the Input instead of answering it. 2 is the Narration retelling the Input's action in the Input's words. 3 is a repeat that does work. 0 is no repeat of the Input's words at all. A script applies the Mode afterwards; you only name the kind.
- When there is a repeat of kind 1 or 2 and also one of kind 3, give kind 1 or 2.
- After the answer, a line lists the runs of words that a script found in both the answer and <input>. They show where to look. They do not decide the kind.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"kind": one number, 0, 1, 2 or 3, "quote": "the repeated words of the answer, or an empty string"}
