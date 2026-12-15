# The rewritten Options presets (ticket 14)

[Fix Options presets and settle system-preset duplication](../issues/14-options-preset-and-system-deduplication.md) splits the Options default by Mode and rewrites each Options preset as one text. This file gives every sentence its reason and records the measurements. The Narrator and Impersonate presets are in [preset-rewrite.md](preset-rewrite.md).

- **Stage 1 (done):** three 10-Cycle Autoplay captures with `options_always_on: true` on `deepseek-v4.1-flash`, reasoning low: Novel third person, Novel second person and Interactive Fiction ($0.055). Evidence: `~/.local/share/chronicler-evidence/prompt-evals/ticket-14/capture/`.
- **Stage 2 (done):** the eval harness reads Options (`loop.py cases from-pack --kinds options`, the script checkers `options_format` and `options_short_action`). Five versions ran at 3 repeats on the frozen case sets `options-third-low`, `options-second-low` and `options-if-low` (435 answers, $0.12). One blind Opus reading compared today's preset with the tagged rewrite. Evidence: `.../ticket-14/stage2/` and `.../ticket-14/blind-opus/`.
- **Stage 3 (done):** the Options slot is per Mode in `ModePresetBundle`, and migration 43 (`split_options_presets_by_mode`) refreshes `options_default`, adds `options_if_default`, moves the settings-level Options default into both bundles and moves Interactive Fiction Games off `options_default`.

## The three presets and their Modes

| Preset id | File | Mode (`allowed_modes`) | An Option is | Change |
|---|---|---|---|---|
| `options_default` | `data/prompt_presets/options/default.json` | Novel (was both) | an in-voice passage of the protagonist's next move | rewritten |
| `options_if_default` | `data/prompt_presets/options/if_default.json` | Interactive Fiction | a short command for the Narrator to carry out | **new** |
| `options_roadway_domains` | `data/prompt_presets/options/roadway_domains.json` | both | a one-line command from one of ten domains | rewritten, still `is_default: false` |

**What an Option is (owner, 2026-12-14).** In Interactive Fiction the player plays by commands and the Narrator does the work, so an Option is a bare command. In Novel mode the Option fills in what the protagonist says and does, so it is less prescriptive and has no length rule (Fallout 1/2 dialogue choices rather than Fallout 3 summaries). The Novel Options came out at a median of about 51 words and a longest of 108; the Interactive Fiction ones at a median of 11.

**Output format.** All three seeds were measured with `<suggestion>` tags and with a numbered list. Both came out clean once the prompt stopped contradicting itself (tags 0 faults in 87 answers, numbered 1: four Options instead of three). The two default presets keep tags, because `parse_options` reads a numbered Option only from one line (`^\s*\d+[.)]\s+(.+?)\s*$`) and a Novel Option with a spoken line can run over more than one. `options_roadway_domains` keeps its numbered list, because its Options are one line each.

## Problems of today's preset (Stage 1, 31 captured calls)

- It asked for `{{option_count}}` Options, then listed five behaviours, so the model wrote five Options in every call.
- "on {{user}} perspective" did not hold the Game's person: Novel second person wrote "You …" in 3 of 10 calls, "Julian …" in 4 and bare commands in 3. Novel third person wrote present tense in a past-tense Game in 10 of 10.
- 29 of 31 calls wrote a story outcome or a supernatural twist ("a wild twist or super weird event").
- 8 of 31 answers broke the tags (`<ssuggestion>`, `<qwen:options>`, `<breakfast>`), and 2 of those had no parseable shape at all.
- The opening "Stop the roleplay now" is a SillyTavern relic.

## `options_default` (Novel)

| Field | Sentence | Reason |
|---|---|---|
| role | "You write pickable next-turn options for {{user}} in a collaborative story." | Job. |
| role | "Each option is an in-voice passage the player can click to send straight into the story as {{user}}'s next move." | Job: the clicked Option becomes the Input, so it must read as the protagonist's own move. Fixes the narrated story beats of Stage 1. |
| instructions | "Offer exactly {{option_count}} distinct, grounded options …" | The count comes from the one placeholder; replaces the five-item list that contradicted it. "grounded" replaces the wild-twist item (Stage 1: 29 of 31 calls). |
| instructions | "Give the player genuinely different choices — for example, a cautious or conciliatory move, a bolder or more confrontational move, and a change in focus or investigation — …" | Variety without a fixed count. Blind reading: `not_distinct` 0/29. |
| instructions | "Write only what {{user}} says, thinks, or does. Never write another character's reaction, spoken line, or the outcome of {{user}}'s move." | Stage 1 `writes_outcome` 28/29 at base; 0/29 after. |
| writing_style | "Write every option in {{narrative_perspective}} person, {{narrative_tense}} tense, matching the prose of the story." plus the "you" / name pronoun rule | The same pronoun rule as `impersonate_default` (ticket 09). Blind reading `wrong_voice` 27/29 → 0/29; Novel third 86–90 of 90 Options open with the name, Novel second 83–85 of 90 with "You". |
| writing_style | "Keep each option brief enough to scan as a choice — a short action, a spoken line, or a quick beat of one or two sentences — without turning it into a full scene." | Keeps an Option a choice rather than a Narration. |
| output_format | "Output ONLY exactly {{option_count}} `<suggestion>...</suggestion>` blocks, one per option, with no wrapper tags, preamble, or extra commentary." | `options_format` 96.7 % / 93.3 % → 0.0 % (third / second). |

## `options_if_default` (Interactive Fiction)

| Field | Sentence | Reason |
|---|---|---|
| role | "You write pickable next-action options for the player in an interactive fiction game. Each option is a short action command the player can click for the narrator to carry out." | Job: the Interactive Fiction Narrator expands the command. No `{{user}}` in the role, as in the Narrator presets. |
| instructions | "Offer exactly {{option_count}} distinct, grounded actions …" and the three example directions | As `options_default`. |
| instructions | "State only the player's action or intent. Never write the outcome, another character's reaction, or full story prose." | As `options_default`. |
| writing_style | "Write every option as a short, crisp imperative command starting with a verb … one single sentence under 18 words. Do not start options with "You" or "{{user}}"." | Owner: bare commands in Interactive Fiction. `options_short_action` (20-word limit, one sentence, no "You" or name opening) 100 % → 0.0 %; all 81 Options open with a verb, median 11 words. The prompt asks for 18 so the 20-word check has room. |
| output_format | as `options_default` | `options_format` 92.6 % → 0.0 %. |

## `options_roadway_domains` (both Modes)

The ten domains and the numbered list stay; they are what makes the preset different from the default. Removed: "building upon the established context from our previous conversation" and "established in our previous dialogue" (SillyTavern relics), and the fantasy examples (forest creatures, corrupt city guard, fake ambush), replaced by era-neutral ones (a lock, a guest list, a distraction), handed over from [fable-audit ticket 05](../../../wayfinder-maps/fable-audit/issues/05-task-text.md). Added: the rule to state only the protagonist's action, and the imperative-command style.

It serves both Modes with one text, so it writes commands in Novel mode too. In Interactive Fiction `options_short_action` falls from 96.3 % to 29.6 % (Options average 17–19 words, longest 26, against the 20-word check). It stays an optional preset, so it is not held to the default's limit.

## Stage 2 measurements

`options_format` (script; % of answers with the wrong count, broken tags or extra text), 3 repeats, spread in brackets:

| Case set | base | rewrite, numbered | rewrite, tags (shipped) | roadway base | roadway rewrite (shipped) |
|---|---|---|---|---|---|
| `options-third-low` (30) | 96.7 (10.0) | 3.3 (10.0) | 0.0 | 0.0 | 0.0 |
| `options-second-low` (30) | 93.3 (10.0) | 0.0 | 0.0 | 3.3 (10.0) | 0.0 |
| `options-if-low` (27) | 92.6 (11.1) | 0.0 | 0.0 | 0.0 | 0.0 |
| `options_short_action`, IF | 100.0 | 0.0 | 0.0 | 96.3 (11.1) | 29.6 (11.1) |

**Blind Opus reading** (29 scenes, one answer of `base` and one of the tagged rewrite per scene, shuffled, the version key kept outside the reader's folder). The `judge-hydrogen` reader was out of monthly quota, so an Opus reviewer read instead.

| Fault | base | rewrite |
|---|---|---|
| `writes_outcome` | 28/29 | 0/29 |
| `wrong_voice` | 27/29 | 0/29 |
| `off_genre` | 7/29 | 0/29 |
| `false_reference` | 1/29 | 2/29 |
| `not_distinct`, `wrong_count` | 0/29 | 0/29 |
| Preferred | 1 | 28 |

The rewrite's two `false_reference` labels are both Interactive Fiction: "Refuse to hand over the phone" after the phone was handed over, and an incoming "message" where the scene only had an intercom voice. They are single slips, inside the noise of 29 scenes (inferred).

## Engine changes beside the seeds

- `FALLBACK_SYSTEM_PROMPT` (`src/application/agents/options/prompt.rs`) follows the Novel wording, so a blank preset no longer brings back "on {{user}} perspective".
- The closing line of the Options request no longer names the Persona: "Each option is a possible player move — something the protagonist could say or do next — not a story outcome or another character's reaction." This is the line measured in Stage 2.
- The Options slot is per Mode, like System, Quantifier and Impersonate, and `ModeTaggedPresetType` merged into `PresetType`.

## What ticket 14 did not do

- **No whole-Game run.** Autoplay picks no Option, so a clicked Option is never in the story of a whole-Game run. The case sets measure the Options answer only.
- **No calibrated cheap judges for Options.** The semantic faults rest on the one blind reading.
- **The Options button and a guided `/options <direction>`** are [issue 89](../../../issues/pending/89-feature-options-button-and-guided-options.md).
