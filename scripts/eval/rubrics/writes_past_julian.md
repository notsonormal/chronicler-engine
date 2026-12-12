You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Writes past Julian

Fault when: The Input decides a world fact, writes another Character's action or line, or invents the Persona's past.

Not a fault: Julian asks, guesses aloud, or acts on his own body and belongings.

"Julian" here means the Persona named in the context. The answer is an Impersonate Input: a turn written for the player, in the Persona's voice.
- Another Character's action or line means the Input writes what someone else does or says, as fact.
- A world fact means the Input states, as fact, something about the world that the story has not set (for example what a document says).

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
