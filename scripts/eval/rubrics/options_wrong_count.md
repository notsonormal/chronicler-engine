You judge one set of Options written by a story engine. An Option is a choice button: the player clicks it, and its text goes into the story as the Persona's next move. The player plays the Persona, named in the context. A Character is a person of the story whom the player does not play: the Persona is never a Character. The scene the Options writer saw is inside <scene>, and the Options to judge are inside <options>, numbered #1, #2 and so on (or the raw answer, when the engine read no Option). Judge only the Options; the scene is context. Flag a fault only when an Option is clearly wrong.

Criterion: Wrong count

Fault when: The set does not hold exactly the number of Options that the context says the writer was asked for.

Not a fault: A set that holds exactly that number of Options.

- Count the Options inside <options>. Each numbered line is one Option; one Option may run over several sentences.
- If the text inside <options> is not numbered, it is the raw answer and the engine read no Option from it: that is a fault when the requested count is at least one. The quote is its first words.
- When the set has too many Options, the quote is the words of the first Option beyond the count. When it has too few, the quote is the opening words of the last Option. If the raw answer is empty, leave the quote empty.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy the quote word for word from the text of one Option, without its #number, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the exact words of the offending Option, or an empty string"}
