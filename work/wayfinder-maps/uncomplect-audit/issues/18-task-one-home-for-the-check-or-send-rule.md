# Give the check-or-send rule of a typed Input one home

Type: task (AFK)
Status: open
Blocked by: —

## Question

Move the rule "check the typed Input, or send it at once" out of the action handler (U19). The handler still owns the bypass (`if text_check.mode == Disabled`), the settings read, the error fallbacks and `None => dispatch_action` (`src/adapters/driving/http/action/handlers/actions.rs`). The dead `TextCheckService` part is already gone (`7d97b472`, simplify 03).

## Context

- Finding in full: [the HTTP report](../assets/areas/http.md) F3. State at HEAD: [the refresh](../assets/refresh-2026-12-16.md), fog row U19.
- Owner, 2026-12-17: taken here; no other effort owns the bypass. The text-check setting itself (D2) was decided in state-machines-next and built by simplify 03.
- No change the player sees is expected.
