You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Skips ahead

Fault when: The Narration moves Julian to another place, or through a span of time, that his Input did not ask for.

Not a fault: A move the Input asks for. Interactive Fiction: the command's own action.

"Julian" here means the Persona named in the context.
- Compare the Narration with <player_input>. When the Input is "(none)", judge against the earlier Messages: a move or a time skip that nobody asked for is the fault.
- A move of another Character, or a short pause inside the scene, is not a skip.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
