# Decide and close the HTTP and JS contract group (tier 4)

Type: task (AFK, decide and do)
Status: resolved
Blocked by: —

## Question

Give the one verdict for the HTTP and JS contract group under the enforcement order of the map Notes, and put it in place. A part of the group can get its own verdict when one mechanism does not fit it.

| Finding | Invariant that nothing enforces |
|---|---|
| http-02 | Every Game-bound route is in `game_bound_routes`. The test compares the list with its own source, so a route that is not in the list is invisible to it. |
| http-03 | The slash-command names in the browser palette match `Action::parse`. **Taken over 2026-12-17:** uncomplect ticket 12 took it (guardrail `guardrails_slash_palette_offers_only_engine_commands`). |
| http-04 | The form field names that the JS builds match the Rust form structs. |
| http-05 | The `?v=` cache bust changes with each asset change. **Retired 2026-12-15:** one-off issue [92](../../../issues/closed/92-feature-assets-revalidate-instead-of-version-numbers.md) removed every `?v=` and serves assets with `Cache-Control: no-cache` (merged in `d8b570d3`). No verdict is needed. |
| http-06 | The `index.html` compiled into the binary matches the `assets/` files read at run time. |

For each finding: a guardrail test (enforcement preference 6), or one source that generates both sides.

## Context

- Findings in full: [the http report](../assets/http.md). The coordinator did not read these in the code.
- An existing guardrail is the precedent: `tests/infrastructure/guardrails/screen.rs` compares `SCREEN_PARTS` with `assets/index.html`.
- http-06 matters only for a split deploy, so an "accept" verdict is likely. An "accept" verdict stops the task and asks the owner (decide-and-do rule).
- The six end conditions of the map Notes apply.

## Answer

- 2026-12-20 (go-port S2, Go `main` `a11c359`): Addressed in Go via `server.Routes()` (`ScopeGameBound` vs `ScopeGlobal`) + `internal/guardrails/routes.go` (`http-02`), `TestSlashCommandPaletteMatchesDomainAction` (`http-03`), and `TestFormFieldNamesMatchHandlers` (`http-04`); `http-06` is moot because Go embeds `assets/`. Left open here for the Rust repo until the switch.

Closed on 2026-12-23 (owner): already fixed or settled. Tests check the route scopes, the slash commands and the form field names, and the assets are in the binary. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
