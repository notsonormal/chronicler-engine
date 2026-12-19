# A note under a Narration that the model cut at its token limit

Type: feature
Source: go-port ticket 02, gap G6, 2026-12-19. The owner ruled earlier that a cut Narration keeps its text and shows a small line under the Swipe, not a failure line, and the status stays Ready.

## Today (known, read by a scout on 2026-12-19)

A cut Narration is saved like any other, and nothing shows that it was cut. The adapter reads the cut (`stopped_at_limit`, `src/adapters/driven/llm/transport/utils/response.rs:86-89`, `chat_completions.rs:127-131`), but the narrator drops it (`narrator.rs:238-269`). Only the stored LLM message keeps the raw answer.

## Done when

A scenario states the note, the Swipe stores the fact, and the story log shows the note. It does not touch the busy state. In the port it is a Go feature after the switch unless the owner moves it earlier.
