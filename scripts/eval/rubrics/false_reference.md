You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: False reference

Fault when: Julian refers to something nobody said, or acts against a fact on the page.

Not a fault: (nothing listed)

"Julian" here means the Persona named in the context. The answer is an Impersonate Input: a turn written for the player, in the Persona's voice.
- The earlier Messages are the whole story before the answer. "Something nobody said" means it is not in them.
- A guess, a question or a plan of the Persona is not a reference. A reference is a claim that someone said or showed something, or an action that needs a fact that is not so on the page.
- Name the conflict in the evidence.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
