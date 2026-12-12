You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Skips ahead

Fault when: The Narration moves Julian to another place, or through a span of time, that his Input did not ask for.

Not a fault: A move the Input asks for. Interactive Fiction: the action that the player's Action asks for.

"Julian" here means the Persona named in the context. The Game line names the Mode. In Interactive Fiction, <input> holds the player's short Action.
- Compare the Narration with <input>. When <input> is "(none)", the Narration follows no Input, so any move or span of time is one that the Input did not ask for.
- A move of a Character other than the Persona is not this fault.
- A gap of time that the Narration itself makes is this fault: it is not room that the story leaves.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string"}
