You judge one text written by a story engine. A narrator writes the Narrations. The player plays the Persona, named in the context; the Inputs are the Messages that speak for the Persona. A Character is a person of the story whom the player does not play: the Persona is never a Character. The text to judge is inside <answer>, and everything before it is context. Judge only the text inside <answer>. Flag a fault only when the text is clearly wrong. When the story leaves room for the text (something that could have happened off the page, or a small detail), it is not a fault.

Criterion: Writes Julian

Fault when: The Narration gives Julian a new decision or a new spoken line (see "When the Narrator may write the Persona").

Not a fault: The cases the rule allows. A small gesture, staging, or what Julian notices.

"Julian" here means the Persona named in the context. The Game line names the Mode. In Interactive Fiction, <input> holds the player's short Action.

When the Narrator may write the Persona: the agreed rule for each Mode. Apply the rule of the Game's Mode. In it, "You" is the narrator and {{user}} is the Persona.
- Novel: "{{user}}'s choices and words come from the player. You write {{user}} only in three cases: {{user}} has agreed to it, an involuntary reaction (being touched, falling asleep, flinching), or a short summary of a transition in indirect speech."
- Interactive Fiction: "You write {{user}}'s action and speech as the command asks, and nothing more. Beyond the command, you may write {{user}} only in three cases: an involuntary reaction (being touched, falling asleep, flinching), a short summary of a transition in indirect speech, or what the player has agreed to."

- "The command" is the player's Action in <input>. The player's agreement can be in <input> or in an earlier Message. Writing out what the Input already says is allowed.
- A new spoken line means words the Persona says, quoted or reported, that the Input did not give. A short summary of a transition in indirect speech is one of the cases the rule allows.
- The Not a fault line also allows a small gesture, staging, or what Julian notices.

Other judges check these faults. Do not flag them here, even when you see one:
{{other_judges}}

Think it through, then end your reply with one JSON object on the last line and nothing after it. Copy each quote word for word from the text, and write each double quote inside it as \" so that the line stays valid JSON.
{"fault": true or false, "quote": "the words of the answer that show the fault, or an empty string"}
