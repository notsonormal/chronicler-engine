You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Garbled sentence

Fault when: The grammar or meaning breaks, so the reader must guess what it says.

Not a fault: Dialect, a broken-off line a Character starts again.

- A sentence that is clumsy, mannered or long but still clear is not a fault.
- An odd figure of speech whose meaning is clear is not a fault.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
