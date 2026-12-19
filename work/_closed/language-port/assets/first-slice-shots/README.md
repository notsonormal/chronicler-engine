# Self-check of the first Go slice (stage 5)

The coordinator ran these checks on 2026-12-19, against chronicler-engine-go `4e4d00c` with the real model (OpenCode Go, `deepseek-v4.1-flash`). The server ran on port 19441 and the dashboard in Chrome at 1280 × 800.

| Shot | What it shows |
|---|---|
| `01-opening.png` | The Death Flag opening at first start. All 12 images loaded. The status line says Ready. The sidebar shows the dungeon image and Alec. |
| `02-busy-generating.png` | The status line on "Generating narration…" right after the send. |
| `04-second-send-refused.png` | A second Action sent from the input box during the Job. The notice says "The Game is busy, so the Action was not sent." The second Action stays in the input box. A direct `POST /action/check` gets 409 with "Still thinking...". |
| `03-busy-quantifying.png` | The status line on "Quantifying…", 4 s after the send. |
| `05-saved-narration.png` | The saved Narration in the story log, and Ready again. |
| `06-sidebar-after-move.png` | After the Action "I leave the dungeon … walk up into the halls of Blackwood Estate": the Narration carries the Room name Blackwood Estate, the sidebar shows the Room's image, and Alec is no longer present. |
| `07-failed-model-call.png` | A copy of `data/` whose Narrator Connection names a model that does not exist. The status line shows "The language model could not be reached." with Details. The Action is back in the input box. The failure banner says "Narrator failed — no narration was written". |
| `07b-failure-details.png` | The failure banner's Details: the raw HTTP 400 answer of OpenCode Go. Rust gives the same line for this error (`generation_status.rs`, any HTTP status other than 401, 402, 403 and 429). |
| `08-after-restart.png` | The same Game after a restart with the real `data/`: the same 5 log entries, the Room Blackwood Estate, and the stored failure line. |

## Narrations

The two Narrations read like the Rust server's. They are in the second person, past tense, with Alec's speech in quotes. The Narrations stay in the scene and move the player as the Action asked.

## Prompts against Rust

Both servers started a new Death Flag Game with the Persona `leon_blackwood` and sent the same first Action. Rust ran at chronicler-engine `9efa9596` (`python build.py run`).

- **The Narrator request** is the same byte for byte: 4 messages (system 5,351 characters, user 11,676, assistant 5,244, user 1,990), and the same `model`, `max_tokens`, `reasoning_effort` and `stream`.
- **The Quantifier request** is the same, except for the text inside `<LatestMessage>`. That text is the Narration, which the real model wrote differently on each server.

## Findings

- **The story log shows controls outside the slice.** The brief says that the rows leave out Delete, Retrigger, Swipe, Rewrite, Edit and the Room button. The Go server renders all of them. They are in shots 01, 05 and 06. Handed to the stage 6 review.
