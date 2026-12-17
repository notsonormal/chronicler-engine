# Give the check-or-send rule of a typed Input one home

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Move the rule "check the typed Input, or send it at once" out of the action handler (U19). The handler still owns the bypass (`if text_check.mode == Disabled`), the settings read, the error fallbacks and `None => dispatch_action` (`src/adapters/driving/http/action/handlers/actions.rs`). The dead `TextCheckService` part is already gone (`7d97b472`, simplify 03).

## Context

- Finding in full: [the HTTP report](../assets/areas/http.md) F3. State at HEAD: [the refresh](../assets/refresh-2026-12-16.md), fog row U19.
- Owner, 2026-12-17: taken here; no other effort owns the bypass. The text-check setting itself (D2) was decided in state-machines-next and built by simplify 03.
- No change the player sees is expected.

## Answer

Resolved on 2026-12-17, merged into main as `ad31a09d` (owner approved in chat), after the after-plan review; the full gate passed.

- **U19 holds**, fixed. `ActionCheck::before_send` (application) returns `SendDecision::{Preview, Send}`; the handlers only act on it. The checker is an application port (`TextChecker`), `HarperTextChecker` takes an `EnabledTextCheck`, so it has no `Disabled` branch. This reverses the old note "the text check is an HTTP concern" (owner confirmed in chat).
- **A bug fixed:** the old handler sent the `{{user}}`-replaced copy, so a Persona named `/guide` turned `{{user}} waves.` into a Guide command. The engine now sends the Input as typed.
- **Spec (owner approved):** Scenarios 6.9 (sent as typed), 6.10 (Disabled sends at once) and 6.11 (a failed settings read sends without a check) in `docs/specs/actions.md`, each with an HTTP test that failed with the old behaviour patched back.
- **Fence:** `AppState` holds no checker; arch-lint `deny-scope-dep` `server` → `driven-text-check`.
- Not this ticket: `bootstrap run_branches::test_engine_output_teed_to_file` failed once under load (it reads the tee file before the copy thread writes the boot line).
