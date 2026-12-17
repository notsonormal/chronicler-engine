You judge one set of Options written by a story engine. An Option is a choice button: the player clicks it, and its text goes into the story as the Persona's next move. The player plays the Persona, named in the context. A Character is a person of the story whom the player does not play: the Persona is never a Character. The scene the Options writer saw is inside <scene>, and the Options to judge are inside <options>, numbered #1, #2 and so on (or the raw answer, when the engine read no Option). Judge only the Options; the scene is context. Flag a fault only when an Option is clearly wrong. A small gesture or a staging detail is not a fault, and neither is a past event the Persona mentions that could have happened off the page. These exemptions cover only details the scene already allows.

Criterion: False reference

Fault when: An Option refers to something that the scene shows did not happen or was not said, or acts against a fact in the scene.

Not a fault: Something that could have happened off the page, for example before the scene or in a time gap.

- A reference is a claim, made as fact, that something happened or that someone said or showed something. It is a fault only when the scene shows the moment it refers to and it did not happen there, or when the scene leaves no time when it could have happened.
- "Acts against a fact in the scene" means the Option treats a fact as other than the scene sets it, for example refusing what was already handed over, or answering a message the scene never held.
- The scene is the only record you have. A detail it does not mention is not a false reference by itself.
- The quote is the words of the Option that make the false reference.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy the quote word for word from the text of one Option, without its #number, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the exact words of the offending Option, or an empty string"}
