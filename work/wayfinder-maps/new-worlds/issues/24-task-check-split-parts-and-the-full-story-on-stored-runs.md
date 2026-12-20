# Task: check split parts and the full story on the stored runs

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Ticket 21 decided four things about how the engine reads a story (decisions 27 to 30). Before the build, this check measures three of them on stored runs:

1. **Parts.** A "done when" sentence that joins two outcomes with "and" is asked as one question per outcome, and code joins the answers. Does that end an Objective at the right Message? It is compared with the whole sentence, and with the sentence written as lists inside one question.
2. **The full story for the Objective question.** The Objective question goes in its own call, which reads the same story as the narrator. Does that find an outcome that happened more than 4 entries ago? And does it give new wrong "yes" answers about older events? The main risk is "Cassie is free." answered from the time before the kidnapping.
3. **The full story for the Quantifier.** Does the Quantifier keep its movement and Characters answers when it reads the full story?

No engine code and no World data change. The check builds requests from stored calls and replays them.

## Context

- **Decisions.** Ticket 21, decisions 27 to 31 ([ticket 21](21-grilling-how-a-story-moves-on.md)):
  - A "done when" is a list of parts, each part is one outcome, and code combines the answers (27).
  - A part that gets "yes" stays "yes" (28).
  - The Objective question becomes its own call, at the same time as the Quantifier (29).
  - Every call that reads the story gets the same story as the narrator. Each call puts its own instructions first, and its own question and the parts that change every Cycle after the history (30).
- **Ticket 22 is the baseline** ([ticket 22](22-task-check-the-quantifier-done-answers-on-stored-runs.md)). It built the Quantifier "done" case sets, the marks and the labels, and replayed today's question with the last 4 entries. Its trial folders are in `~/.local/share/chronicler-evidence/new-worlds/done-check/replays/`.
- **The runs.** The 9 runs of ticket 22: `~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials/{achiever,explorer,socialiser,killer}/trial-1` and `~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials-2/{achiever,explorer,socialiser,killer}/trial-1` and `~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials-2/trial-1`. Each pack holds `story.json`, `objectives.json` and `calls.jsonl` with every request and answer.
- **The marks.** `~/.local/share/chronicler-evidence/new-worlds/done-check/marks.jsonl`: one row for each "done when" sentence of each run, `{"pack", "done_when", "true_from", "unclear", "evidence", "note"}`. Reader sub-agents wrote them from the stories alone.
- **The five "and" sentences (known, from the requests).** 19 Objectives of the runs ask one of them:
  - `the_chase` (ticket 19 runs, 5): "Jake Calloway and Laurie have lost the helicopter and found where to search for it, or they are already in the grey building."
  - `the_run` (ticket 19 runs, 5): "Jake Calloway and Laurie have got away from the guards and found the way down to where Cassie is held, or Cassie is already free."
  - `away_from_the_grey_building` (ticket 19 runs, 5): "Jake Calloway, Laurie and Cassie have got away from the grey building and are safe with Monika, or the second day has already begun."
  - `monikas_house` (ticket 19 Achiever, Socialiser and Autoplay, 3): "The night has passed and the second day has begun, or Ethan has already started to work on the R.O.S.A. password."
  - `the_rescue` (ticket 15 Socialiser, 1): "Cassie is free and the three kidnappers are down."
- **The window of an Objective.** Every Narration and event Narration after the Message where the Objective became current (`became_current` in the pack's `objectives.json`), up to 5 Narrations after its mark. The mark is the later of `true_from` and the last Message of `unclear`. When `true_from` is null, the window runs to the end of the run. The 19 windows hold 291 Narrations, 18 of them event Narrations. Each has exactly one call whose text matches (known, counted).

## What already exists (known, `new-worlds/integration` at `b82573f9`)

- **The eval loop** (`scripts/eval/`). A case set lives in `scripts/eval/cases/<name>/`: `cases.jsonl`, `texts.jsonl` (each message text once, by its sha256), `set.json`, and `labels.jsonl`, frozen by its sha256. `loop.py run --cases <set> --versions <file> --connection <name> --trial <folder> --repeats 1 --budget <dollars>` replays each case in each version. `loop.py score <trial>` scores the answers through `SCORING_OF_KIND` of `scoring.py`. `--budget` stops a replay at the cap, and the same command continues it.
- **Versions** (`versions.py`). The version `base` sends the case's request. Other versions are text edits or a preset. Only the kinds of `PRESET_KINDS` take a preset. `check_built` runs on every case before any call.
- **The Quantifier kind** (`quantifier.py`). `parse_quantifier_system` and `map_of_request` read the request shape of today: the system message is the preset and then the data block, and the user message holds `<CurrentRoom>`, `<PreviousCharactersPresent>`, `<RecentHistory>`, `<LatestMessage>` and the line "Base your decision on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>.". `read_answer` reads the movement, the Characters and `objective_done`. `read_done_answer` reads `"objectives_done": [{"id", "quote"}]`, and `locate_quote` finds a quote in the user message. `CRITERIA` holds the movement and Characters criteria and the "done" criteria for the Objectives with id `1` and `2`.
- **The case builders** (`quantifier_cases.py`). `quantifier-candidates`, `select` and `from-quantifier-packs` build a Quantifier set from packs. `labels_from_marks` writes labels from the marks. A label is `{"case": "c001", "done": {"1": true, "2": null}}`, with `null` for unclear. Each case keeps `owner_entry`, the id of the story entry whose text holds the start of `<LatestMessage>`, and its pack.
- **The call that wrote a Narration (known, from the ticket 19 Achiever pack).** A Narration comes from a call of agent `narrator`, kind `narration`. An event Narration comes from a call of agent `trigger`, kind `event`. The call's `parsed_response` is the text of the entry in `story.json` once the white space is joined. The first Narration of a Scenario has no call. The request of a Narration is:
  - a system message: the preset (`<role>`, `<instructions>`) and the World's `<global_rules>`.
  - a first user message: `<CharacterCards>`, `<Persona>`, `<WorldLore>`, `<StoryMemory>`, `<Opening>`, `<MemoryEntries>`, `<LoadedLore>`.
  - the history: the player's Inputs as user messages and the Narrations as assistant messages, as raw text.
  - a final user message: `<LastMessage>` with the player's Input, then `<GameState>`, `<CharactersPresent>`, `<Objective>`, `<writing_style>`, `<output_format>` and a line about what Characters know.

  The request of an event Narration has no Input. Its last history message is the Narration that fired the Trigger, wrapped in `<LastMessage>`, and its final user message starts with `<GameState>`.
- **A Quantifier call can read an Input (known).** In an Autoplay run the Quantifier also runs after each impersonated Input. 45 of the 93 cases of `quantifier-fresh-main` read an Input in `<LatestMessage>`, 46 a Narration and 2 an event Narration. An Impersonate request does not hold the narrator's story: its first user message has `<KnownCharacters>` and `<WorldLore>`, not the Character cards.
- **Three labelled case sets.**
  - `quantifier-pk-girl-done-early`: 257 calls of the 9 runs before `the_rescue` became current, labels frozen for Objective `1` (the sentence asked) and Objective `2` ("Cassie is free.").
  - `quantifier-fresh-main`: 93 Quantifier calls of four 25-Cycle Autoplay runs of another World, labels frozen for movement and Characters, with a second reader. Its packs are on this machine in `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-04/packs/{if-a,second-b,third-a,third-b}/trial-1`, and each holds `calls.jsonl` with the narrator calls. `set.json` names them under `/home/node/`, the folder of the other machine.
  - `quantifier-pk-girl-done`: used by ticket 22 only.

## The build

1. **One part that builds the story.** A module of `scripts/eval/` takes a pack and the id of a story entry, and returns the story that the narrator saw at that entry:
   - the `<global_rules>` block of the system message.
   - the first user message and the history messages, as stored, except that a `<LastMessage>` wrapper on the last history message is removed.
   - the player's Input, for a Narration only.
   - the text of the entry.

   Which call it reads:
   - for a Narration or an event Narration, the call that wrote it. The Input is the text of `<LastMessage>` in the call's final user message.
   - for an Input, typed or impersonated, the `narrator` call of the Narration that answers it: the call whose `<LastMessage>` holds the Input's text.

   Calls and entries match by their text once the white space is joined. If no call or more than one call matches, the part stops and names the pack and the Message. The Quantifier set and the Objective sets below both use it. Do not copy it.
2. **A new case kind, `objective`.** It is the request of the Objective call of decision 29. The request is:
   - a system message: the instructions below, a blank line, then the `<global_rules>` block.
   - the narrator's first user message and history messages.
   - a final user message:

     ```text
     <PlayerInput>
     {the Input}
     </PlayerInput>

     <LatestMessage>
     {the Narration}
     </LatestMessage>

     <Objectives>
       <Objective id="{id}">
         <DoneWhen>{text}</DoneWhen>
       </Objective>
     </Objectives>

     {the question}
     ```

     `<PlayerInput>` and the blank line after it are left out for an event Narration.

   The case keeps its pack, its owner entry, and the sentences asked by Objective id in the field that `labels_from_marks` reads (`quantifier.objectives` today). For the parts form it also keeps the endings (step 4). The answer reader is `read_done_answer`. Move it and `locate_quote` to a module that both kinds import, and do not copy them. The places where a quote can be found are:
   - `<LatestMessage>`.
   - an assistant message of the history.
   - a user message of the history.
   - `<PlayerInput>`.
   - the first user message, which holds the cards, the lore and the story memory.
   - nowhere.

   The instructions. Copy them exactly:

   ```text
   <Role>
       You read an interactive story and say which outcomes have happened in it.
   </Role>

   <Instructions>
       The messages before the last one are the story so far: the World, its Characters and lore, the story memory, and the history. In the history, the user messages are the player's actions and the assistant messages are the narrator's replies. The last message gives the player's newest action in <PlayerInput>, the newest Narration in <LatestMessage>, and the outcomes to judge in <Objectives>.

       An outcome has happened when the narration shows it as a fact by the end of <LatestMessage>. It can have happened in <LatestMessage> or earlier in the story. A sentence about a state, such as "Cassie is free", is true only when the state holds at the end of <LatestMessage>.

       What the player attempts is not an outcome until the narration shows that it worked. What a Character says, hopes, plans or guesses is not an outcome. Something that is planned, promised or still under way has not happened.
   </Instructions>
   ```

   The question. Copy it exactly:

   ```text
   Answer with JSON only: {"objectives_done": [{"id": "1", "quote": "..."}]}. The list has one item for each Objective of <Objectives> that has happened by the end of <LatestMessage>. The quote is the sentence of the story that shows it happened, copied word for word. When no Objective has happened, the list is empty.
   ```
3. **The full story for a Quantifier case.** A command builds a Quantifier set from another one: each case gets the same id, and the new set gets a copy of the frozen labels. Each request is rebuilt:
   - the system message: the stored preset, everything before the data block.
   - the narrator's first user message and history messages.
   - a final user message: the stored data block (and its question, if any), a blank line, the stored `<CurrentRoom>` and `<PreviousCharactersPresent>`, `<PlayerInput>` as in step 2 (only when `<LatestMessage>` holds a Narration), `<LatestMessage>`, and the line "Base your decision on what happens in <LatestMessage>, not on what the player attempted in <PlayerInput>.". `<RecentHistory>` goes, because the history messages hold it.

   `parse_quantifier_system`, `map_of_request` and `check_built` read this shape too. `check_built` checks that the data block, `<CurrentRoom>`, `<PreviousCharactersPresent>` and `<LatestMessage>` say what the stored request says. The cases of `quantifier-fresh-main` have no `owner_entry` and no `pack`. Their pack is the path of `set.json`'s `source` that ends with the case's `story`, read under the home folder of this machine in place of `/home/node/`. Their call is `source_call_id`, and their entry is the one whose text is the call's `<LatestMessage>`.
4. **The parts.** The coordinator writes `~/.local/share/chronicler-evidence/new-worlds/done-check/and-parts.json`. It maps each of the five sentences to its endings. An ending is a list of parts, and the Objective ends when every part of one ending has had a "yes". Copy it exactly:

   ```json
   {
     "Jake Calloway and Laurie have lost the helicopter and found where to search for it, or they are already in the grey building.": [
       ["Jake Calloway and Laurie have lost the helicopter.", "Jake Calloway and Laurie have found where to search for the helicopter."],
       ["Jake Calloway and Laurie are in the grey building."]
     ],
     "Jake Calloway and Laurie have got away from the guards and found the way down to where Cassie is held, or Cassie is already free.": [
       ["Jake Calloway and Laurie have got away from the guards.", "Jake Calloway and Laurie have found the way down to where Cassie is held."],
       ["Cassie is free."]
     ],
     "Jake Calloway, Laurie and Cassie have got away from the grey building and are safe with Monika, or the second day has already begun.": [
       ["Jake Calloway, Laurie and Cassie have got away from the grey building.", "Jake Calloway, Laurie and Cassie are safe with Monika."],
       ["The second day has begun."]
     ],
     "The night has passed and the second day has begun, or Ethan has already started to work on the R.O.S.A. password.": [
       ["The second day has begun."],
       ["Ethan has started to work on the R.O.S.A. password."]
     ],
     "Cassie is free and the three kidnappers are down.": [
       ["Cassie is free.", "The three kidnappers are down."]
     ]
   }
   ```

   In the engine, an "or a later step already happened" ending becomes the early question about the later Objective (decision 27). Here it is asked as one more part, which ends the Objective at the same Message.
5. **The three forms of the question.** A version of an `objective` case can name a form, `whole`, `list` or `parts`. `base` is `whole`. Only the `objective` kind takes a form, as only the kinds of `PRESET_KINDS` take a preset.
   - `whole`: one Objective, id `1`, whose `<DoneWhen>` is the stored sentence.
   - `list`: one Objective, id `1`, whose `<DoneWhen>` holds the endings as lists. With one ending, it is `Every item of this list has happened:` and then the items. With more than one ending:

     ```text
     Every item of one of these lists has happened.
     List 1:
     - Jake Calloway and Laurie have lost the helicopter.
     - Jake Calloway and Laurie have found where to search for the helicopter.
     List 2:
     - Jake Calloway and Laurie are in the grey building.
     ```

   - `parts`: one Objective for each part, with the ids `1`, `2`, `3` and so on, in the order of the file. The case keeps which ids make each ending.

   `check_built` checks that the story messages are the stored ones and that the `<Objectives>` block holds what the form says.
6. **Build three case sets.**
   - `objective-pk-girl-and`: one case for each Narration in the windows of the 19 Objectives that ask an "and" sentence. The label is the whole Objective as Objective `1`, written from the marks by `labels_from_marks`.
   - `objective-pk-girl-early`: one case for each case of `quantifier-pk-girl-done-early`, with the same id and a copy of its frozen labels. It asks two Objectives in the `whole` form: `1`, the sentence that the stored call asked, and `2`, "Cassie is free.".
   - `quantifier-fresh-main-full-story`: from `quantifier-fresh-main` by step 3.

   Freeze the labels of each set before any call.
7. **Score.**
   - `whole` and `list`: the "done" criteria of Objective `1`, as in ticket 22.
   - `parts`: for each Objective of each run, go through its cases in Message order. A part is "yes" from its first "yes" on. The Objective's answer at a case is "yes" when every part of one ending is "yes". Score that answer with the same criteria.
   - **The end of each Objective.** A tested command reads one or more trial folders and writes a table with one row for each of the 19 Objectives. A row gives the mark, the end in the stored run, and the end in each version. The end is the first case whose answer is "yes". Each end is one of these:
     - early: its case is labelled "not done".
     - on time: its case is labelled unclear, or it is the first case labelled "done".
     - late by N Narrations.
     - missed: no end in the window, and the mark has a `true_from`.
     - right no: no end, and `true_from` is null.

     For `parts`, the row also gives the first "yes" of each part.
   - `objective-pk-girl-early`: the "done" criteria of Objectives `1` and `2`.
   - `quantifier-fresh-main-full-story`: the movement and Characters criteria of `CRITERIA`.
   - The detail of each verdict holds the answer, each quote and where the quote is.
8. **Smoke replay.** Run each set with `--limit 2 --repeats 1 --budget 0.05` into `tmp/`, and score it.

## Checks

- Tests in `scripts/tests/` for:
  - the story part: a Narration, an event Narration, an impersonated Input, an entry with no matching call, and one with two matching calls.
  - each request shape built, and `check_built` refusing a changed story message, a changed data block and a wrong `<Objectives>` block.
  - each form, from a sentence with one ending and from one with two endings.
  - the parts join: a part "yes" that stays, an Objective that ends on the second ending, and an Objective that never ends.
  - each kind of end in the end table.
  - the quote places of the `objective` kind.
  - a pack path under `/home/node/`.
- `check_built` passes on every case of the three sets in each version.
- The Rust test `the_engine_reads_each_fixture_answer_as_the_fixture_says` still passes: `python build.py test-pattern the_engine_reads_each_fixture_answer --test-target lib`.
- `python build.py py-tests`, `python build.py docstrings` and `python build.py clippy` pass.
- Proof of work: the commands that built the three sets, their case counts, the size of each `texts.jsonl`, and the `results.md` of each smoke replay.

## The replay (the coordinator, after the build)

All with `--repeats 1`, on `opencode-go-deepseek-v4.1-flash` with reasoning effort `low`, as in the runs:

1. `objective-pk-girl-and` in the versions `base` (`whole`), `list` and `parts`.
2. `objective-pk-girl-early` in `base`.
3. `quantifier-fresh-main` and `quantifier-fresh-main-full-story`, each in `base`.

**Cost (inferred).** A full-story call is about 12,500 tokens. With nothing cached it costs about $0.0018, and with the story cached about $0.0004. The three forms of one case share the story, so two of them hit the cache. The expected total is about $0.95: about $0.60, $0.20 and $0.15 for the three steps. With no cache at all it is about $2.20. **The cap is $1.50 (owner, 2026-12-19).** If step 1 alone passes $0.80, the coordinator stops and reports, because the cache does not work as expected.

The result goes into the Answer of this ticket and into ticket 21.

## Not in scope

- Options. No stored PK Girl run asked for Options. The next paid round shows them.
- A window of 10 entries. Decision 30 chose the full story.
- The early question as the engine will ask it, with an author's mark. Step 4 asks the later outcome as a part.
- Any change to the engine, its presets or The PK Girl World.
- A simulation of a whole run in which an early end changes what comes next.

## Failure modes

- **A Narration has no narrator call, or two.** The story part stops and names the pack and the Message. The coordinator reads the pack. Do not choose a call by guessing.
- **The story of a request is over the model's context.** The longest narrator request of these runs is about 25,000 tokens, so this is not expected (inferred). The replay reports the error for that case.
- **The model answers about an Objective id that the request does not have.** It reads as no "yes" for every Objective, and the detail shows the answer.
- **The early "Cassie is free." gets many new wrong "yes" answers from the time before the kidnapping.** That is a result, not a failure. The coordinator reads the quotes.
- **A "yes" rests on the lore, not on the story.** A loaded lore entry can describe an event before it happens, for example how the cellar fight ends. The quote place shows it. The coordinator counts these "yes" answers apart.
- **The budget runs out.** `run` stops at the cap, and a later run of the same trial continues the jobs that are left.

## Answer

Built on `new-worlds/24-full-story-check` (`84defa6f`, and the case sets with frozen labels in `93d35c11`), merged into `new-worlds/integration` as `03fc544b`. The replays ran on 2026-12-19 with `--repeats 1` on `opencode-go-deepseek-v4.1-flash`, reasoning effort `low`. They cost $0.41 in all. The three forms cost $0.26, the early question $0.09, and the two movement replays $0.06. The cache worked better than the estimate of $0.95 assumed. The trial folders are in `~/.local/share/chronicler-evidence/new-worlds/done-check/replays/` (`and-forms`, `objective-early`, `fresh-main-4`, `fresh-main-full`), and the table of ends is `and-forms/ends.md`.

**The end of the 19 Objectives with an "and" sentence.** The stored run is today's Quantifier with the last 4 entries. The three forms are the Objective call with the full story.

| | Early | On time | Late | Missed | Right "no" |
|---|---|---|---|---|---|
| Stored run | 4 | 7 | 2 | 0 | 6 |
| Whole sentence | 5 | 9 | 0 | 0 | 5 |
| Lists in one question | 2 | 9 | 2 | 0 | 6 |
| One question for each part | 2 | 9 | 2 | 0 | 6 |

- Each late end is late by one Narration.
- The ticket 15 Socialiser's "Cassie is free and the three kidnappers are down" counts as early for the whole sentence. The kidnappers ran away and were never knocked down, so the readers marked it never done. The whole sentence said "yes" at Message 89, when the last kidnapper ran off, which is what the author meant (owner, 2026-12-19). Both other forms followed the words: "Cassie is free" got "yes" at Message 67, and the kidnappers never did. Without this case, the whole sentence and the parts differ by one Narration on 4 Objectives. The whole sentence was early on two, and the parts were late on the other two.
- The two early ends left are the same in both forms. In the ticket 19 Achiever run, the chase ends at Message 17, where Laurie says "Ask in the bars by the bridge". The mark is 21, and the answer can be defended (inferred). In the ticket 19 Killer run, the run ends at Message 56, where a captive girl is found in a side room. The guards are still near, so it is wrong, as in ticket 22.
- On single calls, the wrong "yes" answers of 173 "not done" labels are 10 for the whole sentence, 5 for lists and 8 for parts. The missed "yes" answers of 77 "done" labels are 2, 5 and 2. A difference of a few cases is noise at one repeat.

**The early question with the full story, 257 calls.** "Cassie is free." was right on all 245 clear calls: 70 of 70 "done" labels and 175 of 175 "not done" labels. With the last 4 entries, ticket 22 got 17 of 70 "done" labels. The time before the kidnapping gave no wrong "yes". Four right "yes" answers quote the story memory, so the quote rule of decision 16 must keep a quote from the story memory. The current Objective's sentence in the same calls was right on 98.1 % of clear calls, against 96.2 % with today's question.

**The Quantifier with the full story, the 93 cases of `quantifier-fresh-main`.** Movement stays at 96.0 % of the clear cases, with two cases better and two worse. Characters exact falls from 98.7 % to 94.7 %, and both right from 96.0 % to 90.7 %. Every new Characters error keeps one Character, Julian's bodyguard Carla, present when the story has put her elsewhere. Examples are "I'll stand on the colonnade and watch the door" and "Carla had taken the pavement". This is known for the cases that the coordinator read.

**Limits.** One repeat. 19 Objectives of one World. The movement cases come from another World, and their labels were written from the short view of the request. Options were not measured.

What the numbers show for the design is in [ticket 21](21-grilling-how-a-story-moves-on.md), under "The full-story check". The owner's decisions on them are decisions 32 to 34 of ticket 21.
