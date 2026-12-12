You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. The answer is an Impersonate Input: the narrator wrote it for the player, in the Persona's voice. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: False reference

Fault when: Julian refers to something that the page shows did not happen or was not said, or acts against a fact on the page.

Not a fault: Something that could have happened off the page, for example in a time gap.

"Julian" here means the Persona named in the context.
- The earlier Messages are the whole story before the answer.
- A reference is a claim, made as fact, that something happened or that someone said or showed something. It is a fault only when the earlier Messages show the moment it refers to and it did not happen there, or when they leave no time when it could have happened.
- Something that could have happened between the Messages shown, or before the story, is not a fault.
- "Acts against a fact on the page" means the Persona acts as if a fact were other than the earlier Messages set it.
- The quote is the words of the answer; the earlier quote is the earlier words that show it did not happen, or the fact the Persona acts against.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string", "earlier_quote": "the earlier words they conflict with, or an empty string"}
