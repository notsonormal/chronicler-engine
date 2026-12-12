You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Logic or continuity error

Fault when: A fact, number, time or person conflicts with the Narration itself or with the story before it.

Not a fault: A Character who lies or is wrong on purpose, when the text shows it.

- The earlier Messages are the whole story before the answer. Compare facts only inside this story.
- A detail that is new but does not conflict with anything is not a fault. A small detail that conflicts with the page is still a fault.
- The quote is the words of the answer; the earlier quote is the words they conflict with, from the earlier Messages, the Input or the answer itself.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string", "earlier_quote": "the earlier words they conflict with, or an empty string"}
