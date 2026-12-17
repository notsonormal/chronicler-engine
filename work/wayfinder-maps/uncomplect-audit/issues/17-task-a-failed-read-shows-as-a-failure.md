# Show a failed read inside a part or a dialog as a failure

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Make a failed storage read inside a screen part or a dialog answer as a failure, not as an empty success (U8). Today, for example, the prompt presets page calls `list_presets(...).unwrap_or_default()` four times and renders an empty list with a 200 (`src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`), and `render_or_error_fragment` covers only a template failure (`src/adapters/driving/http/utils/fragment.rs`).

## Context

- Finding in full: [the HTTP report](../assets/areas/http.md) F5. State at HEAD: [the refresh](../assets/refresh-2026-12-16.md), fog row U8.
- Owner, 2026-12-17: taken here from R8 part B of [Confirm where each product fault goes](../../weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md) (weekly-retro; "fix here", never filed). R8 part A (a failed Game create, rename or delete shows "Internal Server Error") stays there.
- Part B's places (weekly-retro dispositions, R8 row, at the time): `utils/fragment.rs` (14 callers), `screen.rs`, `response.rs`, `stub_server.rs`. Recount at HEAD.
- The player sees a change (an error instead of an empty list): propose the answer and its words, and stop for the owner before building it.

## Answer

Resolved on 2026-12-17, merged into main as `e48fd389` (owner approved in chat), after the after-plan review; the full gate passed on the merged result.

- **Holds** in two places: the Prompt Presets part (`list_presets(..).unwrap_or_default()` ×4) and the New Game opener (`persona_choices` turned a failed read into "No personas available").
- **Owner decisions:** a failed preset read answers 500 through the screen notice (Scenario 45.11 already required it); a failed Persona read answers 500 "The form was not opened." with new Scenario 20.86; the header keeps its quiet "Unknown" fallback, because it loads on every screen and the Games part still answers 500. Name lookups on error paths stay as fallbacks.
- `render_or_error_fragment` is deleted (8 callers, not 14); renders return `Result`.
- **Breaking tests:** a `ListPresets` row in the 45.11 table, and the Scenario 20.86 test; both failed on the old code.
- **Fence:** the deleted helper, plus the guardrail `HTTP reads are not swallowed` (catches `unwrap_or*` and a `match` whose `Err` arm gives an empty value on a service read).
