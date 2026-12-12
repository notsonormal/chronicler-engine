You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. The answer is an Impersonate Input: the narrator wrote it for the player, in the Persona's voice. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Opens by repeating the last line

Fault when: The Input starts by repeating or listing back what the Character just said.

Not a fault: A one-word answer to a question ("Yes.").

"The Character" is the one who spoke last in the last Narration of <earlier_messages>. When nobody speaks there, this is not a fault.
- Look at how the Input starts (its first sentence or two). Repeating in other words, or summing up what the Character said, counts.
- Using a name or an object both use for the same thing, inside a reply that moves on, is not a repeat.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string"}
