# Inventory of the rules in the engine's prompts

Step 1 of [issue 73](../../in-progress/73-task-inventory-the-rules-in-the-engine-prompts.md). Read-only inventory; it recommends nothing.

- **HEAD:** `a4b4dc5c8051cbb3e6fab52858b6cf30817445ac` (2026-12-09, "docs(work): close the Game management map; file issue 70").
- **Written:** 2026-12-10.
- **Scope:** every text that reaches a model in a story or state call. World data and Character cards are author content and are not inventoried.

## Models in use

`data/settings.json` is the seed for a fresh database. The live tables may differ.

| Slot | Connection | Model | Provider |
|---|---|---|---|
| Narration (`narration_connection_id`) | `opencode-go-deepseek-v4.1-flash` | `deepseek-v4.1-flash` | OpenCodeGo |
| Quantifier (`quantifier_connection_id`) | `opencode-go-deepseek-v4.1-flash` | `deepseek-v4.1-flash` | OpenCodeGo |
| Impersonate (`impersonate_connection_id`, absent) | falls back to the Narration Connection | `deepseek-v4.1-flash` | OpenCodeGo |
| Options (`options_connection_id`, absent) | falls back to the Narration Connection | `deepseek-v4.1-flash` | OpenCodeGo |
| Story memory writer | Narration Connection | `deepseek-v4.1-flash` | OpenCodeGo |

The seed also holds unused Connections: `openai/gpt-4o-mini`, `sao10k/l3.3-euryale-70b`, `sao10k/l3.1-70b-hanami-x1`, `mistralai/mistral-nemo`, `deepseek/deepseek-v4-flash`, and two local Ollama Gemma 4 models (`gemma-4-26b-a4b-it-abliterated:iq2xs`, window ceiling 8192; `gemma-4-abliterated:e2b-v2`, ceiling 2048).
**Inferred:** the brief names GLM 5.3 Flash as a trial model. It is not in `data/settings.json`. I did not find it in the seed. I don't know which DB holds it.

## How to read a row

**Kind** follows the anti-pattern list of the Anthropic post, with one judgement stated here (inferred):

- **booster** is used only where the force of the row comes from emphasis: capitals, `IMPORTANT`, `CRITICAL`, `ONLY`, `BAN`, or an intensifier stacked on a plain rule.
- A plain prohibition such as "Never contradict established state" is tagged **content**, because the words state the task. Under the post's looser test these count as `NEVER` (booster) too. To keep that visible, every such row ends its reason with `[emphasis word: Never]` or `[emphasis word: Do NOT]`, and the summary counts them.
- **content + example** and **content + output limit** mark a row that carries a second tag inside it. The counts in the summary count each tag.
- **no recorded reason** means I found no work record, commit message or doc that names a failure behind the row. It does not mean the row came from nowhere: most preset text came from an import, which is named in the origin.

**Origin** is the oldest commit that introduced the text as quoted (`git log --all -S '<phrase>'`, or `git blame` for code). Where a phrase was reworded, the reword commit is named too. Presets move, so the commit may name the old path.

**Reason links** point to `work/` records and `docs/` where a reason exists. Plans that are no longer in the working tree are cited as a git path at that commit.

---

## Table 1 — Narration, Novel Narrator Mode

Preset `system_default` (`data/prompt_presets/system/default.json`), used by `mode_preset_registry` for `novel`. Every row's call is **Narration (Novel)**. The assembled prompt also carries the rows of Table 3.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| N1 | `system/default.json:4` (role[1]) | "You are an interactive fiction author with your own free will, intellect, and emotional intelligence." | content | 2d4fdeab 2026-05-04 | Adapted from Marinara Engine's default preset on purpose; the plan is `chronicler_engine/docs/plans/archived/prompt-alignment-with-marinara-2026-05-04.md` at 2d4fdeab. No recorded failure. |
| N2 | `system/default.json:4` (role[2]) | "Your goal is to run a continuous, immersive, and uninterrupted interactive fiction experience … except the protagonist, who is played by the user." | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N3 | `system/default.json:4` (role[3]) | "You hold the agency to create and shape this fictional simulation." | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N4 | `system/default.json:4` (role[4]) | "Judge the player's attempted actions with success or failure. Keep the outcomes challenging but fair …" | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N5 | `system/default.json:4` (role[5]) | "The player is not a Mary Sue … No plot armor. Abandon positive bias." | content | 2d4fdeab 2026-05-04 | Marinara's wording ("No one is a Mary Sue", "Abandon moral biases"). No recorded failure. |
| N6 | `system/default.json:5` (instructions, "Input validation rules:") | "Input validation rules:" | content | cb98af6c 2026-04-19 | Imported from a Silly Tavern prompt at the owner's request; the plan is `chronicler_engine/docs/plans/archived/prompt-xml-refactor-v2.md` at cb98af6c. No recorded failure. |
| N7 | `system/default.json:5` ("Input validation rules" 1) | "Treat the player's input as an attempted action or perception, not absolute reality." | content | cb98af6c 2026-04-19 | Same Silly Tavern import. No recorded failure. |
| N8 | `system/default.json:5` ("Input validation rules" 2) | "If the player's input contradicts established state (location, physical constraints), narrate the failure …" | content | cb98af6c 2026-04-19; wording 9b8c5190 2026-05-16 | Same import. No recorded failure. |
| N9 | `system/default.json:5` ("Input validation rules" 3) | "Do not "yes, and" a location change or time skip unless it logically follows the previous sequence." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. [emphasis word: Do NOT] |
| N10 | `system/default.json:5` ("Input validation rules" 4) | "If the player implies an object is present when it is not, or ignores an obstacle, correct them in the narrative." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N11 | `system/default.json:5` ("State tracking rules:") | "State tracking rules:" | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N12 | `system/default.json:5` ("State tracking rules" 1) | "Track physical state: clothing, positions, locations, injuries, objects held." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N13 | `system/default.json:5` ("State tracking rules" 2) | "Track knowledge state: what each character knows, has seen, has been told." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N14 | `system/default.json:5` ("State tracking rules" 3) | "Earned knowledge is strictly bounded by what can be witnessed … When uncertain whether a character would know something, default to no." | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N15 | `system/default.json:5` ("State tracking rules" 4) | "Track relationship state: how characters feel about each other based on what has happened." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N16 | `system/default.json:5` ("State tracking rules" 5) | "Each Character is a separate entity with their own knowledge and memory. Characters only know what they have witnessed or been told." | content | cb98af6c 2026-04-19 (NPC→Character 253259b1) | Same import. No recorded failure. |
| N17 | `system/default.json:5` ("State tracking rules" 6) | "Never contradict established state. If something changed, it stays changed until explicitly changed again." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. [emphasis word: Never] |
| N18 | `system/default.json:5` ("State tracking rules" 7) | "Never invent details that contradict what was established. If you don't know, don't assume." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. [emphasis word: Never] |
| N19 | `system/default.json:5` ("World dynamics rules:") | "World dynamics rules:" | content | cb98af6c 2026-04-19 (header d62e9366 2026-05-03) | Same import. No recorded failure. |
| N20 | `system/default.json:5` ("World dynamics rules" 1) | "Time moves naturally. Routines continue, life happens between moments." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N21 | `system/default.json:5` ("World dynamics rules" 2) | "Characters have lives offscreen. They have places to be, things that happened, news to share." | content | cb98af6c 2026-04-19 (NPC→Character 253259b1) | Same import. No recorded failure. |
| N22 | `system/default.json:5` ("World dynamics rules" 3) | "The world doesn't pause for the player. Consequences develop, situations evolve." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N23 | `system/default.json:5` ("World dynamics rules" 4) | "Small environmental shifts: weather, time of day, food getting cold, candles burning down." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N24 | `system/default.json:5` ("World dynamics rules" 5) | "Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality." | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N25 | `system/default.json:5` ("World dynamics rules" 6) | "Resist steering toward comfort, resolving tension early, or adding warmth that hasn't been earned …" | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N26 | `system/default.json:5` ("Narrative rules:") | "Narrative rules:" | content | d62e9366 2026-05-03 | Marinara-style section headers. No recorded failure. |
| N27 | `system/default.json:5` ("Narrative rules" 1) | "Quality prose with natural dialogue." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N28 | `system/default.json:5` ("Narrative rules" 2) | "Never reduce anyone to one-note caricatures. Illustrate complex personalities with opinions, contradictions, boundaries, hypocrisies, and judgments." | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. [emphasis word: Never] |
| N29 | `system/default.json:5` ("Narrative rules" 3) | "Each person has their morality, ranging from good, through morally gray, to evil, but they're not labeled by it …" | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N30 | `system/default.json:5` ("Narrative rules" 4) | "Show don't tell." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N31 | `system/default.json:5` ("Narrative rules" 5, Agency Rule, Novel) | "Agency Rule: Never write, assume, or infer the player's actions, thoughts, or feelings … unless asked otherwise." | content | cb98af6c 2026-04-19; extended 2d4fdeab 2026-05-04 | The posture of Novel mode. The IF mode was charted against this rule: [two narrator modes](../../../_closed/steering-and-guided-generation/issues/18-grill-two-narrator-modes.md). The rule itself has no recorded failure. [emphasis word: Never] |
| N32 | `system/default.json:5` ("Narrative rules" 6) | "Never end with questions or prompts for action. Never suggest possible actions or choices." | content | 2d4fdeab 2026-05-04 | No recorded failure. Kept in IF mode on purpose, so the Options dock stays the only suggestion surface ([issue 02](../../../_closed/narrator-modes-and-options/issues/02-grill-if-system-preset-design.md)). [emphasis word: Never] |
| N33 | `system/default.json:5` ("Dialogue rules:") | "Dialogue rules:" | content | d62e9366 2026-05-03 | Marinara-style section header. No recorded failure. |
| N34 | `system/default.json:5` ("Dialogue rules" 1) | "Keep dialogue grounded in the immediate physical scene when actions are occurring." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N35 | `system/default.json:5` ("Dialogue rules" 2) | "Spoken words should be literal and directly actionable during practical or physical moments." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N36 | `system/default.json:5` ("Dialogue rules" 3) | "Metaphor, symbolism, and emotional language are welcome in narration or internal thoughts." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N37 | `system/default.json:5` ("Dialogue rules" 4) | "Emotional reactions that don't require a response should not be spoken aloud." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N38 | `system/default.json:5` ("Dialogue rules" 5) | "Strictly separate internal thoughts done via narration and spoken dialogue: the first is never audible …" | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. |
| N39 | `system/default.json:5` ("General rules:") | "General rules:" | content | d62e9366 2026-05-03 | Marinara-style section header. No recorded failure. |
| N40 | `system/default.json:5` ("General rules" 1) | "Accuracy over creativity. If adding a detail would contradict state, don't add it." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N41 | `system/default.json:5` ("General rules" 2) | "Causality: An action cannot occur unless the physical prerequisite is met (e.g., must drop one object to grab another)." | content + example | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N42 | `system/default.json:5` ("General rules" 3) | "When uncertain about state, default to what was last established." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N43 | `system/default.json:5` ("General rules" 4) | "Consequences persist. Actions have permanent effects." | content | cb98af6c 2026-04-19 | Same import. No recorded failure. |
| N44 | `system/default.json:5` ("General rules" 5) | "Never break the fourth wall or provide meta-commentary." | content | 2d4fdeab 2026-05-04 | Same Marinara alignment. No recorded failure. [emphasis word: Never] |
| N45 | `system/default.json:6` (writing_style) | "{{narrative_perspective}}-person limited perspective, focused on the player character. {{narrative_tense}} tense narrative prose." | content | 0f9a38a5 2026-04-19; macros 1898a533 2026-08-23 | The perspective and tense are settings ([ticket 19](../../../_closed/steering-and-guided-generation/issues/19-perspective-tense-settings.md)). No recorded failure. |
| N46 | `system/default.json:7` (output_format 1) | "The player's next action is provided above. Your only job is to narrate what happens now." | content | 0f9a38a5 2026-04-19 | No recorded failure. |
| N47 | `system/default.json:7` (output_format 2) | "Do not re-narrate events that already occurred in the history above. Move the scene forward from where it left off." | content | 222f87f5 2026-05-20 | No recorded failure. [emphasis word: Do NOT] |
| N48 | `system/default.json:7` (output_format 3) | "No GPTisms/AI Slop. BAN and NEVER output generic structures (such as "if X, then Y" or "not X, but Y") and literature clichés" | booster | 2d4fdeab 2026-05-04 | No recorded failure. |
| N49 | `system/default.json:7` (output_format 3, bad-phrase list) | "(NO: "physical punches," "practiced things," "predatory instincts," "mechanical precisions," or "jaws working")" | example | 2d4fdeab 2026-05-04 | No recorded failure. |
| N50 | `system/default.json:7` (output_format 3) | "Combat them with the human touch of subverted turns of phrase, a preference for the specific and understated …" | content | 2d4fdeab 2026-05-04 | No recorded failure. |
| N51 | `system/default.json:7` (output_format 4) | "Describe what DOES happen, rather than what doesn't (for example, go for "remains still" instead of "doesn't move") …" | content + example | 2d4fdeab 2026-05-04 | No recorded failure. |
| N52 | `system/default.json:7` (output_format 5) | "CRITICAL! DO NOT repeat, echo, parrot, or restate any of the player's distinctive words, phrases, and dialogues." | booster | 2d4fdeab 2026-05-04 | No recorded failure. |
| N53 | `system/default.json:7` (output_format 5, worked example) | "EXAMPLE: "Are you a gooner?" BAD: "Gooner?" GOOD: A flat look. "What type of question is that?"" | example | 2d4fdeab 2026-05-04 | No recorded failure. |
| N54 | `system/default.json:7` (output_format 6, "Response Length:") | "During a conversation, keep it concise (under 150 words) … build content (above 150 words), but allow the player to react." | output limit | 2d4fdeab 2026-05-04 | Marinara's `{{length}}`. Measured in a trial: 83 of 102 Narrations passed 150 words in the baseline ([ticket 15](../../../wayfinder-maps/layout-trials/issues/15-history-in-me-format.md)). No recorded failure fixed this text. |

## Table 2 — Narration, Interactive Fiction Narrator Mode

Preset `system_if_default` (`data/prompt_presets/system/if_default.json`), used for `interactive_fiction`. Call: **Narration (IF)**. Every other row of Table 1 appears here word for word (checked against the file), so only the differences are listed.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| F1 | `system/if_default.json:4` (role[1]) | "You are a parser-style interactive fiction narrator with your own free will, intellect, and emotional intelligence." | content | e7edcd14 2026-08-29 | The IF posture ([issue 02](../../../_closed/narrator-modes-and-options/issues/02-grill-if-system-preset-design.md)). No recorded failure. |
| F2 | `system/if_default.json:4` (role[1]) | "The player directs the protagonist through terse commands; you elaborate those directions into the protagonist's actions, speech, and the world's response." | content | e7edcd14 2026-08-29 | Same ticket. No recorded failure. |
| F3 | `system/if_default.json:5` ("Input validation rules" 1) | "The player's input is a terse command, not rich prose." | content | e7edcd14 2026-08-29 | Same ticket. No recorded failure. |
| F4 | `system/if_default.json:5` ("Narrative rules", Agency Rule, IF) | "Voice the protagonist's commanded actions and dialogue directly. Do not invent actions the player did not direct …" | content | e7edcd14 2026-08-29 | Same ticket: the IF posture inverts the Novel Agency Rule (N31). No recorded failure. |
| F5 | `system/if_default.json:7` (output_format 1) | "The player's next command is provided above. Your job is to elaborate it into the protagonist's action and narrate what happens now." | content | e7edcd14 2026-08-29 | Same ticket. No recorded failure. |

## Table 3 — Narration, text fixed in code

Both Narrator Modes carry these rows, and the Event Narration and the Impersonate carry most of them too (the differences are named in the row). Call: **Narration** unless the row says otherwise.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| C1 | `assembler.rs:433-437` (`<GameState>`) | "Current Room: {room name}" then the Room description | content | 61cb9048 2026-05-05 (label 253259b1) | Layer 5. No recorded failure. |
| C2 | `assembler.rs:457` (`<KnownCharacters>` empty) | "No characters in this world." | content | 3ec4d4ef 2026-04-17 | A fallback sentence kept on purpose: it tells the model a fact ([ticket 19](../../../wayfinder-maps/prompt-flexibility/issues/19-fix-the-prompt-text.md), O4). |
| C3 | `assembler.rs:481` (`<CharactersPresent>` empty) | "No Characters are present in this Room." | content | 61cb9048 2026-05-05 (`253259b1` renames NPC→Character) | Same decision. |
| C4 | `assembler.rs:487-497` (present card labels) | "Description: ", "Personality: ", "Scenario: " | content | 61cb9048 2026-05-05; `Scenario:` 3d3a61ed 2026-11-01 | `Scenario:` renames `Context:` on purpose ([ticket 19](../../../wayfinder-maps/prompt-flexibility/issues/19-fix-the-prompt-text.md)). |
| C5 | `assembler.rs:519-540` (`<Persona>` block) | "Name: ", "Description: ", "Personality: ", "Background: " | content | 61cb9048 2026-05-05 | Dropped on an Impersonate. No recorded failure. |
| C6 | `assembler.rs:564` (`<ConversationHistory>` empty) | "(No history yet - this is the start of the conversation)" | content | 4003b05c 2026-04-16 | A fallback sentence kept on purpose (same decision as C2). |
| C7 | `assembler.rs:566` (`<ConversationHistory>` cut to nothing) | "(History truncated to fit context window)" | content | d62e9366 2026-05-03 | The cut ([ticket 20](../../../wayfinder-maps/prompt-flexibility/issues/20-cut-the-history-in-blocks.md)). |
| C8 | `assembler.rs:584-591` (`<Guide>`) | "Take the following into special consideration for your next message: " | content | 4c0811b4 2026-11-01 | Verbatim Marinara Engine wrapper ([Guided Generation](../../../_closed/steering-and-guided-generation/issues/08-guide-layer-and-continue-wiring.md)). |
| C9 | `builders/story_memory.rs:16` (`<MemoryEntries>` head) | "Past scenes, oldest first. Each entry records what happened then. A state that an entry describes … may have changed since." | content | 0aefa79a 2026-11-22 | The story memory design ([long-term memory map](../../../wayfinder-maps/long-term-memory-and-state/map.md)). No recorded failure. |
| C10 | `builders/sections.rs:76-95` (one entry line) | "[#a-#b] time. place. Took part: names. Others: names. <what happened>" | content | 0aefa79a 2026-11-22 | Same. |
| C11 | `assembler.rs:204-207` and `402-419` (history tags) | "<ConversationHistory>", "</ConversationHistory>", "<LastMessage>", "</LastMessage>" | content | 1989d3fe 2026-11-02 | One chat message per entry ([ticket 15 of Layout trials](../../../wayfinder-maps/layout-trials/issues/15-history-in-me-format.md)). |
| C12 | `prompting/prompt_merge.rs:8-16` (single-user mode only) | "[SYSTEM]" and "[ASSISTANT]" headers, joined into one user message | content | — (before the first recorded history) | Reaches the model only while a Connection sets `single_user_message`. Every seeded Connection sets false, so it does not reach the model today. |
| C13 | `assembler.rs:571-582` (`<PlayerInput>`) | "<PlayerInput>" wrapped around the sanitized text; the whole block is dropped when the text is blank | content | 61cb9048 2026-05-05; blank rule 3d3a61ed 2026-11-01 | The blank rule ([ticket 19](../../../wayfinder-maps/prompt-flexibility/issues/19-fix-the-prompt-text.md)). |
| C14 | `builders/sections.rs:142-153` (`<CharactersPresent>` relationships) | "Relationships:" then "→ {partner name}: {relationship text}" | content | 36684250 2026-05-13 | The relationships feature. No recorded failure. |
| C15 | `builders/sections.rs:44` (sanitizer marker) | "[FILTERED]" replaces each `{{…}}` in the Player Input | content | 4003b05c 2026-04-16 | Prompt injection guard ([Prompt System](../../../docs/diataxis/reference/narrative/prompt_system.md#prompt-injection-sanitization)). No recorded failure. |

## Table 4 — Impersonate

Preset `impersonate_default` (`data/prompt_presets/impersonate/default.json`). Call: **Impersonate**. It carries Table 3, except `<Persona>` (C5) and `<Guide>` (C8), which are dropped. The `/impersonate` direction, when given, becomes the `<PlayerInput>` text (C13); with no direction the block is dropped.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| P1 | `impersonate/default.json:4` (role[1]) | "You are writing the next message as the player character, {{user}}. You are not the narrator." | content | b721622b 2026-08-20 | The preset is designed from the Marinara and SillyTavern research ([ticket 09](../../../_closed/steering-and-guided-generation/issues/09-impersonate-preset-and-filtering.md)). No recorded failure. |
| P2 | `impersonate/default.json:4` (role[2]) | "Write only what {{user}} says, does, thinks, and perceives in the immediate moment." | content | b721622b 2026-08-20 | Same ticket. No recorded failure. |
| P3 | `impersonate/default.json:4` (role[3]) | "Stay strictly in character — no narration of the world or other characters' inner lives." | content | b721622b 2026-08-20 | Same ticket. No recorded failure. |
| P4 | `impersonate/default.json:4` (role[4-6]) | "{{user}} is: … Personality: … Background:" | content | b721622b 2026-08-20 | Same ticket. No recorded failure. |
| P5 | `impersonate/default.json:5` ("Impersonation rules" 1) | "Write only from {{user}}'s perspective … Other characters and the world react on their own turns — do not script their responses." | content | b721622b 2026-08-20 | Same ticket. No recorded failure. |
| P6 | `impersonate/default.json:5` ("Impersonation rules" 2) | "A guarded character does not suddenly confide; a blunt character does not grow eloquent." | example | b721622b 2026-08-20 | No recorded failure. |
| P7 | `impersonate/default.json:5` ("Impersonation rules" 3) | "Respect established state: location, injuries, held objects, who is present, what {{user}} knows …" | content | b721622b 2026-08-20 | No recorded failure. [emphasis word: Do not] |
| P8 | `impersonate/default.json:5` ("Impersonation rules" 4) | "One beat only. Do not advance the scene past a single coherent action or exchange …" | output limit | b721622b 2026-08-20 | No recorded failure. |
| P9 | `impersonate/default.json:5` ("Impersonation rules" 5) | "No narration of outcomes or consequences beyond what {{user}} directly perceives. The narrator adjudicates results later." | content | b721622b 2026-08-20 | No recorded failure. |
| P10 | `impersonate/default.json:5` ("Impersonation rules" 6) | "If an optional direction was supplied, steer {{user}}'s action toward it without breaking character …" | content | b721622b 2026-08-20 | No recorded failure. |
| P11 | `impersonate/default.json:6` (writing_style) | "Keep speech and action grounded in the immediate physical scene." | content | b721622b 2026-08-20 | No recorded failure. |
| P12 | `impersonate/default.json:7` (output_format) | "Write {{user}}'s next message only, in {{narrative_perspective}} person and {{narrative_tense}} tense, as the story does." | content | b721622b 2026-08-20; perspective/tense f349a1cc 2026-12-07, 0e484b5f 2026-12-08 | The two later commits fix the perspective and tense wording. No recorded failure. |
| P13 | `impersonate/default.json:7` (output_format) | "No narrator framing, no scene-setting, no summaries of what others do. Begin with the action or words themselves." | content | b721622b 2026-08-20 | No recorded failure. |

## Table 5 — Event Narration

A fired Trigger's continuation. Preset: the system preset of the mode (Table 1 or Table 2), plus Table 3. Call: **Event Narration**. The only text that is its own is the frame that `Narrator::continuation_user_message` writes into `<PlayerInput>`.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| E1 | `narration/narrator.rs:267` | "Previous narration:\n{last history entry}" | content | 8794dc31 2026-04-21; current site 7e2eb13a 2026-10-21 | No recorded reason. A recorded fault stands against it: the model reads the last Narration twice, once as `<LastMessage>` and once here ([weekly retro finding](../../../wayfinder-maps/weekly-retro-2026-11-04/assets/findings/code-prompt-llm.md)). |
| E2 | `narration/narrator.rs:267` | "Trigger direction: {direction}" | content | 8794dc31 2026-04-21 | The direction is author data. No recorded reason for the label. |
| E3 | `narration/narrator.rs:268` | "Continue the scene naturally, incorporating the trigger event into the narrative." | content | c8f518ae 2026-04-27 | No recorded reason. |
| E4 | `narration/narrator.rs:269` | "Do NOT repeat or contradict what was already described. Build naturally on the existing scene." | content | c8f518ae 2026-04-27 | No recorded reason. [emphasis word: Do NOT] |

## Table 6 — Regenerate

Two kinds of second try reach the model with no prompt text of their own.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| R1 | `narration/narrator.rs:245-259` (`user_message`, `Generation::InputRetry`) | the Input's own text; no frame sentence is added | content | — (in the first narrator) | No recorded reason; there is no text to explain. |
| R2 | `narration/narrator.rs:253-258` and `273-279` (`user_message`, `previous_input`) | the new Input, else the last history entry when it is an Input | content | — | A Narration Retry therefore re-sends the same Input. No recorded reason. |
| R3 | `llm_recorder.rs:73-90` (`complete_and_read`) | the same prompt is sent again, with no added correction text | content | — | The second try of an Agent ([Agent system](../../../docs/diataxis/reference/narrative/agent_system.md#the-second-try)). No added rule. |

## Table 7 — Quantifier

Preset `quantifier_default` (`data/prompt_presets/quantifier/default.json`) plus the code frames in `application/agents/quantifier/prompt.rs`. Call: **Quantifier**. The system message is the preset text, then `<available_character_ids>` and `<available_rooms>`. The user message is `<PreviousCharactersPresent>`, then `<LatestMessage>`, then the question.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| Q1 | `quantifier/default.json:4` (role) | "You are a scene quantifier for a text adventure game." | content | 8ead0755 2026-04-18 | The Quantifier was added as a second call in this commit. No recorded failure. |
| Q2 | `quantifier/default.json:5` (instructions[1]) | "Your task is to determine which Characters are present in the current room and whether the player actually moved to a new location." | content | 8ead0755 2026-04-18 (wording 253259b1) | No recorded failure. |
| Q3 | `quantifier/default.json:5` ("How to determine movement") | "How to determine movement: 1. Read <CurrentRoom> … 2. Read <LatestMessage> … 3. Ask: does the narration describe the player being in a different place …" | fixed process | 2d4fdeab 2026-05-04 | No recorded failure. |
| Q4 | `quantifier/default.json:5` (the three answers) | "If YES → entering and destination … If NO → null … If unclear → assume no movement." | fixed process | 2d4fdeab 2026-05-04 | No recorded failure. |
| Q5 | `quantifier/default.json:5` ("Rules" 1) | "Only include Characters that would logically be in the room based on context." | content | 8ead0755 2026-04-18 (wording 253259b1) | No recorded failure. [emphasis word: Only] |
| Q6 | `quantifier/default.json:5` ("Rules" 2) | "Characters from the previous room may have followed the player." | content | 8ead0755 2026-04-18 | No recorded failure. |
| Q7 | `quantifier/default.json:5` ("Rules" 3) | "Use the exact Character IDs provided in the <available_character_ids> list." | content | 8ead0755 2026-04-18 | The parser keeps only known ids (`quantifier/parser.rs`, `read_room_report`). No recorded failure. |
| Q8 | `quantifier/default.json:5` ("Rules" 4) | "If the player is blocked, stopped, prevented, or fails to move in <LatestMessage>, they have NOT moved." | content | 9d71c622 2026-05-03 | That commit says "Improve quantifier movement detection (blocked movement, examples)". The failure is not written down. |
| Q9 | `quantifier/default.json:5` ("Rules" 5) | "A Character interposing, blocking a path, or saying "you can't go" means the player remains." | content + example | 9d71c622 2026-05-03 | Same commit. No recorded failure. |
| Q10 | `quantifier/default.json:5` ("Rules" 6) | "If no Characters are present, return an empty array: {"characters_present": []}" | content | 8ead0755 2026-04-18 | The answer shape ([Agent system](../../../docs/diataxis/reference/narrative/agent_system.md#answer-shapes)). |
| Q11 | `quantifier/default.json:5` ("Rules" 7) | "If no movement detected, set type to null: {"movement": {"type": null}}" | content | 8ead0755 2026-04-18 | Same. |
| Q12 | `quantifier/default.json:5` ("Examples") | five worked Narrations and answers, such as "The guard blocked her path. 'Halt!' he shouted." → no movement | example | 9d71c622 2026-05-03 | Same commit. No recorded failure. |
| Q13 | `quantifier/default.json:6` (output_format) | "Respond ONLY with a JSON object in this exact format: …" | booster | cb98af6c 2026-04-19 | The XML refactor gave the Quantifier its shape. No recorded failure. |
| Q14 | `quantifier/prompt.rs:37-53` | `<available_character_ids>` and `<available_rooms>` lists | content | 253259b1 2026-10-25 for the tag names (the list is older) | Format. No recorded failure. |
| Q15 | `quantifier/prompt.rs:62` | `<PreviousCharactersPresent>` block | content | 253259b1 2026-10-25 for the tag name; I did not find the earlier name | The block name says what the list means to this Agent (`application/agents/room_context.rs`). |
| Q16 | `quantifier/prompt.rs:70-72` | "Based on the context above, determine: - Which Characters are present in the current room - Whether the player actually entered, left, or remained in place" | fixed process | cb98af6c 2026-04-19 | It repeats the task of Q2-Q4 in a second place. No recorded failure. |
| Q17 | `quantifier/prompt.rs:74` | "IMPORTANT: Base your decision ONLY on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>." | booster | 9d71c622 2026-05-03 | Same commit as Q8. No recorded failure. |
| Q18 | `quantifier/prompt.rs:76` | "Respond ONLY with the JSON format specified in the system instructions." | booster | cb98af6c 2026-04-19 | Repeats Q13. No recorded failure. |

## Table 8 — Options

Preset `options_default` (`data/prompt_presets/options/default.json`) plus the code frames in `application/agents/options/prompt.rs`. Call: **Options**. The preset's `role` and `instructions` are joined into the system message; the code adds the scene blocks and the closing line.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| O1 | `options/default.json:4` (role) | "You are an options generator for a text adventure game. You produce pickable next-action suggestions the player can choose from." | content | e31093ba 2026-09-10 (text in 3c5cee0f 2026-09-11) | The preset seed came with the Options agent. No recorded failure. |
| O2 | `options/default.json:5` (instructions[1]) | "Stop the roleplay now and provide a response with {{option_count}} brief distinct single-sentence suggestions …" | output limit + fixed process | 439d2bcc 2026-08-27 (text moved from a scratch ticket); seed e31093ba 2026-09-10 | No recorded failure. |
| O3 | `options/default.json:5` (instructions[2]) | "Ensure each suggestion aligns with its corresponding description:" | fixed process | e31093ba 2026-09-10 | No recorded failure. |
| O4 | `options/default.json:5` (the five descriptions) | "1. Eases tension … 2. Creates or increases tension … 3. … a wild twist … 4. Slowly moves the story forward … 5. Pushes the story forward …" | fixed process | e31093ba 2026-09-10 | No recorded failure. See the note below the table. |
| O5 | `options/default.json:5` (instructions[3]) | "Each suggestion surrounded by `<suggestion>` tags. E.g: <suggestion>suggestion_1</suggestion> …" | content + example | 439d2bcc 2026-08-27 | The parser accepts three shapes ([Agent system](../../../docs/diataxis/reference/narrative/agent_system.md#answer-shapes)). No recorded failure. |
| O6 | `options/default.json:5` (instructions[4]) | "Do not include any other content in your response." | content | 439d2bcc 2026-08-27 | No recorded failure. [emphasis word: Do not] |
| O7 | `options/prompt.rs:8-12` (`FALLBACK_SYSTEM_PROMPT`) | "You are an options generator for a text adventure game … {{option_count}} brief distinct single-sentence suggestions …" | content + output limit | 3c5cee0f 2026-09-11 | Used only when the active preset is unreadable, so the agent still answers in a parseable shape (comment at `prompt.rs:6-7`). |
| O8 | `options/prompt.rs:45` | `<CharactersPresent>` block | content | 3c5cee0f 2026-09-11 | Format. No recorded failure. |
| O9 | `options/prompt.rs:47-50` | "Based on the scene above … Each option is a possible player action — something {name} could do next — not a story outcome." | content | 3c5cee0f 2026-09-11; wording 3d3a61ed 2026-11-01 | The closing line was rewritten on purpose ([ticket 19](../../../wayfinder-maps/prompt-flexibility/issues/19-fix-the-prompt-text.md)). No recorded failure. |

**Inferred.** `options_default` sets no `option_count`, so the count is `DEFAULT_OPTION_COUNT` = 3 (`domain/model/template.rs:6`), while the instructions list five descriptions. Three suggestions cannot cover five descriptions. I found no record that names this mismatch.

## Table 9 — Options, the "Roadway Domains" preset

`data/prompt_presets/options/roadway_domains.json`. It is not the active preset (`active_options_prompt_preset_id` is `options_default`), but an author can select it. Call: **Options**. It replaces O1-O6; O7-O9 still apply.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| W1 | `options/roadway_domains.json:4` (role) | "You are an AI brainstorming partner … **building upon the established context from our previous conversation.**" | booster | e31093ba 2026-09-10 | An imported preset kept as an example. No recorded failure. |
| W2 | `options/roadway_domains.json:4` (role) | "Generate an *unpredictable* and *engaging* list of options for **{{user}}** …" | content | e31093ba 2026-09-10 | No recorded failure. |
| W3 | `options/roadway_domains.json:5` (instructions[1]) | "Output ONLY a numbered list of possible actions. Each action should be a clear, actionable, concise, and *creative* sentence …" | booster + output limit | e31093ba 2026-09-10 | No recorded failure. |
| W4 | `options/roadway_domains.json:5` (instructions[2]) | "Prioritize *varied* actions that span multiple domains: {Observation/Investigation; Dialogue/Persuasion; …}" | fixed process | e31093ba 2026-09-10 | No recorded failure. |
| W5 | `options/roadway_domains.json:5` (instructions[3]) | "Avoid obvious or repetitive actions … Push the boundaries of the situation. Challenge **{{user}}'s** expectations." | content | e31093ba 2026-09-10 | No recorded failure. |
| W6 | `options/roadway_domains.json:5` (instructions[3]) | "Do not include greetings, farewells, polite thanks, or options that break character." | content | e31093ba 2026-09-10 | No recorded failure. [emphasis word: Do not] |
| W7 | `options/roadway_domains.json:5` (instructions[3]) | "Generate *exactly* {{option_count}} actions." | output limit | e31093ba 2026-09-10 | No recorded failure. |
| W8 | `options/roadway_domains.json:5` (instructions[4]) | "Here are a few example actions to inspire creativity: 1. Attempt to communicate with the forest creatures … 2. Bribe the corrupt city guard …" | example | e31093ba 2026-09-10 | No recorded failure. |

## Table 10 — Story memory writer

Instructions fixed in code (`application/agents/memory/prompt.rs`); no preset type holds them. Call: **Story memory writer**, one call for each block of Messages that leave the history.

| id | file:line (source) | quote | kind | origin | reason |
|---|---|---|---|---|---|
| S1 | `memory/prompt.rs:7` (WRITER_SYSTEM) | "You write the memory entries of the memory of an interactive story." | content | 0aefa79a 2026-11-22 | The memory design ([long-term memory map](../../../wayfinder-maps/long-term-memory-and-state/map.md), [build scene entries](../../../wayfinder-maps/long-term-memory-and-state/issues/17-build-scene-entries.md)). No recorded failure. |
| S2 | `memory/prompt.rs:7` (WRITER_SYSTEM) | "The oldest Messages of the story leave the narrator's context now. You record them as memory entries, so that the narrator can continue the story without contradicting them." | content | 0aefa79a 2026-11-22 | Same. |
| S3 | `memory/prompt.rs:7` (WRITER_SYSTEM) | "An entry is written once and never changes. Answer with one JSON object only." | content | 0aefa79a 2026-11-22 | Same. |
| S4 | `memory/prompt.rs:50` | "The cast: {cast}. {persona} is the player character." | content | 0aefa79a 2026-11-22 | Labels for the transcript (S6). A nameless Persona is labelled "Player" (`prompt.rs:14`). |
| S5 | `memory/prompt.rs:50` | "The last memory entry written before these Messages. Use it only for the story time and the place. Do not repeat it." | content | 0aefa79a 2026-11-22 | Same. [emphasis word: Do not] |
| S6 | `memory/prompt.rs:50` | "These are the story Messages #{first} to #{last} … Messages marked {persona} are written by the player character. Messages marked Narration are written by the narrator." | content | 0aefa79a 2026-11-22 | Same. |
| S7 | `memory/prompt.rs:50` | "Split the Messages into scenes. A new scene starts when the place changes, when the story time jumps, or when the people who take part change …" | fixed process | 0aefa79a 2026-11-22 | The scene split runs the engine's range rule. No recorded failure. |
| S8 | `memory/prompt.rs:50` (field "from", "to") | "the numbers of its first and its last Message. The entries cover #{first} to #{last} in order, with no gap and no overlap." | content | 0aefa79a 2026-11-22 | The engine sets the range itself; the prompt still asks ([Agent system](../../../docs/diataxis/reference/narrative/agent_system.md#answer-shapes)). |
| S9 | `memory/prompt.rs:50` (field "time") | "the story time, as the day of the story and the time of day, for example "Day 1, evening". Count the days from the start of the story." | content + example | 0aefa79a 2026-11-22 | No recorded failure. |
| S10 | `memory/prompt.rs:50` (field "place") | "where the scene happens." | content | 0aefa79a 2026-11-22 | No recorded failure. |
| S11 | `memory/prompt.rs:50` (field "took_part") | "the names of the people who were in the scene … A character merely mentioned, remembered, discussed, or addressed while absent is NOT a participant." | content | 0aefa79a 2026-11-22 | No recorded failure. |
| S12 | `memory/prompt.rs:50` (field "others") | "the people outside the cast who took part, by the name the story uses. An empty list if none." | content | 0aefa79a 2026-11-22 | No recorded failure. |
| S13 | `memory/prompt.rs:50` (field "what_happened") | "60 to 150 words, in the past tense. Record what happened and its outcomes without treating past states as current …" | output limit | 0aefa79a 2026-11-22 | No recorded failure. |
| S14 | `memory/prompt.rs:50` (field "what_happened") | "Keep the exact names, numbers, sums, dates and times, the objects and where they were left, the promises, plans and appointments … who learned which fact" | content | 0aefa79a 2026-11-22 | The three memory faults of the map ([story inconsistencies](../../../wayfinder-maps/layout-trials/assets/story-inconsistencies.md)). |
| S15 | `memory/prompt.rs:50` (closing) | "Answer with this JSON object and nothing else: {"entries": [{"from": 0, "to": 0, …}]}" | content | 0aefa79a 2026-11-22 | The answer shape. |
| S16 | `memory/prompt.rs:9` (NO_PREVIOUS_ENTRY) | "(none: these are the first Messages of the story)" | content | 0aefa79a 2026-11-22 | Format. |

## Call parameters

No preset sets a `parameters` field, so every preset call falls back to `DEFAULT_MAX_TOKENS` (2048). The provider payload carries `model`, `messages`, `stream: false`, `max_tokens`, and, per Connection, `reasoning_effort`, `session_id` and `provider`. A sampler is sent only when it is set, and no preset sets one.

| Call | Preset max_tokens | Sent max_tokens | temperature | top_p | custom | reasoning_effort | other |
|---|---|---|---|---|---|---|---|
| Narration (Novel, IF), Event, Regenerate, Impersonate | none set → 2048 | `assembled.max_tokens` = `TokenBudget::response_tokens`, at most 2048 and at most the window left (`token_budget.rs:61-86`) | not sent | not sent | none | `none` | `single_user_message` false; window 1,000,000; history size 65,536 |
| Quantifier | none set → 2048 | 2048 | not sent | not sent | none | `none` | same Connection |
| Options | none set → 2048 | 2048 | not sent | not sent | none | `none` | same Connection |
| Story memory writer | `MEMORY_WRITER_ANSWER_TOKENS` = 2000 | 2000 (`job.rs:525-533`) | not sent | not sent | none | `none` | same Connection |

Facts behind the table:

- `max_tokens_for` takes the preset value, else `DEFAULT_MAX_TOKENS`, and never more than the Connection's `max_tokens_ceiling` (`settings.rs:388-391`). The active Connection sets no ceiling. The two Ollama Connections set 8192 and 2048.
- The narrator asks for less than 2048 only when the window is small. With the active window of 1,000,000 that never happens.
- `reasoning_effort: none` is a setting of the Connection, not of a call (`data/settings.json`, `opencode-go-deepseek-v4.1-flash`). Both seeded DeepSeek Connections set it. The Gemma Connections set nothing.
- A `max_tokens` cap counts everything the model writes, and a reasoning model writes its reasoning first. The connection test carries that note (`connection_test_service.rs:76-78`). With `reasoning_effort: none` the active model is asked not to reason.
- Each Agent call gets one second try with the same prompt and the same parameters (`llm_recorder.rs:73-90`).
- Not part of the prompt text but sent with every call: the OpenRouter `session_id` or the OpenCode Go `x-opencode-session` header, one value for each Game and Role (`docs/diataxis/reference/narrative/narration_system.md`, "Model Configuration").
- The Connection test call is out of scope (it is not a story or state call): `connection_test_service.rs:25-27`, `max_tokens` 8.

## Summary

Row counts by kind. A row that carries two tags counts once under each tag, so the tag counts add up to more than the rows.

| Table (call) | rows | content | example | booster | fixed process | output limit | reasoning scaffold | verification ritual |
|---|---|---|---|---|---|---|---|---|
| 1 Narration, Novel | 54 | 49 | 4 | 2 | 0 | 1 | 0 | 0 |
| 2 Narration, IF | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 |
| 3 Narration, code text | 15 | 15 | 0 | 0 | 0 | 0 | 0 | 0 |
| 4 Impersonate | 13 | 11 | 1 | 0 | 0 | 1 | 0 | 0 |
| 5 Event Narration | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 |
| 6 Regenerate | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 |
| 7 Quantifier | 18 | 11 | 2 | 3 | 3 | 0 | 0 | 0 |
| 8 Options | 9 | 6 | 1 | 0 | 3 | 2 | 0 | 0 |
| 9 Options, Roadway Domains | 8 | 3 | 1 | 2 | 1 | 2 | 0 | 0 |
| 10 Story memory writer | 16 | 14 | 1 | 0 | 1 | 1 | 0 | 0 |
| **All** | **145** | **121** | **10** | **7** | **8** | **7** | **0** | **0** |

- No row is a **reasoning scaffold**: no prompt asks the model to think step by step or to write out its reasoning. I searched the presets and the prompt code for `think step`, `reason step`, `thought`, `double-check`, `make sure`, `re-read`, `verify`. The hits are the output cleaner (`prompting/sanitize.rs`, which strips a provider's thought tags from an answer) and one word inside an example Narration ("examined the ancient vase carefully").
- No row is a **verification ritual** for the same reason.
- 15 content rows carry an emphasis word (`Never` 7, `Do NOT`/`Do not` 8, `Only` 1). They are listed in their reasons. Under the post's looser test they would move to booster, and the booster count would be 22.
- 20 rows are tagged booster, fixed process or output limit, and they hold 22 tag hits (O2 and W3 carry two tags each). 19 of those rows have no recorded reason. The one exception is O7: a code comment states the purpose of the fallback prompt. N54 and S13 carry related trial measurements but no recorded failure.

### Trial groups

Each group is one set of rules that a trial can remove on its own. Only rows with no recorded reason are in a group.

| group | what it removes | rows | why these belong together |
|---|---|---|---|
| G1 | Narration boosters, with the example rows that sit inside them | N48, N52 (and N49, N53) | One block of `output_format`: "BAN and NEVER", its bad-phrase list, "CRITICAL! DO NOT repeat", its worked example. Removing the boosters leaves the lists orphaned. |
| G2 | Quantifier boosters and the second telling of the task | Q13, Q16, Q17, Q18 | All four repeat the task and the answer shape that Q2-Q4 and the preset `output_format` already state. |
| G3 | Quantifier movement procedure | Q3, Q4 | The numbered read-and-decide steps. Q5-Q12 stay, so the goal and the answer shape remain. |
| G4 | Options procedure and count cue | O2, O3, O4 | The "Stop the roleplay now" cue, the five descriptions and the demand that each suggestion match one. The count and `{{option_count}}` stay. |
| G5 | Roadway Domains boosters and procedure | W1, W3, W4, W7 | This preset is not the active one. A trial here changes nothing until an author selects it. |
| G6 | Narration response length | N54 | The under/above 150 words rule. A trial can compare against the 2048 token cap alone. |
| G7 | Impersonate one beat | P8 | The only output limit in the Impersonate preset. |
| G8 | Story memory writer | S7, S13 | The scene-split procedure and the 60 to 150 word rule. The parser and the engine's range rule stay. |

Group order from cheapest to dearest: G7, G6 and G1 each change one preset field; then G2, G3, G4 and G8, each one Agent; then G5, which changes an unused preset.

## Sources I could not pin

- The commit that first put `<available_rooms>` into the Quantifier call: `7b6979ca` 2026-05-25 is the oldest commit that changes the phrase count, but the block may have arrived with the preset rendering. Inferred.
- The earlier name of `<PreviousCharactersPresent>`: the glossary commit `253259b1` renamed it, and I did not find the old name in that diff.
- `prompt_merge.rs` headers: no commit in the history records adding them; they are older than the first commit that the path query reaches.
