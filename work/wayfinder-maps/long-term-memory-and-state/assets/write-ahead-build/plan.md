# Plan: write the story memory after the response (ticket 21, step 1)

Read on `b71e2940` (`b71e29403b42a908457ae3e5cc72f55b2c265bbb`). Every `file:line` below was checked at that commit.
Epistemic marks: **known** (read in the code or measured from a stored pack), **inferred**, **guessed**, **recommended** (a choice the ticket leaves to the build).

Ticket: [Write the story memory after the response, while the player reads](../../issues/21-write-the-story-memory-after-the-response.md). This plan is the plan only. Nothing here is built.

**The recommended design holds.** The write ahead runs in the same Job, which keeps the Game busy, and the writer before the narrator call stays as the backup. No point below makes it fail. Two points of the ticket text are wrong, and one of them changes what the player sees (section 9, open question Q1):

- While a Game is busy, every story control waits, not only Send (section 1, point 4).
- The reserve is for the next Player Input only. The next Narration is not in the history of its own call (section 1, point 3).

**Open for the owner:** Q1 (the story controls wait during the write ahead) and Q2 (the words on screen while it runs). Both change what the player sees. The recommended answer to both is "as built", and phases 1 to 3 do not depend on the answers (section 9).

---

## 0. What the player gets (known and inferred)

The ticket 17 check pack (`/home/node/.local/share/chronicler-evidence/long-term-memory-and-state/ltm17/redmist_julian/trial-1`, read only) gives the turns with a cut. The wait is from the end of the previous Job's last call to the end of the narrator call (method in section 8). The engine saves the Narration milliseconds after the call ends, and the page shows it within its 1 s poll (`assets/dashboard-screen.js:3`).

| Story call | Kind of Job | Writer calls before it | Writer time | Wait |
|---|---|---|---|---|
| 2834 | Impersonate | 2 (both failed) | 21.64 s | 26.45 s |
| 2838 | Narration | 2 | 16.75 s | 20.44 s |
| 2884 | Narration | 2 | 16.59 s | 20.69 s |
| 2926 | Narration | 2 | 14.41 s | 18.88 s |
| 2968 | Narration | 2 | 22.13 s | 26.66 s |
| 3020 | Impersonate | 2 | 20.17 s | 24.91 s |

The 95 Narration Jobs with no writer call waited 3.75 s (median), 4.60 s (90th percentile) and 5.86 s at most (**known**, computed 2026-12-04; the output is kept with this task's evidence as `ltm17-waits.txt`).

- The 46.6 s turn of the ambition audit caught up a copied database that had no memory entries ([audit report](../../../../issues/assets/ambition-audit-2026-11-28/01-faster/report.md), section B1). A normal cut at the trial size costs about two writer calls (**known**, table above).
- Two of the six cuts happened in an Impersonate Job, not a Narration Job (**known**, table above). Autoplay plays each cycle as two Jobs: an Impersonate, then a Continue (`JobRequest::next_in_autoplay`, `src/domain/model/generation.rs:168-173`). So the write ahead plans both kinds of next call (section 2.2).
- After the build, a cut turn should wait as long as a normal turn, about 4 s, when the next Input fits the reserve (**inferred**).

---

## 1. The four points of the ticket

### Point 1: the Swipe that owns an entry written ahead

**Answer: the Swipe of the last text that the Job saved.** The write ahead appends its entries to that Swipe, after the entries its own backup wrote, each writer call in its own transaction.

- Today every entry already covers Messages older than its owner. The backup of Job N writes entries for Messages that leave at the cut of N, and saves them with the Swipe of Narration N (`JobWriter::write_swipe`, `src/application/generation/gate.rs:906-922`, the insert at `:915`). An entry written ahead has the same shape: it covers old Messages, and its owner is Narration N (**known**).
- A read takes the entries of the active Swipes of the Messages before the place (`StoryReads::memory_entries_of`, `src/adapters/driven/storage/stories.rs:197-209`: `JOIN … s.swipe_index = m.active_swipe_index`, `WHERE m.id < ?2`, `ORDER BY m.id, e.position`). So:
  - **A Retry of Narration N** reads only the Messages before N (`before = Some(tail.last.id)`, `src/application/pipeline/job.rs:271-275`). It shows neither the backup entries nor the entries written ahead of Swipe N. Its own backup writes what its cut needs, as today. After the new Narration, its Job writes ahead again for the new Swipe (**known**). The Retry costs the writer calls of the write ahead once more. It adds no wait over today, except the wait for the running write ahead before the Retry is accepted (Q1).
  - **A swipe switch** back to Swipe N gives back both lists of N (**known**, same read).
  - **A delete** of Message N removes both, by the cascade of `memory_entries.swipe_id` (`src/adapters/driven/storage/utils/plumbing.rs:1027-1039`) (**known**).
- So scenarios 46.8, 46.9 and 46.10 stay true with no code (**inferred** from the read above).
- **The storage change.** `UNIQUE(swipe_id, position)` (`plumbing.rs:1038`) and the insert numbers positions from 0 for each call (`Tx::insert_memory_entries`, `src/adapters/driven/storage/transaction.rs:211-244`, positions at `:226-231`). An append to a Swipe that holds entries would break the unique key. The insert must number from the Swipe's next free position: read `COALESCE(MAX(position) + 1, 0)` for the Swipe once, before the loop. No migration is needed (**known**: the table and the key stay).
- **Why not the owner of the covered Messages.** An entry tied to the Swipe of the newest Message it covers would survive a Retry of N. But that Swipe's Job did not write it, which breaks "A memory entry belongs to the Swipe whose Job wrote it" (`docs/specs/story_memory.md:15`, `CONTEXT.md:59-60`) (**recommended** against).
- **Why one transaction for each call.** The backup breaks at the first failed call, and the entries keep no gap (`Job::run_writer_calls`, `job.rs:355-379`). A save after each call keeps that rule. A stop during the third call then keeps the entries of the first two (**recommended**).

### Point 2: the entries that a narrator call shows

**Answer: a call shows an entry once the first Message of the entry has left its history.** An entry whose Messages are all still in the kept history stays out of `<MemoryEntries>` until the cut drops its first Message.

- Today the block shows every stored entry that fits its space (`render_story_memory_layer`, `src/application/prompting/builders/story_memory.rs:49-67`), and the renderer gets the whole list (`render_prompt`, `src/application/prompting/assembler.rs:345-358`). Every entry covers only Messages that left, because the backup writes only the dropped Messages (`LeavingMessages::writer_calls`, `src/domain/model/history_cut.rs:117-144`) (**known**).
- An entry written ahead covers Messages that stay in the history until the next cut. The cut is a prediction (point 3), so it can drop fewer Messages than planned. Without a rule, the narrator would see such an entry and its Messages (**inferred**).
- **Three reasons for the hold-back (recommended):**
  1. The cache. The block stands before the history, and today it changes only at a cut, when the history start moves anyway (`docs/diataxis/explanation/prompt_system_design.md:30`). An entry that shows one turn early changes the prefix one turn early. That turn would lose the cached history, about 16,000 tokens at the trial size (**inferred**).
  2. The list space. A repeated scene takes room that an older entry would use (**inferred**).
  3. When the plan is right, the narrator's prompt is the one it would be today (**inferred**).
- **Why the first Message, not the last.** The writer chooses the scene ranges inside a call. With a plan one Message too long, the last scene spans the kept boundary. "Shows when its first Message left" shows that scene with a short repeat. "Shows when its last Message left" would hide the part that left, which is a hole (**recommended**).
- **Where.** A pure method on `MemoryEntries` (`src/domain/model/memory_entry.rs:23-66`), for example `shown_before(first_kept: Option<u64>)`, called where the renderer knows `kept_from` (`render_prompt`, `assembler.rs:345-358`). `None` (no Message kept) shows all. The fit that drops the oldest entries stays as it is.
- **The reserve rule does not change.** `cut_of` still reserves the block space when any entry exists (`assembler.rs:255-272`).
  - Edge case: with a small window, entries written ahead turn on the reserve one turn early. The reserve can then make a cut of its own. Its Messages may already be covered, and the backup writes any rest (**inferred**). At the trial size and at the default history size, the history keeps its full size with the reserve (ticket 17 plan, section 5), so the case does not arise there (**inferred**).
- **A scenario to check in phase 2.** 46.2 widens the window after a cut (`tests/http/story_memory.rs:393-415`, `widen_window`). If the widened history takes back the Messages that the entry covers, the hold-back hides the entry, and "the narrator's prompt holds the same <StoryMemory> block" fails. Its Given says the covered Messages stay out ("every Message after the covered ones stays in the history"). So the test must widen only that far. If it widens further, the test changes and the scenario keeps its words (**inferred**; not run).

### Point 3: the size of the reserve for the next turn

**Answer: a stand-in Player Input of 300 tokens, and no reserve for the next Narration.** The write ahead plans the cut that the next Job's narrator call will make. It uses the same assembler code, with the stand-in in place of the unknown Input.

- **Only the Input moves the next cut.** The Job saves the typed Input before the narrator call (`job.rs:195-197`), so the Input is the last history entry of the call. The renderer then leaves out the `<PlayerInput>` layer (`after_layers`, `assembler.rs:396-406`). The answer of the call is not in the history: its length comes off the input limit (`TokenBudget::input_limit`, `src/application/prompting/token_budget.rs:44-52`). So the next Narration takes no room in the next cut. It enters the history only one turn later, and the write ahead of that turn plans it (**known**). The ticket's "a reserve for the next Player Input and the next Narration" is therefore only the Input.
- **The cut depends on the Input in one place.** `HistoryCut::of` walks the entries in order, and its state at entry i depends only on entries 0 to i (`history_cut.rs:26-51`). So the next cut is today's cut plus one last entry. A larger stand-in drops at least as many Messages as a smaller one (**known**, from the loop). The plan therefore only errs in one direction for each size:
  - An Input larger than the stand-in drops more. The backup writes the rest before the narrator call, and the player waits for that call (**known**: the backup reads the cover mark, `memory_entry.rs:54-59`).
  - An Input smaller than the stand-in drops fewer. The entries come early. The hold-back of point 2 keeps them out of the prompt until their Messages leave. Their Messages leave at a later cut anyway, so they cost no extra call (**inferred**).
- **The size.** In the ticket 17 trial, the Persona's Inputs were 688 characters (median), 912 (90th percentile) and 1,094 at most. That is about 176, 232 and 278 tokens with the 4-token message overhead (**known**, `story.json` of the pack; `CHARS_PER_TOKEN = 4`, `token_budget.rs:91`; `MESSAGE_OVERHEAD_TOKENS = 4`, `:14`). Typed Inputs are likely shorter (**guessed**). 300 tokens covers every Input of that trial (**recommended**).
- **Why not larger.** A cut drops to 75 % of the history space (`KEPT_AFTER_CUT_PERCENT`, `history_cut.rs:10`). A stand-in near a quarter of the space would plan a cut on every turn after a cut, in small calls with short scenes (**inferred**). 300 tokens is under 2 % of the trial's 16,000 and under 0.5 % of the default 65,536 (**known**).
- **The constant** goes in `token_budget.rs` beside `MEMORY_WRITER_CALL_TOKENS` (`:93-97`), for example `NEXT_INPUT_RESERVE_TOKENS: usize = 300` (**recommended**).

**The next call has two kinds after a Narration (recommended).** The write ahead plans each possible next call and writes for the one whose cut drops the most Messages. A cut drops a prefix of the story, so the longest drop also covers the shorter ones.

| End of the story after the Job | Next calls planned | Stand-in Input |
|---|---|---|
| a Narration (`Tail::awaits_narration` false, `src/domain/model/tail.rs:65-67`) | a Narration with a new typed Input, and an Impersonate | 300 tokens for the Narration, none for the Impersonate |
| an Input (an Impersonate Input, or the Retry of a typed Input) | a Continue: a Narration with no new Input | none |

- With this table, Autoplay plans its next call exactly, so its backup writes only after a failed call (**inferred**). The trial can then show the effect on all six kinds of cut turn of section 0.
- The candidates are a pure function of the tail, beside `JobRequest::next_in_autoplay` in `generation.rs` (**recommended**).

**Inputs of the plan that can change before the next call.** The stand-in is the only guess. Each of these also makes the plan stale, and the backup covers each one (**known**: the backup reads the stored entries, `job.rs:277`, `:299-305`):
- the Game config, which a plain Job does not lock (`GameWriter::save_config`, `gate.rs:477-485`, refuses only during Autoplay);
- a Connection edit;
- a `/guide`, whose text sits in the reserve for the Input and the Guide and not in the cut (`history_reserve_tokens`, `token_budget.rs:16-24`).

### Point 4: the new write step of the Job

**Answer: the write ahead is a part of `Job::run`, after the Options run, under the Job id check. Its functions are in `.agents/skills/verify-gate/coverage.toml`, so `/verify-gate` must run.**

- **Where.** `Job::run` (`job.rs:151-179`) runs the generations, then the Options run (`:166-177`), then `end` (`:178`). The write ahead goes after the Options run and before `end`. It runs only when no part failed and the Job saved a text (**recommended**). Then a failure line keeps its timing, because `end` writes it at once.
- **Which Jobs.** Every Job that saved a text: a Narration, an event Narration, an Impersonate, a Retry and a Retrigger. The `/options` Job saves no text, so it writes nothing ahead (**recommended**).
- **The writes, all through `JobWriter::hold`, which checks the Job id** (`gate.rs:755-766`):
  - `JobWriter::step(Step::WritingStoryMemory)` before each writer call, as `Job::run_writer_calls` does today (`job.rs:367`);
  - a new `JobWriter::save_memory_entries(at, entries)` after each call that answers. It appends to the Swipe through the new numbering of point 1.
- **A stop, a reset or a delete during the write ahead** makes the next hold answer `JobFailure::EntryMoved` (`gate.rs:764`). The finished calls' entries stay, the running call's answer lands nowhere, and the Job ends as `JobEnd::EntryMoved` (`job.rs:525-531`). An Autoplay run then stops as it does today (**inferred**; `AutoplayRun::run_jobs` is not changed).
- **The functions of `coverage.toml` that change** (`.agents/skills/verify-gate/coverage.toml:36-58`):
  - `Job::run` changes (the new part);
  - `Job::narrate` changes, because the load it does moves into a helper that the write ahead shares (section 3);
  - `Job::write_story_memory` changes if the build reuses it for the write ahead (recommended: one function with the save as a parameter);
  - `JobWriter::save_memory_entries` is new and joins the list;
  - `JobWriter::save_text`, `write_new_message` and `write_new_swipe` keep their text. Only `Tx::insert_memory_entries` changes, and it is not in the list.
- **The model.** The TLA+ model already gives the Job states for the backup writer calls ("memory", "memnext", "memstep", `.agents/skills/verify-gate/model/VerifyGate.tla:324-390`). The write ahead adds states of the same Job after its Options step: a writer call, its hold, its save. The model gets no new actor and no new kind of holder. The check must show that a stop, a reset or a delete during the write ahead lands no entry of the running call and leaves the Game idle (**inferred** from the model's text; not run).

---

## 2. The design in the code

### 2.1 The order of one Job after the build

```text
generate (each generation, as today):
    room check → Input save → narrate:
        load → reserve the cut → backup writer calls (only the uncovered Messages) → narrator call
    → text save (with the backup entries) → Quantifier → state update → [event Narration]
Options run (when the toggle is on)
write ahead (no failure and a text saved):
    load the end of the story → plan each next call with its stand-in → choose the longest drop
    → for each writer call: step(WritingStoryMemory) → writer call → save_memory_entries
end
```

### 2.2 The plan of the next call

- **A shared load.** `narrate` loads the Game, the settings, the preset, the World bundle, the start state, the tail, the history and the entries (`job.rs:258-277`). It then builds `NarrationValues` (`:280-294`). Move that into one owned value, for example `NarrationLoad`, with a method that gives `NarrationValues<'_>` for an Input. `narrate` and the write ahead both use it. This is the one refactor of the build, and it changes no behaviour (**recommended**).
- **The stand-in Input.** For a planned Narration with a new Input, the history gets one more `StoryRow` (`src/domain/model/state/message_types.rs:32-41`) after the last Message:
  - id: the last id plus one;
  - type and kind: a typed Input;
  - text: `NEXT_INPUT_RESERVE_TOKENS × CHARS_PER_TOKEN` characters;
  - input: the same text.

  The renderer then takes the same path as for a real Input, the `after_layers` rule included (**recommended**). Pass only the real Messages to `LeavingMessages::writer_calls`, with the matching prefix of `entry_tokens`. Then the stand-in can never reach a writer prompt, even when the overflow guard drops every Message (`HistoryCut::drop_until_fits`, `history_cut.rs:57-76`) (**known**: `writer_calls` takes `dropped_count = min(kept_from, history.len())`, `:129`).
- **The start state** of the plan is the current state of the tail after the state update (`Tail::current_state`, as the Options run reads it, `job.rs:454-456`). The plan uses the preset type of each candidate (`Generation::preset_type`, `generation.rs:43-48`) and its call plan (`Job::call_plan`, `job.rs:585-601`).
- **The writer calls** come from `LeavingMessages::writer_calls` on the chosen plan's cut. That keeps one history space for each cut and 4,000 tokens for each call (46.13, 46.14) (**known**, `history_cut.rs:113-144`).
- **A plan with no uncovered dropped Message** makes no call and no hold. The status step of the Job does not change then (**recommended**).

### 2.3 Storage

- `Tx::insert_memory_entries` numbers from the Swipe's next free position (point 1). The in-save path still starts at 0, because its Swipe is new.
- `TxWrite::InsertMemoryEntries` and its change kind stay. An append alone now raises `STORY` without an `InsertSwipe` in the same unit. Check `ChangeCounters::kinds_of_write` (`src/adapters/driven/storage/changes.rs`) and keep `STORY`, so that the screen loads once more and shows nothing new (**inferred**; the entries are not on screen).

### 2.4 What stays

- The backup: `Job::narrate`'s reserve, `writer_calls` and `write_story_memory`, in their order (`job.rs:296-327`; the ticket cites `:296-326` at `8e1f2c77`, and the order is the same).
- The writer, its prompt, its second try and its reader (`src/application/agents/memory/`).
- `Step::WritingStoryMemory` and its status words (`src/adapters/driving/http/layout/handlers/endpoints.rs:80`), unless Q2 asks for new words.
- The failure banner: a write-ahead call that fails twice records a failed call of the story memory Role, so the banner names the story memory, as for the backup. It shows after the Narration instead of with it (**inferred** from `LlmCallRecorder`, `src/application/llm_recorder.rs:126-128`).

---

## 3. Files per change

| File | Change |
|---|---|
| `src/adapters/driven/storage/transaction.rs` | `insert_memory_entries` numbers from the Swipe's next free position |
| `src/adapters/driven/storage/changes.rs` | check only: the kind of the write stays `STORY` |
| `src/application/generation/gate.rs` | new `JobWriter::save_memory_entries(at, entries)` under `hold` |
| `src/domain/model/memory_entry.rs` | new `MemoryEntries::shown_before(first_kept)` (point 2) |
| `src/domain/model/generation.rs` | the next-call candidates of a tail (point 3 table) |
| `src/application/prompting/builders/story_memory.rs`, `assembler.rs` | the block takes only the entries whose first Message left (`render_prompt` passes `kept_from`) |
| `src/application/prompting/token_budget.rs` | `NEXT_INPUT_RESERVE_TOKENS` |
| `src/application/pipeline/job.rs` | `NarrationLoad`; the write-ahead part of `run`; `write_story_memory` with the save per call for the write ahead |
| `docs/specs/story_memory.md`, `docs/specs/dashboard.md` | scenarios (section 4) |
| `tests/http/story_memory.rs`, `tests/http/races.rs`, other tier-1 files with a long story | scenario tests, and scripts for the new calls (section 4) |
| `tests/storage/story_storage.rs` | the append contract |
| `scripts/trial.py`, `scripts/tests/test_trial.py` | the wait lines of the pack (section 8) |

---

## 4. Scenarios and tests

Placed by `tests/STRATEGY.md` ("Where a test goes", rules 1 and 2): a behaviour the player can see gets a tier-1 scenario test; a pure module gets unit tests beside it. Seam-case files keep one `CASE` tag for each test (`scripts/validate_seam_cases.py`).

### 4.1 `docs/specs/story_memory.md`: the text before the scenarios

- Line 15 stays true: an entry written ahead belongs to the Swipe whose Job wrote it.
- Add a paragraph after line 19. After a Job saves its text, it plans the cut of the next narrator call, with a stand-in for an unknown Input. It writes the entries for the Messages that cut would drop and that no entry covers. Each call's entries are saved at once. The writer before the narrator call writes only what is still uncovered.
- Line 13 gets the hold-back: a call shows an entry once the first Message of the entry has left its history.
- Line 23: "A stop at each story memory writer call, before or after the Narration, is a row of …".

### 4.2 Scenarios that stay, and the ones whose steps change

- **46.1 and 46.14 stay true for the backup**, word for word in their Thens. A seeded story's first Action has no Job before it, so only the backup can write.
- **Chained scenarios** (46.1, 46.3, 46.5, 46.13, 46.15, and the helper `story_after_two_cuts`, `tests/http/story_memory.rs:295-309`) name a writer call of the second Action. In the `CUTTING` story, each Action cuts again (`:300-304`). After the build, the Job of the first Action also writes ahead for the second Action's cut. The scripts and the per-Job role lists (`calls_of_action`) must change:
  - **Recommended:** the backup scenarios keep their path with a Given that the write ahead cannot foresee: a next Input longer than the reserve, or a Connection edit between the Actions. Then each scenario tests one path.
  - Where that is not possible, the Then names "the next writer call" and the test reads it from the Job that made it.
  - Each fix goes once into the shared helpers (`story_after_one_cut`, `story_after_two_cuts`, `StoryApp`), not into copies in each test.
- **46.2** (point 2): check the width that `widen_window` gives.
- **46.8, 46.9, 46.10** stay (point 1). Their tests may need the extra script entries of the write ahead.

### 4.3 New scenarios (numbers after 46.16)

Each gets one tier-1 test in `tests/http/story_memory.rs`, unless noted.

1. **46.17: A Narration before a cut writes the memory entries after it is saved, and the next Action makes no writer call before its narrator call.**
   - Given a Game whose next Action will cut the history, with an Input within the reserve.
   - When the client sends POST /action with command="look".
   - Then the calls of the Job are the narrator, the Quantifier, then the story memory writer.
   - And the writer's prompt holds the oldest Messages that the next cut drops.
   - When the client sends POST /action with command="wait".
   - Then the model receives no writer call before the narrator call.
   - And the narrator's prompt holds the memory entry in `<MemoryEntries>` and none of the Messages it covers.
2. **46.18: While the write ahead runs, the story log shows the Narration and the Game is busy.** *Open: its Thens follow Q1 and Q2.*
   - Given the Game of 46.17, and a model held at the write-ahead call (`ScriptedModel` holds a call).
   - When the client sends POST /action with command="look".
   - Then the story log shows the Narration.
   - And the status display answers "Writing the story memory...".
   - And a second POST /action is refused with `409`.
   - When the writer answers, then the Game is idle.
3. **46.19: An Input longer than the reserve leaves the rest of the cut to the writer before the narrator call.**
   - Given a Game whose last Job wrote entries ahead.
   - When the client sends POST /action with an Input longer than the reserve, which drops more Messages.
   - Then the writer is called before the narrator with only the Messages that no entry covers.
   - And its previous entry is the last entry written ahead.
4. **46.20: An entry whose Messages are all still in the history stays out of the narrator's prompt.**
   - Given a Game whose last Job wrote an entry ahead, and a Connection widened so that the next cut drops none of its Messages.
   - When the client sends POST /action with command="wait".
   - Then the narrator's prompt does not hold the entry.
   - When the Connection is narrowed again and the client sends POST /action with command="listen", then the narrator's prompt holds the entry.
5. **46.21: A Retry does not show the entries written ahead by the Job of the retried Narration, and its own Job writes ahead again.**
   - Given a Game whose last Narration's Job wrote an entry ahead.
   - When the client retries the last Narration with POST /swipe/new.
   - Then the narrator's prompt does not hold that entry.
   - And after the new Narration, the writer writes ahead for the same Messages.
   - When the client switches back to the first Swipe, then the next Action shows the entry of the first Swipe.
6. **46.22: A write-ahead call that fails on both tries keeps the Narration, and its Messages go to the next Action.**
   - Given the Game of 46.17, and a model whose write-ahead call fails on both tries.
   - When the client sends POST /action with command="look".
   - Then the Narration is saved, the Game becomes idle, and the failure banner names the story memory.
   - When the writer answers again and the client sends POST /action with command="wait".
   - Then the writer is called before the narrator with the Messages of the failed call.
7. **46.23: The Job of an Impersonate writes ahead for the Narration that answers its Input.**
   - Given a Game whose cut will drop Messages once the Persona's next Input is in the history.
   - When the client sends POST /action with command="/impersonate".
   - Then after the Input is saved, the writer writes the entries.
   - When the client sends POST /action with an empty command (a Continue), then the model receives no writer call before the narrator call.
8. **46.24: A Job that ends with a failure line writes nothing ahead.**
   - Given a Game whose next Action will cut the history, and a Quantifier answer that the Game rules refuse.
   - When the client sends POST /action with command="look".
   - Then the failure line shows, and the model receives no writer call after the narrator call.

`docs/specs/dashboard.md`, Scenario 39.4 (`:60-85`), gets one row (test in `tests/http/races.rs:1039` area):

| Kind of Job | Model call | Status while held | Records in the story log after the stop |
|---|---|---|---|
| Narration before a history cut | the write-ahead writer call | Writing the story memory... | the Input of the Job, the Narration and the room it arrived in, and no memory entry of the held call |

### 4.4 Tests below tier 1

- **Unit, `src/domain/model/memory_entry_tests.rs`** (rule 2):
  - `shown_before`: an entry wholly in the kept history is left out;
  - an entry that spans the boundary shows;
  - `None` shows all;
  - the order stays.
- **Unit, `src/domain/model/generation_tests.rs`**: the candidates for a tail that awaits a Narration (one Continue, no stand-in), and for a tail that ends with a Narration (a Narration with the stand-in, and an Impersonate).
- **Seam cases, `src/application/prompting/assembler_tests.rs`:**
  - `assembler-story-memory-holds-back-kept-entries`: an entry whose first Message is kept is not in the block, and an entry whose first Message left is;
  - `assembler-plan-cut-with-stand-in-matches-the-next-call`: the cut planned with a stand-in of N tokens equals the cut of the real call whose Input is N tokens. This is the parity that `assembler-plan-cut-matches-the-assembly` gives the backup.
- **Driven adapter, `tests/storage/story_storage.rs`:**
  - `story-memory-entries-appended-to-a-saved-swipe`: entries written after the Swipe's own entries read back after them, in order, with every field;
  - `[failure]` with `Storage::with_failure` on `TxWrite::InsertMemoryEntries`: the earlier entries and the Swipe stay;
  - `[failure]`: an append that names another Game's Message is refused.
- **No new Job unit file.** The Job is tested through tier 1, as today.

---

## 5. `/verify-gate`

**Needed (known).** `Job::run`, `Job::narrate` and, as recommended, `Job::write_story_memory` change, and all three are in `coverage.toml` (`:55-58`). `JobWriter::save_memory_entries` is new, and it joins the list with its hash after the model covers it. The skill:

1. adds the write-ahead states to the Job of `VerifyGate.tla`;
2. runs `check.py` on its configs;
3. records the hashes with `python scripts/verify_coverage.py record`;
4. moves `sync_commit`;
5. regenerates the diagrams in `docs/diataxis/reference/diagrams/` (`job_life.md` gets the states after the Options step; a diagram of a stop during the write ahead beside `stop_during_the_story_memory_writer_call.md`).

---

## 6. Docs that the change makes wrong

`docs/AGENTS.md`, "Direction of edits": the spec and the test change with the behaviour, and a Diátaxis doc changes where it states a part, an invariant or a name.

| Doc | What is wrong after the build |
|---|---|
| `docs/diataxis/reference/game_flow.md:39`, `:50`, `:60` | the flow chart and the parts name the writer only before the narrator call; `:60` says the Job saves the entries in the transaction of the text save |
| `docs/diataxis/reference/narrative/prompt_system.md:71`, `:75` | `<MemoryEntries>` holds "the memory entries of the Messages that left" needs the hold-back rule; `:75` names one cut "before the writer calls", and the plan of the next call is a second use |
| `docs/diataxis/reference/narrative/agent_system.md:26-29` | the before-narration hook "saves them with the new Swipe"; the write ahead runs after the Job's last part and saves into the saved Swipe |
| `docs/diataxis/explanation/agent_system_design.md:22` | "must answer before the narrator call": the design reason now names the write ahead, and the writer before the narrator call as its backup |
| `docs/diataxis/explanation/prompt_system_design.md:32` | the cut and the writer order; add why an entry waits until its first Message leaves (the cache) |
| `docs/diataxis/reference/storage.md:105`, `:138` | "the text save writes them in the transaction of their Swipe": an append after the save also writes them |
| `docs/diataxis/reference/diagrams/job_life.md`, a new stop diagram | generated by `/verify-gate` |
| `CONTEXT.md:144` (Step) | stays true; add the term of the write ahead when its code lands, with `/domain-modeling` (map Notes, "Names") |
| `docs/diataxis/reference/frontend/dashboard.md:65-67` | stays true: Send and Autoplay are disabled while any Job holds the Game |

The generated indexes (`docs/AGENTS.md`, `tests/AGENTS.md`, the Structure block of `AGENTS.md`) regenerate in the pre-commit hook.

---

## 7. The build phases

Each phase is one implementer session of under about 150k tokens of context, run one after the other in one checkout. The wiki gives the reason: ticket 14 reached about 200k in one session (2026-11-12), and the split of ticket 17 kept each phase between 127k and 160k (2026-11-22). Each phase writes its tests first. Nobody commits between phases unless the coordinator asks.

**Phase 1: storage, the Job write and the pure rules.**
- Files: `transaction.rs` (the numbering), `changes.rs` (check), `gate.rs` (`JobWriter::save_memory_entries`), `memory_entry.rs` and its tests (`shown_before`), `generation.rs` and its tests (the candidates), `token_budget.rs` (the constant), `tests/storage/story_storage.rs`.
- Nothing calls the new parts yet, so no behaviour changes.
- Green: `python build.py clippy`, `test-pattern "memory_entr"`, `test-pattern "generation" --test-target lib`, `test-pattern "story" --test-target storage`.

**Phase 2: the prompt side and the shared load.**
- Files: `story_memory.rs` and `assembler.rs` (the hold-back), `assembler_tests.rs` (the two seam cases), `job.rs` (only the `NarrationLoad` refactor of `narrate`, with no new behaviour).
- Green: `clippy`, `test-pattern "assembler" --test-target lib`, `test-pattern "narrator" --test-target lib`, and `test-pattern "story_memory"` with every existing scenario green. This phase fixes 46.2's width here if the hold-back breaks it.

**Phase 3: the write ahead in the Job.**
- Files: `job.rs` (the part of `run`, the plan of the next calls, `write_story_memory` with the save per call), and the tier-1 tests outside `tests/http/story_memory.rs` that get a write-ahead call they did not script (`ScriptedModel` fails a test on a stray call, `src/test_support/scripted_model.rs:1-7`). Expect `tests/http/races.rs`, the Autoplay tests and the support wiring.
- Green: `clippy`, `test-pattern "races"`, `test-pattern "autoplay"`, then `python build.py integration`. The only known red: the tests of `tests/http/story_memory.rs`. Name each failing test in the phase report.

**Phase 4: the specs and the scenarios.**
- Files: `docs/specs/story_memory.md` (section 4.1, the chained scenarios of 4.2, 46.17 to 46.24), `docs/specs/dashboard.md` (the 39.4 row), `tests/http/story_memory.rs` (helpers first, then the scenarios), `tests/http/races.rs` (the 39.4 row).
- 46.18 follows Q1 (a): the Game stays busy, and a second POST /action is refused with `409`. Its status Then is "Writing the story memory...". Phase 6 adds the Thens of the other two places of Q2.
- Green: `test-pattern "story_memory"`, `test-pattern "races"`, `python scripts/validate_feature_spec.py`, `python build.py integration` all green.

**Phase 5: the wait lines of the trial pack.**
- Files: `scripts/trial.py` (section 8) and `scripts/tests/test_trial.py`.
- Green: `python -m unittest scripts.tests.test_trial`. Then a run of the new lines on a scratch copy of the ticket 17 pack, outside the repo, gives the six rows of section 0.

**Phase 6: the write indicator (added 2026-12-05, from the owner's Q2 answer in section 9).** It runs after phase 4.
- Send, while the busy step is `WritingStoryMemory`, shows "Writing memory…" with its spinner in place of "Generating…" (`send_control_answer`, `src/adapters/driving/http/layout/handlers/action_controls.rs`, which reads `Busy`).
- The status display keeps "Writing the story memory..." (`step_label`, `endpoints.rs`).
- A new line at the end of the story log, under the newest entry, says "Writing the story memory…" while the step lasts. It is rendered from the busy step, and it leaves when the step changes or the Game is idle. The screen part that draws it, and the change kind that redraws it (`GameKind::BusyState`), are the build's choice. If the line cannot be drawn without a second source of the busy state, stop and report the refactor it needs.
- Both writers get the indicator, because the backup and the write ahead run under the same step.
- Files: `action_controls.rs`, the story part of the screen and its template, `docs/specs/dashboard.md` (a scenario for each place), 46.18 in `docs/specs/story_memory.md` (its Thens name the three places), the tier-1 tests, one browser test of the story line, `docs/diataxis/reference/frontend/dashboard.md` and `docs/diataxis/explanation/dashboard_design.md`.
- Green: `clippy`, the tier-1 tests of the new scenarios, `python scripts/validate_feature_spec.py`, `python build.py integration` and `python build.py browser`.

**After phases 5 and 6 (the coordinator):**
1. the docs of section 6, and the glossary term with `/domain-modeling`;
2. `/verify-gate` (section 5);
3. `/simple-after-plan`: the comment pass, the doc review, `/code-review`, the full `python build.py` and the retro.

The Spec brief of `/code-review` names the two visible changes: the status after the Narration, and the story controls that wait (wiki, 2026-11-23). The trials come before the code review, so the reviewers get the trial evidence (wiki, 2026-11-12).

---

## 8. The trial plan of the check

**A fresh reference is needed (inferred).** The ticket 17 pack ran on `0aefa79a` with the reader fix, before ticket 20 and issue 28:
- Ticket 20 gives the Quantifier and the Options agent a second try, and it makes a refused answer a failed call (map, Decisions so far).
- Issue 28 changed the cut and the assembler. That includes the overflow guard that counts the prompt in tokens (commit `37402702`, "Let the overflow guard count the prompt in tokens").
- Both can change the call counts and the cut.
- The wait is a time, and the provider's speed changes from day to day.

So the reference runs on the build's base commit (`b71e2940`, or the commit of `long-term-memory-2` that the build starts from), on the same day as the check trial. The ticket 17 numbers of section 0 stay as a check that the method reads the same shape.

**The two trials.** Each is 100 Cycles of `scripts/trial_setups/redmist_julian.json` at 16,000 tokens (map Notes, "The outside check" and "The size of a trial"). Write `trial.py compare` with `--out`, because without it the tool overwrites the reference's `compare.md` (wiki, 2026-11-22).

**The judge.** The three memory faults and the other fault kinds, with the check step, by the method of Layout trials ticket 05. It passes when the memory faults do not go up and no other kind goes up. This ticket changes when entries are written, not their text, so equal counts are the expected result (**inferred**).

**Reading the wait from a pack (phase 5 adds it to `trial.py`).** The pack has every call with `created_at`, stamped when the call ends (`LlmCallResult::to_message`, `src/application/ports/llm_provider.rs:63-75`; `llm_recorder.rs:126-128`). It also has every story entry with its timestamp and the memory entries of its Swipe. A Job's own engine work is under 0.15 s (audit B1). So:

1. **A story call** is a narrator or `trigger` call (`is_story_call`). Its story entry is the one `owner_entry` finds.
2. **A writer call belongs to a story call's Job** when it comes right before that story call (only writer calls between them), and an entry that it wrote belongs to that story call's entry. Match a writer call to its entry by the first Message id of its prompt (`[#id …]`) and the entry's `from`.
   - A writer call whose entries belong to the previous story entry is a write ahead of the previous Job.
   - A writer call that failed on both tries has no entry. Count it as part of the story call's Job, which is the worst case for the new code, and list it.
3. **The wait of a story call** is its `created_at` minus the `created_at` of the newest earlier call that does not belong to its Job. The page shows the Narration within its 1 s poll after that.
4. **A turn with a cut** is a story call whose history starts later than the previous story call's history (the pack's cut reading, `history_cover`), or that had writer calls in its Job.
5. **Report for each kind of Job** (Narration and Impersonate):
   - the cut turns, with their wait (median and largest), against the other turns' median;
   - the backup writer calls and the write-ahead calls;
   - the time the write ahead held the Game after each Narration, from the Job's last other call to its last writer call. This is how long the story controls wait (Q1).

**Expected (inferred).** Autoplay plans its next call exactly (point 3), so the check trial should show no backup call except after a failed call. The cut turns should wait as long as the other turns, about 4 s. The writer calls and their tokens should stay about the same, because the same Messages are written once. The cached share should stay at the reference's level, because the hold-back keeps the block steady. The ticket 17 trial had 86.0 %.

**What the trial cannot show.** Autoplay types no Input, so the 300-token stand-in only competes with the exact Impersonate plan. An optional probe can show a typed turn. It times Send to the visible Narration on a copy of the check trial's database at a turn before a cut, with a typed Input, as the audit's B1 did. It costs a few paid calls, so it is the coordinator's choice.

---

## 9. Open questions for the owner

**Answered by the owner on 2026-12-04.** These answers replace the recommendations below where they differ.
- **Q1: (a).** Send and the other story controls are greyed out until the write ahead ends. The gate does not change.
- **Q2: a new indicator, not (a) or (b).** While the step is `WritingStoryMemory`, three places say so:
  1. Send, which is disabled, shows "Writing memory…" with its spinner, in place of "Generating…" (`send_control_answer`, `action_controls.rs`, reads `Busy::step`).
  2. The status display shows "Writing the story memory..." (`step_label`, `endpoints.rs:80`), as today.
  3. A line at the end of the story log, under the newest entry (the new Narration during a write ahead, the Player Input during the backup), says "Writing the story memory…" until the write ends. It is a new element of the story part, rendered from the busy step, and it leaves when the step changes or the Game is idle.
  The indicator covers the backup writer too, because both run under the same step. Each place gets a scenario, and the story line gets a browser check, because it is a new visible element (`docs/diataxis/reference/frontend/dashboard.md`, `docs/diataxis/explanation/dashboard_design.md`).

### The questions as asked

Both change what the player sees. Phases 1 to 3 do not depend on them. Phase 4 builds 46.18 with the recommended answers.

**Q1: the story controls wait while the write ahead runs.** The ticket says that only Send is disabled. In the code, a busy Game refuses every story request:
- Send and Autoplay are disabled (`send_control_answer`, `autoplay_controls_answer`, `src/adapters/driving/http/layout/handlers/action_controls.rs:18-38`);
- a new Job, which an Option pick also starts, is refused (`GameWriter::accept`, `gate.rs:342-344`);
- a swipe switch (`:510`), an edit (`:537`) and a delete (`:551`) are refused, each through `require_idle` (`:335-340`).

Today these wait a few seconds after the Narration, for the Quantifier and the Options. With the write ahead, they wait about 15 to 25 s more on a turn before a cut (section 0). The player can read and type.
- (a) As built: keep the Game busy until the write ends. No change to the gate. **Recommended.** The trial measures how long the hold lasts.
- (b) A story request stops the write ahead and goes on at once. That is a change to the gate and its TLA+ model. The backup then writes before that request's Narration, so that turn waits as today.
- (c) A writer in the background that keeps no hold. It gains the most, adds a second kind of holder, and needs the owner's yes (ticket, Question).

**Q2: what the screen says while the write ahead runs.** As built, the status display shows "Writing the story memory..." (`endpoints.rs:80`), and Send shows "Generating…" (`action_controls.rs:11`), after the Narration is on screen. A write-ahead call that fails twice shows the story memory banner after the Narration, with today's words.
- (a) As built: the existing words. **Recommended**, no new copy.
- (b) New words for the write ahead on Send and in the status display, for example "Saving the story memory…". A new `Step` variant and its status words, about 10 lines and one scenario.

---

## 10. Choices left to the implementer (recommended answers above)

- the name of `NarrationLoad`, `shown_before` and the constant;
- whether `write_story_memory` takes the save as a parameter or the write ahead has its own loop (the save per call is required either way);
- how the stand-in text is made (its length is what counts).

---

## Departures

- **2026-12-05, phase 1: the two storage `[failure]` tests of section 4.4 are not added.** The write guard fails an injected write before its body runs (`WriteGuard::write`, `src/adapters/driven/storage/write_guard.rs`). So no fault in the append can change their outcome, and they could not fail on a bug of this build. Two existing tests own those facts: `the_failed_memory_entry_write_rolls_the_whole_unit_back` and `a_memory_entry_write_to_another_game_message_is_refused` (`tests/storage/story_storage.rs`). The refusal runs before the new position read, on the same path.
- **2026-12-05, phase 1: the append test is a plain function, not a `CASE`.** `tests/storage/story_storage.rs` declares no seam cases, so the test is `the_memory_entries_appended_to_a_saved_swipe_read_back_after_its_own`.
- **2026-12-05, phase 1: the next-call candidates are the enum `NextCall`** (`src/domain/model/generation.rs`): `NarrationOfANewInput`, `Impersonate` and `Continue`. `NextCall::candidates(tail)` gives the rows of the point 3 table. Each candidate answers `takes_a_new_input()` (the stand-in) and `preset_type()`. The plan left the shape open.
- **2026-12-05, phase 2: the two assembler tests of section 4.4 are plain functions, not `CASE`s.** The repo has no seam-case tags any more. They are `test_the_story_memory_holds_back_an_entry_whose_first_message_is_kept` and `prop_a_stand_in_input_plans_the_cut_of_a_typed_input_of_its_size` (`src/application/prompting/assembler_tests.rs`). The `assembler-plan-cut-matches-the-assembly` parity that the plan cites went away with issue 28's one reserved cut per Job.
- **2026-12-05, phase 2: the stand-in parity test builds its stand-in row in the test**, by section 2.2, because the stand-in of the plan is phase 3 code. It proves that the cut depends on the Input only through its size: it fails when the token count reads bytes, with an Input of curly quotes and dashes. Phase 3 points the test at its own stand-in builder.
- **2026-12-05, phase 2: the hold-back broke six story memory tests, not only 46.2.** The tests of 46.2, 46.7 and the helper `next_action_shows` (46.4, 46.6, 46.9, 46.10) widened the window so that the history held every Message, and the hold-back then hides every entry. No wider window can keep the covered Messages out and drop no uncovered one in the `CUTTING` story: the cut walks from the oldest Message and drops a quarter of its space each time. So:
  - `next_action_shows` pads the story, and its Action makes one writer call of the script (`NEXT_ENTRY`);
  - 46.7 reads the Impersonate at the same window, with the writer call of its cut;
  - 46.2 starts from a new shape, `ONE_CUT`: a story that passes a 6,000-token history space once, by under a quarter, so its cut drops only Messages that one writer call covers. Its Given in `docs/specs/story_memory.md` now reads "And a history space that keeps every Message after the covered ones, with room for the next Actions" instead of the widened window.
- **2026-12-05, phase 2: one assembler test got a new fixture.** `test_the_story_memory_ends_the_first_user_message` showed an entry whose Messages were all still in the history. It now uses a cut history.
- **2026-12-05, phase 2: `NarrationLoad` is in `src/application/narration/narrator.rs`, beside `NarrationValues`, not in `job.rs`.** Design rule 7 (the guardrail type check) bans record fields such as `WorldBundle` and `Tail` in `job.rs`. The load holds only the records of `NarrationValues`. The settings, the preset and the call plan stay locals of `Job::narrate`, because they depend on the type of the call, and the write ahead needs them for each next call. The call plan now comes before the world and story reads instead of between the history and the entries read. Only a step with two failures at once (no Connection, and a failed story read) can show a different failure line.
- **2026-12-05, phase 2: `Job::narrate` changed, so the build warns that the TLA+ model may not match.** `/verify-gate` stays the coordinator's step after phase 5 (section 5).
- **2026-12-05, phase 3: the write ahead is best effort and writes no failure line.** The plan left open what a failed read, plan or entry save of the write ahead does. Like the writer, it logs a warning and the Job ends `Done`. The Narration is already saved, and the backup writes what stays uncovered. Only a moved entry ends the Job, as `JobEnd::EntryMoved` (`Job::write_ahead`, `src/application/pipeline/job.rs`).
- **2026-12-05, phase 3: the stand-in builder is `NarrationLoad::stand_in_input(id)`** (`src/application/narration/narrator.rs`). It is an associated function, because the free-function guardrail bans a free function in that folder. The phase 2 parity test now builds its stand-in with it. The order of each next call comes from `NextCall::order_after(tail)` (`src/domain/model/generation.rs`). Every candidate places a new Message after the same Swipe, so one `NarrationLoad` serves the plans of them all.
- **2026-12-05, phase 3: only one tier-1 helper outside `tests/http/story_memory.rs` got a write-ahead call.** `long_story_app` (`tests/http/support/app_wiring.rs`) scripts one more writer reply for the three Connection tests of `tests/http/settings_connection_form.rs`. Their narrow window makes the Job of the cutting Action write ahead. The races and Autoplay tests needed no change.
- **2026-12-05, phase 3, finding: a typed Input shorter than the stand-in can cost a small writer call on each turn.** Point 3 inferred that early entries cost no extra call. That holds once the real cut has happened. Before it, the planned cut ends at the stand-in, so each later Job's plan drops the Messages that its turn added, and writes them ahead. In a throwaway tier-1 check with a short Input ("wait"), the second Job wrote ahead one Message. With trial-sized turns this is inferred to be at most about one extra call for each cut. Phase 5's trial counts the write-ahead calls.
- **2026-12-05, phase 4: the chained scenarios run on `ONE_CUT`, and `CUTTING` is gone.** With the write ahead, a story that the cut of `look` drops by more than one writer call holds now writes its next space ahead, so the backup paths of 46.1, 46.3, 46.11, 46.12 and 46.16 would no longer show. They start from `ONE_CUT`, whose cut leaves room for the next Actions, so the Job writes nothing ahead. Their next cut comes from `NEXT_CUT_PADDING` (50) seeded Messages, which no write ahead can foresee: `StoryApp::pad`, used by 46.1, 46.3 and `next_action_shows`. 46.1 pads before its `wait`. `SPLITTING` pads 300 Messages instead of 400, so its cut stays at two writer calls.
- **2026-12-05, phase 4: the failure scenarios script the write ahead to fail too.** 46.5, 46.6 and 46.15 keep their backup Then (the failure banner, the earlier entries) only if the writer fails for the whole Job: a write ahead that succeeds clears the banner, because the banner reads the newest attempt of each role. Their Givens now say "on both tries, before and after the narrator call".
- **2026-12-05, phase 4: 46.13 reads the backup calls apart from the write-ahead calls,** and 46.7 no longer cuts again: its Impersonate shows the first entry, whose Messages left the history at the first cut.
- **2026-12-05, phase 4: 46.17 sends an Input as long as the reserve, not a shorter one.** A shorter real Input drops fewer Messages than the planned cut, so the Messages it keeps hold the first Messages of the entry written ahead, and the hold-back keeps the entry out. 46.17's When now reads "an Input as long as the reserve". The other write-ahead scenarios send `INPUT_WITHIN_THE_RESERVE`, which passes the history space after `NEAR_A_CUT_NARRATION`.
- **2026-12-05, phase 4: 46.24 makes the failure line with a failed event Narration, not a corrupt start state.** `corrupt_start_state` edits `tail.start_at()`, the state before the last Message, and the Job of a story with more than one Message reads its current state, so no failure line came. The near-a-cut story, its Narration and its Input live in `tests/http/support/app_wiring.rs` (`story_near_a_cut_app`, `NEAR_A_CUT_NARRATION`, `INPUT_WITHIN_THE_RESERVE`), because the 39.4 row of `tests/http/races.rs` uses them too.
- **2026-12-05, phase 6: the story memory line is part of the `story-log` part, not a new part.** `NarrationLogTemplate::new` takes the busy state of the Game (`GameViewQuery::busy`, the one registry), and derives both the view-only state and the line from it. `Busy::writes_story_memory` names the step for Send and the line. No change kind is new: a change of the step already raises `GameKind::BusyState`, and every move of the revision loads the whole visible tab.
- **2026-12-05, phase 6: the status display gets a Given in 39.1, not a scenario of its own.** 39.1 already owns the label of each step. Send and the line get 39.18 and 39.19 in `docs/specs/dashboard.md`. Both run on the writer before the narrator call (`story_at_a_cut_app`, which now holds the window and padding that the 39.4 row of `tests/http/races.rs` used), and 46.18 covers the write ahead, so each writer shows the indicator in one test.
- **2026-12-05, phase 6: the browser test is stub tier (Scenario 30.27 of `docs/specs/browser_story_log.md`), and the follow rule of the story log changed.** The words and the place of the line are a rendered fragment, so tier 1 owns them. What only a browser shows is that the line is in view: it arrives in a load that adds no entry, after the Narration it stands under, so the follow of `assets/dashboard-story-log.js` left it below the fold. A load that adds the line now follows the bottom too, under the same "was at its bottom" rule.
- **2026-12-05, phase 6, finding: three Vale errors of phase 4 stay in `docs/specs/story_memory.md`.** The writing-ahead paragraph before the scenarios and the titles of 46.17 and 46.21 pass 25 words, so `python build.py vale` fails on them. Phase 6 did not change those lines.
- **2026-12-05, phase 6: Send is wider, 188 px instead of 150 px, and its label does not wrap.** "Writing memory…" overflowed the 150 px button by about 28 px and wrapped onto two lines. The width stays fixed so the Action input does not change size between labels. The layout check of the command input (`check_command_input_width_is_stable`, `tests/browser/stub/layout.rs`) now checks both busy labels, and measures the label's own box, because a button reports no scroll overflow.
- **2026-12-05, phase 5: the ticket 17 pack keeps its memory entries under the older key `scene_entries`.** `trial.py` reads only `memory_entries`, with no reader of the old key. So the check renamed the key on its scratch copy, and the write-ahead match then ran on the 36 entries. Without the rename, every writer call counts in the Job after it, and the six rows are the same.
- **2026-12-05, phase 5: the wait lines also name the event Narration.** Its story call is timed by the same method, so it gets a row of its own beside Narration and Impersonate. In the ticket 17 pack it is one turn of 3.30 s.
- **2026-12-05, phase 5: the waits also go to `summary.json`, and `compare` puts them side by side.** The check reads the cut turns against the reference there. A median of an even count is the mean of the two middle waits, not the upper one that the word counts use.
- **2026-12-05, after-plan review: a later commit fixed the three Vale errors of phase 4,** and `python build.py vale` passes on `docs/specs/story_memory.md`.
- **2026-12-05, after-plan review: the story memory block waits for the first drop.** A call whose history fits its space shows no block, even with entries written ahead, as the spec says. The rule of ticket 17 kept room for the block once a memory entry existed, which then meant after a cut. With entries written ahead it showed a block with the opening alone, as check call 157 of the trial showed.
- **2026-12-05, after-plan review: the reserve is the stand-in.** The spec, the glossary and the code use one name: `STAND_IN_INPUT_TOKENS`, and `INPUT_SHORTER_THAN_THE_STAND_IN` in place of `INPUT_WITHIN_THE_RESERVE`. `NarrationLogTemplate::new` takes two flags, view only and writing the story memory, which the render derives from one read of the busy state.
- **2026-12-05, second after-plan review: one read of the Game row per step.** `PromptPresetService::require_preset` takes the preset id, and the Job passes the id of the Game row it already read, so the write ahead and the hook settings read one row each. The pick of the largest planned drop is `min_by_key` over the first Message each plan keeps, and a tie goes to the first candidate. No test sets up an Impersonate plan that drops more than the Narration plan: a wrong pick costs one backup writer call, never a wrong prompt.
- **2026-12-05, second after-plan review: `NarrationLogTemplate::new` takes the busy state,** and the template derives view only and writing the story memory from it, in place of the two flags of the first review.
- **2026-12-05, second after-plan review: Scenario 46.25 pins the failed entry save of the write ahead.** It keeps the Narration with no failure line, and the next Action's writer before the narrator call starts at the unsaved Messages. The write-ahead scenarios moved to `tests/http/story_memory/write_ahead.rs`.
- **2026-12-05, second after-plan review: the layout check counts the line boxes of the busy Send label.** The width check alone passed on a label that wraps, since each line stays inside the button.
