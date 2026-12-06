# The grilling of the story memory type: design tree, facts and round 1

Source: [Decide the story memory type a person chooses](../../../issues/pending/62-question-memory-type-a-person-chooses.md). A crewmate prepared this on 2026-12-05 at `b2c37c3f`. It is not the answer. The coordinator asks the owner, and the next session starts from this file.

Labels: **known** (read in the code, the data or a stored record at `b2c37c3f`), **inferred** (follows from known facts), **guessed** (no evidence).

In this file, **the short form** is the form of [ticket 18](../issues/18-short-form-memory-test.md): one summary for each writer call, with 5 events and 2 key facts. **High** is one summary for about 2,000 tokens of Messages, **medium** one for about 4,000. **Story A** is `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1`, the story that ticket 18 measured.

## What is already fixed

These need no question.

- The engine offers the short form beside the memory entries, as a story memory type that a person chooses (owner, 2026-12-05, after reading the Answer of [18](../issues/18-short-form-memory-test.md)).
- The memory principle holds for both types (map Notes, "The memory in principle"). Each item is written once from the Messages that leave at a history cut, and it never changes. No item is rewritten from an earlier item. The opening Narration stays in the prompt, word for word. The oldest item leaves the prompt when the list passes its space, and it stays stored. Each item is tied to the Swipe whose Job wrote it, and the list keeps its previous value when a writer call fails.
- A form that combines or shortens old summaries is out of scope ([18](../issues/18-short-form-memory-test.md), "Not in scope").
- The writer runs after the response, in the write ahead of [21](../issues/21-write-the-story-memory-after-the-response.md). The writer before the narrator call stays as the backup. The story controls are greyed out while it runs, and three places say "Writing the story memory" ([the write-ahead plan](write-ahead-build/plan.md), section 9).
- The Memory tab of [19](../issues/19-memory-view.md): an edit is a new version beside the writer's item, a kept item counts in the list's space, and the edit and the keep go with the item's Swipe. Its build is [22](../../../issues/pending/61-feature-build-memory-view.md).
- The player's story stays whole. A memory goes to the model only, and a person sees it in the Memory tab (map Notes).
- A card changes only from a scene that the Character took part in. The memory entries of the same Messages name who took part (`took_part`) ([07](../issues/07-card-change.md), Answer, Q6).

## The facts

### The measurement (ticket 18)

- **known** On the 35 kept questions of story A over 3 runs: memory entries 92 % (89 to 97), high 78 % (74 to 80), medium 66 % (66 to 66), no memory 0 %, the whole story 95 % ([short form](short-form.md), "The score"). A gap under about 10 points is noise.
- **known** One summary is about 340 tokens at both frequencies. The list costs about 65 tokens for each Cycle at high, 36 at medium, and 105 for the memory entries.
- **known** The short form loses small exact values, places, times of day and reasons. Every loss is in the writer, not the narrator ([short form](short-form.md), "The questions that the short form misses").
- **known** No summary says which day it is, because the form has no story time. F40 ("How many days remain until the master-key handoff?") fails in every run of both frequencies. Every run keeps "Friday at ten". The memory entries answer F40 in every run.
- **known** Medium loses what high keeps: F18 (the gatekeeper's cousin) and F26 (since three o'clock) in every run. F05, F19 and F40 are lost at both frequencies.
- **known** The measured writer gets only its Messages and the cast names. It gets no earlier summary ([`short_form_high.json`](candidates/short_form_high.json), `writer_user`). The two candidates differ only in `part_tokens` (2,000 and 4,000).
- **known** The prompt asks to "Keep the exact names, numbers and objects", and gives no longer list of what to keep. The memory entry prompt has a long list (`src/application/agents/memory/prompt.rs:51`). Part of the gap may be the prompt (inferred in ticket 18, not measured).
- **known** 51 of 51 writer calls answered on the first try and could be read. The largest answer was 442 tokens.
- **known** The writer side of a run of 5 cuts costs about 26,200 tokens at high (11 calls), 23,400 at medium (6 calls) and 30,000 for the memory entries (5 calls). One run of the memory test at high costs about 715,000 prompt tokens in all, questions included.
- **known** The tool splits a cut evenly at Message boundaries. The engine splits greedily at 4,000 tokens (`HistoryCut::writer_calls`, `src/domain/model/history_cut.rs:117`). On story A, a greedy split at 4,000 gives one medium call of a single Message ([short form](short-form.md), "The two frequencies").

### One scene in the three forms (story A, run 1)

Gabriella meets Julian and Carla in the marble hallway, then Julian sees Jezebel in her office.

| Form | What the narrator gets of the hallway |
|---|---|
| Memory entries, `#537 to #540` | "Day 1, morning, The marble hallway of the mansion. Took part: Julian, Carla, Gabriella." Gabriella wears "a lavender gown and pearls", warns of "a draft in the east wing", and says "she would be in the west parlor that afternoon" ([entries](scene-entries/entries-r1.md)) |
| High, `#538 to #548` | One bullet: Gabriella, "dressed in lavender silk", offers a tour and warns of a draft. No west parlor. No day. The same summary also holds Jezebel's office ([summaries](short-form/summaries-r1.md)) |
| Medium, `#524 to #548` | One bullet: "Gabriella intercepted them in the marble hallway offering a house tour and warning of a draft". No colour, no west parlor, no day |

- **known** F07 (the colour of the gown) and F08 (the west parlor) come from this scene. Medium misses both in every run. High misses F07 in 1 run of 3 and F08 in 2 of 3.

### The size against the space

The list gets half the history space (`LayerRenderer::cut_of`, `src/application/prompting/assembler.rs:255-271`). At a large window the history keeps its full size, and the list gets half the history size beside it ([17](../issues/17-build-scene-entries.md), Answer).

| History size | Space of the list | Memory entries hold | High holds | Medium holds |
|---|---|---|---|---|
| 16,000 (the trial size) | 8,000 | about 76 Cycles | about 123 | about 222 |
| 65,536 (the default) | 32,768 | about 312 Cycles | about 505 | about 908 |

- **inferred** From the rates above ([short form](short-form.md), "The space of the list").
- **inferred** At the default size, the first cut comes after about 160 Cycles. So the oldest high summary leaves the prompt after about 665 Cycles of play, and the oldest memory entry after about 470.
- **inferred** At the default size, medium's smaller size changes the prompt only in a Game longer than about 665 Cycles. Below that, both frequencies show every summary.

### Where a choice could live (the engine at `b2c37c3f`)

- **known** The Connection holds the model, the key, the window and the history size (`LlmConnection`, `src/domain/model/settings.rs:337-364`, `max_history_tokens` at `:355`). One Connection can serve several roles and every Game. The history size lives there because it depends on the model's window ([08](../issues/08-history-cut.md)).
- **known** The story memory writer has no Connection slot of its own. It uses the Narration slot's Connection (`Job::story_memory_call`, `src/application/pipeline/job.rs:383-390`). So a person who points the Narration slot at another Connection also moves the writer.
- **known** `AppSettings` holds the Connections, the role slots, the text check, the Agent list and the preset registry (`src/domain/model/settings.rs:458-476`). Its Agent list names the Quantifier and the Options agent only. The story memory writer is not in it, and it always runs (`AgentConfig::defaults`, `src/domain/model/agent.rs`, and `src/bootstrap/wiring.rs:113`).
- **known** A prompt preset holds text and generation parameters for one call type. The Options preset also holds `option_count` (`src/domain/model/prompt_preset.rs:66-82`). No preset type exists for the memory writer, and its prompt is code (owner, ticket 14).
- **known** The Game record holds its own copies of the narrator mode, the perspective, the tense, the four preset ids and `options_always_on` (`Game`, `src/domain/model/game.rs:23-45`). A new Game takes the posture and `options_always_on` from the World card and the preset ids from the Settings registry (`GameCatalogue::new_game_request`, `src/application/games/catalogue.rs:264-292`).
- **known** The New Game form asks only for the World and the Persona (`src/adapters/driving/http/games/templates/games.rs:147-180`).
- **known** The Games panel shows the mode, the perspective, the tense and the four presets of a Game. A person can change each of them during the Game (`/games/:id/mode`, `/posture`, `/presets`). They are view only while Autoplay holds the Game (`src/adapters/driving/http/games/handlers/games.rs:260`). `GameWriter::save_config` refuses a config write only during Autoplay, not during a plain Job (`src/application/generation/gate.rs:477-485`).
- **known** A reset makes a fresh Game from the World and the Persona through the same `new_game_request` (`catalogue.rs:229-262`). So a new Game field must also say what a reset keeps.
- **known** A change of the Game record is a migration step. The newest step is 35 (`create_memory_entries`, `src/adapters/driven/storage/utils/plumbing.rs:75`). `options_always_on` was added to `games` with `ALTER TABLE … ADD COLUMN` guarded by `column_exists` (`plumbing.rs:729-733`).

### The memory entries in the engine

- **known** The writer is one Agent behind the before-narration hook (`StoryMemoryWriter`, `src/application/agents/memory/agent.rs`). Its call goes through the shared two-try call `complete_and_read`. Its answer cap is 2,000 tokens, and one call gets at most 4,000 tokens of Messages (`MEMORY_WRITER_ANSWER_TOKENS` and `MEMORY_WRITER_CALL_TOKENS`, `src/application/prompting/token_budget.rs:95-97`).
- **known** Each writer call gets the last memory entry written before, "only for the story time and the place". The prompt says: "Count the days from the start of the story. If the Messages do not say, carry on from the previous entry" (`prompt.rs:51`).
- **inferred** So a story day reaches each entry only through the previous entry. After a summary with no day, an entry writer has no day to carry on.
- **known** The entries are rows of `memory_entries`: `swipe_id` with `ON DELETE CASCADE`, `position`, `from_message`, `to_message`, `story_time`, `place`, `took_part`, `others`, `what_happened`, each `NOT NULL` (`plumbing.rs:1022-1040`). The narrator reads the entries of the active Swipes before the Job's place, so Retry, swipe switch and delete need no code of their own ([17](../issues/17-build-scene-entries.md), Answer).
- **known** `<StoryMemory>` holds `<Opening>` and `<MemoryEntries>` under one head line (`render_story_memory_layer`, `src/application/prompting/builders/story_memory.rs:49-67`). The Impersonate call shows the same block ([17](../issues/17-build-scene-entries.md), Answer, "One failed call").
- **known** The write ahead of [21](../issues/21-write-the-story-memory-after-the-response.md) is not built at `b2c37c3f`. Its plan shows an item once the first Message of the item has left the history (`MemoryEntries::shown_before`, [plan](write-ahead-build/plan.md), point 2). That rule reads only `from`, which a summary also has (inferred).
- **known** The memory view of [22](../../../issues/pending/61-feature-build-memory-view.md) is not built either. It builds after 21.

### The parts that read the memory entries

- **known** The card change writer of [07](../issues/07-card-change.md) changes a card only from a scene she took part in, read from the `took_part` of the memory entries. A short-form summary has no `took_part`.
- **known** In the check trial of ticket 17, the entries `#1412 to #1413` to `#1424 to #1432` are Louise's kitchen scenes on day 1. Each names "Took part: Julian, Louise" (Jezebel and Carla also in `#1412 to #1413`). Here Louise learns that Julian takes his eggs hard and his tea strong, and she sits across from him at dinner ([writer calls](scene-entries-build/writer-calls.jsonl), calls 2966 and 3018). Her card still says she "doesn't know a lot about {{user}}" ([07 prep](07-card-change-grilling.md)).
- **known** A high summary covers about 6 Cycles and several scenes. Summary `#538 to #548` holds the hallway, where Gabriella is present, and Jezebel's office, where she is absent (the scene table above).
- **inferred** So a "took part" list for each summary is coarser than one for each scene. It would name Gabriella for Jezebel's office too.
- **known** [24](../issues/24-card-change-writer-measure.md) measures the card change writer on story A now. It also asks whether the memory writer's call can write the card changes too.

### The check

- **known** The map's outside check is a 100-Cycle trial of `scripts/trial_setups/redmist_julian.json` at 16,000 tokens, read by the judge for the three memory faults (map Notes). One of the three is "no story clock".
- **known** The check trial of ticket 17 spent about 3.4 million tokens (`summary.json`, [07 prep](07-card-change-grilling.md)). The writer used 45,981 of them, 1.3 % ([17](../issues/17-build-scene-entries.md), Answer).
- **known** The trial setup names the World, the Persona, the posture, the presets, the Connections and `history_tokens` (`scripts/trial_setups/redmist_julian.json`, `scripts/trial.py:70`). It has no field for a memory type.
- **known** A build that moves a writer from the tool into the engine adds a seam case that replays the measured answers through the engine's reader (map Notes, "A build replays the measured answers"). The 51 short-form answers are stored in [`short-form/memory/`](short-form/memory/).

## The design tree

Each node gives what it waits for. **Owner** marks a choice for the owner. **Crew** marks a point that facts or a measurement settle. The crew defaults are in the next section.

1. **Where the choice lives and when it can change.** Owner, Q1 (round 1).
   1. Not offered: a Connection field or a preset (crew, by facts, default 12).
   2. The default type of a new Game, and what a reset keeps (crew, default 1).
   3. What a switch does to the list already written. Later, only under Q1 B or C: a mixed list, or a rewrite of the list in the new type.
2. **Which types and frequencies a person sees.** Owner, Q2 (round 1).
   1. "None". Part of Q2.
   2. "Low" (one summary for each whole cut). Part of Q2. Unmeasured.
   3. The words a person reads for each choice (crew, default 14).
3. **The form and the writer prompt.** Owner, Q3 (round 1).
   1. The measurement before the build, under Q3 B or C (crew, see "Paid measurements").
   2. The split of a cut into writer calls (crew, default 4).
4. **The parts that read the memory entries in a short-form Game.** Owner, Q4 (round 1).
   1. The Character memory and the world facts. Later, when their tickets come. They follow the answer to Q4.
5. **The writer, the storage and the block** (crew, defaults 2, 3, 5 and 6).
6. **The space of the list** (crew, default 5). The same rule as the memory entries. The map leaves the limits for later.
7. **The Memory tab for a short-form Game** (crew, default 7). The owner's rules of [19](../issues/19-memory-view.md) do not depend on the form.
8. **The check and the reading pack** (crew, defaults 9, 10 and 11).
9. **The build ticket** (crew, after round 1). See "The facts that the build ticket needs".

## Round 1

----
❓ **Q1** - **Where does a person choose the story memory type, and can it change during a Game?**

Example from story A: a person plays with memory entries. After the third cut, at Message `#591`, the list holds the entries of `#524` to `#590`. Each entry starts with its story time, such as "Day 1, morning". The person now wants the smaller list of the short form.

- **Option A: each Game chooses it in the New Game form, and it stays for that Game.** In this case, the person keeps the memory entries in this Game, or starts a new Game with the short form. The Games panel shows the type, read only. It gets one form of list in each Game, and one writer for each Game. It gives up a change of mind in a running Game.
- **Option B: each Game chooses it in the New Game form, and the Games panel can change it later, as it changes the presets.** In this case, the next cut at `#615` writes summaries of `#591` to `#614`. The narrator then sees the entries of `#524` to `#590`, then the summaries. If the person goes back to entries at `#638`, the entry writer has no story day to carry on from the summaries. It gets a change of mind at any time. It gives up a list of one form, and the story day after a switch back.
- **Option C: one setting in the Settings tab, for every Game.** In this case, the person's change also changes every saved Game, each from its next cut, as in B. It gets one place to set it. It gives up a different type for each Game, and every saved Game gets a mixed list after a change.

Facts:
- **known** The Game record already holds its own copies of the mode, the posture and the presets. The Games panel changes them during a Game, and the New Game form asks only for the World and the Persona.
- **known** Each item is written once, from the Messages that leave at a cut. So a switch can only change the items of later cuts, or pay to write the old Messages again.
- **inferred** A rewrite of story A's list after five cuts would cost about 11 high calls and 26,000 tokens. At 4 to 11 s for each call (the memory entry calls of the check trial), the Game would stay busy for about 45 s to 2 minutes.
- **known** The entry writer reads the story day from the previous entry. A summary has no day, unless Q3 adds one.
- **known** The history size is a Connection field. The crew does not offer the Connection for the memory type: the writer follows the Narration slot, so a change of that slot would change the memory type of a running Game.

➡️ Option A. Every item is written once from Messages that have left, so a later switch can only mix two forms or pay to write the story again. One type for each Game also keeps the story day of the memory entries whole. What it gives up: to try the other type, a person starts a new Game.

----
❓ **Q2** - **Which story memory types does a person see?**

Example from story A after its fifth cut (Messages `#524` to `#637`, 57 Cycles):
- Memory entries: 25 to 31 entries, about 6,000 tokens. The narrator answers 92 % of the questions.
- High: 11 summaries, about 3,700 tokens, 78 %.
- Medium: 6 summaries, about 2,100 tokens, 66 %.
- None: the narrator sees the opening and the history only, and answers none of the questions (0 %). It does not know that Gabriella said she would be in the west parlor, or that the handoff is Friday at ten.

- **Option A: memory entries, short summaries often (high) and short summaries less often (medium).** It gets the two measured frequencies, as in the application the owner described. It gives up a simple choice of two. Medium scores 12 points under high, and its smaller list changes the prompt only in a Game longer than about 665 Cycles at the default size.
- **Option B: memory entries and one short form, at high.** It gets the better short form and one choice of two. It gives up the frequency setting of the other application.
- **Option C: A, plus none.** It gets a Game with no writer calls, which saves about 1 % of the tokens of a trial. It gives up every fact that leaves the history: the narrator then contradicts or forgets the old part of the story.

Facts:
- **known** High scores 78 %, medium 66 %. Medium misses F18 and F26 in every run, which high keeps. Medium holds F24 better: high misses it in 2 of 3 runs, medium in 1 ([report](short-form/report.md)).
- **inferred** At the default size the list holds about 505 Cycles of high summaries. The first cut comes after about 160 Cycles, so every high summary stays in the prompt for about 665 Cycles of play.
- **known** Medium makes 6 writer calls for story A's five cuts, high 11. The tokens are about the same (23,400 against 26,200), because each Message is sent once.
- **known** "Low" (one summary for each whole cut) was not measured. One 600-word summary of all the dropped Messages scored 67 %. A form of 7 bullets over a whole cut has less room than that (inferred). It is not an option here, because its score is not known.

➡️ Option B. At the default size, medium's smaller list changes nothing in the prompt for the first 665 Cycles, and it scores 12 points lower. One short form is also one choice less in the New Game form. What it gives up: the frequency setting of the other application.

----
❓ **Q3** - **Does a short summary say which day of the story it is?**

Example from story A: Campion sets the master-key handoff for "Friday at ten in the morning". Every summary of every run keeps that. No summary says which day it is now. So when the memory test asks "How many days remain until the handoff?", the narrator answers "I don't know" in every run. The memory entries start each scene with "Day 1, morning" and answer in every run.

- **Option A: the form as measured.** 5 events and 2 key facts, 78 %. It gets the form the owner chose, with no new measurement. It gives up the story day, which no frequency can recover.
- **Option B: each summary also gets the story day of its first and last Message, as the memory entries do.** For example "[#591-#602] Day 1, afternoon to Day 1, evening". The writer then reads the previous summary to carry on the day. It gets the day back in the prompt. It gives up the form as measured: it needs a new memory test run before the build.
- **Option C: B, plus the list of what to keep from the memory entry prompt.** The exact values, places, times of day, reasons and who learned what. It may also recover the gown's colour and the west parlor (guessed). It gives up a small list: the bullets may grow toward the size of the memory entries (guessed). It needs the same new measurement.

Facts:
- **known** "No story clock" is one of the three memory faults that the map's check counts. The memory entries and the world facts hold a story time (map, Out of scope, "A separate story clock").
- **known** The loss of the day is in the form: F40 fails at both frequencies. The other losses are in the writer, and high recovers some of them.
- **known** The measured writer gets no earlier summary. Under B and C it must read the previous summary, as the entry writer reads the previous entry.
- **inferred** A new measurement of B or C is 3 memory test runs at high, about 2.1 to 2.2 million prompt tokens. 50 to 70 % of them were cached in the runs of ticket 18.

➡️ Option B. The story day is the one loss that a frequency cannot recover, and "no story clock" is one of the three faults that the map's check counts. It adds one line to each summary, not a new kind of content. What it gives up: about 2.2 million tokens of measurement before the build.

----
❓ **Q4** - **Do the cards change in a short-form Game?**

Example from the check trial of ticket 17: on day 1, Julian tells Louise in the kitchen that he takes his eggs hard and his tea strong, and she sits across from him at dinner. The memory entries of those scenes say "Took part: Julian, Louise". The card change writer (ticket 07) reads that list, and it changes Louise's goal "doesn't know a lot about {{user}}". A short summary has no such list.

- **Option A: yes, and the card writer finds who took part from the Messages itself.** Louise's card changes in both types of Game. It gets the same card behaviour in every Game. It gives up one more thing for the card writer to get right, which the measurement of ticket 24 must also check.
- **Option B: no, a short-form Game is the light type.** No card changes, and later no Character memory or world facts. Louise's card says she knows little about Julian for the whole Game. It gets fewer calls and tokens. It gives up the card changes the owner chose in ticket 07.
- **Option C: yes, and each summary also names who took part.** The card writer reads it as it reads the memory entries. It gives up the form as measured. A summary covers about 6 Cycles and several scenes, so the list is coarse. Summary `#538` to `#548` would name Gabriella for Jezebel's office too, where she was not present.

Facts:
- **known** Ticket 07 decided that a card changes only from a scene she took part in, through the `took_part` of the memory entries.
- **known** Summary `#538 to #548` holds the hallway with Gabriella and the office without her. The memory entries split them into `#537 to #540` and `#541 to #548`.
- **known** Ticket 24 runs now. It also asks whether the memory writer's call can write the card changes too. Under A, a short-form Game needs a separate card writer call in any case (inferred).

➡️ Option A. It keeps the card changes that the owner chose in every Game, and it keeps the short form as measured. The participant check can join the measurement of ticket 24. What it gives up: the card writer does one more judgement, and a separate call in a short-form Game.

**Added by the coordinator on 2026-12-05.** Q1 to Q3 went to the owner as round 1. Q4 waits for the owner's go or no-go of [24](../issues/24-card-change-writer-measure.md), because it depends on whether card changes are built. Its example also needs a new case: in the 12 runs of ticket 24, the card writer never changed Louise's goal "doesn't know a lot about {{user}}" ([the runs](card-change-writer/README.md#the-paid-runs-2026-12-05)).

## The crew defaults

These follow from facts, or from the owner's earlier answers. The coordinator shows them to the owner with round 1. Each holds unless a round 1 answer changes it.

1. **The default type.** The New Game form selects the memory entries, which score highest. Existing Games get the memory entries, by the migration's column default. A reset keeps the type of the Game it replaces.
2. **Storage.** The type is a column of `games`, added with `ALTER TABLE … ADD COLUMN` guarded by `column_exists`, at the next free step (36). The summaries go in a new table by the pattern of `memory_entries` (`swipe_id` with `ON DELETE CASCADE`, `position`, `from`, `to`, the events, the key facts). So Retry, swipe switch and delete need no code, and no old `CREATE TABLE` changes.
3. **The writer.** A second Agent on the same hook and in the same write ahead. Its prompt is the candidate's text word for word, as in ticket 17. It uses the shared two-try call and an answer cap of 2,000 tokens. A failed call adds nothing, and its Messages go to the next cut.
4. **The split.** A short-form cut splits evenly at Message boundaries into calls of about 2,000 tokens, as the tool measured. So no summary covers a single Message. The memory entries keep their greedy split of 4,000 tokens.
5. **The block and its space.** `<StoryMemory>` holds `<Opening>` and `<Summaries>` under the measured head line, in the same place. The list gets the same space as the memory entries, half the history space. The oldest summary leaves the prompt first and stays stored.
6. **The order of the builds.** The short form builds after 21 and 22 are merged, because both change which items a prompt shows. The hold-back of 21 applies to a summary by its first Message.
7. **The Memory tab.** The same tab and the same actions: versions, keep, "Read its Messages", "Left the prompt" and "Not written yet". A row shows the range and the first event. The edit form holds the events and the key facts as text. A kept summary counts in the space, as a kept entry does.
8. **The Games panel.** It shows the type of the Game, read only, beside the mode, the perspective and the presets (under Q1 A).
9. **The trial setup.** A new optional field `memory_type`, beside `history_tokens`. The reading pack shows the summaries of each cut, as it shows the entries.
10. **The check.** One 100-Cycle trial of `redmist_julian` at 16,000 tokens with the short form. The judge counts the three memory faults against a memory entries trial of the same base commit. A seam case shows that a memory entries Game gets the same prompt as before, so the memory entries need no new trial.
11. **The replay.** A seam case reads the 51 recorded short-form answers through the engine's reader (map Notes rule).
12. **Not offered.** A Connection field: the writer follows the Narration slot, so a slot change would switch a running Game. A preset: the writer has no preset type, and its prompt is code (owner, ticket 14).
13. **Docs.** `docs/specs/story_memory.md` and `docs/specs/games.md` get the scenarios. `CONTEXT.md` gets the type and the summary as terms when their code lands. `docs/diataxis/reference/frontend/dashboard.md` and the prompt system docs change where they name the memory entries alone.
14. **The words.** "Short summaries" is a working name. The build chooses the words of the New Game form with `/impeccable`.

## The later questions

| Question | What it waits for |
|---|---|
| What a switch does to the list: a mixed list, or a rewrite in the new type (about 11 calls and 26,000 tokens for story A after five cuts) | Q1 B or C |
| Whether the short form gets the list of what to keep, if the measurement of B shows that the details still go | Q3 B and its measurement |
| What the Character memory and the world facts read in a short-form Game | Q4, and their own tickets |
| A smaller space for the short form, for example 10 % of the history space | The limits, which the map leaves for later |

## Paid measurements

None ran for this file.

- **Under Q3 B or C.** 3 memory test runs of the changed candidate at high on story A. About 715,000 prompt tokens each, so 2.1 to 2.2 million in all, with 50 to 70 % cached in ticket 18. The lost-facts probe adds about 71,000 tokens if it runs again.
- **Under Q4 A.** The participant check of the card writer joins the runs of [24](../issues/24-card-change-writer-measure.md). No separate estimate (guessed: small, because it reads the same Messages).
- **The build's check trial.** One 100-Cycle trial at 16,000 tokens, about 3.4 million tokens. A memory entries reference on the same base commit costs about 3.4 million more, unless the trial of 21 or 22 on that commit serves.

## The facts that the build ticket needs

- **known** The Game record and its migration: `games` gets one column, as `options_always_on` did (`plumbing.rs:729-733`). `NewGame`, `new_game_request` and the reset carry it (`catalogue.rs:229-292`).
- **known** The New Game form and its handler: `games.rs` templates (`:147-180`) and `create_game_handler`.
- **inferred** The writer: a new Agent beside `StoryMemoryWriter`, and the Job chooses the writer from the Game's type. `Job::narrate` and `Job::write_story_memory` are in `.agents/skills/verify-gate/coverage.toml`, so a change to them runs `/verify-gate` (as in [the write-ahead plan](write-ahead-build/plan.md), section 5).
- **inferred** The read: the narrator reads the summaries of the active Swipes before the Job's place, as `StoryReads::memory_entries_of` reads the entries (`src/adapters/driven/storage/stories.rs:197-209`).
- **known** The block: `render_story_memory_layer` renders one kind of item today. It needs a second kind, or one list of items with a kind.
- **known** The writer call size is one constant today (`MEMORY_WRITER_CALL_TOKENS`). The short form needs its own size and the even split.
- **known** The replay data: [`short-form/memory/`](short-form/memory/).
- **inferred** The check: a `memory_type` field in `trial.py`, the summaries in the reading pack, and the judged trial of crew default 10.
