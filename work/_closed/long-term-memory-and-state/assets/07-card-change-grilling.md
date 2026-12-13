# The grilling of the card change: design tree, facts and round 1

Source: [Decide what a card change of one Game holds and who writes it](../issues/07-card-change.md). A crewmate prepared this on 2026-12-04 at `b71e2940`. It is not the answer. The coordinator asks the owner, and the next session starts from this file.

Labels: **known** (read in the code, the data or a stored record at `b71e2940`), **inferred** (follows from known facts), **guessed** (no evidence).

## What is already fixed

These need no question. The owner fixed them at charting (map Notes, "Card changes"), or an earlier ticket decided them.

- A card change applies to one Game. It is saved against the Character of that Game. The World card stays as the author wrote it.
- A writer changes the card directly. No person approves it. A person can view, edit and revert a change in the dashboard.
- Each card change records the Message and the Swipe that made it. A Retry, a swipe switch or a delete that removes that Swipe also removes the change. The list of changes is the version history of the card in that Game.
- A card change for the World, and a Persona memory that goes into the next Game, are out of scope (map, Out of scope).
- The card has the minimal form of ticket 10: the SillyTavern fields as written, one new field `secrets`, no `summary`. A card change can change `secrets` like any other field. The rule "she knows her own card" covers a card change ([10](../issues/10-card-structure.md), Answer).
- The label "known only to her" does not hold on this model. [12](../issues/12-prompt-entry-modes.md) decides which card text stays out of which call ([11](../issues/11-card-probe.md), Answer). A card change follows the rule of the field that it changes.
- The memory is three lists: memory entries, the Character memory and the world facts. No part of the memory is a text that a writer rewrites from its own earlier version. Every entry is written once at the history cut. The Character memory also changes while the Character is absent (map Notes, "The memory in principle"; [05](../issues/05-memory-candidates.md), Answer, change 2).

## The facts

### The card today

- **known** The text fields of a Character card are `description`, `personality`, `scenario`, `example_dialogue` and `summary`. A Character card also has `relationships` (`with`, `static`, `dynamic`), `inventory`, `triggers` and two image paths (`src/domain/model/character.rs`). The card structure of ticket 10 is not built yet: no `secrets` field exists, and `summary` is still read.
- **known** A Character card belongs to a World. The table `characters` has `world_id` and `UNIQUE(key, world_id)`, so every Game of one World reads the same row (`src/adapters/driven/storage/utils/plumbing.rs`). The seed adds a card only when its id is absent (`src/bootstrap/load.rs`), so an author's later change to a data file does not reach the database.
- **known** A Persona card belongs to no World. The table `personas` has one row for each Persona, and a Game names its Persona by `persona_key`. `PersonaCard` has `inventory` and no `relationships`.
- **known** No Redmist card has a relationship toward the Persona. Each of the five cards has three relationship lines, all toward other Characters (`data/characters/redmist_estate/*.json`).
- **known** Every Redmist relationship line sets `dynamic` to a two-word label, for example Carla toward Gabriella: "deep suspicion". `Relationship::display_text` shows `dynamic` when it is set. So the prompt shows "→ Gabriella: deep suspicion", and the author's sentence in `static` reaches no prompt. The stored call `~/.local/share/chronicler-evidence/long-term-memory-and-state/ltm17/redmist_julian/trial-1/calls/02670-narration.md`, line 237, shows it. Ticket 10 assumed that `static` reaches the prompt ("It is her view of another Character and drives her behaviour").
- **known** No prompt part reads `inventory`. The Quantifier and the Options prompts read `description` only (`src/application/agents/room_context.rs`).
- **known** The Narration gets the Persona card in a `<Persona>` block before the history. The Impersonate call has no `<Persona>` block, and its preset holds the Persona's text (stored call `02672-impersonate.md`, lines 12 and 18).
- **known** The dashboard shows a Character only as a portrait in the visual sidebar. No view shows card text (`docs/diataxis/reference/frontend/dashboard.md`).

### Card text that goes stale in play

- **known** Louise's `scenario` ends "Goals: Louise doesn't know a lot about {{user}}, but she's eager to learn about their tastes". In the check trial of ticket 17, on day 1 of the story, Julian tells her he takes his eggs hard and his tea strong, and she sits across from him at dinner. Her card still says she knows little about him (memory entries from `#1412` to `#1424`, `assets/scene-entries-build/writer-calls.jsonl`).
- **known** Julian's card says he is "slightly overwhelmed by his sudden inheritance" and "has arrived at the Redmist Estate". On day 1 of the same trial, he funds the clinic, hires a mason and plans a settlement with a cousin.
- **inferred** In a 100-Cycle story (about one and a half story days), the lasting changes to a Character are mostly her situation, her goals and how she stands toward a person. In the 36 memory entries of the check trial, no Character changes her look or her personality.

### Marinara Engine (ME), for comparison

From [How Marinara Engine keeps memory with its agents](marinara-memory.md), sections 5, 6 and 9.3.

- **known** The Card Evolution Auditor proposes a change every 8 Messages. It counts "changed job, home, body, powers, core beliefs, relationships, backstory, appearance, or long-term circumstances". It ignores "temporary mood, current scene location, transient clothing, injuries already healed, and vague implications". Its prompt says: "False positives are worse than missed changes."
- **known** A change names one field, the old text word for word, and the new text. The write replaces the old text by the new text. The prompt reads the whole changed card again for each reply. ME has no list of changes over an authored card.
- **known** A person approves each change, because the edit changes the card of every chat, and nothing links it to its Message. A change of one Game with a Message and Swipe pin removes both risks (inferred in that asset).
- **known** ME has no Persona card change.
- **known** For a person's edit, ME has two patterns. A tracker edit is laid over a regenerated reply and is retired by the next tracker run that changes the field. A person's edit of a Lorebook Keeper entry takes the entry out of the Agent's control.

### The engine around a card change

- **known** Retry, swipe switch and delete act only on the last Message (`GameWriter::switch_swipe` and `delete_last` in `src/application/generation/gate.rs` refuse any other Message). So a story move can only remove the newest card change. An edit (`GameWriter::edit`) changes the active Swipe text of any Message and changes nothing else.
- **known** Memory entries are rows of `memory_entries`, each pointing at the `message_swipes` row whose Job wrote them, with `ON DELETE CASCADE`. The narrator reads the entries of the active Swipes before the Job's place. So Retry, switch and delete need no code of their own ([17](../issues/17-build-scene-entries.md), Answer).
- **known** Each memory entry has `took_part`: the cast names of who took part in the scene, written by the writer by the Marinara rule ("A character merely mentioned ... while absent is NOT a participant"). In ticket 16, 1 name of 188 was outside the cast. The Characters present of the Swipe state are not a source: one story has 14 to 20 wrong State lines.
- **known** The shared two-try call is `LlmCallRecorder::complete_and_read` (`src/application/llm_recorder.rs`). A failed or refused answer gets one more try, and both tries are recorded.
- **known** The hooks are before-narration (the memory writer), after-narration (the Quantifier) and end-of-Job (the Options) (`src/application/agents/trait_def.rs`). [21](../issues/21-write-the-story-memory-after-the-response.md) moves the memory writer after the response.
- **inferred** A 100-Cycle story is about 41,000 tokens ([model context](model-context.md)), so about 410 tokens for each Cycle. At the default history size of 65,536 tokens, the first history cut comes after about 160 Cycles. At the trial size of 16,000 tokens, it comes at about Cycle 40.
- **inferred** While the Messages that cause a change are in the history, the narrator reads them. A card change matters to the prompt only after those Messages leave the history.
- **inferred** Text before the history is in the cached prefix, and the card block of [12](../issues/12-prompt-entry-modes.md) probably sits there (the working layout of ticket 11). A change to that text loses the cache of everything after it. A history cut already loses the cache of the history. So a card change written at a cut costs little extra cache. A card change written in another Cycle loses the cache of the whole history for the next call.

### The research

- **known** A changed fact is the weakest point of every memory method. Every method scored at most 28 % on a changed fact that needs two steps ([LLM memory research](llm-memory-research.md), section 2.6).
- **known** Nobody has measured whether a model can tell a durable change from a passing detail ([15](../issues/15-story-memory-size.md), Answer, "Not known"). The memory test scores one text block, so it cannot score a card change.

## The line between a card change, the Character memory and the world facts

The crew's proposed line. It holds under option A of Q1. Under option B, the card change and the Character memory are one list.

| Part | One job | Test | Example from the check trial |
|---|---|---|---|
| Memory entry | What happened in one scene | An event, with a time and a place | Julian and Louise talk in the kitchen at seven |
| Character memory | What she did, saw, was told and learned | Something that she knows | Louise was told that Julian takes his eggs hard and his tea strong |
| World fact | What is true of the world, whoever knows it | A thing, a number, a place, a debt, a contract | Alistair owes a moneylender on Collier's Row |
| Card change | Who she is now, where her card is no longer true | A sentence of her card is now false, or the author would write it into her card if the story started now | Louise's goal "doesn't know a lot about {{user}}" is false. She now trusts Julian, a relationship line that her card does not have |

- **inferred** One event can cause lines in several parts. That costs tokens, and every line comes from the same Messages (the rule of ticket 15).
- **inferred** A role change of a Character ("Carla is now head of security") is a card change, because it makes a sentence of her card false. A fact that names her but changes nothing of her card ("Carla fitted a relay in Julian's phone") is a world fact or a memory entry.
- **inferred** Who learned a secret is a line in the learner's memory (the Character memory, or the story memory for the Persona). It is not a change to the card of the Character who hides it.

## The design tree

Each node gives what it waits for. "Crew" marks a point that facts or a measurement settle, with no question to the owner.

1. **What a card change is.** Q1 (round 1).
   1. Which kinds of lasting change count. Q4 (round 1).
   2. How a change reaches the prompt. It follows from Q1: under A, the whole current card. Under B and C, the author's card with dated lines under it.
   3. The fields of each kind (crew, after Q1 and Q4). Recommended mapping under Q4 A: situation and goals in `scenario`, secrets in `secrets`, a relationship as a relationship line. `name`, `example_dialogue`, `triggers`, `inventory` and the images do not change. `example_dialogue` is an example of her voice, not a fact.
   4. The `dynamic` field (crew, after Q1). Under A, a change of a relationship replaces the line that the prompt shows, and the author's line stays in the version history. The data that prefills `dynamic` goes to [12](../issues/12-prompt-entry-modes.md) and the card structure build.
   5. Can a card change come from a scene where she was absent? Later, after Q1 and Q4.
   6. The space of the lines, and which line leaves the prompt. Later, only under Q1 B or C.
2. **The writer.**
   1. When it runs: at the history cut, after each Narration, or every few Messages. Later, after Q1. Under B, the memory principle already puts it at the cut.
   2. Whether the memory writer's call also writes the card changes (crew, by measurement, after 2.1). Ticket 15 lists this as not known. ME does it in one call and has code patches for mixed-up answers.
   3. The failure rule (crew). The previous card stays. The call gets its second try through `complete_and_read`. If the writer runs at the cut, the Messages of a failed call go to the next cut, as for the memory entries.
   4. The check of the old text (crew, under Q1 A). A change names the passage it replaces, word for word, as in ME. A change whose passage is not in the current card is a failed answer.
   5. The measurement before the build (crew). A prototype on stored stories, as ticket 16 did: the writer runs over the Messages of story A, and the owner reads the changes and gives a go or a no-go.
3. **The Persona card.** Q2 (round 1).
4. **A person's edit.** Q3 (round 1).
   1. A person's revert of a change that a later change built on (crew, under Q1 A). The revert restores the passage. A later change whose old passage no longer matches shows as a conflict in the view.
5. **An edit of an older Message.** What happens to a card change that the old text made. Later, after Q1 and Q3. The same question is open for the memory entries (map, Not yet specified), so one rule for every writer is better.
6. **The view in the dashboard.** Later, after Q1 and Q3, and after [19](../issues/19-memory-view.md). A prototype with `/impeccable`.
7. **The facts for the build ticket.** See the last section.

## Round 1

----
❓ **Q1** - **When something lasting changes about a Character, does her card text change?**

The owner fixed that a Character card can change inside one Game, with a list of changes as its version history. The owner also fixed the rule that no part of the memory is a text that a writer rewrites from its own earlier version. The card is not one of the three memory lists, so it is open whether that rule covers the card.

Example from the check trial: Louise's card says "Louise doesn't know a lot about {{user}}, but she's eager to learn about their tastes". On day 1 Julian tells her how he takes his eggs and his tea, and she sits with him at dinner.

- **Option A: her card text changes.** The writer replaces the passage that is no longer true. The model reads one card that is true now. The author's text and every change stay in the version history. What she did, was told and learned stays a separate list, the Character memory. The card keeps about its size.
- **Option B: her card stays as written, with dated lines under it.** Each lasting change is a dated line under her card ("day 1: Louise knows Julian's tastes and ate with him"). These lines are her Character memory, so one list for each Character holds both. No text is rewritten. The old sentence stays in the card, and the model must see that the newer line replaces it. The lines grow with the story.
- **Option C: two lists, and neither rewrites.** The card changes are dated lines under her card, separate from her Character memory. It keeps the split between who she is and what she knows, and it keeps the rule. The old sentence stays, as in B, and there are two growing lists for each Character.

Facts:
- **known** Card text goes stale in play: Louise's goal on day 1, and Julian's "has arrived at the Redmist Estate".
- **known** ME replaces the old text with the new text, and the prompt reads the whole changed card. ME has no lines over an authored card.
- **known** Every memory method scored at most 28 % on a changed fact that needs two steps. A card that holds both the old and the new sentence is that case (inferred).
- **inferred** Option A rewrites one passage, not the whole card. Each change names its Message, and the author's text stays in the version history. So a change cannot drift from cut to cut as the rewritten summary of the base did.
- **known** Only the newest change can leave through a story move, because Retry, switch and delete act only on the last Message.

➡️ Option A. The card is the model's picture of who she is now, and a stale sentence beside a newer line is the case that every memory method handles worst. The rule against rewriting was made for a summary written from its own earlier summary. A change of one passage, with the author's text kept, does not have that fault (inferred).

----
❓ **Q2** - **Does the Persona's card change during a Game?**

The Persona is the protagonist that the player plays. The Narration reads the Persona card in a `<Persona>` block, and the Impersonate call and Autoplay play the Persona from its text.

- **Option A: yes, as a Character card does.** Julian's card follows the story in this Game only, and the stored Persona stays as written for other Games. The Impersonate call and Autoplay play a Julian who is no longer "slightly overwhelmed" after he runs the estate. The writer changes the protagonist that the player chose, and the player can revert it in the dashboard.
- **Option B: no.** The Persona card stays as the player chose it. What Julian did and learned is in the story memory only. The Impersonate call keeps reading "has arrived at the Redmist Estate" for the whole Game.
- **Option C: only a person changes it.** No writer touches the Persona card. A person can edit it for this Game in the dashboard. The player keeps full control, and a stale card stays stale until the player edits it.

Facts:
- **known** A Persona belongs to no World and plays many Games. One stored card serves each Game that names it.
- **known** Julian's card holds text that goes stale: "slightly overwhelmed by his sudden inheritance", "Now, Julian has arrived at the Redmist Estate". In the check trial, he funds a clinic and plans a settlement with a cousin on day 1.
- **known** The Persona card has no relationship lines.
- **known** ME has no Persona card change. The map Notes say a memory for the Persona is most likely the same as the story memory.

➡️ Option A. The Impersonate call and Autoplay play Julian from his card. A card that stays on day 1 pulls him back to day 1 for the whole Game (guessed). A change applies to this Game only, and the player can see and revert it.

----
❓ **Q3** - **What does a Retry do to a person's edit of a card?**

The owner fixed that a writer's change belongs to the Swipe that made it, so a Retry, a swipe switch or a delete that removes that Swipe also removes the change. A person's edit in the dashboard is made by no Swipe.

- **Option A: a person's edit belongs to the Game.** No Retry, swipe switch or delete removes it. A later writer change can still change the same part of the card again.
- **Option B: a person's edit belongs to the Game and locks that part.** No story move removes it, and the writer does not change that part again until the person unlocks it. It needs a lock control in the view.
- **Option C: a person's edit belongs to the last Swipe at the time of the edit.** A Retry or a delete of that last Message removes it, as it removes a writer's change. A person who edits and then presses Retry loses the edit.

Facts:
- **known** ME tracker edits survive a regenerated reply and are retired by the next tracker run that changes the field. A person's edit of a Lorebook Keeper entry takes it out of the Agent's control.
- **inferred** If the writer runs at the history cut, it sees only the Messages that leave. After a person reverts a false change, the writer gets the same change again only if newer Messages support it.
- **known** [Decide the memory view of the dashboard](../issues/19-memory-view.md) has the same open question for an edit of a memory entry.

➡️ Option A. A person's correction is not a part of the story, so a story move should not take it away. A lock adds a control that is not needed while the writer sees only new Messages (inferred). One rule for a card edit and a memory entry edit is easier to understand.

----
❓ **Q4** - **Which kinds of lasting change can a card change hold?**

The map keeps a watch list out of scope until a trial shows a fault or this ticket includes it: mood, clothes, wounds, items, money, quests, needs, and the unused card fields `relationships[].dynamic` and `inventory`.

- **Option A: who she is and where she stands.** Her role and situation, her goals, how she stands toward a person (the Persona included), and her secrets. Her look and her personality stay as the author wrote them. The watch list stays out.
- **Option B: A, plus a lasting change to her look or her personality.** A scar, cut hair, a temper that hardens. This is ME's list. The writer can change the author's design of the Character, and a wrong change stays for the rest of the Game unless a person reverts it.
- **Option C: B, plus items and money.** The card also tracks what she owns and carries, through `inventory`, which no prompt reads today. It is a state tracker inside the card.

Facts:
- **known** ME counts body and appearance, and ignores mood, place, clothes and healed injuries. Its prompt says that a false change costs more than a missed one.
- **inferred** In the 36 memory entries of the check trial, the lasting changes are of situation, goals and relationships. No Character changes her look or her personality.
- **known** No Redmist card has a relationship toward Julian. A change of how she stands toward him needs a new relationship line.
- **known** No prompt reads `inventory`.

➡️ Option A. It covers what the trial stories change, and it keeps the author's design of each Character safe from a wrong change. A change of look or items can come in when a trial shows a fault that it causes.

## The later questions

| Question | What it waits for |
|---|---|
| Can a card change come from a scene where she was absent? Facts: the memory entries already record who took part, and with every card in the prompt Carla told an absent Gabriella's secrets in 8 of 9 runs ([11](../issues/11-card-probe.md)) | Q1 (under B the owner's answer for the Character memory, "yes", applies) and Q4 |
| When does the writer run: at the history cut, after each Narration, or every few Messages? A person sees it: at the default size the first cut is after about 160 Cycles, so a card would not change before then. A change outside a cut loses the cache of the history | Q1 (under B the memory principle puts it at the cut) |
| How much space do the lines get, and which line leaves the prompt first? | Q1 B or C |
| What happens to a card change when a person edits the older Message that made it? | Q1, Q3, and the same question for the memory entries (map, Not yet specified) |
| The view of the card changes in the dashboard: where it lives and what it shows | Q1, Q3 and [19](../issues/19-memory-view.md) |

## The facts that the build ticket needs

- **known** Storage. A new table for each Game's changes, by the pattern of `memory_entries`: a row points at the `message_swipes` row whose Job wrote it, with `ON DELETE CASCADE`. A migration takes the next free step and raises `LATEST_VERSION` (map Notes, "Standing rules"). A person's edit is a row with no Swipe under Q3 A or B.
- **inferred** The read. The prompt builds the card of a Character from the World card and the changes of the active Swipes before the Job's place, as the narrator reads the memory entries.
- **known** The order. The card structure of ticket 10 is not built, and its build waits for [12](../issues/12-prompt-entry-modes.md). A card change of `secrets` needs that build first.
- **known** The relationship data. Every Redmist line sets `dynamic`, so the author's `static` sentence reaches no prompt. The card structure build or [12](../issues/12-prompt-entry-modes.md) must decide this before a card change replaces a relationship line.
- **known** The writer. A new Agent, through `complete_and_read` for its second try. If it runs at the cut, it shares the step and the order of [21](../issues/21-write-the-story-memory-after-the-response.md).
- **known** The dashboard. A change kind for the counters (`src/domain/model/change.rs`) once a view shows the changes.
- **inferred** The check. The memory test cannot score a card change. A prototype on stored stories, read by the owner, comes first, as in ticket 16. The trial pack must show the card changes of each Cycle (map, Not yet specified, "The reading pack").
- **known** A replay. A seam case reads the measured writer answers through the engine's reader (map Notes, "A build replays the measured answers").

## Round 1 answers (owner, 2026-12-05)

Each question went as recommended: Q1 A (the card text changes), Q2 A (the Persona card changes, in this Game only), Q3 A (a person's edit belongs to the Game) and Q4 A (who she is and where she stands). The answers are in the Context of the ticket.

What the answers settle in the design tree, with no further question (crew, 2026-12-05):

- **1.2 How a change reaches the prompt.** The prompt reads the whole current card of each Character in this Game: the World card with the changes of the active Swipes and the person's edits laid over it.
- **1.3 The fields.** A change replaces one passage, or adds a relationship line. It can change the role sentence at the head of `description` (for example "the 25-year-old personal chef of {{user}}"), but not the look that follows it. It can change `scenario` (situation and goals), `secrets` and a relationship line, and it can add a relationship line, for example toward the Persona. `name`, `personality`, `example_dialogue`, `triggers`, `inventory` and the images do not change. In every Redmist card the role is the first sentence of `description` (known, `data/characters/redmist_estate/*.json`).
- **1.4 The `dynamic` field.** A relationship change replaces the line that the prompt shows, and the author's line stays in the version history. What `static` and `dynamic` mean is decided first by [12](../issues/12-prompt-entry-modes.md) or the card structure build.
- **1.6 The space of the lines.** Not needed: under Q1 A the card keeps about its size.
- **2.3 and 2.4 The failure rule and the check of the old text.** A change names the passage it replaces, word for word. A change whose passage is not in the current card is a failed answer. It gets its second try, and if that fails the card stays as it was.
- **2.5 The measurement before the build.** A prototype writer runs over the Messages of story A, and the owner reads the changes and gives a go or a no-go, as in ticket 16. That measurement also settles 2.2, whether the memory writer's call writes the card changes too.
- **4.1 A revert that a later change built on.** The revert restores the passage. A later change whose passage no longer matches shows as a conflict in the view.
- **5 An edit of an older Message.** In the first build, an edit of an older Message changes no card change, as the owner left it for the memory entries ([19](../issues/19-memory-view.md), Answer). It stays with the open item of the map.
- **6 The view.** The view of the card changes gets its own prototype ticket after this one, as the memory view did.

## Round 2

----
❓ **Q5** - **When does the card writer run?**

Example from the check trial: on day 1, Julian tells Louise how he takes his eggs and his tea. Her card still says that she "doesn't know a lot about {{user}}". The question is when her card changes.

- **Option A: at the history cut, in the memory write after the response.** Her card changes when the Messages that tell it leave the history: about 30 to 40 Cycles later at the trial size, and about 120 to 160 at the default size (inferred: a cut keeps 75 % to 100 % of the history space, at about 410 tokens for each Cycle). Until then the narrator reads those Messages in the history. It adds one or two calls to each cut, a few seconds of the memory write while the controls are greyed out.
- **Option B: after each Narration.** Her card changes in the same Cycle. It is one more call each Cycle, and the controls stay greyed out for that call every Cycle.
- **Option C: every 8 Messages, as Marinara Engine does.** Her card changes within about 4 Cycles. The controls stay greyed out for that call every fourth Cycle.

Facts:
- **inferred** A card change matters to the narrator only after the Messages that cause it leave the history. While they are in the history, the narrator and the Impersonate call read them (stored call `02672-impersonate.md` has the history).
- **known** A memory writer call took about 4 to 11 s in the check trial. The owner chose that the story controls stay greyed out while a Game is busy ([21](../issues/21-write-the-story-memory-after-the-response.md), Context).
- **inferred** The size of each option, from the sizes of the check trial (100 Cycles, 3.4M tokens, about 410 tokens for each Cycle, about 2,600 tokens for the cards): at the cut, about 12 calls of about 7,000 tokens (about 2.5 % more tokens); after each Narration, about 100 calls of about 4,000 (about 12 %); every 8 Messages, about 25 calls of about 4,700 (about 3.5 %). For comparison, the Quantifier costs 383,000 tokens, 11 % of the trial (known, `summary.json`).
- **inferred** The card block sits before the history, in the cached prefix. A cut already loses the cache of the history, so a change at the cut costs no extra cache. A change in another Cycle loses the cache of the history for the next call.
- **known** At the cut, the memory entries of the same Messages already name who took part in each scene (`took_part`). Q6 can use them under option A.

➡️ Option A. The narrator reads the Messages until they leave, so a change before the cut adds little to the story, and the other options make the player wait every Cycle or every fourth Cycle. What it gives up: the dashboard shows no card change before the first cut, about 160 Cycles into a Game at the default size.

----
❓ **Q6** - **Can a card change come from a scene where she was absent?**

Example: in the library, Julian tells Jezebel that he will make Carla head of security. Carla is not in the room. The question is whether Carla's card changes then.

- **Option A: only from a scene she took part in.** Carla's card changes when she is told, in a scene she takes part in. Until then, Julian's decision is in the memory entry of the library scene. Her card holds only what she would know.
- **Option B: from any scene.** Carla's card says head of security at once. She knows her own card (ticket 10), so in her next scene she can act as if someone had told her.

Facts:
- **known** Ticket 10 decided the rule "she knows her own card". A card change follows it.
- **known** With every card in the prompt, Carla told an absent Gabriella's `secrets` in 8 of 9 runs ([11](../issues/11-card-probe.md), Answer). Text on a card reaches the scenes of that Character.
- **known** The memory entries record who took part in each scene, by the rule that a Character merely mentioned while absent is not a participant. In ticket 16, 1 name of 188 was outside the cast.
- **known** The owner answered "yes" for the Character memory: it also changes while the Character is absent (map Notes, "The memory in principle"). That list holds what she carries, not who she is.

➡️ Option A. A card that changes behind her back tells her what she has not learned. The decision is still in the story memory, so the narrator can use it when she is told.

