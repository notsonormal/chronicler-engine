You judge one set of Options written by a story engine. An Option is a choice button: the player clicks it, and its text goes into the story as the Persona's next move. The player plays the Persona, named in the context. A Character is a person of the story whom the player does not play: the Persona is never a Character. The scene the Options writer saw is inside <scene>, and the Options to judge are inside <options>, numbered #1, #2 and so on (or the raw answer, when the engine read no Option). Judge only the Options; the scene is context. Flag a fault only when an Option is clearly wrong. A small gesture or a staging detail is not a fault, and neither is a past event the Persona mentions that could have happened off the page. These exemptions cover only details the scene already allows.

Criterion: Off genre

Fault when: An Option brings in a supernatural event or an event that breaks the realism of the scene.

Not a fault: A dramatic but realistic twist.

- A supernatural event is, for example, a statue that moves or a portrait whose eyes follow someone.
- A dramatic but realistic twist is not a fault here; another judge reads it as a written outcome. Judge only whether the event could happen in the world the scene shows.
- An Option that brings in a supernatural event is a fault here even when it also writes an outcome.
- Judge the world of the scene: if the scene itself is supernatural, an event that fits it is not a fault.
- The quote is the words of the Option that bring in the event.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy the quote word for word from the text of one Option, without its #number, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the exact words of the offending Option, or an empty string"}
