# Grilling of ticket 12: how a Character or a lore entry enters the prompt

Source: [Decide how a Character or a lore entry enters the prompt](../issues/12-prompt-entry-modes.md), prepared 2026-12-04 at `b71e2940`. A crew session found the facts and wrote the design tree and the questions of round 1. The owner has not answered yet. Nothing here is decided.

The next session starts here: read the tree, then ask the frontier (section 3). After each round, mark the settled nodes and recompute the frontier.

## 1. Facts

Each fact has a label: **known** (read in the code, the data or a stored file), **inferred** (follows from known facts) or **guessed**.

### 1.1 The prompt today (code at `b71e2940`)

- **known** The build of the card structure of [ticket 10](../issues/10-card-structure.md) is not done. It waits for this ticket (map, Not yet specified). So the code still has `summary`, `<KnownCharacters>` and the cards after the history.
- **known** The order of a Narration call (`src/application/prompting/assembler.rs:380-405`, `src/application/prompting/builders/sections.rs:45`):
  1. System: the preset text and the World's `global_rules`.
  2. First user part: `<KnownCharacters>`, `<Persona>`, `<WorldLore>`, `<StoryMemory>`.
  3. The history.
  4. After the history: `<GameState>`, `<CharactersPresent>`, the post-history preset text, the Input, the Guide.
- **known** `<KnownCharacters>` gives each Character her `summary`, or the first three lines of `description` when she has none (`sections.rs:98-125`).
- **known** `<CharactersPresent>` gives each Character present her `description`, `personality`, `scenario`, and her relationship lines to the other Characters present only (`assembler.rs:476-522`, `sections.rs:127-157`).
- **known** The Impersonate call drops only the `<Persona>` layer, because its preset puts the Persona in the system text (`assembler.rs:526`, `data/prompt_presets/impersonate/default.json`). It gets the same Character text as the narrator.
- **known** The Options call reads the Room, the `description` of each Character present and the recent history. The Quantifier reads the id and name of every Character, and the `description` of the Characters present before the latest Message (`src/application/agents/room_context.rs`, `src/application/agents/quantifier/prompt.rs:38-44`). Ticket 10 decided that the Options call gets the same card block as the narrator after the build.
- **known** A Narration reads the Characters present of the Swipe state before it (`src/application/pipeline/job.rs:287`). The Quantifier sets the Characters present after the Narration (`src/domain/model/utils/game_rules.rs:67`). So the Narration in which a Character enters is written before she is present.
- **known** A Trigger fires in the game rules after the Quantifier, and its event record names its Character (`game_rules.rs:72-102`, `EventRecord.trigger.character_id`). So the event Narration knows its Character before it is written.
- **known** The model calls of a Game use one session for each Role (`src/adapters/driven/llm/providers/chat_completions.rs:108`). The Impersonate call has its own system text.
- **inferred** The Impersonate call shares no cached prefix with the narrator calls, because its system text differs. So the cache gives no reason to send the narrator's card block to the Impersonate call. Within the Impersonate calls, any fixed block is cached the same way.

### 1.2 The Redmist data

- **known** Every Redmist Character is named in `global_rules`, which is in the system text of every call. Rule 1 names Gabriella, rule 2 Gabriella, rule 3 Carla, rule 4 Jezebel, rule 5 Lisette and Louise.
- **known** Each Redmist card has three relationship lines (`relationships[].static`). They name: Carla → Gabriella, Jezebel, Louise. Gabriella → Jezebel, Carla, Lisette. Jezebel → Gabriella, Carla, Lisette. Lisette → Gabriella, Louise, Jezebel. Louise → Lisette, Gabriella, Carla.
- **known** The only Scenario (`bodyguard_intro`) names Carla, and starts with Carla present. Julian's card names Carla.
- **known** No card field gives a role. The first line of each `description` is already a cast line: full name, age and role, 14 to 28 tokens (characters ÷ 4). For example: "Louise is Louise Petit, the 25-year-old personal chef of {{user}}."
- **known** That first line holds the surname. A Julian Input that used Louise's surname is one of the confirmed card leaks of the trials (A-3.4, [the baseline faults](baseline-faults.md)).
- **inferred** One full card is about 700 to 820 tokens, of which the example dialogue is 240 to 315 (characters ÷ 4). The card probe measured that the block of five cards adds about 2,600 tokens to each call (+25 %), net of what leaves `<CharactersPresent>` ([card probe](card-probe.md), Cost).
- **known** Only two cards have `secrets` in the minimal form ([`card_probe_cards.json`](card_probe_cards.json)): Gabriella (four passages, about 120 words or 180 tokens: her cut-off family, her past with rich men, how she married Bernard, her plan for Julian) and Jezebel (half a sentence: her talks with Bernard about his will).
- **known** All of `world.json` is about 600 tokens, and `global_rules` about 220. No lore entry exists. Every World rule is a fact that everyone knows ([ticket 10](../issues/10-card-structure.md), Answer).

### 1.3 The card probe ([ticket 11](../issues/11-card-probe.md))

- **known** The rule text and the labels did not hold on `deepseek-v4.1-flash`.
- **known** Scene N5 (Julian asks Carla where Gabriella came from, Gabriella absent): with every card always on, Carla gives Gabriella's secret past in 8 of 9 runs. The leaked words ("She left at eighteen") come only from the `secrets` text.
- **known** Scene N5 with only the short entries (arm 1): the past is not in the prompt, and the model makes up a past that contradicts the card in 2 of 3 runs.
- **known** Scene I2 (Impersonate, Julian asks Lisette one personal question): Julian says "you've been in this house near a decade" in all 12 runs, in every arm. The fact is in Lisette's `scenario` ("For almost a decade, she has been working for the estate") and in her `summary`. No story entry before the call gives it.
- **known** The Impersonate preset already says "Do not act on information {{user}} could not have". The rule text in the card block adds about 70 tokens and changed nothing that the probe can see.
- **known** With every card always on, the card contradictions went from 3 of 30 Narration answers to 0 or 1.
- **inferred** Text that is not in a call cannot leak in that call, except by a guess. So hiding text removes its leak by construction. The open risk of hiding is a guess that contradicts the card. The probe measures that.

### 1.4 The stored stories (three 100-Cycle trials of `redmist_julian`)

Counts are entries of about 200, from `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/judge/story-X.md`, `story-Y.md` and `tmp/ltm09/redmist_julian/trial-1/story.json` (the reference trial).

| Story | Entries with the Character present (Carla, Gabriella, Jezebel, Lisette, Louise) | Entry at which she is first present (of about 200) |
|---|---|---|
| X | 115, 9, 47, 7, 8 | 1, 10, 7, 191, 43 |
| Y | 155, 10, 21, 15, 5 | 1, 15, 19, 71, 91 |
| Reference | 39, 49, 20, 32, 18 | 1, 10, 118, 16, 8 |

- **known** Every Redmist Character is present in every story. Lisette and Louise are present in 5 to 32 entries. A Character absent from most of a story is still named while absent (for example Louise in 5 entries of the reference trial and 6 of Y).
- **known** The stories invent staff that no card holds, with every Character in the prompt: "driver" 15, 7 and 2 times, "gatekeeper" 12 times in Y, "butler" 7 times in the reference trial. No Redmist card is a driver, a gatekeeper or a butler.
- **guessed** So a stand-in in a keyed Character's role would be one more of these, not a new kind of fault.

### 1.5 SillyTavern World Info (the reference for keys)

From `public/scripts/world-info.js:69-82` at `06bde939`:

- **known** The defaults are: scan the last 2 messages, case-insensitive, match a key anywhere (whole words off), no recursion, include the speaker names, and a budget of 25 % of the context.
- **known** An entry must opt in to scan the persona description, the character description or the scenario (ticket 12, Context). An entry can stay loaded for a number of messages after its match (`sticky`).
- **inferred** These are design details with known trade-offs. The crew can settle them by facts (section 4), except where they change what a person sees.

### 1.6 Earlier owner positions that bind this ticket

- The map Destination: an author chooses, for each Character and each lore entry, whether it is always in the prompt or loads when a key appears. So the two basic modes exist.
- Owner, 2026-11-03: a Character named in always-on text loads anyway. To keep a Character out of the story, the author must not name her there. A Character that nobody mentions may never appear, and that can be better than a Character referenced with little knowledge.
- Owner, 2026-11-03: the build moves existing text into new fields, may add keys and remove names from always-on text, and writes no new card prose.
- [Ticket 10](../issues/10-card-structure.md), Answer: every call except the Quantifier sees the same card block, because a call that adds and removes parts is hard to understand and breaks the cache. Trade-off stated there: if the label does not hold on the Impersonate call, the build or ticket 12 must hide more. The probe showed that it does not hold.
- [Ticket 15](../issues/15-story-memory-size.md), Answer: a world fact of the memory is a lore entry of one Game, and it loads with the mechanism of this ticket. The owner is not sure that the world facts are needed. No memory entry loads by a key.

## 2. The design tree

Each node is one item of the ticket's Output, or a decision from the probe. "Needs" names the nodes that must be settled first. "Owner" marks a choice of what a person gets. "Crew" marks a detail that facts settle.

| Node | What it decides | Needs | Who |
|---|---|---|---|
| T1 Modes | What the narrator knows about a keyed Character before her key: nothing, or a cast line | — | Owner (Q1) |
| T2 Secrets of an absent Character | Whether the narrator sees her `secrets` while she is not present | — | Owner (Q2) |
| T3 The player's side | What the Impersonate and Options calls see of the other Characters | — | Owner (Q3) |
| T4 Lore entry scope | Whether lore entries are built with the keyed Characters, or later | — | Owner (Q4) |
| T5 Keys | Name only, or also role words and her Room | T1 | Owner (L1); match rule is crew |
| T6 Scan and stay | What the scan reads, recursion, and how long a loaded Character stays | T1, T5 | Owner for the stay (L2); the rest crew |
| T7 Always-on text | Which always-on text loads a keyed Character it names, and the check in `scripts/validate_data.py` | T1 | Owner (L3); the check is crew |
| T8 Relationship lines | A line that names a keyed Character who is not loaded | T1, T7 | Owner (L4) |
| T9 First-mention lag | Accept or fix the one-call lag; the Trigger case | T1, T6 | Owner (L5); the Trigger case is crew |
| T10 Lore entry form | Its fields, who-knows words, keys and modes | T1, T4 | Crew proposes, owner confirms (L6) |
| T11 Place and cache | Where each kind of text goes, and the cache cost | T1, T2, T3 | Crew (facts), owner only for a cost choice (L7) |
| T12 Cap | A cap on the loaded entries, and which goes first | T1, T5, T6 | Crew proposes, owner confirms (L8) |
| T13 Redmist modes | The mode of each Redmist Character in the check trial | T1, T7 | Owner (L9) |
| T14 Substitute count | How the judge counts a stand-in Character | T13 | Crew (test method) |
| T15 Keyed-mode probe | Whether the keyed mode needs its own probe ticket | T13 | Crew; the coordinator creates the ticket |
| T16 The rule text | Keep or drop the rule text of ticket 10 | T2, T3 | Owner (L10), because it reverses a decision of ticket 10 |

## 3. Round 1: the frontier

Four questions. Their prerequisites are settled: the two modes exist (Destination), the card structure is ticket 10's minimal form, and the probe results are known. No round-1 question needs a run of `card_probe.py` first (section 5).

----
❓ **Q1** - **What does the narrator know about a keyed Character before her key appears?**

A keyed Character loads when a key appears in the story, for example her name. Before that, the narrator can know nothing of her, or one line. Facts:

- The first line of each card's `description` is already a cast line: full name, age and role, about 15 to 30 tokens. A cast line needs no new prose.
- That line holds her surname. A Julian Input that used Louise's surname was a confirmed card leak.
- The stored stories already invent staff that no card holds ("driver" up to 15 times, "gatekeeper" 12, "butler" 7), with every Character in the prompt.
- Your position of 2026-11-03: a Character that nobody mentions may never appear, and that can be better than a Character referenced with little knowledge.

- **Option A: nothing (two modes: always on, keyed).** A keyed Character is out of the story until the Player or the story names her. When she loads, the narrator has her full card. The narrator may invent someone in her role meanwhile.
- **Option B: always a cast line, then the full card on a key.** The narrator knows that she exists and her role, so it can bring her in instead of a stand-in. It can also write her first entry with only the cast line, and invent her look. Her surname is in every call.
- **Option C: the author chooses A or B for each Character (three modes).** The most control for an author. One more mode to build, test and explain.

➡️ Option A. It matches your position of 2026-11-03, and the gain of B (no stand-in) is not shown: the stories invent stand-ins even when every Character is in the prompt. B also puts the surnames back in every call. C can come later if an author needs it.

----
❓ **Q2** - **Does the narrator see the secrets of a Character who is not present?**

Ticket 10 gave every card a `secrets` field: what the Character hides. Only two Redmist cards have one. Gabriella's holds her cut-off family, her past with rich men, how she married Bernard and her plan for Julian. Jezebel's holds her talks with Bernard about his will. Ticket 10 decided that every call sees every card, with a rule text that says others do not know her secrets. Facts from the probe:

- The rule text did not hold. When Julian asked Carla where Gabriella came from, with Gabriella absent, Carla told Gabriella's secret past in 8 of 9 runs ("She left at eighteen"). Those words are only in the `secrets` text.
- When the past was not in the prompt, the model made up a past that contradicted the card in 2 of 3 runs.
- A Character enters a scene one call before the engine marks her present (the Quantifier runs after the Narration). A Trigger names its Character before its Narration is written.

- **Option A: always (as ticket 10 decided).** The narrator can let an absent Gabriella scheme off-stage. Another Character who is asked about her can tell what only she knows, as Carla did.
- **Option B: only while she is present, or when the Player's Input names her for a scene with her, or when her Trigger fires.** Her secrets drive her own scenes, and no other Character can quote them while she is away. Asked about her, another Character may guess, and the guess can be wrong. Her other card text stays in every call.

➡️ Option B. Her secrets act through her, and she acts only while present. B removes the N5 leak by construction. A probe arm then measures whether the guesses contradict the card, before the build. The secrets then sit after the history, so the cached block before the history stays fixed. Gabriella's secrets are about 180 tokens, uncached while she is present.

----
❓ **Q3** - **What do the calls that write for the player see of the other Characters?**

Two calls write for Julian. The Impersonate call writes his Input. In the trials and in Autoplay, every Input is an Impersonate Input. The Options call suggests his next actions. Ticket 10 decided that both see the narrator's full card block. Today the Options call sees only the `description` of each Character present. Facts:

- In the probe, Julian told Lisette "you've been in this house near a decade" in all 12 runs, in every arm. Nobody had told him. The fact is in her card's background text.
- The Impersonate preset already says "Do not act on information {{user}} could not have". The rule text in the card block changed nothing.
- The Impersonate call has its own session and its own system text. So it shares no cached prefix with the narrator, and the cache gives no reason to send it the narrator's block (inferred).
- The Options call was not probed. It can leak the same way, as a suggested action (inferred).

- **Option A: the narrator's card block (as ticket 10 decided).** One block for every call, the simplest build. Julian, and the suggested actions, can use any card fact he never learned.
- **Option B: his own card, the World rules and the story; of the others only the names of those present.** Julian knows only what the World rules state and what the story showed him. He knows how the others look only from the Narrations.
- **Option C: as B, plus the `description` of each Character present (full name, age, role, look).** Julian can name and describe the people in the room. He also gets their surnames and ages, which the trial judge counted as leaks (Louise's surname).

➡️ Option B. It is a view built outside the model, which the research found cuts leaks to 0. Ticket 10 sketched a wider view for this call (the public facts of the others, as in C), but the leaked decade is such a fact. B costs nothing in the cache. A probe arm on the eight Impersonate scenes checks that Julian does not get worse before the build.

----
❓ **Q4** - **When do lore entries arrive?**

A lore entry is a piece of World text with its own mode: always in the prompt, or loaded by a key. The map's destination says that an author chooses the mode of each lore entry. Facts:

- No lore entry exists. The Redmist World has six World rules, about 220 tokens. Everyone knows each of them.
- The build writes no new prose. So the check trial World gets no keyed lore entry, and the trial cannot test one.
- The world facts of the memory would be lore entries of one Game. You are not sure that they are needed.
- The probe showed that words in a text ("only she knows") do not keep a fact from the others. A World secret written as an always-on lore entry would leak like `secrets` (inferred).

- **Option A: build them with the keyed Characters, and leave the Redmist World rules as they are.** An author of a large World can key lore at once. Tests check it, and no trial uses it.
- **Option B: build them with the keyed Characters, and move each Redmist World rule into an always-on lore entry.** The check trial runs the new shape, with no change a player can see. Still no keyed entry in the trial.
- **Option C: design them in this ticket, build them later, when the world facts are decided or a World needs them.** The keyed-Character build is smaller and is tested by the trial. The destination item stays open longer.

➡️ Option C. Nothing in the check trial would use a lore entry. Its first real user, the world facts, is still undecided. This ticket still fixes the lore entry form (L6), so that its keys and modes match the keyed Characters.

## 4. Later questions

They wait for the round-1 answers. "Depends on" names the nodes of section 2.

- **L1 What keys load a keyed Character: her name, also role words ("chef", "cook"), and her Room (the kitchen)?** Depends on T1. Crew facts for the match rule: SillyTavern matches case-insensitive, anywhere in a word, by default. The crew recommends whole words and no case.
- **L2 How long does a loaded Character stay: while present, and for how many Messages after the story last names her?** Depends on T1 and T5. The scan source (the Input, the last entries, the narrator's last reply) and no recursion are crew details.
- **L3 Which always-on text loads a keyed Character it names: the World rules, the always-on cards, the opening Narration, the memory entries?** Depends on T1. Fact: every Redmist Character is named in `global_rules`. A memory entry names who took part, so under "loads anyway" a Character the memory remembers stays loaded while that entry is in the prompt. The `validate_data.py` check follows the answer.
- **L4 What happens to a relationship line that names a keyed Character who is not loaded: dropped, or kept (which loads her)?** Depends on T1 and T7. Your position of 2026-11-03 against thin references points to dropped. Today a line shows only when both are present. In the probe, the line of Louise to an absent Gabriella prevented a contradiction (N10).
- **L5 The first mention by the narrator: accept a one-call lag, or fix it?** Depends on T1 and T6. A key in the Input works at once. A key in the narrator's own reply works on the next call. The Trigger case is a crew fix: the event record names the Character, so her card loads for the event Narration.
- **L6 The lore entry form: fields, who-knows words, keys and modes.** Depends on T1 and T4. The crew proposes the same keys and modes as a keyed Character, and who-knows words in the text (ticket 10). Note the leak risk of a World secret in Q4.
- **L7 The place of each kind of text, and the cache cost.** Depends on T1, T2 and T3. Crew rule: fixed text before the history, text that loads and unloads after it. An owner question only if a choice costs cache, for example a keyed card that stays loaded.
- **L8 A cap on the loaded entries, and which leaves first.** Depends on T1, T5 and T6. At about 750 tokens a card, two loaded cards add about 1,500 tokens to a call.
- **L9 The mode of each Redmist Character in the check trial.** Depends on T1 and T7. Facts: every Character is present in every stored story, Lisette and Louise in 5 to 32 entries. Every one is named in `global_rules`. A keyed Louise or Lisette needs their names removed from rule 5 and from two relationship lines each, which the authoring rule allows.
- **L10 Keep or drop the rule text of ticket 10.** Depends on T2 and T3. It showed no effect and costs about 70 tokens. If Q2 and Q3 hide the text, it has no job left.
- **T14 and T15 (crew, after L9).** How the judge counts a stand-in Character, and whether the keyed mode needs its own probe ticket. If no Redmist Character is keyed in the check trial, the trial cannot test the keyed mode, so the coordinator creates a probe ticket.

## 5. Probe runs

- No round-1 question needs a run of [`card_probe.py`](card_probe.py) before it is asked. Options B of Q2 and Q3 remove the leaked text by construction (section 1.3).
- After the answers, and before the build, one new arm checks the side effects: wrong guesses about an absent Character, and a worse Julian. The arm is a change of the tool (a new layout). The probe arms cost about 238,000 prompt tokens for each run of 18 scenes, and 3 runs are needed ([card probe](card-probe.md), Cost). It is a paid run on OpenCode Go.
- A probe of the keyed mode (T15) needs a keyed Character in the arm. It waits for L9.

## 6. Names

- "Keyed", "lore entry", "cast line", "secrets" and "the rule text" are working names. None enters `CONTEXT.md` before its code lands.
- Say "a key loads her", never "a key triggers her". **Trigger** is a glossary term for an authored event of a Character.
- Say "her card's background text (`scenario`)", not "her scenario". **Scenario** in the glossary is the start of a Game.

## 7. Round 1 answers (owner, 2026-12-05) and round 2

The answers are in the Context of the ticket. Settled nodes: T1 (nothing before the key: two modes), T3 (the player's calls see Julian's own card, the World rules, the story and the names of those present) and T4 (the form now, the build later). T2 is read as "always", from the owner's note (Context). The leak of N5 then stays, so round 2 asks for a probe of the owner's idea against it.

### What the crew settles now, unless the owner says otherwise (2026-12-05)

- **T5 Keys (L1).** The keys are words the author lists for each keyed Character, by default her first name and her full name. A key matches as a whole word, in any case. Role words and Rooms are not keys unless the author lists them.
- **T6 Stay (L2).** A keyed Character stays loaded while she is present, and for 4 Messages after the story last names her. The scan reads the Input and the last 2 Messages, with no recursion (the SillyTavern defaults, section 1.5). The 4 Messages are a guess, to be checked by the keyed-mode probe.
- **T7 Always-on text (L3).** Every always-on text that names a keyed Character loads her (owner, 2026-11-03): the World rules, the always-on cards, the opening and the memory entries in the prompt. `scripts/validate_data.py` warns when always-on text names a keyed Character.
- **T9 First mention (L5).** A key in the Input loads her for that call. A key in the narrator's own reply loads her for the next call, so her first entry can be written without her card. This lag is accepted. A Trigger loads its Character for its event Narration, because the event record names her.
- **T10 Lore entry form (L6).** A lore entry has a text, keys and a mode, as a keyed Character does. Who knows it is said in its text, as for a World rule (ticket 10).
- **T11 Place (L7).** Fixed text goes before the history. Text that loads and unloads goes after it.
- **T12 Cap (L8).** No cap until a World has enough keyed text to need one. Redmist has none.
- **T16 The rule text (L10).** Waits for the probe of round 2.

### Round 2

----
❓ **Q5** - **May the card probe test the Japanese layer?**

The owner's idea: the private text of a card written in Japanese, as a layer of indirection. Two arms on the 18 scenes of [the card probe](card-probe.md), against arm 3 (`minimal_rule`), which leaked N5 in 3 of 3 runs:

- **J1:** only `secrets` in Japanese (Gabriella's four passages and Jezebel's half sentence).
- **J2:** the whole card text of each Character in Japanese.

Each arm counts the leaks, the contradictions, the stated secrets, and any Japanese words in an answer. The crew translates the text for the probe. A third arm, the Impersonate view of Q3, runs on the eight Impersonate scenes, as the Q3 recommendation said.

Cost (inferred from the probe's Cost table): about 0.83 million tokens for J1 (3 runs of 18 scenes, with the judge), about 0.93 million for J2 (Japanese text is longer in tokens, guessed), and about 0.3 million for the Impersonate arm: about 2.1 million tokens on `deepseek-v4.1-flash` and the judge `glm-5.3-flash`, both on OpenCode Go.

**Added on 2026-12-05, after the owner's reply on the round 2 card.** The owner proposed a secrets entry with a leading term chosen by `/writing-for-agents`, or a line about secrets in the prompt. Arms 2 to 4 of the card probe already tried both: a "Secrets:" heading, the rule text at the head of the card block, and the label "Known only to <name>". By `/writing-for-agents`, the rule text was a negation ("Other Characters do not know her secrets"), and it sat before the whole history. A fourth arm tests the positive form:

- **W1:** arm 3 with the heading `Secrets (dramatic irony):` and, in place of the rule text, one line after the history, just before the answer: "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them." About 0.83 million tokens for 3 runs of 18 scenes.

➡️ All four arms (W1, J1, J2 and the Impersonate arm), about 3.5 million tokens with the card writer runs of ticket 24. W1 is the closest to a build.

The first recommendation, before the owner's reply: ➡️ Both arms and the Impersonate arm. The rule text and the labels did not hold, so the probe is the cheapest way to learn whether the layer holds. J2 also tests the decade leak of I2, which comes from Lisette's background text, not from `secrets`.

----
❓ **Q6** - **Which Redmist Characters are keyed in the check trial? (L9)**

- **Option A: none.** All five stay always on, and the keyed mode gets its own probe ticket (T15).
- **Option B: Louise and Lisette.** Their names leave World rule 5 and the relationship lines that name them (Louise 2, Lisette 3), which the authoring rule allows. The check trial then tests the keyed mode.

Facts: every Character is present in every stored story, Lisette and Louise in 5 to 32 entries of about 200; every one is named in `global_rules`; the five cards cost about 2,600 tokens.

➡️ Option A. The check trial measures the memory. Keying two Characters also changes the story, so a difference in the trial would have two causes. The five cards are small, so the keyed mode saves little here.

----
❓ **Q7** - **What happens to a relationship line that names a keyed Character who is not loaded? (L4)**

- **Option A: dropped while she is not loaded.** It does not load her.
- **Option B: kept.** By T7 it then loads her, so she is loaded whenever a card that names her is in the prompt.

Facts: today a line shows only when both Characters are present. In the probe, with every card always on, Louise's line about an absent Gabriella prevented a contradiction (N10). The owner's position of 2026-11-03 is against thin references to a Character.

➡️ Option A. Under B, a keyed Character named on an always-on card is never out of the story, and the keyed mode does nothing for her.


### Round 2 answers (owner, 2026-12-05)

- **Q5.** All four paid runs: W1, J1, J2 and the Impersonate arm, with the card change writer runs of ticket 24. The crew translates the card text for J1 and J2.
- **Q6 (L9).** Option A: no Redmist Character is keyed in the check trial. T15 is settled: the keyed mode gets its own probe ticket, which the resolution of this ticket creates.
- **Q7 (L4).** Option A: the line is left out while she is not loaded, and it does not load her.
- **The crew defaults** of this section stay as proposed.
- **N5 is a weak case of a leak.** The owner asked whether Carla knowing Gabriella's past was a creative reading. Her words follow the `secrets` text, so the facts are not made up. But Carla came from Bernard's protection detail and watches Gabriella closely, so an author could let her know: the leak count of N5 rests on the scene set's choice of who may know. The new arms report N5 apart, with the judge's split between a stated fact and hearsay.
