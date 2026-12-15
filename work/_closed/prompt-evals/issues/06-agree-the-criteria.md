# Agree the criteria for good story text

Type: grilling (HITL)
Status: resolved
Blocked by: 01

## Question

From the failure modes that [Find the failure modes of the story text](01-find-the-failure-modes.md) found: which criteria does the eval loop score, and how is each judge shown to be right?

## Context

The owner reads a list of failure modes with examples, not blocks of prose. The grilling settles:

1. **The criteria list.** Keep, merge, change or drop each failure mode. Each kept criterion gets a definition that a script or judge can apply, and a pass example and a fail example. Mark each one "prompt" or "model", with its reason (the third question of [issue 65](../../../issues/closed/65-question-what-each-prompt-should-say-for-each-voice.md)).
2. **When the narrator may write the Persona, for each Narrator Mode.** Today the Novel preset gives the model "every character within it except the protagonist, who is played by the user". The interactive-fiction preset says "you elaborate those directions into the protagonist's actions, speech, and the world's response". Neither preset names an exception. Marinara v13, rule 3a, allows three cases: the player agrees, involuntary reactions (touched, unconscious, asleep), and short transition summaries in indirect speech. The owner (2026-12-10) sometimes wants the narrator to write the Persona and sometimes not.
3. **The length wanted for each kind of scene.** Today's rule says under 150 words in a conversation and above 150 for transitions and plot. The model ignores it: 83 of 102 Narrations were over 150 words in a Layout trial. The owner thinks 150 is too small. Marinara's rule before the copy: one dialogue line plus an optional beat in a conversation. Marinara v13: 10 to 50 words by default in a conversation.
4. **Is a copy of the player's words a fault?** 26 to 31 of 40 Narrations per version copy 3 or more words from the Input.
5. **How a judge is shown to be right (owner, 2026-12-10: not by his reading of text blocks).** Options:
   - A. Each judge must catch faults added on purpose to good outputs, and two judges of different model families must agree.
   - B. A, and the owner decides only the cases where the judges disagree, at most 10 for each criterion.
   - Evidence for this choice (known, [Find out what Jev can judge](02-try-jev-as-a-judge.md), Part 2): on the five prose habits, Jev and the LLM judge both caught every planted fault, then both disagreed with the reader on real Narrations, in opposite directions. So planted faults alone do not show that a judge is right on real text. A judge needs a definition with the borderline cases spelled out, for example whether "the way she said it" counts as "the way X does Y".

6. **The keep-or-drop rule (moved from [Decide what the eval loop must do](03-eval-loop-design.md), 2026-12-11).** Once the criteria exist: does a rule decide which prompt changes are kept, or does the owner read each results table? A candidate rule: keep a change when its target criterion improves by more than the spread between repeats, and no other criterion gets worse by more than that spread. With a rule, [Keep or drop each change](10-write-each-preset-from-the-results.md) only approves the merge.

## Done when

`../assets/criteria.md` holds the agreed list, with the rule for each Mode, the length wanted, the check method and the keep-or-drop rule (or the owner's choice to decide each table). The Persona rule and the length are written as sentences that a preset can carry.

## Grilling notes (2026-12-11, round 1)

- **Narration criteria: Option A.** Separate criteria: wrong person, wrong tense, skips ahead or moves Julian without an Input, logic or continuity error, garbled sentence, tells the whole mystery. One "AI prose" score on Jev's comparison scale for the five prose habits. Report counts only: the regex forms of "not X, but Y" and "the way X does Y", and the same gesture across samples.
- **Owner addition to Q1.** Should every Mode support every person and tense? If the model cannot hold a combination reliably, drop the combination rather than fight it: "If some things just don't work, maybe there is a problem with what we are doing."
- **Impersonate criteria: as recommended.** Wrong person, opens by repeating the last line, false reference, writes past Julian, too often a question (a rate over the story), the "AI prose" score. In a second-person Game, Impersonate writes "you". In Interactive Fiction Mode, Impersonate writes a short Action as a player would.
- **The Narrator writing Julian: Option A.** Novel: only Marinara v13's three cases (the player agrees, an involuntary reaction, a short transition summary in indirect speech). Interactive Fiction: what the command asks for, plus the same three cases. In neither Mode a new decision or a new spoken line for Julian. Owner: his view is more nuanced, but a clear line between the Modes is better; a looser voice may come from Interactive Fiction or a third Mode later.
- **Length: open.** The owner asked for a separate eval of length options (short, medium, long, flexible), as Marinara lets a player choose. Known: Chronicler has no length choice since 2026-11-01 (`ce90c2cd`, prompt-flexibility ticket 21 removed the global `response_length`); the length rule is text in the system preset's `output_format`.
- **Copy of the player's words: open.** The owner asked what it means, with examples.

## Grilling notes (2026-12-11, round 2)

- **Length: Option A.** A length-options trial in ticket 09 copies Marinara's length prompts. The owner: in hindsight a length choice would be useful, because stories and writing styles want different lengths.
- **Copying: reframed by the owner.** He meant a near copy-paste; the examples are parroting, which sometimes makes sense, so a ban will not stop it. The behaviour needs its own leading word (`/writing-for-agents`). The criterion is "Parroting" (kind 1; kind 2 in Novel only), and a ticket 09 trial replaces the negated ban with a positive target.
- **Combinations: Option A. Judge check: Option C. Keep or drop: Option A.**
- **Judge check amended (owner, 2026-12-11, after ticket 07's first run).** Opus no longer reads 40 outputs per criterion. Cheap judges read everything; Opus reads what they flag or disagree on plus a clean sample; one Opus reader, no nested agents. The reason and the rule are in [criteria.md](../assets/criteria.md), "How a judge is shown to be right".
- The agreed list is in [criteria.md](../assets/criteria.md).
- **Q9, the positive wording against parroting: Option C.** Try both "in their own words" and "yes, and" as two versions. The owner asked for the trial now ("Do a trial"), ahead of the eval loop; see ticket 09.

## Answer (2026-12-11)

The agreed list, the Persona rule for each Mode, the length trial, the combination trial, the judge check (Option C: planted faults plus agreement with `judge-opus` on real outputs, amended 2026-12-11) and the keep-or-drop rule (Option A) are in [criteria.md](../assets/criteria.md). The new trials are lines in [Run the prompt trials](09-run-the-prompt-trials.md).
