# Run the prompt trials

Type: task (AFK)
Status: open
Blocked by: 04, 07, 08

## Question

Score each prompt version against the base prompt on every criterion, with the loop and the judges.

## Context

Each version changes one thing against the base. Run a version that builds on another after it. A new idea for a prompt change becomes a line in this list, not a new ticket.

- **Narrator style block.** The current block (inventory rows N48 to N53), a plain rewrite with no booster words and no phrase list, and Marinara v13's Output Format adapted (texts: `narrator-style-*.txt` in [issue 73's trial folder](../../../issues/assets/73-prompt-rule-inventory/trial/)). First score the 160 Narrations that issue 73 already has; add samples only where the spread is too large to decide.
- **Reasoning above "low".** The shipped default became `low` on 2026-12-11 (`7e3de527`), so the base runs at `low`. Try `reasoning_effort: medium` for the Narrations, through a new Connection in the narration slot (settings have separate narration, Quantifier, Impersonate and Options slots). Issue 73 measured a median of 122 reasoning tokens and at most 607, with no Narration cut off at 2048.
- **A description of user turns and assistant turns** (owner, 2026-12-10). Each call sends the system message, then each Narration as an `assistant` message and each Input as a `user` message. The presets never say what a user turn holds or which person it uses. In a second-person Game, both kinds of turn say "you". What the model's own turn may contain follows the Persona rule of ticket 06.
- **Impersonate: the answer becomes the player's next turn** (owner, 2026-12-10). Today: "You are writing the next message as the player character, {{user}}. You are not the narrator." Try, for example, "write as {{user}}, to be given to the player as the user turn". Naming the person in the closing `output_format` line fixed perspective drift in 10 of 10 samples (commit `0e484b5f`), so try the new sentence in that place too.
- **One word for each thing, with or without a short glossary** (owner, 2026-12-10). Today the presets say "the user", "the player", "the protagonist", "the player character" and `{{user}}` for the same people. Run after the turn description.
- **Without the "free will" line.** Both system presets open "You are an interactive fiction author with your own free will, intellect, and emotional intelligence." Keep the job description that follows.
- **The length rule of ticket 06**, scored by words for each scene kind.
- **A Quantifier line for places off the map**, if [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) asks for one. [Measure a Quantifier that asks Jev first](12-measure-a-quantifier-that-asks-jev-first.md) gives a first measure on the 80 cases. Watch the stay score (98 to 100 % today): a line that invites new places may turn stays into false moves.

For a version that targets a fault, first count how often the base prompt makes that fault on DeepSeek V4.1 Flash. If it is rare, report that and do not run the version.

## Done when

`../assets/trial-results.md` has, for each version, every criterion's score against the base, the spread between repeats, the cost, and the cut-off or failed calls.
