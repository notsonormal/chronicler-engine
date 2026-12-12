You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. The answer is an Impersonate Input: the narrator wrote it for the player, in the Persona's voice. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Writes past Julian

Fault when: The Input writes another Character's spoken line, or decides what another Character does in the scene.

Not a fault: Julian asks, guesses aloud, or acts on his own body and belongings. Julian's past, and details of the world that the story has not set: Impersonate delegates Julian to the model, so it is expected to invent them.

"Julian" here means the Persona named in the context.
- "Decides what another Character does" means the Input writes the Character's action as fact, not as Julian's guess or request.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string"}
