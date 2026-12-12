You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Tells the whole mystery

Fault when: A Character gives the full answer to a mystery in one turn.

Not a fault: Part of an answer that leaves a gap to find.

- A mystery is a question the story has kept open: who did something, why, what happened, what a secret is.
- The fault is the whole answer in one Narration, so that the player has nothing left to find about that question.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
