# Task: check the Quantifier's "done" answers on the stored runs

Type: task (AFK)
Status: open
Blocked by: —

## Question

Does the Quantifier question of ticket 21 give fewer wrong "yes" answers than today's question, without more missed ones? How many wrong "yes" answers would the quote rule catch? And does the early question about a waiting Objective work?

The check replays stored Quantifier calls of The PK Girl runs in new versions of the request. It scores each "done" answer against labels from the stories. No engine code and no World data change.

## Context

- **Decisions.** Ticket 21, decisions 15 to 19 and 24 to 26 ([ticket 21](21-grilling-how-a-story-moves-on.md)):
  - The Quantifier is asked about each current Objective, and about each waiting Objective that its author marks as able to happen early (15).
  - A "yes" quotes the sentence that shows the outcome, and the engine drops a "yes" whose quote is not in the text that the Quantifier read. Something planned, promised or still under way is not done (16).
  - The check runs now, with the eval loop that exists (18, 19).
  - Every tag of a prompt uses PascalCase (24). Ticket 23 makes that change in the engine after this check, and this check measures the new names first (26).
- **The runs.** The packs of ticket 15 and ticket 19 in `~/.local/share/chronicler-evidence/new-worlds/`: `pk-girl-objectives-trials/{achiever,explorer,socialiser,killer}/trial-1` and `pk-girl-objectives-trials-2/{achiever,explorer,socialiser,killer}/trial-1` and `pk-girl-objectives-trials-2/trial-1`. Leave out every folder whose name holds `stopped` or `lost`, and `pk-girl-objectives-trials/trial-1`: that Autoplay run never asked a "done when" question, because its first Objective never ended.
- **The count (known).** These 9 runs hold 416 Quantifier calls that ask a "done when" question. 257 of them come before `the_rescue` became current: their "done when" sentence is that of `the_chase`, `the_small_window` or `the_run`, or one of the two ticket 15 sentences before the cellar.
- **The coordinator writes the marks.** A reader sub-agent reads the story of one run, with no Quantifier answer and no Swipe state. For each "done when" sentence that the run asked, and for "Cassie is free.", it marks the first Message where the sentence is true. The coordinator checks each mark against the story review of the run. The marks file is `~/.local/share/chronicler-evidence/new-worlds/done-check/marks.jsonl`. This ticket turns the marks into labels and does not make the marks.

## What already exists (known, `new-worlds/integration` at `9258ea56`)

- **The case sets.** `python scripts/eval/loop.py cases quantifier-candidates`, `cases select` and `cases from-quantifier-packs` build a Quantifier case set from packs (`scripts/eval/quantifier_cases.py`). `cases freeze` freezes its labels (`scripts/eval/case_sets.py`).
- **The replay.** `loop.py run --cases <set> --versions <file> --connection opencode-go-deepseek-v4.1-flash --trial <name> --repeats 1 --budget <dollars>` replays each case in each version. The version `base` always runs and sends the stored request. A version is text edits, a preset, or a preset and edits (`scripts/eval/versions.py`). An edit refuses a find text that does not appear exactly once in the request. A preset can be an absolute path or `git:<rev>:<path>`. The default of `--repeats` is 3. This check uses 1.
- **The scores.** `loop.py score <trial folder>` scores each answer against the frozen label with the criteria of `scripts/eval/quantifier.py` (`CRITERIA`, `outcome_of`), through `quantifier_verdicts` of `scripts/eval/scoring.py`. Today every criterion is about the Room or the Characters present.
- **The answer reader.** `read_answer` of `quantifier.py` copies the engine's reader. It reads `objective_done` only from an answer that it reads as JSON, and only the JSON value `true` is a "yes". A Rust test keeps it matched to the engine (`parser_tests.rs`). The engine sends a refused answer again. When every attempt fails, its default reading has no "yes" (`src/application/agents/quantifier/utils/orchestration.rs`).
- **The request (known, `src/application/agents/quantifier/prompt.rs`).** The system message is the preset, a blank line, then this data block, and the question only when an Objective has a "done when" sentence:

  ```text
  <available_character_ids>
    <Character id="..." name="..."/>
  </available_character_ids>

  <available_rooms>
    <Room id="..." name="..."/>
  </available_rooms>

  <objective>
    <done_when>{sentence}</done_when>
  </objective>

  Also add "objective_done" to your JSON answer. Set it to true only if what <done_when> says has happened by the end of <LatestMessage>, and to false otherwise.
  ```

  The user message holds `<CurrentRoom>`, `<PreviousCharactersPresent>`, `<RecentHistory>` (entries `<Entry sender="...">`, the Persona's name for an Input and `Narrator` for a Narration), then `<LatestMessage>`. The preset names `<available_rooms>` 3 times, `<available_character_ids>` once and `<LatestMessage>` once.
- **The gap (known).** `split_quantifier_system` refuses any request with text after `</available_rooms>`. So today `cases quantifier-candidates` fails on these packs ("its data block is not ... with nothing after it").
- **A second gap (known).** `check_quantifier_built` of `versions.py` refuses a version whose data block differs from the stored text. The versions of this check rename the tags of the data block and change its question.
- **The owner of a call.** `owner_entry` of `scripts/trial.py` finds the story entry whose text holds the start of `<LatestMessage>`. A label applies to the call through that entry's id.

## The build

1. **Read the Objective block.** `split_quantifier_system`, `map_of_request` and the check of a built request accept, after `</available_rooms>` (or its new name):
   - nothing, as today.
   - today's block and question, as above.
   - the new block and question of the version `new` below, with one or two Objectives.

   Each tag is read under its old name and its new name (decision 26): `available_character_ids` or `AvailableCharacterIds`, `available_rooms` or `AvailableRooms`, `objective` or `Objective`, `done_when` or `DoneWhen`. `map_of_request` also gives the "done when" sentence of each Objective asked, with its id (`1` for today's block).

   `check_quantifier_built` compares what the data block says, not its text. The Characters, the Rooms and the sentence of Objective 1 must be the same as in the stored request. A version can rename the tags, change the question and add Objectives.
2. **Build two case sets.** A tested option of `cases select` names every candidate whose request asks a "done when" question, or only the candidates that ask one of the sentences of a file. Each case keeps the id of its owner entry, the pack it came from, and the sentences asked. Build:
   - `quantifier-pk-girl-done`: the 416 calls.
   - `quantifier-pk-girl-done-early`: the 257 calls before `the_rescue`.

   Record in `set.json` that the ticket 15 runs played `new-worlds/integration` before `72a3c7c8` and the ticket 19 runs at `72a3c7c8`. First check that the system text before the data block is the same in every case, and say so in `source_commit_basis`.
3. **Turn the marks into labels.** A tested command reads `marks.jsonl` and writes `labels.jsonl` of a set. A mark row is `{"pack": "<pack folder from ~>", "done_when": "<sentence as asked>", "true_from": <Message id or null>, "unclear": [<Message id>, ...]}`. For each Objective asked in a case:
   - "done" when the owner entry's id is at least `true_from`.
   - "not done" when it is lower, or when `true_from` is null.
   - "unclear" when the owner entry's id is in `unclear`.

   A label is `{"case": "c001", "done": {"1": true, "2": null}}`, with `null` for unclear. A case whose Objective has no mark is an error that names the pack and the sentence.
4. **Read the new answer.** A new reader, apart from the engine copy `read_answer`, finds the JSON as `read_answer` does and reads `"objectives_done": [{"id": "1", "quote": "..."}]`. An id is compared as text. A missing field, a field that is not a list, or an item with no id reads as no "yes", as the engine reads a bad `objective_done` today. It also finds where each quote is, after it straightens quotation marks and apostrophes, unescapes the XML entities that the engine writes, joins white space and ignores case:
   - in `<LatestMessage>`.
   - in a `Narrator` entry of `<RecentHistory>`.
   - in an entry of the Persona.
   - nowhere.

   The docstring says that the engine does not read this answer yet.
5. **Score the "done" answers.** A label holds either the Room and Character fields or the `done` field. Each criterion selects only the labels that have its fields. An answer that is not read as JSON counts as no "yes", as in the engine. The replay sends one attempt, and the engine would send a refused answer again. So the coordinator counts the refused answers of each version. For the Objective with id `1`, and for the Objective with id `2` where it was asked, these criteria apply:
   - the answer is right, among the clear labels.
   - the answer is right, among the labels "not done" (this gives the wrong "yes" answers).
   - the answer is right, among the labels "done" (this gives the missed "yes" answers).
   - the answer is right after the quote rule. A "yes" whose quote is in `<LatestMessage>` or in a `Narrator` entry stays. Any other "yes" becomes "no". This criterion does not apply to a version that asks for no quote.

   The detail of each verdict holds the answer, the quote and where the quote is.
6. **Write the versions files** in `~/.local/share/chronicler-evidence/new-worlds/done-check/`. Copy the texts below exactly.
   - **The renamed preset.** It is a copy of the preset that the cases hold, with only the tag names changed. `check_built` shows whether anything else differs.
   - **`pk-girl-done-versions.json`** for `quantifier-pk-girl-done`:
     - `names`: the renamed preset, and edits that rename the four data block tags. The question keeps its wording, with `<DoneWhen>` in place of `<done_when>`.
     - `new`: the same, and the Objective block and question as below.
   - **`pk-girl-done-early-versions.json`** for `quantifier-pk-girl-done-early`: `early`, which is `new` with the second Objective.
   - **`jev-names-versions.json`** for `quantifier-jev-second`: `names` without the Objective edits. Those cases were recorded with the preset of `10b094a3`, so their renamed preset is a copy of `git:10b094a3:data/prompt_presets/quantifier/default.json`.

   The block and question of `new`. `{sentence}` stays as the stored request holds it:

   ```text
   <Objectives>
     <Objective id="1">
       <DoneWhen>{sentence}</DoneWhen>
     </Objective>
   </Objectives>

   Also add "objectives_done" to your JSON answer. It is a list with one item for each Objective of <Objectives> whose <DoneWhen> has happened by the end of <LatestMessage>. Something that is planned, promised or still under way has not happened. Each item gives the id of the Objective and the sentence of <LatestMessage> or <RecentHistory> that shows it happened, copied word for word: {"id": "1", "quote": "..."}. When no Objective has happened, the list is empty.
   ```

   `early` adds this Objective after the first one:

   ```text
     <Objective id="2">
       <DoneWhen>Cassie is free.</DoneWhen>
     </Objective>
   ```
7. **Smoke replay.** Run each versions file with `--limit 2 --repeats 1 --budget 0.05` into `tmp/`. Score it with labels from a test marks file. Do not freeze the labels of a set.

## Checks

- Tests in `scripts/tests/` for:
  - each accepted request shape and each refused one.
  - `check_built` refusing a version that changes a Room, a Character or the sentence of Objective 1.
  - each old and new tag name.
  - the selection by sentence.
  - each rule from marks to labels, including the error for a missing mark.
  - the new reader on a right answer, a bad field, a bad item, an id as a number, and each place of a quote.
  - each criterion, and the quote rule on a version that asks for no quote.
- `check_built` passes on every case of each set in each version.
- The Rust test `the_engine_reads_each_fixture_answer_as_the_fixture_says` still passes: `python build.py test-pattern the_engine_reads_each_fixture_answer --test-target lib`.
- `python build.py py-tests`, `python build.py docstrings` and `python build.py clippy` pass.
- Proof of work: the commands that built the two sets, the case counts (416 and 257), and the `results.md` of each smoke replay.

## Not in scope

- The full replay, the freeze of the labels and the report. The coordinator does them after the marks exist, with `--repeats 1` and a budget cap.
- Any change to the engine, its presets or The PK Girl World. Ticket 23 renames the tags in the engine.
- A replay of the narrator. Decisions 9 and 10 of ticket 21 wait for round 3.
- A simulation of a whole run in which an early "yes" changes what comes next.

## Failure modes

- **A stored request has a shape that the grammar does not know.** `cases quantifier-candidates` stops and names the call, as it does today. Fix the grammar only if the shape is one of the three above.
- **A sentence of a case has no mark.** The label command stops and names the pack and the sentence. The coordinator adds the mark.
- **The model writes `objective_done` in the version `new`.** It reads as no "yes". The detail of the verdict shows the answer, so the coordinator can count these.
- **A quote is too short to show anything,** for example "Cassie". It still counts as found. The coordinator reads the quotes of the "yes" answers in the details.
- **The budget runs out.** `run` stops at the cap, and a later run of the same trial continues the jobs that are left.
