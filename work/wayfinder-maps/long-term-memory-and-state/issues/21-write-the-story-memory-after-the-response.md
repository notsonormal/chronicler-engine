# Write the story memory after the response, while the player reads

Type: task (AFK)
Status: claimed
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
- **Related.** [invariant-audit ticket 19](../../invariant-audit/issues/19-task-one-long-message-passes-the-writer-call-limit.md) covers a single Message above the writer call limit. It does not change when the writer runs. The streaming of the Narration is [issue 30](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md). Both changes shorten the wait of the player, and they are independent.
- **The check.** One trial as in the map Notes ("The outside check"). It also reports the wait from Send to the visible Narration on the turns with a cut, against the reference trial.

## Answer
