# Work stream: dashboard UI

Goal: a dashboard that shows the player what the engine did, in the glossary's words, and that follows one design direction.

## Where the work lives

- Closed map: [Fixes from the UI review of 2026-12-14](../../_closed/ui-review-fixes/map.md) (charted 2026-12-14; merged into `main` at `chronicler-engine@f83b822c` and closed 2026-12-15). Holds the initial review (`assets/review-2026-12-14/report.md`) and the clean re-review (`assets/review-2026-12-15/report.md`), with the shots they cite.
- Open map: [Dashboard design](../../wayfinder-maps/dashboard-design/map.md) (charted 2026-11-01). It owns the look, the visual sidebar, the phone notes and the app-wide confirm boxes.
- Open map: [Characters and Personas in the dashboard](../../wayfinder-maps/character-and-persona-editor/map.md). The Worlds tab tree, the Character, Persona and Trigger editors, the portrait upload and the copy (tickets 17 to 22) are built on `character-and-persona-editor/integration` as of 2026-12-17, waiting for the owner's merge approval.
- Open map: [Rewrite a Message](../../wayfinder-maps/rewrite/map.md). All four tickets are resolved. It waits on the owner's use of the panel.
- Open map: [The story log reaches the whole story](../../wayfinder-maps/story-log/map.md) (charted 2026-12-15). It owns which Messages the story log shows, how the player reaches older ones, and when the log follows new content. It took over pending issues [19](../../issues/closed/19-story-scroll-back.md) and [23](../../issues/closed/23-story-log-earlier-messages-investigation-plan.md), and the story log parts of the UI review ticket on following new content.
- One-off issues taken over by the UI review fixes map on 2026-12-14 (closed by ticket 09): [16](../../issues/closed/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) and [51](../../issues/closed/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md).
- Closed one-off issues: [95](../../issues/closed/95-feature-compact-action-bar.md) (compact action bar with left-side More actions menu and icon buttons, merged with [89](../../issues/closed/89-feature-options-button-and-guided-options.md) on `main` at `chronicler-engine@cf04dd97` on 2026-12-16) and [96](../../issues/closed/96-feature-action-bar-status-slot-gap.md) (full-width left-aligned action bar status footer strip, merged on `main` at `chronicler-engine@53cf758c` on 2026-12-16).

## Key context

- **2026-12-14 UI review:** a play-through of `main` at `chronicler-engine@88427bbc` from a detached worktree, with about 25 real turns. It found no broken feature and no console error. It found four P2 findings: the screen does not follow new content in three places, and the Prompt Presets tab says "Active" for a preset the Game does not use. It also found several P3 findings.
- **2026-12-15 re-review clean pass & merge:** on `ui-review-fixes/integration` at `chronicler-engine@e1b02a01`, a fresh UI investigator verified all in-scope findings fixed with 0 regressions and 0 new P1–P3 findings ([report](../../_closed/ui-review-fixes/assets/review-2026-12-15/report.md)). Merged into `main` at `chronicler-engine@f83b822c` and closed on 2026-12-15.
- **Charting decisions (owner, 2026-12-14):** discovery and build stay in the UI review fixes map, on one branch `ui-review-fixes/integration`, with one merge approval at the end. The look, the phone layout and the confirm boxes went to Dashboard design.
- **Correction (charting, 2026-12-14):** the cut-off third Character portrait at 1280 px first looked like a bug. As of `chronicler-engine@9cd3f6c9`, `check_character_portraits_horizontal_layout` in `tests/browser/stub/layout.rs` asserts the one-row strip, so the finding went to Dashboard design ticket 08.
