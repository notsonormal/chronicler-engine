# Show a failed read inside a part or a dialog as a failure

Type: task (AFK)
Status: open
Blocked by: —

## Question

Make a failed storage read inside a screen part or a dialog answer as a failure, not as an empty success (U8). Today, for example, the prompt presets page calls `list_presets(...).unwrap_or_default()` four times and renders an empty list with a 200 (`src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`), and `render_or_error_fragment` covers only a template failure (`src/adapters/driving/http/utils/fragment.rs`).

## Context

- Finding in full: [the HTTP report](../assets/areas/http.md) F5. State at HEAD: [the refresh](../assets/refresh-2026-12-16.md), fog row U8.
- Owner, 2026-12-17: taken here from R8 part B of [Confirm where each product fault goes](../../weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md) (weekly-retro; "fix here", never filed). R8 part A (a failed Game create, rename or delete shows "Internal Server Error") stays there.
- Part B's places (weekly-retro dispositions, R8 row, at the time): `utils/fragment.rs` (14 callers), `screen.rs`, `response.rs`, `stub_server.rs`. Recount at HEAD.
- The player sees a change (an error instead of an empty list): propose the answer and its words, and stop for the owner before building it.
