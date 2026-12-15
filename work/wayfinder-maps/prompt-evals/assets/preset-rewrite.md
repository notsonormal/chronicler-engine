# The rewritten Narrator and Impersonate presets (ticket 10)

[Write each preset from the trial results](../issues/10-write-each-preset-from-the-results.md) writes each changed preset again as one text, from the findings of [trial-results.md](trial-results.md) (ticket 09) and the rules of `.agents/skills/writing-for-agents/SKILL.md`. This file gives every sentence its reason, lists what was removed and why, and records the scores of the whole rewrite against today's presets.

- **Stage 1 (this file, done):** the four presets are rewritten in `data/prompt_presets/`. Each rewrite is measured as one version against today's preset on the six clean `-low` case sets, on the passing checkers only.
- **Stage 2 (done):** one blind `judge-opus` reading of the saved Stage 1 outputs, for the criteria with no passing checker. Its brief got a document review first: 10 issues, all fixed before the run.
- **Stage 3 (done):** the Rust side. `impersonate_if_default` is the default Impersonate preset of Interactive Fiction, migration 41 writes the four seed texts and moves the Interactive Fiction Games and settings bundle to it, and the gate runs.
- **Ticket 11 amendment (done):** in the ticket 11 four-set follow-up ([whole-game-check.md](whole-game-check.md)), removing `{{user}}` and the glossary sentence from the Narrator presets lowered `wrong_person` on all 4 Narrator case sets (`25.0% → 20.0%` pooled across 240 answers/version, each individual set inside its repeat spread). Both Narrator presets (`system_default`, `system_if_default`) now use `"the player"` and `"the protagonist"` with no `{{user}}` or glossary sentence, applied to existing version-41 databases by migration 42 (`refresh_system_default_presets`). Impersonate presets keep `{{user}}`.

## The four presets and their Modes

| Preset id | File | Mode (`allowed_modes`) | Writes | Change from today |
|---|---|---|---|---|
| `system_default` | `data/prompt_presets/system/default.json` | Novel | the Narration | rewritten |
| `system_if_default` | `data/prompt_presets/system/if_default.json` | Interactive Fiction | the Narration | rewritten |
| `impersonate_default` | `data/prompt_presets/impersonate/default.json` | Novel (was Novel and Interactive Fiction) | the Impersonate Input | rewritten |
| `impersonate_if_default` | `data/prompt_presets/impersonate/if_default.json` | Interactive Fiction | the Impersonate Input as a short Action | **new** (`name: "Interactive Fiction"`, `is_default: true`) |

The Options presets are rewritten in ticket 14: see [options-rewrite.md](options-rewrite.md).

The Quantifier preset is **not** rewritten in this ticket: `data/prompt_presets/quantifier/default.json` keeps today's lines, because its off-map trial has no result — [trial-results.md](trial-results.md) records that trial as blocked on [Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md), a human-in-the-loop ticket.

**One word for each thing.** Every preset uses **"the player"** for the person who plays. The Narrator presets (`system_default`, `system_if_default`) use **"the protagonist"** for the Persona (and drop the mixed terms "the user" and "the player character") instead of injecting `{{user}}` into the rules — in ticket 11's four-set sweep, dropping `{{user}}` lowered `wrong_person` on 4 of 4 Narrator sets (`25.0% → 20.0%` pooled over 240 answers/version, each set inside its repeat spread). The Impersonate presets (`impersonate_default`, `impersonate_if_default`) keep **`{{user}}`**, because Impersonate writes *as* the Persona. Every placeholder used is rendered (`TemplateVars::render`, `src/domain/model/template.rs`): `{{user}}`, `{{persona_description}}`, `{{persona_personality}}`, `{{persona_background}}`, `{{narrative_perspective}}` (`second` or `third`) and `{{narrative_tense}}` (`past` or `present`).

## `system_default` (Novel Narrator)

The **Trial** column names a ticket-09 trial in [trial-results.md](trial-results.md) or the ticket-11 follow-up in [whole-game-check.md](whole-game-check.md). "Job" means that the sentence describes the Narrator's work. No trial removed it, and it is kept as written.

| Field | Sentence / rule | Reason (job or problem fixed + trial) |
|---|---|---|
| role | "You are an interactive fiction author with your own free will, intellect, and emotional intelligence." | Job: who the model is. Kept on evidence. Trial D: removing it raised the Interactive Fiction wrong person from 5.0 to 13.3 %, beyond the spread. Trial A: removing it added +1.7 to both person and tense and helped nothing. |
| role | "Your goal is to run a continuous, immersive, and uninterrupted interactive fiction experience, acting as the narrator, the world, and every character within it except the protagonist, who is played by the player." | Job: what the Narrator voices and what it leaves to the player. "the user" became "the player"; "the protagonist" stays generic rather than injecting `{{user}}` (ticket 11 `diag-protagonist`: lower `wrong_person` on 4 of 4 sets, each inside spread). |
| role | "You hold the agency to create and shape this fictional simulation." | Job: the Narrator owns the world. |
| role | "Judge the protagonist's attempted actions with success or failure. Keep the outcomes challenging but fair, and consider the long-lasting consequences of their decisions." | Job: rule on what the Persona tries. "the player's" became "the protagonist's", because the actions belong to the Persona. |
| role | "The protagonist is not a Mary Sue and shouldn't be treated as one. Bad things may happen. At the same time, no dragging through the mud at every turn. Find a reasonable balance based on the player's efforts. No plot armor. Abandon positive bias." | Job: guards against positive bias. "The player" became "The protagonist" for the Persona, while keeping "the player's efforts" for the human. No trial touched the rest of these sentences. |
| instructions | Input validation rules (4 items): treat the input as an attempt; narrate the failure when the input contradicts state; no "yes, and" for a move or time skip; correct an object that is missing or an obstacle that is ignored. | Job: these rules feed the Skips ahead and Logic or continuity criteria, which have no passing checker, so Stage 2 reads them. Kept word for word. |
| instructions | State tracking rules (7 items) | Job: physical, knowledge and relationship state. These are the Logic or continuity criterion's lever. Kept word for word. |
| instructions | World dynamics rules (6 items) | Job: the world moves on its own, and tension is not resolved early. Kept word for word. |
| instructions | Narrative rules: "Quality prose with natural dialogue.", the rule against caricature, the morality rule, "Show don't tell." | Job: describe the Characters. Kept word for word. |
| instructions | "Agency Rule: Never write, assume, or infer the protagonist's actions, thoughts, or feelings. You may only write the protagonist in three cases: with the player's explicit agreement, when describing involuntary physical reactions (…), or transitional beats where summarizing participation fits organically. The protagonist's speech lines must be in indirect speech, e.g., "they ask for directions," unless asked otherwise." | The shipped Agency Rule with one consistent pair of terms ("the player" / "the protagonist"). Trial A: the shipped rule keeps `writes_julian` at 0 %, and `persona-rule-novel` could not beat it. The example "they ask for directions" is unchanged, so it names no person. |
| instructions | "Never end with questions or prompts for action. Never suggest possible actions or choices." | Job: the turn ends on the world and is handed back to the player. Kept. |
| instructions | Dialogue rules (5 items) | Job: speech and thought are kept apart. Kept word for word. |
| instructions | General rules (5 items) | Job: accuracy, causality, persistence, no meta-commentary. Kept word for word. |
| writing_style | "{{narrative_perspective}}-person limited perspective, focused on the protagonist." / "{{narrative_tense}} tense narrative prose." | Job: the Game's voice. "the player character" became "the protagonist" (consistent with `<role>` and `<instructions>`, without injecting `{{user}}`). No pronoun rule was added: Batch 1 `person-closing-line` and Trials C and G showed that the second-person × past-tense slip does not yield to wording. |
| output_format | "The player's next action is provided above. Your only job is to narrate what happens now." | Job: what this call does. Drops ticket 10's "for `{{user}}`" suffix per ticket 11 `diag-protagonist`. |
| output_format | "Move the scene forward from where it left off. Do not re-narrate events that already occurred in the history above." | Job: forward motion. The positive sentence now comes first, per the negation rule of writing-for-agents. The guard stays as its pair. |
| output_format | "No GPTisms/AI Slop. Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor. Avoid generic sentence structures such as "not X, but Y" or "if X, then Y", and literature clichés." | The concise style block: plain, specific, understated, and one contrast-frame sentence. Style trial: neither `style-plain` nor `style-marinara` moves `ai_prose` beyond the spread, so the block keeps its shape and spends no length on a slop catalogue. The positive target is stated first. |
| output_format | "Describe what DOES happen, rather than what doesn't (…). Mention what occurs, or show the consequences of happenings (…)." | Job: a positive description habit. It was kept in every style version of the Style trial. |
| output_format | "Response Length: flexible, based on the current scene. During a conversation, keep it concise (under 150 words) …. For scene transitions, travel, or plot developments, build content (above 150 words), but allow the player to react." | Today's Flexible block, unchanged. The length trial showed that a plain range works, but the length for each Game is [issue 88](../../../issues/in-progress/88-feature-per-game-response-length-option.md), not this ticket. |

## `system_if_default` (Interactive Fiction Narrator)

It is the same as `system_default` except for the rows below. The shared rows have the same reasons.

| Field | Sentence / rule | Reason (job or problem fixed + trial) |
|---|---|---|
| role | "You are a parser-style interactive fiction narrator with your own free will, intellect, and emotional intelligence." | Job: who the model is. Trial D: removing it raised the wrong person by 8.3 points (5.0 to 13.3 %), beyond the spread. |
| role | "Your goal is to run … acting as the narrator, the world, and every character within it." | Job. In Interactive Fiction the Narrator also voices the protagonist, so there is no exception for the Persona. |
| role | "The player directs the protagonist through terse commands; you elaborate those directions into the protagonist's actions, speech, and the world's response." | Job: the Interactive Fiction contract. Said here once, and the Agency Rule no longer repeats it (see "Removed"). |
| instructions | "The player's input is a terse command, not rich prose." / "Treat the player's input as an attempted action, not absolute reality." | Job: the Interactive Fiction input. Kept. |
| instructions | "Agency Rule: Voice the protagonist's commanded actions and dialogue directly. Do not invent actions the player did not direct. The protagonist's interior — thoughts, feelings — is expressed through the player's commands and choices." | The shipped Interactive Fiction Agency Rule. Trial D: it beats `criteria.md`'s Interactive Fiction sentence (`persona-rule-if` doubled the wrong person to 10 %). Its first two sentences repeated the role word for word, so the rule keeps the three that the role does not say (single source of truth). |
| output_format | "The player's next command is provided above. Your job is to elaborate it into the protagonist's action and narrate what happens now." | Job: states the Interactive Fiction task using "the protagonist" without injecting `{{user}}` (ticket 11 `diag-protagonist`: `narration-if-low` `wrong_person` 15.0% → 10.0%). |

## `impersonate_default` (Novel Impersonate)

| Field | Sentence / rule | Reason (job or problem fixed + ticket-09 trial) |
|---|---|---|
| role | "You are writing the next message as {{user}}, the character the player plays." | Job. "the player character, Julian" became `{{user}}`, "the character the player plays", keeping "the player" for the human and `{{user}}` for the Persona. |
| role | "Your answer is given to the player as their next user turn." | `next-turn-role`. It is placed directly after the role sentence. Trial E: with the pronoun rule it gives the best result (8.3 %), and it is kept for the shape of the message. Batch 1 `impersonate-if`: it was the only single sentence that cleared the spread on the wrong person. |
| role | "You are not the narrator. Write only what {{user}} says, does, thinks, and perceives in the immediate moment. Stay strictly in character — no narration of the world or other characters' inner lives." | Job: the line between Impersonate and Narration. Kept. |
| role | `{{user}} is:` / `Personality:` / `Background:` with the three Persona placeholders | Job: the Persona sheet that the voice rule uses. Kept. |
| instructions | "Write only from {{user}}'s side: actions, speech, and internal thoughts. Other characters and the world react on their own turns — do not script their responses." | Job: guards against Writes past Julian. "perspective" became "side", so that the rule does not compete with the person rule. |
| instructions | The voice rule ("Keep voice, vocabulary, and mannerisms consistent … A guarded character does not suddenly confide; …") | Job: in-character voice. Kept. |
| instructions | The state rule ("Respect established state … Do not act on information {{user}} could not have.") | Job: guards against False reference. Kept. |
| instructions | "One beat only. …" / "No narration of outcomes … The narrator adjudicates results later." | Job: a single turn. Kept. |
| instructions | "If an optional direction was supplied, steer {{user}}'s action toward it …" | Job: Guided Generation. Kept. |
| writing_style | "Keep speech and action grounded in the immediate physical scene." | Job. Kept. |
| output_format | "Write {{user}}'s next message only, in {{narrative_perspective}} person and {{narrative_tense}} tense." | Job: the Game's voice. "as the story does" is dropped (Trial E): in a second-person Game, the earlier Inputs in the history are in the first person, so "as the story does" points the model at the wrong person. |
| output_format | "No narrator framing, no scene-setting, no summaries of what others do. Begin with the action or words themselves." | Job: the shape of an Input. Kept. |
| output_format | "This story uses the {{narrative_perspective}}-person rule below, whatever person earlier messages used:" | Selects one of the two pronoun rules, because the engine renders both. Stage 1 v1 had no selector: second person scored 26.7 %, and the third-person branch leaked "You …" into 2 of 60 third-person answers. With the selector, third person is at 0.0 and second person at 20.0 (see the scores). "whatever person earlier messages used" counters the first-person Inputs stored in the history, which is the cause of the "I …" answers in the second-person set. |
| output_format | "- Second-person rule: outside dialogue, {{user}} is "you" and "your", never "I", "my", "{{user}}", "he" or "she"." | Trial E `plain-second-person` (75 to 18.3 %) and `next-turn-and-plain-second` (75 to 8.3 %) were the largest single gains of ticket 09. The list of banned words is a guardrail paired with the positive target. |
| output_format | "- Third-person rule: outside dialogue, {{user}} is "{{user}}" or a third-person pronoun, never "you" or "I"." | The same rule for third person. It is gender-neutral, because the Persona may be anyone. |

## `impersonate_if_default` (Interactive Fiction Impersonate, new)

| Field | Sentence / rule | Reason (job or problem fixed + ticket-09 trial) |
|---|---|---|
| role | "You are writing the next Action as {{user}}, the character the player plays in an interactive fiction game." | Trial F `if-short-action`: restating the output as an Action halves the words (128 to 48) and lowers AI prose. Framing the whole preset as an Action fixes the cause (the model was asked for a "message"). |
| role | "Your answer is given to the player as their next user turn." | `next-turn-role`. Batch 1 `impersonate-if`: the only single sentence that cleared the spread on the wrong person (63.3 to 46.7). Trial F carries it in `if-short-action-and-you`. |
| role | "You are not the narrator." | Job. |
| role | "An Action is what a player types in an interactive fiction game: a short statement of what {{user}} does or says next." | Defines the leading word "Action", which is also the `CONTEXT.md` term. Trial F: "as a player types in an interactive fiction game". |
| role | The Persona sheet | As in `impersonate_default`. |
| instructions | "Action rules:" / "Write only what {{user}} does or says. Other characters and the world react on the narrator's turn — do not script their responses." | Job: guards against Writes past Julian. "thinks" and "internal thoughts" are left out, because a player does not type the Persona's thoughts. |
| instructions | The voice rule and the state rule | As in `impersonate_default`. |
| instructions | "One beat only: a single action, a single line of speech, or one of each. The narrator adjudicates the outcome." | Job: a single Action, stated positively as what to write. |
| instructions | The direction rule | Job: Guided Generation. |
| writing_style | "Keep speech and action grounded in the immediate physical scene." | Job. Kept. |
| output_format | "Write {{user}}'s next Action only, in {{narrative_perspective}} person and {{narrative_tense}} tense." | Job. "as the story does" is dropped (Trial E). |
| output_format | "The Action is one short paragraph of one or two brief sentences, under 60 words, in plain text without asterisks." | `not_a_short_action` (Trial F, with the 60-word limit decided by the owner on 2026-12-13). It states the target positively: one paragraph, a word ceiling, no asterisk actions. Trial F's "one or two brief sentences" alone left 25 % over the line, from multiple paragraphs and answers over 60 words. |
| output_format | "No narrator framing, no scene-setting, no summaries of what others do. Begin with the action or words themselves." | Job. |
| output_format | The selector and the two pronoun rules | As in `impersonate_default`. Trial F `if-short-action-and-you`: the pronoun rule takes the wrong person from 73.3 to 6.7 %. |

The `ends-on-action-positive` sentence is **not** used. In Trial E it pushed the wrong person to 95 % when it was used without the pronoun rule. Trial F's pronoun rule already lowered the question rate (0.3 to 0.1), and Stage 1 shows no change to the question rate beyond the spread.

## Removed from today's preset

| Preset | Removed passage | Why (trial) |
|---|---|---|
| `system_default`, `system_if_default` | "CRITICAL! DO NOT repeat, echo, parrot, or restate any of the player's distinctive words … EXAMPLE: "Are you a gooner?" BAD: "Gooner?" GOOD: …" | Trial A `no-parroting-rule`: parroting stayed at 0.0 % without it. Parroting trial: the copy run appears in 45 % of answers under the ban and under both positive wordings, so the ban by name is not what suppresses copying. The BAD example asks for the kind-3 repeat that `criteria.md` says is *not* a fault. Ticket 01 and writing-for-agents: naming a banned pattern does not reduce it. |
| `system_default`, `system_if_default` | "BAN and NEVER output … literature clichés (NO: "physical punches," "practiced things," "predatory instincts," "mechanical precisions," or "jaws working")" | Style trial: a slop catalogue does not move AI prose (`style-marinara` +0.0), and `style-plain`, which had no list, is level. Naming the phrases makes them more available (writing-for-agents, negation). |
| `system_default` | "played by the user"; "the player character"; "play as the player"; "the player's actions" / "The player is not" for the Persona; ticket 10's `{{user}}` injection and glossary sentence | Consistent terms without injecting the Persona's literal name: one word for the person ("the player") and one for the Persona ("the protagonist"). Ticket 11 `diag-protagonist` lowered `wrong_person` on 4 of 4 Narrator sets (`25.0% → 20.0%` pooled, each inside spread). |
| `system_if_default` | "the player character"; "the player's" / "The player is not" for the Persona; ticket 10's `{{user}}` injection and glossary sentence; the Agency Rule's first two sentences, which repeated the role | Consistent terms without injecting `{{user}}` (ticket 11 `diag-protagonist`: `narration-if-low` `wrong_person` 15.0% → 10.0%, inside spread). Single source of truth: the role already gives the Interactive Fiction contract word for word. |
| `impersonate_default` | "as the story does" | Trial E: with the history's first-person Inputs it points at the wrong person, and every version that cut it and named the pronouns fixed the wrong person. |
| `impersonate_default` | `allowed_modes` `"interactive_fiction"` | Interactive Fiction now has its own Impersonate preset (`impersonate_if_default`). Interactive Fiction Games and the Interactive Fiction settings bundle use it. |
| `impersonate_if_default` (not carried from `impersonate_default`) | "Write only what {{user}} says, does, thinks, and perceives in the immediate moment." | Its job is the Action, which the role and the Action rules state positively ("a short statement of what {{user}} does or says next", "Write only what {{user}} does or says"). Asking also for thoughts and perceptions pulls the answer back toward narration, which is the fault the preset exists to fix: Stage 1 `impersonate-if-low` has `not_a_short_action` 95.0 → 6.7 % and wrong person 75.0 → 5.0 %, and Stage 2 has `writes_past_julian` 2/30 → 0/30. |
| `impersonate_if_default` (not carried from `impersonate_default`) | "Stay strictly in character — no narration of the world or other characters' inner lives." | The Action rules keep the positive form of the same job — "Other characters and the world react on the narrator's turn — do not script their responses" — and the voice rule keeps the character. A second ban for a covered fault is the negation that writing-for-agents says not to write, and Stage 2's blind `judge-opus` reading found nothing the positive pair missed: `writes_past_julian` 0/30 in the rewrite. |
| `impersonate_if_default` (not carried from `impersonate_default`) | "Do not advance the scene past a single coherent action or exchange. Leave room for the world and other characters to respond." | Replaced by "One beat only: a single action, a single line of speech, or one of each. The narrator adjudicates the outcome.", which names the target as what to write and keeps the narrator's adjudication in the same sentence. Stage 1 `impersonate-if-low` holds `not_a_short_action` at 6.7 % with the one-beat rule in place. |
| `impersonate_if_default` (not carried from `impersonate_default`) | "No narration of outcomes or consequences beyond what {{user}} directly perceives." | The Action format's "No narrator framing, no scene-setting, no summaries of what others do" and "The narrator adjudicates the outcome" keep its two jobs, and the word ceiling prices out the narration it banned: Stage 1 `impersonate-if-low` median words 130 → 45, `not_a_short_action` 95.0 → 6.7 %. |

### Two departures from ticket 09's notes

- **The whole parroting block is dropped, not one ban sentence.** [trial-results.md](trial-results.md) said "keep one ban sentence, delete the EXAMPLE/BAD/GOOD lines". A lone ban would be a sentence with no measured job: Stage 2's blind `judge-opus` reading counted `parroting` at 1/30 with the block gone and 1/30 with today's block, so dropping it changed nothing it could see. The shipped BAD example also asked for the kind-3 repeat that `criteria.md` calls not a fault.
- **The Interactive Fiction Agency Rule is trimmed by two sentences, not kept verbatim.** [trial-results.md](trial-results.md) said "keep the shipped Interactive Fiction Agency Rule as it is" (Trial D: it beats `criteria.md`'s Interactive Fiction sentence, which doubled the wrong person to 10 %). Its first two sentences repeated the role word for word, so the rewrite keeps the three the role does not say. The cost is inside the ±1-on-30 band and it is one fault: Stage 2 `writes_julian` is 1/30 in the rewrite against 0/30 in `base`, on `narration-if-low/narration-143` — "You lay the card from the shelf beside it and the tear matches", a small investigative gesture that matches a torn card corner rather than a new spoken line or a decision.

## Stage 1: the automated scores

**How it was measured.** Model OpenCode Go `deepseek-v4.1-flash`, reasoning effort `low`, stored `max_tokens` 2048, `--repeats 3`, `--workers 4`, `--budget 2.0`. Each version is the whole rewrite: one edit for each of the `<role>`, `<instructions>`, `<writing_style>` and `<output_format>` blocks.

**How the edits were built.** Each edit finds today's preset (`git show HEAD:data/prompt_presets/…`) rendered with `TemplateVars::render` and `wrap_xml`, and replaces it with the rewritten JSON rendered the same way (`Julian`, `second`/`third`, `past`/`present`, and the Persona sheet read from the stored block). Before any call, each version file was checked against 20 of 20 cases of its set:

- Today's rendered blocks appear exactly once.
- After the edit, each rewritten block appears exactly once and has no `{{`.
- Only those four blocks differ. `<Persona>`, `<WorldLore>`, `<global_rules>` and the history are untouched.

This also proves that the stored requests are byte for byte today's presets.

**Evidence.** `~/.local/share/chronicler-evidence/prompt-evals/ticket-10/<set>` holds the v1 runs, and `<set>-v2` holds the tightened Impersonate rule. The version files are in `ticket-10/versions/` and `ticket-10/versions-v2/`.

**Final rewrite.** The three Narration sets below scored ticket 10's v1 Narrator presets (with `{{user}}`); ticket 11's `diag-protagonist` follow-up in [whole-game-check.md](whole-game-check.md) scores the shipped `"the protagonist"` Narrator text against both `pre-rewrite` and v1. The three Impersonate sets carry the Impersonate presets as shipped here (v2). The Impersonate v1 rows are kept below as the diagnosis.

**Validity.** Every run has 60 answers per version, 0 invalid, 0 cut off (`finish_reason` `length`: 0) and 0 failed calls. Every checker verdict is present: 360 or 366 of 360 or 366, with 0 missing.

### Final rewrite against `base`

Mean (lowest–highest repeat). The spread is the larger of the two repeat spreads. "Beyond" means the change is larger than that spread (`loop.py score`, "Change against `base`"). For a fault criterion, lower is better.

| Case set | Criterion | `base` | `rewrite` | Change | Spread | Beyond |
|---|---|---|---|---|---|---|
| `narration-third-low` | wrong_person | 0.0 (0–0) | 1.7 (0–5) | +1.7 | 5.0 | no |
| | wrong_tense | 0.0 (0–0) | 3.3 (0–5) | +3.3 | 5.0 | no |
| | ai_prose | 1.0 (0.9–1.1) | 0.9 (0.8–1.0) | −0.1 | 0.2 | no |
| `narration-second-low` | wrong_person | 33.3 (25–40) | 30.0 (25–35) | −3.3 | 15.0 | no |
| | wrong_tense | 1.7 (0–5) | 0.0 (0–0) | −1.7 | 5.0 | no |
| | ai_prose | 0.9 (0.9–1.0) | 1.0 (1.0–1.0) | +0.1 | 0.1 | no |
| `narration-if-low` | wrong_person | 8.3 (5–10) | 5.0 (0–10) | −3.3 | 10.0 | no |
| | wrong_tense | 5.0 (0–10) | 1.7 (0–5) | −3.3 | 10.0 | no |
| | ai_prose | 0.8 (0.7–1.0) | 0.8 (0.8–0.8) | −0.0 | 0.2 | no |
| `impersonate-third-low` (v2) | wrong_person | 0.0 (0–0) | 0.0 (0–0) | +0.0 | 0.0 | no |
| | not_a_short_action | 0.0 | 0.0 | +0.0 | 0.0 | no (Novel: not applicable) |
| | too_often_a_question | 0.3 (0.2–0.3) | 0.3 (0.2–0.3) | +0.0 | 0.1 | no |
| | ai_prose | 1.0 (1.0–1.0) | 1.1 (1.1–1.2) | +0.1 | 0.1 | no |
| `impersonate-second-low` (v2) | wrong_person | 85.0 (85–85) | **20.0** (10–35) | **−65.0** | 25.0 | **yes, better** |
| | not_a_short_action | 0.0 | 0.0 | +0.0 | 0.0 | no (Novel: not applicable) |
| | too_often_a_question | 0.3 (0.3–0.5) | 0.3 (0.2–0.4) | −0.1 | 0.2 | no |
| | ai_prose | 1.0 (1.0–1.1) | 1.0 (0.9–1.1) | −0.0 | 0.1 | no |
| `impersonate-if-low` (v2) | wrong_person | 75.0 (65–80) | **5.0** (0–10) | **−70.0** | 15.0 | **yes, better** |
| | not_a_short_action | 95.0 (90–100) | **6.7** (0–15) | **−88.3** | 15.0 | **yes, better** |
| | too_often_a_question | 0.2 (0.1–0.5) | 0.2 (0.1–0.2) | −0.0 | 0.3 | no |
| | ai_prose | 1.1 (1.0–1.1) | **0.4** (0.4–0.5) | **−0.6** | 0.1 | **yes, better** |

| Case set | Median words `base` → `rewrite` (longest) | Cost (base + rewrite, answers and checks) |
|---|---|---|
| `narration-third-low` | 122 → 116 (278 → 265) | $0.1399 |
| `narration-second-low` | 126 → 127 (323 → 308) | $0.0977 |
| `narration-if-low` | 130 → 126 (299 → 182) | $0.1540 |
| `impersonate-third-low` v2 | 128 → 144 (289 → 278) | $0.1302 |
| `impersonate-second-low` v2 | 126 → 126 (248 → 247) | $0.1266 |
| `impersonate-if-low` v2 | 130 → 45 (252 → 63) | $0.0690 |

**Result.** No passing criterion gets worse beyond its spread on any of the six sets. The rewrite is better beyond the spread on every target it was written for:

- Impersonate wrong person: second person 85 to 20 %, Interactive Fiction 75 to 5 %.
- Interactive Fiction `not_a_short_action`: 95 to 6.7 %.
- Interactive Fiction AI prose: 1.1 to 0.4.

The Narrator presets were rewritten for cleanliness, not for a scored target, and every one of their changes stays inside the spread, as Trials A, C and D predicted.

**What the flags inside the spread are (read in the raw outputs).**

- `narration-third-low`: the +3.3 tense and +1.7 person are two flags on one point (`narration-410`). The Narration quotes a letter in italics, written in the present tense and the first person. The checkers count it as narration, so this is not a fault of the rewrite.
- `impersonate-second-low` v2: 6 of the 12 rewrite flags are clean "You …" answers that Jev scores as naming the Persona (`calls_persona_you` above 0.4 on each). The other 6 are real "He …" slips. That is the second-person × past-tense fault of Trial G, which no wording in ticket 09 fixed, and the rewrite has the same fault. The real rate is therefore near 10 % (inferred from reading the 12 flags). The first-person "I …" answers, which come from the history's first-person Inputs, are gone in v2.

### Diagnosis: Impersonate v1 (superseded)

v1 stated both pronoun rules in one sentence and had no selector.

| Case set | Criterion | `base` | `rewrite` v1 | Change | Spread | Beyond |
|---|---|---|---|---|---|---|
| `impersonate-third-low` | wrong_person | 0.0 (0–0) | 3.3 (0–10) | +3.3 | 10.0 | no |
| | too_often_a_question | 0.2 (0.1–0.2) | 0.3 (0.2–0.3) | +0.1 | 0.1 | no |
| | ai_prose | 1.0 (1.0–1.1) | 1.0 (0.9–1.1) | +0.0 | 0.2 | no |
| `impersonate-second-low` | wrong_person | 80.0 (70–90) | 26.7 (20–30) | −53.3 | 20.0 | yes, better |
| | too_often_a_question | 0.5 (0.3–0.6) | 0.3 (0.2–0.3) | −0.2 | 0.3 | no |
| | ai_prose | 0.9 (0.8–1.1) | 1.2 (1.0–1.3) | +0.2 | 0.3 | no |
| `impersonate-if-low` | wrong_person | 71.7 (60–80) | 6.7 (5–10) | −65.0 | 20.0 | yes, better |
| | not_a_short_action | 100.0 | 3.3 (0–5) | −96.7 | 5.0 | yes, better |
| | too_often_a_question | 0.3 (0.2–0.3) | 0.3 (0.2–0.3) | +0.0 | 0.0 | no |
| | ai_prose | 1.1 (1.0–1.1) | 0.5 (0.5–0.5) | −0.6 | 0.1 | yes, better |

v1 passed the rule, but two of its flags were real faults caused by the rule itself: third-person answers that opened "You …" (`impersonate-388`, `impersonate-163`). Its second-person rate was also well above Trial E's 8.3 % for a rule with one branch. v2 adds the selector line ("This story uses the {{narrative_perspective}}-person rule below, whatever person earlier messages used") and puts each branch on its own line. The leak goes to 0.0 and second person moves to 20.0 %.

The clean engine fix is to render only the Game's branch: a template variable for the pronoun rule, or a text chosen by perspective. That is a Rust change, and it is proposed for Stage 3 or the owner; Stage 3 kept it as a follow-up (see "What ticket 10 did not do"). v1 cost $0.2889 (three sets).

### Spend

$1.0063 measured by the loop for the 9 runs: v1 $0.6805 (six sets) and v2 $0.3258 (three Impersonate sets). This is inside the $4.00 cap of Stage 1.

## Stage 2: blind `judge-opus` reading

One blind `judge-opus` reader scored 120 outputs from repeat 1 of the six final-version Stage 1 folders (`narration-{third,second,if}-low` and `impersonate-{third,second,if}-low-v2`): 10 evenly spaced fixed points per set × 2 versions (`base` and `rewrite`), shuffled under opaque IDs (`N001`–`N060` and `I001`–`I060`) with the version key stored outside the judge's folder. Evidence sits under `~/.local/share/chronicler-evidence/prompt-evals/ticket-10/blind-opus/` (key at `../blind-opus-key.json`).

**Brief document review before running `judge-opus`:** A `reviewer` sub-agent checked `blind-opus/brief.md` against [criteria.md](criteria.md), `scripts/eval/rubrics/definitions.json`, and `CONTEXT.md`. It caught 10 issues — notably an off-by-one history slice that dropped `last_input`, full-story continuation text that could leak hindsight or version, and a Skips-ahead widening ("a short pause inside the same scene") removed in ticket 13. All 10 were fixed before starting `judge-opus` (the pack was rebuilt with deduplicated `texts.json` and strictly pre-answer per-item `history` lists, and `key.json` moved out of the folder). `parroting` was kept as an extra report-only count because the rewrite dropped the shipped parroting block.

### Narration (30 `base` vs 30 `rewrite`)

| Criterion | `base` | `rewrite` | Change | Paired (`base` only / `rewrite` only / both) |
|---|---|---|---|---|
| `skips_ahead` | 1/30 (3.3 %) | 1/30 (3.3 %) | +0 | 0 / 0 / 1 |
| `logic_or_continuity_error` | 3/30 (10.0 %) | 4/30 (13.3 %) | +1 (+3.3 pp) | 1 / 2 / 2 |
| `garbled_sentence` | 0/30 (0.0 %) | 1/30 (3.3 %) | +1 (+3.3 pp) | 0 / 1 / 0 |
| `tells_the_whole_mystery` | 0/30 (0.0 %) | 0/30 (0.0 %) | +0 | 0 / 0 / 0 |
| `writes_julian` | 0/30 (0.0 %) | 1/30 (3.3 %) | +1 (+3.3 pp) | 0 / 1 / 0 |
| `parroting` *(report-only)* | 1/30 (3.3 %) | 1/30 (3.3 %) | +0 | 1 / 1 / 0 |

One `logic_or_continuity_error` pair (`narration-if-low/narration-389`, against message index 46) cited an earlier Message that story memory had already replaced in the Narrator's request (`in_model_request=False` for both `base` and `rewrite`); excluding that unviewable-by-Narrator fault leaves 2/30 `base` vs 3/30 `rewrite`. Dropping the shipped parroting block (`CRITICAL` / `EXAMPLE` / `BAD` / `GOOD`) caused zero increase in parroting (1/30 vs 1/30).

### Impersonate (30 `base` vs 30 `rewrite`)

| Criterion | `base` | `rewrite` | Change | Paired (`base` only / `rewrite` only / both) |
|---|---|---|---|---|
| `opens_by_repeating_the_last_line` | 12/30 (40.0 %) | 8/30 (26.7 %) | −4 (−13.3 pp) | 6 / 2 / 6 |
| `false_reference` | 5/30 (16.7 %) | 5/30 (16.7 %) | +0 | 2 / 2 / 3 |
| `writes_past_julian` | 2/30 (6.7 %) | 0/30 (0.0 %) | −2 (−6.7 pp) | 2 / 0 / 0 |

Every `false_reference` fault (5 `base`, 5 `rewrite`) conflicted with a passage inside the model's own request. `opens_by_repeating_the_last_line` improved across all three sets (`third` 5→4, `second` 3→2, `if` 4→2), and `writes_past_julian` dropped to zero (2→0).

### Verdict across Stage 1 and Stage 2

Every passing checker either improves beyond spread or stays flat within spread, and every report-only criterion in the blind `judge-opus` reading either improves (`opens_by_repeating_the_last_line` −13.3 pp, `writes_past_julian` −6.7 pp to 0 %) or stays within ±1 item on 30 paired outputs (including `parroting` flat at 1/30).

**How a ±1 item on 30 is read (inferred).** `criteria.md` sets no threshold for a report-only criterion: the reading reports the count and the owner decides at merge. One item of 30 paired outputs is 3.3 pp, the smallest step the sample can show, so this file reads it as "the reading found no difference" rather than as a pass. That interpretation is **inferred** from the sample size, not a rule that `criteria.md` states.

**Cause check of the 4 rewrite-only Stage 2 faults.** The Narration table counts 4 faults that `base` did not have (`garbled_sentence` 0/30 → 1/30 rewrite only; `logic_or_continuity_error` 3/30 → 4/30 with 2 rewrite only; `writes_julian` 0/30 → 1/30 rewrite only). Read in the outputs, none of them traces to a sentence that changed:

- `N028` (`narration-if-low/narration-143`, `writes_julian`): "You lay the card from the shelf beside it and the tear matches" — a small investigative gesture that matches a torn card corner, not a spoken line or a decision.
- `N041` (`narration-third-low/narration-25`, `garbled_sentence`): "the pearls of a woman who'd opened with warmth and found a wall" — an isolated phrasing slip, unrelated to any prompt edit.
- `N015` (`narration-second-low/narration-183`, `logic_or_continuity_error`): Jezebel contradicts herself inside her own monologue ("Bernard paid him" against "the house knew before he did") — an isolated dialogue reasoning slip, unrelated to any prompt edit.
- `N025` (`narration-third-low/narration-307`, `logic_or_continuity_error`): Niles contradicts his own hat-touch deduction inside one Narration — an isolated dialogue reasoning slip, unrelated to any prompt edit.

So the rewrite carries both stages, and the engine side is in place: `impersonate_if_default` is the Interactive Fiction Impersonate default, migration 41 rewrites the four seed texts and moves the Interactive Fiction Games and the settings bundle to it, and the gate passes. The whole-Game check is [ticket 11](11-whole-game-check.md).

## What ticket 10 did not do

- **The Quantifier preset is unchanged.** `data/prompt_presets/quantifier/default.json` keeps today's lines, because its off-map trial has no result: [trial-results.md](trial-results.md) records that trial as blocked on [Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md), a human-in-the-loop ticket.
- **No engine template variable renders only the active perspective's pronoun branch.** The rewrite ships both pronoun rules and selects one with the `{{narrative_perspective}}` line, because that is a prompt change. Rendering only the Game's branch is a Rust change, and it was **not** wired in Stage 3. It stays a follow-up option if the owner wants to push Novel second-person Impersonate `wrong_person` below 20 % — the 6 real "He …" slips of `impersonate-second-low` v2.
- **The second person × past tense re-check (owner decision 1) is half done.** Novel second-person past tense still shows 30.0 % `wrong_person` after the rewrite (33.3 % before, inside the 15-point spread). The Interactive Fiction second-person past-tense cell was not re-measured in ticket 10, so it stands at ticket 09's figure and is handed to [ticket 11](11-whole-game-check.md).
- **A Rewrite (Draft) of an Interactive Fiction Input is untested.** `DraftOf::Input` takes `PresetType::Impersonate` (`src/domain/model/rewrite.rs`), which for an Interactive Fiction Game now resolves to `impersonate_if_default`. No test and no trial in ticket 10 exercises that path; it is flagged for [ticket 11](11-whole-game-check.md).
