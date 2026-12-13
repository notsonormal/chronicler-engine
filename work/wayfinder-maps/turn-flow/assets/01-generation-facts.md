# The generation facts, the pending row, a single-Job Stop, and the cost of an early Send

Research asset for [Research the generation facts and the cost of an early Send](../issues/01-research-generation-facts-and-early-send-cost.md).
It answers the three questions of that ticket and every question of [Find what the engine offers for a visible generation](../../dashboard-design/issues/05-find-the-generation-facts.md), so both maps read one set of facts.

- **Tree**: `e70a1419` (`git rev-parse --short HEAD`), 2026-12-12. Every `file:line` below is that tree.
- **Local sources only.** No provider facts are needed for these answers.
- **Labels**: *known* = read in the tree or measured here; *inferred* = follows from known facts, not executed; *guessed* = my judgement, unverified.
- **Timings**: fresh, measured from the two eval runs in `logs/chronicler_20261211.2026-12-11.log` (23:44–23:59 on 2026-12-11, `deepseek-v4.1-flash`, the Quantifier request carrying `"reasoning_effort":"low"` as `db/eval08_second.db` shows). Method and caveats in §2.2.

---

## 1. The busy steps, and what the screen can show (answers `dashboard-design/05`)

### 1.1 The step set

`Step` has six values (`src/domain/model/state/generation_status.rs:226-241`):

| `Step` | Set by | Status label |
|---|---|---|
| `Narrating` | `Kind::step` for Narration, Impersonate, InputRetry (`src/domain/model/agent.rs:63-68`) | "Generating narration…" |
| `WritingStoryMemory` | the writer before the narrator call (`src/application/pipeline/job.rs:362-379`, `372`) | "Writing the story memory…" |
| `WritingAhead` | the write ahead (`job.rs:83-88`, `415`) | "Writing the story memory…" |
| `Quantifying` | `job.rs:241` | "Quantifying…" |
| `GeneratingEvent` | `Kind::step` for `Kind::Event` (`agent.rs:63-68`) | "Generating event…" |
| `Options` | `job.rs:594` | "Generating options…" |

The labels are `step_label` (`src/adapters/driving/http/layout/handlers/endpoints.rs:70-78`).

**A Job's real sequence** (known, `job.rs:177-208` `run`, `212-247` `generate`):

1. `accept` inserts the holder with `plan.first_step()` (`gate.rs:365-375`, `440-462`): a plain Job starts at `Narrating`, an `/options` Job at `Options` (`src/domain/model/generation.rs:318-323`).
2. Per generation: `run_step(step)` → room check → `save_input` (free text only) → `run_step(step)` → `narrate` (which internally re-sets `WritingStoryMemory`/`kind.step()`) → `run_step(step)` → `save_text` → if analysed: `run_step(Quantifying)` → `analyse` → `run_step(Quantifying)` → `update_state` (a fired Trigger loops back with `Kind::Event`).
3. `options.follows(saved.narration, entry_moved)` → `run_step(Options)` → Options call → `save_options` (`job.rs:193-203`, `590-622`).
4. No failure and a saved text → `write_ahead` (`job.rs:204-206`, `440-517`), which re-sets `WritingAhead` before each writer call.
5. `end` (`job.rs:646-677`) then `Drop for JobWriter` (`gate.rs:956-974`) removes the holder.

### 1.2 Every step change does raise `BusyState` — with one caveat

Known. `Step` lives in `JobEntry` (`gate.rs:112-115`), and `Busy` is the value the registry compares: `BusyRegistry::hold` snapshots `busy_of_each` before and after the closed body (`gate.rs:178-192`, `194-200`) and calls `raise_busy_changes` (`gate.rs:202-217`), which raises `GameKind::BusyState` for every Game whose `Busy` value differs (`gate.rs:202-217`, the raise at line 211). `Busy` derives `PartialEq` over `Holder`/`Step` (`gate.rs:252-262`).

- `JobWriter::step` (`gate.rs:891-896`) runs inside `hold`, so a step change raises.
- `accept`'s insert (idle → `Busy::Job(step)`) raises, and `Drop for JobWriter` lowers it. `Autoplay` inserts and removes its run holder too.
- Each raise adds one to the engine-wide `revision` (`src/adapters/driven/storage/changes.rs:27-30`, `37-40`), so the client sees it.

Caveat (known): a `step()` with the *same* step raises nothing, because the `Busy` value does not change. `generate` re-sets `Narrating` before the room check, before the Input save, before `narrate` and before the text save: the first raises (from the accept's step it may already be `Narrating`, so in practice the accept already did it), the rest are no-ops. A later writer call of one write ahead also re-sets `WritingAhead`, a no-op. So the surface a pending row can read is "the step of the moment", not "a change per hold".

### 1.3 How a step change reaches the screen

Known. `index.html:2` sets `data-poll-ms="1000"`, and `dashboard-screen.js:1` defaults to 1000 ms. `GET /changes` (`src/adapters/driving/http/layout/handlers/endpoints.rs:36-41`) answers the stamp `<server>:<revision>`; when it differs the client loads the parts and morphs them in place (the rules are `docs/diataxis/reference/frontend/dashboard.md`, statements 2 and 3). So a step is visible within about one poll, plus the render.

The status display reads the busy state directly: `render_status_display` → `game_view_query.status` (`endpoints.rs:43-56`; `src/application/games/view_query.rs:200-213`) → `busy_answer` (`endpoints.rs:80-92`). A plain Job renders `<span class="status thinking" data-status="thinking">`, an Autoplay run `data-status="autoplay"`. The action area only reads `data-status` (`assets/dashboard-action-area.js:40-57`): `thinking` → the Generating state, `autoplay` → the Autoplay state.

### 1.4 The story-log part can already read the busy state

Known. `render_story_log` reads both the story window and the busy state and passes both to the template:

- `src/adapters/driving/http/app_state.rs:95-105` (`busy` at line 101, `NarrationLogTemplate::new(&window, game_id, busy.as_ref())` at 102).
- `src/adapters/driving/http/templates.rs:35-50`: `view_only: busy.is_some_and(Busy::story_is_view_only)` and `writes_story_memory: busy.is_some_and(Busy::writes_story_memory)` (`gate.rs:275-294`).
- The template source (`templates.rs:19-23`) ends with `{% if writes_story_memory %}<div class="story-memory-line">…Writing the story memory…</div>{% endif %}`.

So **the part that would render a pending row already has the busy state in hand**. What it does not have is the turn's text or kind: `Busy` carries only the step (`gate.rs:252-294`). The in-flight text is not in the DB either (it is saved before the narrator call today — `job.rs:223-225` — which is exactly what `issue 58` removes).

**The morph with a row that comes and goes** (known, `assets/dashboard-story-log.js`):

- `screen:beforemorph` snapshots `atBottom`, the `.log-entry` count and `storyLogShowsMemoryLine` (259-267, 189-195).
- `screen:loaded` re-counts: `addsEntry` (275) or `addsMemoryLine` (276) with a log that was at its bottom → `followStoryLogBottom` (212-228).
- The log is keyed by `id="entry-{{id}}"` (the template), so idiomorph replaces a node with another id and keeps the nodes it can pair. A pending row that disappears when the committed Message lands is therefore a plain add and remove of one keyed child.
- Browser spec 30.27 already covers exactly this for the memory line ("A load that adds the story memory line follows the log's bottom", `docs/specs/browser_story_log.md:292-301`); 30.20/30.21 cover "a load appends an entry" with the log at its bottom or scrolled up. A pending row needs the same two behaviours, and the cheapest way to get them is to make the pending row count like the memory line does (one new branch at `275-276`), not like a `.log-entry` (the count would then also grow when the row is replaced by the committed entry, giving one extra follow).
- The empty-Send rule and `sendPending` live in `dashboard-action-area.js:10-38`: the client already shows "Thinking..." in `#action-status` between the accepted send and the screen that shows the Job.

### 1.5 What a pending row needs — the facts a build ticket starts from

A pending row must read, at render time (inferred from §1.4):

1. **the step of the moment** — known, `Busy::step()`;
2. **what the turn is** — a typed Action (its text), an Impersonate (no text yet), a Retry of an Input (the previous text), a Trigger event;
3. **nothing else the DB holds** — the row is in memory only. The map Notes rule (keep it in memory, replace it whole on commit) then holds: the committed Message is inserted with its own id, the pending node goes, and streaming (issue 30) later appends to the same pending node.

Where those facts can live, with cost (the choice is ticket 02's):

| Option | Change | Cost |
|---|---|---|
| **P1** — the step carries the pending turn (`Busy::Job(Pending { step, turn })`) | one type in the gate; `Busy` stays the single source of "what runs" | the registry now carries player text; every `Busy` comparison must stay cheap and stable (it drives the raise, §1.2); `Autoplay` needs the same field or an explicit `None` |
| **P2** — a second in-memory map (`PendingTurn`, keyed by Game) written by the Job and read by `render_story_log` | no change to `Busy`; the render reads two maps | a second source of "in flight": a stop must clear it, and the writer rule gains a second writer of turn state (the pattern the write-ahead ticket rejected for the memory writer). `GameWriter::stop` (`gate.rs:518-532`) and `Drop for JobWriter` both have to clear it |
| **P3** — store the pending Input in the DB with a flag | the row survives the Job, so it is not "in memory only" | contradicts the issue-58 rule (a failed turn stores nothing) and the map Notes rule |

**Facts a pending row cannot get today** (known): the `Optional` id of the committed Message; the Impersonate text; whether the row will become an Input or a Narration (from the plan, which the gate does not keep). The row therefore needs a placeholder text and kind for Impersonate — an owner/visual question for `dashboard-design`, not an engine one.

### 1.6 `#stop-btn` for a single Job

**The engine can already stop a single Job** (known): `POST /status/reset-busy` → `reset_busy_handler` (`endpoints.rs:103-111`) → `GameWriter::stop` (`gate.rs:518-532`) reads the dock, removes the holder (so the Job id check refuses every later write, `gate.rs:773-783`, `956-974`) and clears the failure line and Options failure in one transaction. `stop` has no busy precondition, so it works on a plain Job, on an idle Game (spec 39.17) and on an Autoplay run. Spec 39.18 already reads "When the client stops the Job … Send … has the label Send".

**What hides it** (known):

- `autoplay_controls_answer` renders `STOP_BUTTON` only for `busy.is_some_and(Busy::is_autoplay)` (`src/adapters/driving/http/layout/handlers/action_controls.rs:32-42`; the constant at 13).
- **The CSS is the real blocker.** `assets/styles.css:767-770` and `792-794` key the Autoplay layout on the *presence* of `#stop-btn`:
  `:has(#stop-btn)` hides `#command-form`, `#autoplay-form`, `#send-control` and `#autoplay-btn`, and makes the status take the free space. Rendering `#stop-btn` during a plain Job would therefore hide the Action input and Send — the opposite of the LTM-21 rule ("while a Game is busy, only Send is disabled … the text box stays usable"). So a single-Job Stop needs either its own control (a different id, a different place: beside Send inside `#send-control`) or a CSS change from `:has(#stop-btn)` to a state key (`.action-area[data-state="generating"] #stop-btn`, or an attribute the server renders). *Known* fact, *inferred* consequence.
- The refusal words say the wrong noun: `RouteWords::new("/status/reset-busy", "Autoplay run", "was not stopped")` (`src/adapters/driving/http/utils/answer_words.rs:160`). A stop of a plain Job that failed to save would answer "Autoplay run was not stopped".
- The action area needs no script change: it derives `generating` from `data-status="thinking"` (`dashboard-action-area.js:47-57`), and no script writes `disabled` (statement 5 of `docs/diataxis/reference/frontend/dashboard.md`). The one script touch is whatever the CSS key needs.

**Specs and tests that name Stop** (known):

| Source | What it says |
|---|---|
| `docs/specs/autoplay.md:378-390` (41.25) | while a run holds the Game, Send and Autoplay are disabled and `#stop-btn` posts `/status/reset-busy`; after the run, no `#stop-btn` |
| `docs/specs/browser_autoplay.md:5, 9, 25-41` (42.2), `43-70` (42.3) | Stop is an Autoplay control; the run is view-only until Stop |
| `docs/specs/dashboard.md:170-216` (39.12-39.15), `227-235` (39.17), `237-250` (39.18), `252-270` (39.19) | Send/Autoplay disabled per busy state, `the autoplay answer holds no #stop-btn` while a plain Job runs, the idle stop clears the failure line, a stop during the writer re-enables Send |
| `docs/specs/dashboard.md:65-106` (39.4) | a stop at each model call, and the records each leaves — the table a single-Job Stop must keep true |
| `docs/specs/browser_story_log.md:252-272` (30.24) | the story-log Save reads `data-status` `thinking`/`autoplay`/`idle`/`failed` |
| `tests/browser/autoplay.rs:162, 220`, `tests/browser/stub/autoplay.rs:75, 97, 104`, `tests/browser/stub/game_header.rs:286-288`, `tests/browser/stub/screen.rs:105` | click and assert `#stop-btn` |
| `tests/browser/stub/layout.rs:1007` | a stub page that injects `#stop-btn` |
| `tests/http/support/http_assertions.rs:243-262` | the shared action-controls assertion: `stop_rendered` as a parameter |

The assertion at `http_assertions.rs:243` ("the send part holds only Send") also fixes the placement: a Stop inside `#send-control` changes that assertion.

### 1.7 The `Step` values the write ahead and the Options already own

Two facts ticket 02 will keep asking for (known):

- `Busy::story_is_view_only` is `is_autoplay() || writes_ahead()` (`gate.rs:280-290`): during the write ahead the story-changing controls of the log render disabled, without the Game being an Autoplay run.
- `Busy::writes_story_memory` is true for `WritingStoryMemory | WritingAhead` (`gate.rs:275-283`), and `send_control_answer` keeps the plain "Send" label only during the write ahead (`action_controls.rs:19-28`).

---

## 2. Early Send release: the span after a saved Narration

### 2.1 The exact post-narration sequence

Known, read from the tree:

1. `narrate` returns the text (`job.rs:227-228`, `281-325`). The narrator call is the last read of the step.
2. `run_step(kind.step())` → `save_text` (`job.rs:230-232`; `gate.rs:813-852`): one transaction that inserts the Narration Message and Swipe, the memory entries of the writer before the narrator call, clears the dock when the kind saves a Narration (`empties_the_dock`, `gate.rs:817-819`, `938-954`), and sets the active Swipe for `Place::NewSwipeOnLast`. **This is the moment the Narration lands and the screen can show it.**
3. `run_step(Quantifying)` → `analyse` (`job.rs:241-243`, `552-569`): one Quantifier call, then `run_step(Quantifying)` → `update_state` (`244-246`, `573-588`): `game_rules::apply` and `save_state_update` — a second transaction on the same Swipe (`gate.rs:861-875`). A fired Trigger loops back to step 2 with `Kind::Event` (a whole second generation).
4. `options.follows(..)` → `run_step(Options)` → the Options call → `save_options` (`job.rs:193-203`, `590-622`; `gate.rs:877-889`). It runs after a saved Narration and only when `options_always_on` (`job.rs:761-763`), or on demand.
5. `write_ahead` (`job.rs:204-206`, `440-517`): reads the tail and the settings, plans each next call (`NextCall::candidates`, `src/domain/model/generation.rs:184-191`) with a stand-in Input of 300 tokens (`NarrationLoad::stand_in_input`, `src/application/narration/narrator.rs:88-100`), picks the plan whose cut drops the most Messages, then one writer call per leaving group, each saved at once into the Swipe of the saved text (`EntriesLand::InSavedSwipe`, `job.rs:72-89`, `423-425`; `gate.rs:849-859`).
6. `end` → `Drop for JobWriter` → the holder goes → Send is free.

### 2.2 Fresh timings (measured here)

Method (known): `logs/chronicler_20261211.2026-12-11.log` holds the eval08 runs (three server starts at 23:44–23:46 and the databases `db/eval08_if.db`, `db/eval08_second.db`, `db/eval08_third.db`; at least two processes wrote to the file at the same time, *inferred* from the interleaved job ids at 23:56–23:59). The window measured here holds 118 `autoplay cycle ended` lines and 240 generations. For each generation, `(game, job, kind, step)` pairs the `Narration complete` line with the next `[Quantifier] Calling provider` and `[Quantifier] Detected Characters` lines in the same span. Job ids collide across the processes, so a few pairs may cross (*inferred*, small).

| Span | n | min | p50 | p90 | max |
|---|---|---|---|---|---|
| Narration answer → text save → Quantifier call start | 240 | 0.01 s | **0.01 s** | 0.02 s | 0.16 s |
| Quantifier call (`reasoning_effort: low`) | 240 | 1.14 s | **1.98 s** | 3.91 s | 12.95 s |
| **Post-narration span: Narration answer → Quantifier result** | 240 | 1.15 s | **2.00 s** | 3.93 s | 13.11 s |
| Story memory writer call (the backup writer, `Step::WritingStoryMemory`) | 4 | 4.41 s | 17.48 s | 18.35 s | 18.35 s |
| Narrator call, for scale | 240 | 1.73 s | 3.38 s | 5.01 s | 142.85 s |

Read with the older numbers:

- `issue 39` measured 0.6–1.2 s for the Quantifier alone (2026-11-28, Narration visible 2.8–3.6 s, Send usable 3.4–4.7 s). **That is now too low**: at `reasoning_effort: low` on this model the Quantifier alone is p50 2.0 s, p90 3.9 s. The fresh *Narration answer → Send free* span on a normal turn is therefore about **p50 2.0 s, p90 3.9 s**, not 0.6–1.2 s. The text save itself is ~10 ms (known).
- The Options were off in that eval (no `Step::Options` span and no Options call in the log), so the fresh figures exclude them. The Options call is a second model call with its own latency; `issue 39`'s premise (the Options belong to the turn on screen) is unchanged.
- The write ahead is the real tail: LTM 21's trial held the Game **11.00–20.06 s after each of 6 Narrations, 16.23 s median** (its Answer, "The hold"), and the 4 fresh backup writer calls in this log took 4.41–18.35 s. On a cut turn the *whole* post-narration span is therefore ~13–22 s, and the Quantifier is a small part of it.

### 2.3 What the next turn's Narrator strictly requires

Known, from what `Job` reads before its own narrator call:

- **Required: the previous turn's analysed state.** `load_narration` (`job.rs:327-358`) reads `start_state(order)` — the `SwipeState` of the previous Swipe (`tail`/`StartState`, `gate.rs:712-721`) — and uses its `scene.characters_present` (line 351) and its room (334-337). That record is written only by `update_state` (`job.rs:573-588` → `gate.rs:861-875`) from the Quantifier result. The `room_check` (`job.rs:264-271`) reads the same record. **So the Quantifier and its state save must land before the next narration, or the next narration runs on the presence and movement of two turns ago.**
- **Required: a fired Trigger's event generation.** `update_state` returns `GenerationOrder::event_after` and the Job runs it (`job.rs:585-587`, `186-191`). A release before it loses the event Narration and its state.
- **Not required: the Options set.** It goes to the dock only (`gate.rs:877-889`). The next narration never reads it.
- **Not required: the write ahead's entries.** The writer before the narrator call stays as the backup and covers what the write ahead left uncovered (`job.rs:360-379`), and a call shows an entry only once the first Message of the entry has left its history (`MemoryEntries::shown_before`, used at `src/application/prompting/assembler.rs:344`). LTM 21's Answer point 2.
- **Already landed at the text save**: the Narration text and Swipe, its pre-analysis state, and the memory entries of the writer before the narrator call (`gate.rs:938-954`).

So the narrowest fact a next turn needs is: **the Quantifier result and its state save, plus any Trigger event it orders.**

### 2.4 The design options for an early Send

Each option names what it buys, what it costs in the gate, and what happens to work that is still in flight. The decision is ticket 02's; the numbers are §2.2's.

**A. Keep busy through the Quantifier, release before the Options and the write ahead.**
Buys: on a normal turn with the Options off, nothing (there is no work after the Quantifier). With the Options on, the Options call. On a cut turn, the whole 11–20 s hold. This is the option that matches §2.3 exactly.
Cost: the gate must learn "the Job still runs, but Send is free" — `require_idle` (`gate.rs:358-363`) is the single check of "busy" for Send *and* for Edit, Delete, Retry and a swipe switch, and only Send may pass early. The cleanest shape is a flag on `JobEntry`, `Drop for JobWriter` unchanged; a second shape is dropping the holder and running the tail outside the gate, which breaks two rules at once (the writer rule: a second writer; the id check: a Stop would no longer cut the tail).
In-flight Options: the next turn's `save_text` empties the dock (`empties_the_dock`), so an Options answer that lands *after* it would put the previous turn's set under the new Narration. A fence is required: a tail check in `save_options`, or skipping the Options run when a newer Message exists (`options_step` re-reads the tail at `job.rs:597`), or a turn id on the dock.
In-flight write ahead: it writes into the Swipe it already saved, keyed by id, so a late landing is legal; the plan was made on the old tail, so it may cover Messages that no longer leave — the `shown_before` rule keeps the block from repeating them, and the next Job's backup writer covers the rest. *Inferred*; the fresh log shows no write-ahead call to measure.
Autoplay: gains nothing (a run has no one to press Send) and loses nothing if the holder is kept (`AutoplayRun::run_jobs` accepts only when `holder.job().is_none()`, `gate.rs:377-420`).

**B. Release right after the text save, and run the tail at the next Job's start ("queue at the next Narrator start").**
Buys: Send free ~0.01 s after the Narration answers (the text save), i.e. ~2 s earlier than A on a normal turn.
Cost: the next narration start waits for the previous Quantifier anyway (§2.3), so the *perceived* gain on a normal turn is one Quantifier call moved, not removed. The tail work would run inside the next Job, which no longer holds the previous Swipe's tail: the write ahead's plan needs `tail` before the new Message (`job.rs:453-517`) and the Options need the dock of the turn on screen. That needs a "pending tail" record the next Job reads, or a Job that keeps its predecessor's plan — a much larger change than A for a smaller gain.
In-flight Options / write ahead: they run inside the next Job, so their fences become the next Job's order — worse, not better: they delay the next narration by an Options call plus 11–20 s of writer calls on a cut turn.
Autoplay: the same order problem, plus it lengthens every cycle.

**C. Keep busy through the Quantifier *and* the Options, release before the write ahead only.**
Buys: the 11–20 s write-ahead hold on cut turns, which is the largest single wait after the Narration.
Cost: the smallest gate change of the three, because the Options keep their "belongs to the turn on screen" guarantee and only the last step moves out. It does not buy the Quantifier.
In-flight write ahead: as in A (id-keyed, stale plan, backup writer).

**D. Keep the busy rule (today) and only shorten the tail.**
Buys nothing directly, but it is the honest baseline: today a cut turn keeps Send disabled for ~13–22 s after the Narration is on screen (§2.2).
Cost: none in the gate; the write ahead's own work would have to get faster or change (LTM 21's left-open items).

**Cheapest first step, in my judgement (guessed)**: C, then A. C moves only the step after the Options and leaves the Options' ownership rule intact; A then moves the Options, with the dock fence it forces.

### 2.5 The `/verify-gate` cost per option

The model is `model/VerifyGate.tla`; the action table is `SKILL.md:83-118`; the hashes are `coverage.toml`. What each option touches (known functions, *inferred* model work):

| Option | Code functions (coverage.toml) | Model actions / variables | New rule or mutant |
|---|---|---|---|
| A | `GameWriter::require_idle`, `GameWriter::accept`, `GameWriter::accept_for_autoplay`, `JobWriter::hold`, `JobWriter::step`, `Drop for JobWriter`, `Job::run`, `Job::options_step`, `Job::write_ahead*` | `holder` gains a "send free" field on the job entry; `YouStartAJob`'s busy check; `TheRunAccepts`; `TheOptions*` and `TheWriteAhead*` now run with Send free | invariant "the analysis of the last saved Narration landed before the next narrator call"; a mutant that removes the send-free check; the diagrams `job-life`, `busy`, `scenarios` |
| B | the same plus `Job::generate`, `Job::narrate`, `Job::load_narration` (the tail hand-over) | a new Job pc value for the catch-up, actions for it, and `last`/`job` ordering rules | a mutant that lets the tail run in the wrong Job; the `job-life` chart |
| C | `Job::run`, `Job::write_ahead`, `Job::write_ahead_of_the_next_cut`, `JobWriter::save_memory_entries`, `Drop for JobWriter`, `GameWriter::require_idle` | `holder` send-free field; `YouPressStop` must still cut the write ahead (it does, the holder survives) | invariant "a Narration saved, then a send, then the write ahead's entries still land in the saved Swipe"; diagrams `stop_during_the_write_ahead` (LTM 21 already added that action) |
| D | none | none | none |

Two facts that the ticket's second half (the pending Input row) adds to the same table are in §3.3.

---

## 3. The atomic Input + Narration save, and prompt fidelity

### 3.1 Today's two saves

Known:

- `Job::generate` saves the Input before the narrator call (`job.rs:223-225` → `273-276` → `JobWriter::save_input`, `gate.rs:796-811`): one transaction that inserts a `Message` of `MessageType::Input`/`MessageKind::TypedInput` and its Swipe (`Swipe::new(text, Maker::Player, start)`, with the start state of the order).
- The narrator call is a second, separate step; a failure leaves the Input stored with no Narration — the defect `issue 58` closes.
- `save_input` runs under the Job id check (`JobWriter::hold`), so a stop during the narrator call keeps the Input (spec 39.4's "the Input of the Job, and no Narration") and only the mechanism of a stop changes.

### 3.2 Why the prompt does not depend on the Input being in the DB

Known, and the reason a pending row is safe:

1. `load_narration` reads the history as **every Message before the place** (`job.rs:338-344`; `window_before(None, STORY_LIMIT)`, and `STORY_LIMIT = i32::MAX as usize` in `src/adapters/driven/storage/stories.rs:17`). No window edge case exists, so appending one row reproduces today's list exactly.
2. The user message of a Narration is the Input text (`narrator.rs:249-259`: `values.input` when non-empty). The history's last row is the same text with `MessageType::Input` → `PromptRole::User` (`assembler.rs:549-557`).
3. `LayerRenderer::after_layers` (`assembler.rs:385-396`) suppresses the `<PlayerInput>` layer when the last kept history entry is a user message whose trimmed text equals the user message (`input_in_history`). Today, with the Input saved, that is always true for a typed Action. So **`render_user_layer` — and therefore `sanitize_for_prompt` (`src/application/prompting/builders/sections.rs:10-31`) — never runs for a typed Action's narration**; the text goes in as a history entry inside `<LAST_MESSAGE>` (`wrap_history`, `assembler.rs:397-412`).
4. `fixed_tokens` (`assembler.rs:322-330`) excludes the Player Input on purpose ("The Player Input and the Guide stay out of it: a new Input changes them"), so the cut arithmetic reads the Input only through its history entry's tokens (`cut_with_reserve`, `assembler.rs:270-320`; `entry_tokens` at 286-287).

The one thing that changes if the Input is not saved and no row is added: `input_in_history` is false, `<PlayerInput>` **is** injected, and the Input is sanitised (`{{…}}` → `[FILTERED]`). That is a different prompt — `sanitize_for_prompt` would silently rewrite the player's Action, and the Input would appear twice-safe but in another layer with another separator. So the atomic save must pass the pending row into the assembly.

### 3.3 The recipe for a pending Input row

Known pattern, already used by the write ahead (`job.rs:465-486`):

1. Build the row the save *would* write: `Swipe::new(text, Maker::Player, start.clone())`, `Message::new(MessageType::Input, MessageKind::TypedInput, swipe)` (exactly `save_input`'s two lines, `gate.rs:797-799`), and turn it into a `StoryRow`.
2. Give it an id **after the last committed Message**: `tail.last.id + 1`, as `stand_in_input` does (`narrator.rs:88-100`, called at `job.rs:469-471`). Only the ordering matters: `assembler.rs:344` maps the first kept row to its id for `shown_before`, and ids are compared by order (`last_insert_rowid()`, `src/adapters/driven/storage/transaction.rs:156-173`, is global to the table, so a concurrent Game's insert can take the number — the prompt does not care, and the committed Message's real id replaces the pending node on screen).
3. Append it to `load.history` and pass `input: Some(row.text)`, with the *committed* `tail` untouched (the `Cow::Owned` concat of `job.rs:472-477` is the pattern). `NarrationValues.history` is a slice, so this is one allocation per narration.
4. `reserve_cut` (`assembler.rs:92-100`, `232-245`) now counts one more entry, exactly as today. `fixed_tokens` is unchanged (§3.2 point 4).
5. Slice the writer calls to the real Messages, as the write ahead already does (`real_messages = load.history.len().min(reserved.entry_tokens().len())`, `job.rs:499-508`), so no writer prompt ever holds the pending row. Here the pending row is the last one, so the slice drops it.
6. The prompt is then byte-identical to today's: same rows, same order, same roles, same ids' *order*, and `render_history_entry` uses only `text` and `message_type` — the timestamp never reaches the prompt.

**Label**: steps 1-6 are *known* to reproduce the same layers and roles from the code; "byte-identical" is *inferred* from the same inputs reaching the same functions. A test can prove it: one integration test that runs a turn with the Input saved and one with the pending row, and compares the recorded `system_prompt`/`user_prompt` of the LLM recorder (`llm_messages`).

### 3.4 What the atomic save changes in `JobWriter` and the gate

Known mechanics, *inferred* shapes:

- `JobWriter::save_input` (`gate.rs:796-811`) becomes a pure builder (no transaction): it returns the `Message` + `Swipe` + `SwipeAt` the pending row needs. It is also the single home of the Input's kind, type and maker, which keeps `GenerationOrder::write`'s rule ("the one home of the Message kind…", `src/domain/model/generation.rs:89-90`) intact for the other kinds.
- `JobWriter::save_text` (`gate.rs:813-848`) gains the pending Input and inserts it in the same transaction before the Narration, through `write_new_message` (`gate.rs:898-916`). `write_swipe` (`gate.rs:938-954`) already puts the entries and the dock in the one transaction, so the pattern holds; the Input's own Swipe needs no dock change.
- The failure path is unchanged in shape: `end` writes only the failure line (`job.rs:646-677`), and nothing of the turn is stored. `issue 58`'s screen rule (the Action goes back to the Action input unless it holds new text) is a client/render rule, not a gate rule.
- Spec 39.4's "the Input of the Job, and no Narration" row becomes "no Message at all" for a stop or a failure at the narrator call, and 39.5's "the story log holds the Input of the stopped Job" changes with it.
- `/verify-gate`: `AJobStartsAGeneration` is the action that writes `last' = "input"` for the first generation of an Action (`SKILL.md:96`, `VerifyGate.tla` `AJobStartsAGeneration`); that write moves to `TheTextIsSaved`. `JobWriter::save_input`'s entry in `coverage.toml` must be re-recorded, `JobWriter::save_text`'s too, and the new rule needs a mutant: "the Input lands without the text" — i.e. a save that lands an Input alone must break a rule, so the model needs the invariant "no Input Message of a Job without its Narration" read from `last`. `sync_commit` moves to the build commit.

---

## 4. What ticket 02 has to decide, with the facts in hand

1. **The pending row's source** (§1.5 P1/P2/P3) and its key in the log: a `{id}` key that changes on commit, or a stable placeholder key (§1.4). The map Notes rule holds either way.
2. **The single-Job Stop's control**: reuse `#stop-btn` and change the CSS key, or a distinct control inside `#send-control` (§1.6). Plus the answer words (`answer_words.rs:160`) and specs 39.12-39.18, 41.25, 42.2.
3. **The early release point**: C (after the Options), A (after the Quantifier, with a dock fence), B (after the text save, with a tail hand-over), or D (§2.4, §2.5).
4. **The atomic save's screen rule**: on a failure or a stop, the Input goes back to the Action input — which needs the text, which lives only in the client at that point unless the Job keeps it for the refusal or the screen re-renders it (§3.4, *inferred*).

## Appendix: sources

- `src/application/generation/gate.rs` — `Holder` 121-135, `Holder::busy` 152-161, `BusyRegistry::hold` 178-192, `busy_of_each` 194-200, `raise_busy_changes` 202-217, `Busy` 252-294, `GameWriter::require_idle` 358-363, `accept` 365-375, `accept_for_autoplay` 377-420, `plan_and_start` 440-462, `busy` 514-516, `stop` 518-532, `JobWriter::hold` 773-783, `save_input` 796-811, `save_text` 813-848, `save_memory_entries` 849-859, `save_state_update` 861-867, `save_failure` 869-875, `save_options` 877-889, `step` 891-896, `write_new_message` 898-916, `write_new_swipe` 917-936, `write_swipe` 938-954, `Drop for JobWriter` 956-974.
- `src/application/pipeline/job.rs` — `run` 177-208, `generate` 212-247, `run_step` 254-262, `save_input` 273-276, `narrate` 281-325, `load_narration` 327-358, `write_story_memory` 362-379, `write_entries`/`run_writer_calls` 381-435, `write_ahead` 440-451, `write_ahead_of_the_next_cut` 453-517, `save_text` 538-548, `analyse` 552-569, `update_state` 573-588, `options_step` 590-622, `end` 646-677.
- `src/application/narration/narrator.rs` — `NarrationValues` 33-46, `NarrationLoad::values` 64-86, `stand_in_input` 88-100, `reserve_cut` 167-178, `narrate` 180-220, `user_message` 249-275.
- `src/application/prompting/assembler.rs` — `ReservedCut` 62-79, `reserve_cut` 232-245, `cut_of` 246-268, `cut_with_reserve` 270-320, `fixed_tokens` 322-330, `render_prompt` 332-368, `fixed_after_layers` 376-383, `after_layers` 385-396, `wrap_history` 397-412, `render_history_entry` 549-557, `render_user_layer` 570-573. `src/application/prompting/builders/sections.rs:10-31` `sanitize_for_prompt`.
- `src/domain/model/state/generation_status.rs:226-241` `Step`. `src/domain/model/agent.rs:50-83` `Kind` and `Kind::step`. `src/domain/model/generation.rs:13-18` `Place`, `85-130` `is_analysed`/`write`, `173-203` `NextCall`, `222-227` `OptionsRun::follows`, `318-323` `first_step`.
- `src/adapters/driving/http/layout/handlers/endpoints.rs:36-41` `/changes`, `43-92` status, `103-111` the stop route. `.../action_controls.rs:8-42` Send, Autoplay and Stop. `src/adapters/driving/http/screen/handlers/parts.rs:22-59` the part table and `story-log`. `src/adapters/driving/http/app_state.rs:95-105` `render_story_log`. `src/adapters/driving/http/templates.rs:19-50` `NarrationLogTemplate`. `src/adapters/driving/http/utils/answer_words.rs:160`.
- `src/application/games/view_query.rs:30-37` `Status`, `200-231` `status`/`is_busy`/`busy`. `src/domain/model/change.rs:11-28` `GameKind`. `src/adapters/driven/storage/changes.rs:27-40` the revision. `src/adapters/driven/storage/stories.rs:17` `STORY_LIMIT`. `src/adapters/driven/storage/transaction.rs:156-173` `insert_message`.
- Client: `assets/index.html:2`, `assets/dashboard-screen.js:1-10` (poll), `assets/dashboard-action-area.js:10-77` (`sendPending`, `data-status`), `assets/dashboard-story-log.js:189-279` (counts and follow), `assets/styles.css:755-800, 840-855` (`:has(#stop-btn)`).
- Specs: `docs/specs/dashboard.md:15-106` (39.1-39.6), `162-270` (39.11-39.19); `docs/specs/autoplay.md:378-390`; `docs/specs/browser_autoplay.md:5-70`; `docs/specs/browser_story_log.md:213-301`; `docs/diataxis/reference/game_flow.md` (the Job and the parts); `docs/diataxis/reference/frontend/dashboard.md`.
- Tests: `tests/http/support/http_assertions.rs:225-262`; `tests/browser/autoplay.rs:162,220`; `tests/browser/stub/{autoplay.rs:75-104, game_header.rs:286-288, layout.rs:1007, screen.rs:105}`.
- Work records: `work/issues/closed/39-…`, `work/issues/closed/58-…`, `work/_closed/long-term-memory-and-state/issues/21-…` (Answer: "The hold", "The wait").
- Gate model: `.agents/skills/verify-gate/SKILL.md:83-118` (the action table), `model/VerifyGate.tla` (`holder`, `job`, `JobPcs`, `AJobStartsAGeneration`, `TheTextIsSaved`, `TheAnalysis*`, `TheStateIsSaved`, `TheOptions*`, `TheWriteAhead*`, `YouPressStop`, `TheJobEnds`, `BusyRefusesStory`, `StoppedJobWritesNothing`), `coverage.toml`, `model/mutants.toml`, `diagrams/`.
