# Write the story memory after the response, while the player reads

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

The owner decided on 2026-11-29 that the story memory writer runs after the response reaches the player. Then the writer works while the player reads and types. Today it runs before the narrator call, and the player waits for it. Design this order, build it test first, and check it with a trial.

The design that the coordinator recommended to the owner (2026-11-29) is **a write ahead in the same Job**. The owner did not choose between designs, so this ticket may change it with a reason in the Answer:

- After the Narration, the Quantifier and the Options, the Job checks whether the next turn will cut the history. It keeps a reserve for the next Player Input and the next Narration. If the cut would drop Messages that no memory entry covers, the Job writes their entries at once.
- The writer before the narrator call stays as the backup. It writes only the Messages that no entry covers, so after a write ahead it usually has nothing to do, and the entries keep no gap.
- The Game stays busy until the write ends. So the busy registry gets no new kind of holder, and the TLA+ model of the gate needs no new actor. While a Game is busy, only Send is disabled (`send_control_answer`, `src/adapters/driving/http/layout/handlers/action_controls.rs:18-25`). The text box stays usable, so the player can type.
- A player who presses Send before the write ends waits for it. Autoplay gains nothing, because it does not read, and it loses nothing.

The coordinator recommended against a writer in the background that does not keep the Game busy. It would gain more, but it adds a second kind of holder to the busy registry, which the TLA+ model would have to cover. Ask the owner before you build that design.

## Context

- **What it costs today (known, ambition audit of 2026-11-28, track 01).** A turn with a cut waited for 5 writer calls (8.97 + 10.91 + 12.65 + 11.36 + 2.75 s, 46.6 s in total) before the Narration showed. A second turn waited for 3 calls (17.5 s). A normal turn shows the Narration after 2.8 to 3.6 s. In the recorded calls of the probe database, the median writer call took 14.14 s. The table is in `01-faster/report.md` of [the audit](../../../issues/assets/ambition-audit-2026-11-28/README.md).
- **The order today** (`src/application/pipeline/job.rs:296-326`, at `8e1f2c77`): `reserve_cut`, then `LeavingMessages::writer_calls`, then `write_story_memory`, then `narrate`. The written entries are returned with the Narration text, so they are saved with the Swipe of the new Narration.
- **Points to settle first.** Write each one in the Answer. Stop and ask the owner if a point changes what the player sees.
  1. The Swipe that owns an entry written ahead. Today an entry is tied to the Swipe whose Job wrote it, and a swipe switch or a Retry gives back the entries of that Swipe (scenarios of `docs/specs/story_memory.md`). An entry written after Narration N is written after the save of Swipe N. What a Retry of Narration N does to it.
  2. The entries that a narrator call shows. Today every entry of the Swipe shows in `<StoryMemory>`, and an entry covers only Messages that left. An entry written ahead covers Messages that are still in the history until the next cut. Showing both the entry and its Messages repeats them.
  3. The size of the reserve for the next turn. The next Input is not known when the write runs. Too small a reserve leaves work for the backup writer, and too large a reserve writes entries early.
  4. The new write step of the Job. It is a write of the `JobWriter` after the Options, so it goes under the Job id check. A change to a function in `.agents/skills/verify-gate/coverage.toml` runs `/verify-gate`.
- **What the player sees during the write ahead (owner, 2026-12-04).** Send and the other story controls are greyed out until the write ahead ends, as the Game stays busy (Q1 of [the plan](../assets/write-ahead-build/plan.md), section 9). The screen must also show that the memory write is running. The owner chose three places: Send shows "Writing memory…", the status shows "Writing the story memory...", and a line at the end of the story log says "Writing the story memory…" until the write ends.
- **Specs.** Scenarios 46.1 and 46.14 of `docs/specs/story_memory.md` say that the writer runs before the narrator call. They stay true for the backup. New scenarios cover the write ahead.
- **Related.** [invariant-audit ticket 19](../../../wayfinder-maps/invariant-audit/issues/19-task-one-long-message-passes-the-writer-call-limit.md) covers a single Message above the writer call limit. It does not change when the writer runs. The streaming of the Narration is [issue 30](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md). Both changes shorten the wait of the player, and they are independent.
- **The check.** One trial as in the map Notes ("The outside check"). It also reports the wait from Send to the visible Narration on the turns with a cut, against the reference trial.

## Answer

Built as the commits after `79f5f5f1`, on top of `long-term-memory-2`, with the recommended design: a write ahead in the same Job ([plan](../assets/write-ahead-build/plan.md)). After an after-plan review and its fixes, every gate step and the browser tier passed on the final tree (1,846 integration, 239 guardrail and 44 browser tests, 0 failed). The check trial passed on the wait and on the cache. By count alone, its judge rule failed on three fault kinds, and none of them traces to the write ahead.

**The four points of the Context.**
1. **The Swipe of an entry written ahead.** It belongs to the Swipe of the last text the Job saved (`JobWriter::save_memory_entries`), and each writer call saves its entries at once. A Retry of that Narration makes a new Swipe, which shows none of them, and its own Job writes ahead again. A switch back shows them again (46.21).
2. **The entries a call shows.** A call shows an entry once the first Message of the entry has left its history (`MemoryEntries::shown_before`). A call whose history fits its space shows no block, even with entries written ahead. So the block, and the cached prefix before the history, change only at a cut (46.20).
3. **The size of the stand-in.** The plan of the next cut gives a Narration of a new Input a stand-in Input of 300 tokens (`STAND_IN_INPUT_TOKENS`). The Persona Inputs of the trials were shorter. A longer typed Input leaves the rest of the cut to the writer before the narrator call, which stays as the backup (46.19). The write ahead plans each next narrator call (a Narration of a new Input and an Impersonate, or a Continue) and writes for the one whose cut drops the most Messages.
4. **The new write step.** The write ahead runs last in `Job::run`, after a text saved with no failure line. Its writer calls take `JobWriter::step(Step::WritingAhead)`, a step of its own since the visual check, and save under the Job id check. `/verify-gate` got the action `TheWriteAheadPlans` and the diagram `stop_during_the_write_ahead`. Every config holds, the model mutants are caught, and the hashes are recorded. A stop during a write-ahead call that then fails ends the Job as Done, because no later hold sees the stop. No entry lands, and an Autoplay run sees the stop at its next accept.

**What the player sees (owner, 2026-12-04).** Send is disabled and says "Writing memory…", and the status display says "Writing the story memory...". A line under the newest entry of the story log says "Writing the story memory…" until the write ends (39.18, 39.19, 46.18, browser 30.27). The other story controls (Edit, Delete, Retry, the swipe arrows, Retrigger) render enabled during a plain Job, as before this change, and a press answers that the Game is busy. They render disabled only while an Autoplay run holds the Game. The owner's words asked for Send. A greyed story log during every Job is a separate change.

**After the visual check (owner, 2026-12-05).** The check found that Retry, Edit and Delete rendered enabled during the write ahead, and that a press put a busy banner over the story memory line. The write ahead now runs under its own step, `Step::WritingAhead`. During it the story log renders its story-changing controls disabled, as during an Autoplay run (`Busy::story_is_view_only`). Send keeps its label "Send", disabled and with no spinner, which replaces the "Writing memory…" label of 2026-12-04, and Send is 150 px again. The status display says "Writing the story memory…", and every step label now ends in "…". The writer before the narrator call keeps `Step::WritingStoryMemory`, and Send reads "Generating…" there.

**After the second review (2026-12-05).** The story-log template reads both flags from the busy state. The write-ahead scenarios moved to `tests/http/story_memory/write_ahead.rs`, and scenario 46.25 covers a failed save of the entries written ahead. The full gate and a mutation run passed.

**The check trial** ([report](../assets/write-ahead-build/trial-report.md), [compare](../assets/write-ahead-build/compare.md)). One 100-Cycle trial of `redmist_julian` at 16,000 tokens on each side, played at the same time.
- **The wait.** The cut turns waited 5.07 s (Narration, 4 turns) and 4.16 s (Impersonate, 2 turns), median, against 22.40 s and 21.12 s in the reference. The other turns waited about 4.2 s on both sides.
- **The hold.** The write ahead held the Game for 11.00 to 20.06 s after each of the 6 Narrations, 16.23 s median. Autoplay gains no time: the wall times were 1246 s and 1270 s.
- **The calls.** Each side cut 6 times. The check made 10 write-ahead calls and no writer call before a narrator call, and no failed call.
- **The cache.** The Narrator-role calls were 85.3 % cached, against 85.5 % in the reference.
- **The judges.** By count, the check story has more faults of kinds 1, 3 and 7, so the plan's judge rule fails on them. Kind 1, a fact that had left the history, is one of the three memory faults: 0 in the reference and 3 in the check, none of them high. The reading of section 7 finds none of them caused by the write ahead. One trial for each side cannot show the quality cost, so this point stays with the judged check trial of the map.
- **Before the block fix.** The trial ran before a review fix: one check call before the first cut showed a block with the opening alone. The fix removed it, so the trial's prompts were, if anything, further from the reference than the build's.

**Left open.**
- Typed Inputs. Autoplay types no Input, so no trial shows how often a typed Input passes the stand-in. Nor does one show the small write-ahead calls that the plan's phase 3 finding expects for short Inputs. The optional probe of section 8 of the plan costs a few paid calls.
- The entries are long on both sides (161 and 185 words median against the prompt's 150). The writer prompt did not change. It belongs to the limits in the fog.
