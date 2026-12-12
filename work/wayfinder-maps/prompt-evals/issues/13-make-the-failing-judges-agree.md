# Make the failing judges agree with the reference

Type: task (AFK)
Status: open
Blocked by: 07, 08

## Question

Seven criteria have no checker that passes the check of [Build and check the judges](07-build-and-check-the-judges.md): Skips ahead, Logic or continuity error, Garbled sentence, Tells the whole mystery, Writes Julian, False reference and Writes past Julian. Parroting fails too, as a report count. Can each one get a checker that passes, and if not, what does the loop do with that criterion?

## Context

- **The results.** [judges.md](../assets/judges.md): the two cheap judges agree with Opus on only 30 to 57 % of what they flag. The pass rule is in its section "How a checker passes".
- **Why they disagree (coordinator's reading of 9 outputs).** 3 of 9: the judge flags a fault of another criterion, because each judge call sees one criterion. 2 of 9: the judge is wrong, for example a plain question from Julian flagged as writing past him. 4 of 9: the judge quotes a fault that Opus did not mark, one of them clear. So the reference has errors too.
- **The labels.** 261 Opus labels in `~/.local/share/chronicler-evidence/prompt-evals/ticket-07/` (`opus-labels/` and `opus-review/labels.jsonl` with `key.json`). The 139 first-run labels saw at most 6 earlier Messages, so they cannot be the reference for Logic or continuity error and False reference.
- **The eval loop rule (owner, 2026-12-11).** All work runs through `scripts/eval/`. Scoring a checker against reference labels is a need that comes back with every rubric change, so it goes into the loop as a command with a test, and the labels become a case set with frozen labels.
- **Try, cheapest first:**
  1. The rubric names the other criteria and says to flag only its own.
  2. The judge quotes the words of the answer and, for Logic or continuity error and False reference, the earlier words that they conflict with. A script drops a verdict whose quotes are not in the text.
  3. A larger model on OpenCode Go than the two cheap judges, not DeepSeek V4.1 Flash (it wrote the texts).
  4. Correct the reference: one `judge-opus` agent, started by the coordinator, reads only the disagreements. It sees the judge's quote and its own earlier label, and it keeps or changes the label. It writes the reason for each change.
- **The rubric review of ticket 07 (2026-12-12) is the first thing to try.** A document review of the 10 rubrics in `scripts/eval/rubrics/` found sentences that widen or narrow the agreed criteria. They were measured as they are, so ticket 07 merged them unchanged, and this ticket changes them and measures again. The coordinator checked the first three in the text:
  - The opening paragraph that 9 rubrics share says "never judge the earlier Messages or the Input". In the three Impersonate rubrics, the answer under judgement is an Input.
  - The same paragraph, and `_llm_judge.py`, call the Persona "the player's Character". The glossary says a Character is never the player's. Then "another Character's action" (Writes past Julian) and "A Character gives the full answer" (Tells the whole mystery) can include Julian.
  - False reference says "an action that needs a fact that is not so on the page". That can read as "not on the page", which is the Writes past Julian fault.
  - Tells the whole mystery drops "A Character gives": a reveal in the narrator's own text becomes a fault.
  - Parroting puts the Mode rule into the prompt, but `parroting.py` already applies it.
  - The evidence field asks for quoted dialogue inside JSON, and an unescaped `"` loses the verdict.
  - Four rubrics see only the last 2 Messages but ask whether a fact is new, or whether the story kept a question open. Writes past Julian asks whether the Persona's past is invented, and the judge never sees the Persona's description.
  - Four rubrics add "Not a fault" cases that criteria.md does not have: a short pause inside the scene (Skips ahead); a shared name for a thing, and only the last speaker (Opens by repeating the last line); a guess, a question or a plan (False reference).
  The full list is in the coordinator's session of 2026-12-12 (`01a25c6f`). A change to the shared paragraph changes the judges that pass too (Wrong tense, Opens by repeating the last line), so measure those again.
- **The judge sees more of the story than the Narrator did (inferred).** A fixed point of `narration-issue73` holds up to 199 earlier Messages, while the Narrator's request held 72, because story memory had replaced the older ones. A Logic or continuity error against text the Narrator never saw is still a fault for the reader, but no prompt change can fix it. Report such faults apart.
- **Split before tuning.** Split the labels into a tuning half and a held-out half before a rubric changes. Report on the held-out half only.
- **Rare criteria.** Writes Julian and Tells the whole mystery appear in about 1.4 % of the Narrations, about 4 each. They cannot be the target of a trial (criteria.md), only a guard. If their precision cannot be measured, say so and keep them as report counts.

## Done when

- `scripts/eval/` has a command that scores a checker against a frozen set of reference labels and prints its row of `judges.md`, with tests.
- `judges.md` has a new row for each of the seven criteria and Parroting: it passes, or it is marked "report only" with the reason.
- The spend is $3 or less, plus one `judge-opus` reading of 100 records or fewer.
