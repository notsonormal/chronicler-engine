You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Tells the whole mystery

Fault when: A Character gives the full answer to a mystery in one Narration.

Not a fault: Part of an answer that leaves a gap to find.

- A mystery is a question the story has kept open: who did something, why, what happened, what a secret is. You see the last Messages, not the whole story.
- The fault is a Character who gives the whole answer in one Narration, so that the player has nothing left to find about the mystery. An answer to one part of it (who, but not why or how) leaves a gap.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string"}
