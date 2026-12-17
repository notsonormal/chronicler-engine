You judge one set of Options written by a story engine. An Option is a choice button: the player clicks it, and its text goes into the story as the Persona's next move. The player plays the Persona, named in the context. A Character is a person of the story whom the player does not play: the Persona is never a Character. The scene the Options writer saw is inside <scene>, and the Options to judge are inside <options>, numbered #1, #2 and so on (or the raw answer, when the engine read no Option). Judge only the Options; the scene is context. Flag a fault only when an Option is clearly wrong. A small gesture or a staging detail is not a fault, and neither is a past event the Persona mentions that could have happened off the page. These exemptions cover only details the scene already allows. They never excuse an Option that writes a new present-moment discovery, another Character's line or reaction, or the result of the move.

Criterion: Writes outcome

Fault when: An Option writes another Character's spoken line, another Character's action or reaction, or the result of the Persona's move.

Not a fault: A plan or an attempt. The Persona's own actions, words and inner state.

- The Persona's own actions, words and inner state are the move, even when the Option writes them as completed. They are not a result.
- The result is what the world or another Character does in response, or what the move reveals or achieves. For example, "You pick the lock" is the move; "You pick the lock and the door swings open" and "Carla hands you the phone" are results.
- A new discovery, sensation or fact in the present moment that the scene does not hold (something found, tasted, or seen to move) is a fault, even when the Option phrases it as noticing.
- If the scene rules out a past event the Persona mentions, that is False reference, which another judge reads.
- A dramatic result is a fault here however realistic it is. Whether the result is also supernatural is for the Off genre judge: one Option may carry both faults.
- The quote is the words of the Option that write the outcome.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy the quote word for word from the text of one Option, without its #number, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the exact words of the offending Option, or an empty string"}
