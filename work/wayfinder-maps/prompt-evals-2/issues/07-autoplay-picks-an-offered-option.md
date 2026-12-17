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
- `docs/specs/autoplay.md` has the changed rule sentence and two new scenarios; tests cover it (`tests/http/autoplay/run.rs`, scripted model).
- The full gate passes, and it merges to `main` with the owner's approval.

## Answer

Yes. An Autoplay run sends the first offered Option as an ordinary Action, and no Impersonate call follows a Narration that offers Options.

**The rule** (`JobRequest::next_in_autoplay`, `src/domain/model/generation.rs`), first match wins:

1. The last Message is an Input: Continue (`Action("")`).
2. The Options dock offers Options: `Action(<raw text of the first Option>)`. Every time the dock offers Options, the first one is used.
3. Otherwise: Impersonate. This covers a Game with "Generate options after each narration" off and a Game whose Options run failed.

**What was built.**

- `JobRequest::next_in_autoplay` now takes the `Tail` and the offered Options as separate arguments. The gate reads the dock only on the Autoplay accept path (`GameWriter::accept_in_autoplay_hold` in `src/application/generation/gate.rs`) and gives the offered texts to the decide closure, whose only caller is `AutoplayRun::decide` (`src/application/autoplay/driver.rs`). A plain accept, an accept for other callers and a draft do not read the dock. The Options stay stored in the dock record, which is per Game. No new storage.
- `docs/specs/autoplay.md`: the intro states only that a run starts ordinary Jobs; the three rules and their order are in one list. The wording uses "Generate options after each narration" and "Options dock", not "always-on Options toggle", and avoids calling the picked Option an Action Job that collides with Continue. Two new scenarios: 41.32 (a run with "Generate options after each narration" set answers the first Option in its second cycle: one Impersonate, one Continue and one Action for the first Option, with no second Impersonate call) and 41.33 (a run on a Game whose last Narration offers Options starts with an Action carrying the first Option's text). Scenario 41.5 now also asserts that the run made four narrator calls (two Impersonates, two Continues). Tests are in `tests/http/autoplay/run.rs`.
- `tests/http/autoplay/fragments.rs` (41.18): the between-two-Jobs check seeds the dock again after the first Job. The first Job of that run is now an Action, and its Narration empties the dock. Its helper comment now says the trailing Narration has one Swipe.
- `CONTEXT.md` and `docs/diataxis/reference/game_flow.md` are unchanged: the rule lives only in `docs/specs/autoplay.md`.
- verify-gate: `AutoplayRun::decide` and `GameWriter::accept_for_autoplay` are covered functions. The model gets a `pick` parameter on `TheRunAccepts`: after a Narration the run starts an `impersonate` or an `action` Job, since the model holds no dock. `scenarios.mjs`, one mutant text, the `SKILL.md` action table and the diagrams are updated. `check.py` passes all 8 configs, all 46 mutants are caught, and the hashes are recorded.
- The three Vale SentenceLength errors on `main` (`ENVIRONMENT.md:104`, `docs/diataxis/reference/frontend/dashboard.md:63`, `docs/specs/dashboard.md:342`) were fixed separately in `prompt-evals-2/integration`; this branch copies those three doc hunks (commit `8ee80f71`) so its Vale step passes.

**Gate.** The full `python build.py` gate passes (exit 0): 262 guardrail tests, 1014 integration tests and 14 browser tests, with no tracked file rewritten.

**Commits.** `b001b107` (the change), `383777c5` (record the answer), `8d5bba21` (merge main), `8ee80f71` (the three Vale doc hunks from main), `fdf07e2d` (review fix: read the dock only on the Autoplay accept path). Nothing is pushed or merged into main.

**Caveats.**

- An unreadable dock fails the Autoplay accept with the "the story" failure line (`Record::Story`). No Record variant was added for the dock.
- An Option offered by an on-demand `/options` before the run starts counts too (41.33 uses "Generate options after each narration" for its setup).
- The Impersonate Job does not empty the dock, so a stale offered set cannot sit behind an Input: rule 1 wins before the dock is read.
