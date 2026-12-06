# Measure a short form of the story memory

Type: prototype (AFK)
Status: resolved
Blocked by: none

## Question

Does a short summary form keep enough of the story to compete with the scene entries? Each summary has an event progression of 5 bullet points and key facts of 2 bullet points.

The answer is a memory test score for the short form, at two frequencies, against the scene entries, together with the size of each form. With it, the owner can decide whether the engine offers more than one type of story memory.

## Context

- **Origin (owner, 2026-11-22).** During the plan review of [Build the scene entries](17-build-scene-entries.md), the owner described a summary form from another online application. In that application, a person sets the summary frequency to none, low, medium or high. Each summary has two sections: "event progression" (5 bullet points) and "key facts" (2 bullet points). The owner asked whether the engine should support several types of summary instead of narrowing down on one. The coordinator proposed measuring this form first, and the owner agreed. A setting for several types gets its own ticket only when two forms have measured scores.
- **Why it matters for the space of the list.** The owner thinks that half the history space for the scene entries may be too much (plan review of ticket 17). A short form that scores near the scene entries would make a small space, such as 10 %, realistic.
- **The memory in principle** (map Notes). No text is rewritten from its own earlier version. So each short summary is written once, from the Messages of one writer call, and added to a list. A version that combines or shortens old summaries is out of scope.
- **The figures to beat** ([Decide the form of the scene entries](16-scene-entries.md), Answer). On the 35 kept questions, over 3 runs: no memory 0 %, one 600-word summary 67 %, the base 77 %, the scene entries 92 % (89 to 97 %), the whole story 95 %. A gap under about 10 points is noise.
- **What a short summary may lose (inferred).** The 600-word summary lost who did small things, the reasons people gave, and who learned what ([the memory test](../assets/memory-test.md)). Seven bullet points are much shorter than 600 words.
- **The tool** ([`memory_test.py`](../assets/memory_test.py)). The `append_cut` schedule adds the answer of each cut to a list, puts the opening at the head, and applies the engine rule for a failed call. It reads only the JSON of the scene entries (`parse_scene_answer`, `render_scene_memory`). So the short form needs a parse step and a render step in the tool. One writer call holds at most one history space of Messages (`HISTORY_SPACE`). The frequency needs a smaller part per call, so the tool needs a setting for the size of one part.
- **The stored story.** Story A (`~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1`), with 5 cuts, the first at #611 (Cycle 44). It was still stored on 2026-11-22. `tmp/` is not in git and can be cleared. If it is gone, stop and report.
- **The model and the cost** (map Notes, "The memory test comes first"). The model is `deepseek-v4.1-flash` on OpenCode Go. One run of 42 questions costs about 640,000 to 1,200,000 prompt tokens for each arm, and 60 to 90 % of them are cached. An agent may not read `.env` files.

## Design (coordinator, 2026-11-22)

- **The form.** One summary for each writer call, as JSON: `from` and `to` (its first and last Message), `events` (5 bullet points, in order) and `key_facts` (2 bullet points). The writer gets the Messages and the cast names, as the scene entry writer does. Keep the bullets as the owner described them, with no added fields such as the story time or who took part. The test asks whether the plain form is enough.
- **The block.** `<StoryMemory>` before the history, with `<Opening>` word for word and the summaries oldest first, as with the scene entries. Only the form of the list differs.
- **Two frequencies.** "Medium" is one summary for about 4,000 tokens of Messages, about 12 Cycles: the size of one writer call of the scene entries. "High" is one summary for about 2,000 tokens, about 6 Cycles. A frequency is the number of Messages that one summary covers.
- **No space limit in the test.** Every summary stays in the block, as in the scene entries measurement. The answer reports the sizes, so the space can be chosen afterwards.

## What the answer needs

- **The candidate files**, one for each frequency, in `assets/candidates/`.
- **The summaries of story A**, as one readable file in the assets, so the owner can compare them with [the scene entries of story A](../assets/scene-entries/entries-r1.md).
- **The score.** 3 runs of each frequency, with the lowest and the highest. Compare them with the scene entries and the whole story, for each kind of question (fact, time, who).
- **The questions that the short form misses in every run but the scene entries answer.** Sort them by what was lost: an exact value, who learned a fact, a reason, a time, or another kind.
- **The sizes.** The tokens of one summary, the tokens per Cycle, and the size of the list after each cut, beside the 105 tokens per Cycle of the scene entries. From these, the number of Cycles that 10 %, 25 % and 50 % of the history space would hold at the trial size and at the default size.
- **The failed calls**, counted by the rule of the engine.
- **The cost.** The prompt and answer tokens of the writer calls.
- **The seven lost facts** of [the inconsistencies of two trial stories](../../layout-trials/assets/story-inconsistencies.md), section 1: whether a summary holds each one.

## Output

An asset, `assets/short-form.md`, and an Answer section. The Answer says whether the short form is within noise of the scene entries, at which frequency, and at what size. If it is, the Answer names the follow-up ticket: a story memory type that the owner can choose, with its place in the engine beside the scene entries. If it is not, the Answer says what the short form loses, so the owner can judge the trade.

## Not in scope

- Any engine change. The tool and the candidate files change only under `assets/`.
- A form that combines or shortens old summaries.
- The "low" frequency. Ticket 16 measured that one writer call over a whole cut at the default size cut off its answer. A short form over a whole cut is the 600-word summary case, which is already measured at 67 %.
- A setting in the dashboard.

## Answer

Measured 2026-12-04. The measurement is in [the short form, measured](../assets/short-form.md). The owner can read [the short summaries of story A](../assets/short-form/summaries-r1.md) beside [the scene entries of story A](../assets/scene-entries/entries-r1.md).

- **Within noise: no, at either frequency (known).** On the 35 kept questions over 3 runs, high scores 78 % (74 to 80 %) and medium 66 % (66 to 66 %). The scene entries score 92 % (89 to 97 %). High is 14 points under, medium 26, and the noise is about 10. High scores like the base (77 %), medium like the one 600-word summary (67 %).
- **The size (known).** One summary is about 340 tokens at both frequencies. The list costs about 65 tokens for each Cycle at high and 36 at medium, against 105 for the scene entries. At 10 % of the trial history space (1,600 tokens) high holds about 25 Cycles, medium about 44 and the scene entries about 15 (inferred from those rates).
- **What the short form loses (inferred from the misses and a word search of the summaries).** Small details of a scene: exact values (how long Marguerite nursed Bernard, the colour of a gown, a dish), places (the west parlor), times of day (since three o'clock) and reasons (why Tomas refused a morning meeting). Every loss is in the writer, not the narrator. High keeps some details that medium drops, so a higher frequency recovers part of the loss at the same size for each summary.
- **A loss built into the form (known).** The form has no story time, so no summary says which day it is. "How many days remain until the handoff?" fails in every run of both frequencies, and the scene entries answer it in every run.
- **What it keeps (known).** The plot facts, and who learned what as well as the scene entries do in this small set (3 of 4 in 5 of 6 runs). It keeps the small acts that the 600-word summary lost, such as who took Campion's call.
- **The form holds (known).** 51 of 51 writer calls answered on the first try and could be read. Every answer had 2 key facts, and 44 of 51 had exactly 5 events. The bullets are long, 27 to 48 words on average.
- **Failed calls (known).** 0 of 51 by the engine rule, with the retry of a failed try in the tool. 31 question calls were refused by the provider's rate limit and asked again. They are not writer calls.
- **The cost (known).** The writer side of a run costs about 23,400 tokens at medium (6 calls) and 26,200 at high (11 calls), against about 30,000 for the scene entries (5 calls).
- **The seven lost facts (known).** High holds 7 of 7. Medium holds 6 and one in part: the drawer was opened, but not that the desk was oak. Neither form gives the day of a fact.
- **The trade for the owner.** At the same space, the short form at high holds about 1.6 times the Cycles of the scene entries, and loses the details of each scene and the story day. This test shows every item, so it cannot say which matters more once the oldest items leave the prompt.
- **No follow-up ticket** for a story memory type that the owner can choose, because neither frequency is within noise.
- **The owner's choice (2026-12-05).** After reading this Answer, the owner chose to offer the short form as a second type anyway. The follow-up is [Decide the story memory type a person chooses](../../../issues/pending/62-question-memory-type-a-person-chooses.md).
