# Stream the Narration to the screen

Source: the ambition audit of 2026-11-28, track 01 ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), section B2)

## The defect

The player sees no word of a Narration until the whole answer exists. Each call sends `"stream": false` (`src/adapters/driven/llm/transport/utils/request.rs:78`), and `Narrator::narrate` waits for the full text through `LlmCallRecorder::complete`. The screen then learns of the new Message from the 1 s `/changes` poll.

The audit measured a streamed call on the normal Connection (OpenCode Go, DeepSeek V4.1 Flash, dev build). The first piece of the Narration arrived after 0.96 to 1.89 s, and the whole Narration after 2.46 to 3.28 s. So the first word could show about 1.0 to 1.5 s sooner, which is a wait 1.6 to 2.6 times shorter (known, 3 streamed calls). The probe changed only the transport (`01-faster/B2-B3-stream-and-client-probe.patch`, behind `CHRONICLER_PROBE_STREAM=1`). It is a measurement, not the feature.

## Impact (inferred)

A turn feels faster, because the player starts to read sooner. The time until Send is usable again does not change, because the Quantifier and the Options still run after the Narration.

## The design to decide

This change needs a design before it is ready. The audit's outline (not built):

1. **Port.** `LlmProvider` returns one text. It needs a streaming call that gives the pieces to a sink and also returns the final text. `LlmCallRecorder` records only the final text.
2. **Job.** The narration step puts the partial text in an in-memory draft for each Game. A draft is never a Message and never a storage write. `save_text` stays the only write, so the writer rule and the transactions do not change.
3. **Change numbers.** The storage change counters rise only after a commit (`src/adapters/driven/storage/changes.rs`), and a draft is never committed. So the draft needs its own in-memory counter, or the push route of point 4.
4. **Screen.** A new `draft` part of the screen, or a Server-Sent-Events route that the page reads while the Game is busy. The 1 s poll alone would lose most of the gain. When the Message lands, the story log replaces the draft.
5. **Failure.** A call that fails part way clears the draft. The failure banner stays as it is.

Questions for the owner: whether a Narration that the Job later refuses (for example, the Persona speaks in it) may show for a moment, and whether Autoplay streams too.

## Done when

- The first piece of a Narration shows on the screen before the narrator call ends.
- A Narration that fails part way leaves no draft on the screen, and the failure line shows as today.
- The stored Message and the recorded LLM call are the same as without streaming.
- Browser checks cover the draft, its replacement by the Message, and a failure part way.
