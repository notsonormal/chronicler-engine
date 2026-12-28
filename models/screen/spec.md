# Screen Sync Specification (Model 2)

This model specifies the revision ledger, the `GET /screen` load protocol, the stale Game header guard, and server-side dialog-save and busy transitions.

## HTTP Headers

| Role | Header | Format |
| --- | --- | --- |
| Response revision | `X-Revision` | `<server>:<revision>` |
| Response Game | `X-Game` | active Game id, or empty when no Game is active |
| Request Game | `X-Chronicler-Game` | Game id that the open page shows |

`GET /changes` returns `{"server":"<server>","revision":<n>}` from the same `revision.Ledger` that supplies `X-Revision` on `GET /screen` and `POST` responses.

## Rules

- **S1 (Revision monotonicity):** `rev` starts at `0` and only stays equal or increases. `Bump` runs only after a committed visible mutation (`pendingBumps > 0`). One logical change may produce one or two bumps (for example, a store commit followed by a Job engine busy-state bump).
- **S2 (`GET /changes` consistency):** `GET /changes` reads `revision.Ledger` directly. It never moves backward and never exposes a revision ahead of committed visible state (`revStateVer <= stateVer`).
- **S3 (`GET /screen` read order):** `GET /screen` reads `X-Revision` (`ScreenBegin`) before it reads the active Game and renders parts (`ScreenSnapshot`). Therefore the minimum visible state guaranteed by `X-Revision` is never newer than the rendered data (`minVer <= dataVer`).
- **S4 (`X-Game` accuracy):** `GET /screen` sets `X-Game` to the active Game id read during `ScreenSnapshot`, or empty when no Game is active.
- **S5 (Invalid or failed screen loads):** A `400` bad `parts` query fails before reading a stamp. A `500` render error closes the in-flight screen request. Neither changes state or advances `rev`.
- **S6 (Stale Game header):** On any Game-bound route, a present `X-Chronicler-Game` header that does not match the active Game (or is sent when no Game is active) is refused with `409`. State does not change and `rev` does not advance.
- **S7 (Rejected or failed writes):** A write refused with `400`, `409` (busy), or `500` (storage error) mutates nothing, does not advance `rev`, and does not trigger a dialog wait.
- **S8 (Dialog Saving and busy transitions):** A committed dialog save returns `X-Revision` and waits until a `GET /screen` response carries a stamp at least as new. Busy start/end transitions commit visibly before advancing `rev`. A switch to the already-active Game is a no-op and does not advance `rev`.
- **S9 (Atomic live snapshot per `GET /screen`):** One `GET /screen` response captures one consistent live state (`busy`, `pending`, status, failure line, and `SendHeld` for dock busy state) under one engine lock hold (`ScreenSnapshot` in the model), and renders every part of that response from that snapshot after releasing the lock. A pending typed Input exists only while the Game is busy, so `story-log` and `status-display` cannot disagree on busy or pending state under one `X-Revision`.
