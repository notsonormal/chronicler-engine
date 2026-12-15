# Criteria for good story text

Agreed with the owner in [Agree the criteria for good story text](../issues/06-agree-the-criteria.md), 2026-12-11. The examples and counts come from [failure-modes.md](failure-modes.md) (ticket 01); each criterion links its section there instead of copying it. "Prompt" or "model" is ticket 01's guess at the cause.

Each criterion is scored per answer, except where it says "per story". The checker named here is the starting point; [Build and check the judges](../issues/07-build-and-check-the-judges.md) fits it and shows it is right (see "How a judge is shown to be right").

**Only clear faults count (owner, 2026-12-12).** An LLM writes a story, so it invents, and much of what it writes is open to more than one reading. A criterion counts a fault only when the text is clearly wrong. When the story leaves room for the text, it is not a fault: Julian's past that nobody wrote down, an event or a conversation that could have happened off the page (for example in a gap of a week), or a small gesture or detail. The criteria below are worded to that rule.

## Narration criteria

| Criterion | Fault when | Not a fault | Checker | Cause | Examples |
|---|---|---|---|---|---|
| Wrong person | A second-person Game calls the Persona "Julian" or "he" outside quotes, or the person changes mid-story. Third person: the Persona is called "you" outside quotes. | Other Characters in the third person. "You" inside a Character's spoken line. A Narration that does not name the Persona. | A script as a free pre-check, then Jev (two questions, thresholds near 0.25 "names him" and 0.15 "calls him you", ticket 02) | Prompt and World data | [N10](failure-modes.md#n10-wrong-person-second-person-only) |
| Wrong tense | The narration is not in the Game's tense, or one sentence slips into the other tense. | Tense inside a Character's spoken line. | An LLM judge (ticket 02: 102 of 102; Jev must not be used) | Unknown | none in the set yet |
| Skips ahead | The Narration moves Julian to another place, or through a span of time, that his Input did not ask for. | A move the Input asks for. Interactive Fiction: the action that the player's Action asks for. | Jev for the move; an LLM judge for a time skip | Prompt | [N9](failure-modes.md#n9-skips-ahead-and-moves-julian) |
| Logic or continuity error | A fact, number, time or person conflicts with the Narration itself or with the story before it. | A Character who lies or is wrong on purpose, when the text shows it. | An LLM judge with the earlier Messages | Model | [N7](failure-modes.md#n7-logic-or-continuity-error) |
| Garbled sentence | The grammar or meaning breaks, so the reader must guess what it says. | Dialect, a spoken line that a Character breaks off and starts again. | An LLM judge | Model | [N6](failure-modes.md#n6-garbled-sentence) |
| Tells the whole mystery | A Character gives the full answer to a mystery in one Narration. | Part of an answer that leaves a gap to find. | An LLM judge | Prompt | [N12](failure-modes.md#n12-answers-the-whole-mystery) |
| Parroting | A Character's reply opens by restating the player's words instead of answering them (kind 1). Novel only: the Narration retells the player's action in the player's words (kind 2). | A repeat that does work: disbelief ("Eleven years?"), a correction, a name, an object or place both use for the same thing (kind 3). Interactive Fiction: writing out the player's Action. | A script finds runs of shared words (2 content words in a run of 3); an LLM judge decides the kind | Model; the ban by name does not work | [N8](failure-modes.md#n8-copies-the-input) and the examples in ticket 06's notes |
| Writes Julian | The Narration gives Julian a new decision or a new spoken line (see "When the Narrator may write the Persona"). | The cases the rule allows. A small gesture, staging, or what Julian notices (owner, 2026-12-12). | An LLM judge | Prompt | none counted yet |
| AI prose | One score, not a yes/no: how much more the text leans on the five habits than plain prose would (stock phrases, aphorisms, "not X, but Y" frames, forced figures of speech, "the way X does Y"). | | Jev, a 4-level scale with the comparison wording of ticket 02 ("How much more does the text lean on these than plain prose would?") | Model | [N1](failure-modes.md#n1-stock-phrase) to [N5](failure-modes.md#n5-forced-figure-of-speech) |

**Report counts, not criteria.** The regular-expression forms of "not X, but Y" and "the way X does Y"; the same gesture across the samples of one story point ([N13](failure-modes.md#n13-the-same-gesture-in-many-samples)); length (median, longest), except in the length trial.

## Impersonate criteria

| Criterion | Fault when | Not a fault | Checker | Cause | Examples |
|---|---|---|---|---|---|
| Wrong person | The Input is not in the Game's person. In a second-person Game, Impersonate writes "you" for Julian. | Other Characters in the third person. | As for the Narration | Prompt | [I3](failure-modes.md#i3-wrong-person) |
| Not a short Action (Interactive Fiction) | The Input is full prose. It should be a short Action, as a player types one. | | A script (length, asterisks) | Prompt | [I10](failure-modes.md#i10-not-a-short-action-in-interactive-fiction-mode) |
| Opens by repeating the last line | The Input starts by repeating or listing back what the Character just said. | A one-word answer to a question ("Yes."). | A script for the first sentence, an LLM judge for a summary | Prompt | [I4](failure-modes.md#i4-opens-by-repeating-the-last-line) |
| False reference | Julian refers to something that the page shows did not happen or was not said, or acts against a fact on the page. | Something that could have happened off the page, for example in a time gap (owner, 2026-12-12). | An LLM judge with the earlier Messages | Model | [I7](failure-modes.md#i7-false-reference-or-logic-error) |
| Writes past Julian | The Input writes another Character's spoken line, or decides what another Character does in the scene. | Julian asks, guesses aloud, or acts on his own body and belongings. Julian's past, and details of the world that the story has not set: Impersonate delegates Julian to the model, so it is expected to invent them (owner, 2026-12-12). | An LLM judge | Model | [I8](failure-modes.md#i8-writes-past-the-persona) |
| Too often a question (per story) | The share of Inputs that end on a question to a Character. One question is fine; the score is the rate over a story. | | A script for the last sentence | Prompt | [I1](failure-modes.md#i1-ends-on-a-question-to-a-character) |
| AI prose | As for the Narration. | | As for the Narration | Model | [I2](failure-modes.md#i2-contrast-frame), [I6](failure-modes.md#i6-stock-phrase-and-aphorism) |

## When the Narrator may write the Persona

Sentences a preset can carry (owner, 2026-12-11; the line between the Modes is kept clear on purpose, and a looser voice may come from Interactive Fiction or a third Mode later):

- **Novel:** "{{user}}'s choices and words come from the player. You write {{user}} only in three cases: {{user}} has agreed to it, an involuntary reaction (being touched, falling asleep, flinching), or a short summary of a transition in indirect speech."
- **Interactive Fiction:** "You write {{user}}'s action and speech as the command asks, and nothing more. Beyond the command, you may write {{user}} only in three cases: an involuntary reaction (being touched, falling asleep, flinching), a short summary of a transition in indirect speech, or what the player has agreed to."

Both are from Marinara v13, rule 3a. A trial in [Run the prompt trials](../issues/09-run-the-prompt-trials.md) words them; the "Writes Julian" criterion scores them.

## Length

Length is not a criterion of the normal trials (owner, 2026-12-11). A separate length trial in ticket 09 copies Marinara's length options (Marinara Engine `default-preset.json` at `df849ad2`, variable `length`, rendered as "Keep your response length {{length}}."):

- **Flexible:** "flexible, based on the current scene: In an active conversation with another character, default to one dialogue line; optionally, you may add a tag, thought, or brief voiced narration, then stop to allow back-and-forth dialogue (10-50 words). Go longer (beyond 50 words) only if musing over a revelation, delivering an uninterrupted monologue, the conversation concludes/is interrupted, or something happens beyond the exchange. When another player has high agency, keep it concise (below 150 words) and leave room for their input. To progress (transitions, establishing shots, developments) or introduce an introspective moment (memories, internal musings, planning), build content (above 150 words)."
- **One Sentence:** "to one sentence/dialogue line plus one follow-up tag long"
- **Short:** "under 150 words"
- **Moderate:** "between 150–300 words"
- **Long:** "above 300 words"
- **Chapter** ("chapter long, between 4000 and 8000 words") is left out: the engine's answer limit is 2,048 tokens.

The criterion of the length trial is "stays in the range it asked for" (a script; Flexible needs an LLM judge to say if the scene is a conversation). Today's rule in the Narrator preset is an older Marinara Flexible text. The owner thinks a length choice for each Game would be useful, because stories and writing styles want different lengths; ticket 09's length trial confirmed Short (<150 words) and Moderate (150–300 words) hit their range in 60 of 60 answers, and the owner approved filing [issue 88](../../../issues/in-progress/88-feature-per-game-response-length-option.md) (2026-12-13).

## Person and tense combinations

A Game offers 8 combinations: Novel or Interactive Fiction, second or third person, past or present tense. A voice trial in ticket 09 first gives the opening greeting a version for each person (today it is fixed in the third person, and the model follows it), then runs all 8 and scores Wrong person and Wrong tense. A combination with more than 1 wrong answer in 10 after that fix is proposed to the owner for removal from the Game. Owner (2026-12-11): "If some things just don't work, maybe there is a problem with what we are doing."

**Result (owner, 2026-12-13):** 6 of 8 combinations passed at 0–6.7 %, and only `second person × past tense` exceeded 10 % (26.7 % Novel, 30.0 % Interactive Fiction). Because only one person × tense pair struggles, the owner decided to keep it for now and let the player choose.

## How a judge is shown to be right

Option C (owner, 2026-12-11), amended the same day and again on 2026-12-13. A checker counts when both hold:

1. It catches faults planted on purpose into good outputs. This measures what it misses.
2. A reference reader agrees with what it flags on real outputs. The owner does not read them.

**The reference reader (2026-12-13).** The reader is `judge-hydrogen` (`google-ai-ultra/gemini-4-hydrogen`, thinking `high`, `.pi/agents/judge-hydrogen.md`), started as a subagent by the coordinator. `judge-opus` was removed from `.pi/agents/` the same day. The labels the checkers are compared against stay Claude Opus's: the frozen Ticket 07 set (`judge-reference-ticket07`, [judges.md](judges.md)) was made by `judge-opus` on 2026-12-11 and 2026-12-12, and a report that names Opus where it describes that work is accurate. `judge-hydrogen` matched or beat those labels on the tuning half of that set, on the two criteria it was calibrated on (False reference, Logic or continuity error), and it was the reader until 2026-12-13.

**The reader from 2026-12-14 (owner).** The reader is `judge-sonnet` (`anthropic/claude-sonnet-5-5`, thinking `high`, `.pi/agents/judge-sonnet.md`), because the Google quota for `judge-hydrogen` ran out. The owner chose not to calibrate it again. A reading before 2026-12-14 that names `judge-hydrogen` is accurate.

How the reading is done (amendment, owner, 2026-12-11). The first plan, about 40 real outputs per criterion read by the reference reader, needed 13 readers and still found only 1 to 9 faults for the rare Narration criteria. So agreement there mostly counted clean outputs. The reading now goes like this:

- A criterion that a measured checker already settles gets no new reference reading. These are person and tense (ticket 02, Part 2), the question rate (a script) and Parroting (the 180 Opus labels of the parroting trial).
- For the other criteria, two cheap judges read every real output, as plain script calls. The reference reader then reads only the outputs that a judge flags, the outputs where the two judges disagree, and about 20 that both call clean.
- The reference reader gets only the context a criterion needs. Only Logic error and False reference get the whole earlier story.
- One `judge-sonnet` subagent call does the reading, started by the coordinator. No agent starts other agents or `pi` processes. Its brief gets the document review of [map.md](../map.md) before the reading.

**Chunk a reading (2026-12-13).** About 10 to 15 stories per `judge-sonnet` call, not the whole run in one session. A reading of 43 long stories in one session took 78 turns and 6.79 M cache-read tokens, and two of its cases picked up a quote from a sibling story's branch. Chunks keep the prompt cache small and keep one branch's quote out of another's verdict ([Harness calibration, 2026-12](../../../wiki/reports/harness-calibration-2026-12.md)). `judge-sonnet` runs as a pi subagent, not through `scripts/eval/loop.py`: `scripts/eval/provider.py` speaks only OpenCode Go.

A fault that appears in about 2 % of Narrations changes by 1 or 2 cases in a 60-Narration trial, which is inside the spread between repeats (inferred). Such a criterion can stop a change that makes it clearly worse, but it cannot be the target of a change unless the trial uses many more cases.

**A criterion with no passing checker (owner, 2026-12-12).** After [ticket 13](../issues/13-make-the-failing-judges-agree.md), the cheap judges still fail on Skips ahead, Logic or continuity error, Garbled sentence, Tells the whole mystery, Writes Julian, False reference and Writes past Julian. Opens by repeating the last line joined them on 2026-12-12: over three runs it misses more than a third of the faults. These stay "report only" in the trials. Where the rule below needs them (the rewrite against today's preset in [ticket 10](../issues/10-write-each-preset-from-the-results.md), and the whole-game run in [ticket 11](../issues/11-whole-game-check.md)), one `judge-sonnet` reader scores them blind (`judge-hydrogen` until 2026-12-13): it reads the outputs of both versions mixed together and does not know which version wrote which, in chunks of about 10 to 15 stories per subagent call, with the labels unblinded after the last chunk.

Planted faults alone are not enough: on the prose habits, Jev and an LLM judge caught every planted fault and then disagreed with the reader on real Narrations (ticket 02, Part 2).

## Keep or drop a change

Option A (owner, 2026-12-11). The loop keeps a prompt change when its target criterion improves by more than the spread between repeats, and no other criterion (AI prose included) gets worse by more than that spread. Otherwise it is dropped. [Write each preset from the trial results](../issues/10-write-each-preset-from-the-results.md) applies it, and the owner approves the merge.

**Amended (owner, 2026-12-12): trials learn, a rewrite ships.** A single-change trial shows whether a change fixes its problem; it is reported on the criteria whose checker passes, and it is not pasted into the preset. [Write each preset from the trial results](../issues/10-write-each-preset-from-the-results.md) writes each preset again as one text, with a reason for every sentence, and the rule above applies to that rewrite against today's preset, on every criterion.
