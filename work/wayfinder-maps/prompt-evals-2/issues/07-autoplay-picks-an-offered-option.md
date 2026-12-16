# Autoplay picks an offered Option

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Can an Autoplay run, when the last Narration offers Options, send the first Option's text as the player's next Input instead of writing an Impersonate Input, so that Autoplay uses the Options a Game generates and does not spend an Impersonate call beside them?

## Context

- **Known.** With `options_always_on` set on a Game (default false, inherited from its World), the Job generates Options after each Narration (`options_step`, `src/application/pipeline/job.rs`), also during an Autoplay run: `docs/specs/autoplay.md` says a failed Options run does not stop a run. The run then ignores any Options offered and makes an Impersonate Job, so with `options_always_on` on, every Cycle generates Options that are never used.
- **Known.** A click on an Option in the dashboard fills `#command-input` with the Option's raw text and sends it as an ordinary Action (`useOption`, `assets/dashboard-action-area.js`). The next Job of a run is a Continue when the last Message is an Input, and an Impersonate otherwise (`JobRequest::next_in_autoplay`, `src/domain/model/generation.rs`; `AutoplayRun::decide`, `src/application/autoplay/driver.rs`).
- **Owner decision (2026-12-16).** When Options are offered, Autoplay picks the first Option, always, with no "some Cycles" rule. When no Options are offered (options off, or the Options run failed), it impersonates as today. This is consistent, and it avoids the additional Impersonate call.
- **Source.** [Ticket 03](03-options-presets-in-a-whole-game.md): its whole-Game check needs a run that clicks Options. Filed 2026-12-16 when issue 89 shipped.

## Done when

- When the last Narration holds offered Options, the next Job of an Autoplay run is an Action whose text is the first Option's raw text, instead of an Impersonate. With no Options offered, the rule is unchanged (Continue after an Input, else Impersonate), and every existing scenario of `docs/specs/autoplay.md` still holds, including 41.5 (a failed Options run goes on).
- `docs/specs/autoplay.md` has the changed rule sentence and a new scenario; tests cover it (`tests/http/autoplay.rs`, scripted model).
- The full gate passes, and it merges to `main` with the owner's approval.
