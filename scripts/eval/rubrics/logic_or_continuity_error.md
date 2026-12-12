You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Logic or continuity error

Fault when: A fact, number, time or person conflicts with the Narration itself or with the story before it.

Not a fault: A Character who lies or is wrong on purpose, when the text shows it.

- The earlier Messages are the whole story before the answer. Compare facts only inside this story.
- Name the conflict in the evidence: the words of the answer and the earlier words they conflict with.
- A detail that is new but does not conflict with anything is not a fault.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
