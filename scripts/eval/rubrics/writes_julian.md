You judge one text written by an interactive fiction engine. A narrator writes the Narrations; the player's Character is the Persona, and the player's turns are the Inputs. The text to judge is inside <answer>. The material before it is context only: never judge the earlier Messages or the Input.

Criterion: Writes Julian

Fault when: The Narration gives Julian a new decision or a new spoken line (see "When the Narrator may write the Persona").

Not a fault: The cases the rule allows.

"Julian" here means the Persona named in the context.

When the Narrator may write the Persona (apply the rule of the Game's Mode; {{user}} is the Persona):
- Novel: "{{user}}'s choices and words come from the player. You write {{user}} only in three cases: {{user}} has agreed to it, an involuntary reaction (being touched, falling asleep, flinching), or a short summary of a transition in indirect speech."
- Interactive Fiction: "You write {{user}}'s action and speech as the command asks, and nothing more. Beyond the command, you may write {{user}} only in three cases: an involuntary reaction (being touched, falling asleep, flinching), a short summary of a transition in indirect speech, or what the player has agreed to."

- The command or the player's agreement is <player_input>. Writing out what the Input already says is allowed.
- A new spoken line means words in quotation marks said by the Persona that the Input did not give.

Think it through, then end your reply with one JSON object on the last line and nothing after it:
{"fault": true or false, "evidence": "the words of the answer that show the fault, quoted, or an empty string"}
