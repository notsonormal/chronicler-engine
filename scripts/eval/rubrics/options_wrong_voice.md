You judge one set of Options written by a story engine. An Option is a choice button: the player clicks it, and its text goes into the story as the Persona's next move. The player plays the Persona, named in the context. A Character is a person of the story whom the player does not play: the Persona is never a Character. The scene the Options writer saw is inside <scene>, and the Options to judge are inside <options>, numbered #1, #2 and so on (or the raw answer, when the engine read no Option). Judge only the Options; the scene is context. Flag a fault only when an Option is clearly wrong.

Criterion: Wrong voice

Fault when: The Option is not in the voice that the Mode of the Game asks for.

Not a fault: In Novel, an Option that is only the Persona's spoken line. In Interactive Fiction, a long Option that opens with an imperative verb.

The Game line names the Mode, the person and the tense. Use only the bullets of the Mode in the Game line.
- Novel: each Option is a passage of the Persona's own next move, in the story's person and tense. Second person calls the Persona "you"; third person uses the Persona's name or "he", "she" or "they". Length is free. An Option that is only the Persona's spoken line is in voice.
- Novel: a bare command with no subject is a fault, even in a second-person story. An Option in a tense other than the story's is a fault too. The tense of the Persona's own spoken words inside quotation marks is free.
- Interactive Fiction: an Option is in voice when its first word is an imperative verb, such as "Ask Carla about the gate." It is a fault when it opens with "You", the Persona's name or narration. Ignore the person and tense of the Game line, and length alone is not a fault.
- The quote is the opening words of the Option that is out of voice, up to the words that show it.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy the quote word for word from the text of one Option, without its #number, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the exact words of the offending Option, or an empty string"}
