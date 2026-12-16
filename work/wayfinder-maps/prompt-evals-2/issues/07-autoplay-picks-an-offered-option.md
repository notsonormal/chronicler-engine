# Autoplay picks an offered Option

Type: build (AFK)
Status: resolved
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

## Answer

Yes. An Autoplay run sends the first offered Option as an ordinary Action, and no Impersonate call follows a Narration that offers Options.

**The rule** (`JobRequest::next_in_autoplay`, `src/domain/model/generation.rs`), first match wins:

1. The last Message is an Input: Continue (`Action("")`).
2. The dock offers Options: `Action(<raw text of the first Option>)`, the Action that a click on that Option sends. Every turn that offers Options uses the first one.
3. Otherwise: Impersonate. This covers a Game with `options_always_on` off and a Game whose Options run failed.

**What was built.**

- `StoryEnd` gets `offered_options`, which the gate reads from the dock record in `story_end_or_not_accepted`. `AutoplayRun::decide` passes the `StoryEnd` to `next_in_autoplay`, which now takes the `&StoryEnd` instead of the tail. The Options stay stored in the dock record, which is per Game. No new storage.
- `docs/specs/autoplay.md`: the rule sentence is a list of three rules, and there are two new scenarios. 41.32: a run with the always-on toggle answers the first Option in its second cycle (one Impersonate, one Continue and one Action, with no second Impersonate call). 41.33: a run on a Game whose last Narration offers Options starts with an Action. Scenario 41.5 now also asserts that the run made four narrator calls (two Impersonates, two Continues). Tests are in `tests/http/autoplay/run.rs`.
- `tests/http/autoplay/fragments.rs` (41.18): the between-two-Jobs check seeds the dock again after the first Job. The first Job of that run is now an Action, and its Narration empties the dock.
- `docs/diataxis/reference/game_flow.md` and `CONTEXT.md` (Autoplay run) state the rule.
- verify-gate: `AutoplayRun::decide` is a covered function. The model gets a `pick` parameter on `TheRunAccepts`: after a Narration the run starts an `impersonate` or an `action` Job, since the model holds no dock. `scenarios.mjs`, one mutant text, the `SKILL.md` action table and the diagrams are updated. `check.py` passes all 8 configs and all 46 mutants are caught. The hashes are recorded.

**Gate.** Every step passes except Vale. The full gate stops at step 14 (Vale) on three errors in files this branch does not touch: `ENVIRONMENT.md:104`, `docs/diataxis/reference/frontend/dashboard.md:63`, `docs/specs/dashboard.md:342` (all `STE 6.3`, sentences over 25 words). They also fail on the branch base and on `main`. Clippy and the guardrails (spec coverage, test structure) pass, the `integration` step passes (1014 tests), and the `browser` step passes (14 tests). The full gate's later steps were therefore run as those separate steps.

**Commits.** `b001b107` (the change). Nothing is merged or pushed.

**Caveats.**

- A dock read error now fails the accept of every Job with the "the story" failure line (it was read only by Autoplay and the views before). No Record variant was added for the dock.
- An Option offered by an on-demand `/options` before the run starts counts too (41.33 uses the always-on toggle for its setup).
- The Impersonate Job does not empty the dock, so a stale offered set cannot sit behind an Input: rule 1 wins before the dock is read.
