# Warn when a case set predates the code that builds its requests

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `scripts/eval/loop.py run` warn, before any model call, when the engine code that builds a case set's requests has changed since the set was recorded?

## Context

- **The miss (known).** `quantifier-jev-second` was recorded at `10b094a3`, before prompt-evals ticket 15 changed what the Quantifier request lists (added Rooms in `<available_rooms>`). Nothing flagged it. Its stays figure (84.6 %) read as a real loss and fed the owner's decision to put the [Jev map](../../../wayfinder-maps/jev-quantifier/map.md) on hold. The coordinator found the cause only by reading `src/application/agents/quantifier/` by hand ([jev ticket 06](../../../wayfinder-maps/jev-quantifier/issues/06-find-why-the-quantifier-moves-a-persona-that-stays.md)). On a set recorded from today's engine, the same preset reads 99.3 % ([ticket 04](04-quantifier-prompt-builder-and-fresh-cases.md)).
- **What exists (known).** Every case set's `set.json` holds `source_commit` (`scripts/eval/case_sets.py`), and `loop.py run` copies it into `trial.json`.
- **Source.** Retro of the coordinator session of 2026-12-15, candidate 2, accepted by the owner on 2026-12-16.

## The build

1. A map in `scripts/eval/` from each case kind to the narrow set of paths that build that call's request: for the Quantifier, its prompt and request code under `src/application/agents/quantifier/` and what it uses in `src/application/prompting/`. Keep each list narrow. A list that matches most commits makes the warning noise that agents learn to ignore.
2. Before the first call, `loop.py run` runs `git log --oneline <source_commit>..HEAD -- <paths>` for the set's kind. If commits are listed, it prints them as a warning and records them in `trial.json` under `request_code_changed_since_set`. It never blocks.
3. A set whose `source_commit` git does not know gets a warning that says so.

## Done when

- A unit test shows the warning for a set older than a change to its paths, no warning for a set at `HEAD`, and the unknown-commit case.
- Run on `quantifier-jev-second`, it lists ticket 15's commits. Run on `quantifier-fresh-main`, it lists none, or only commits that do not change the request (say which).
- `python build.py py-tests` passes.
- Merged to `main` with the owner's approval.

## Answer

Implemented request-staleness checking in `scripts/eval/request_staleness.py` and wired it into `scripts/eval/loop.py` (`cmd_run`).

- **Narrow path map (`REQUEST_CODE_PATHS`).** Maps each replayed call kind (`quantifier`, `options`, `memory`, `narration`, `impersonate`, `event-narration`) to the specific Rust request-building files, `src/domain/model/history_cut.rs` (for `memory` and narrator kinds), `src/application/prompting/sanitize.rs` (`sanitize_prompt`), and the matching `data/prompt_presets/` folder. Excludes `*_tests.rs`, output parsers, `pipeline/job.rs`, `llm_recorder.rs`, `settings.rs`, `prompt_preset.rs`, and `template.rs` so unrelated commits do not trigger warnings.
- **Check before the first call.** Before `replay.start_trial` and before any model call, `cmd_run` runs `git log --oneline <source_commit>..HEAD -- <paths>` over the active case kinds, prints any matching commits as warnings, records them in `trial.json` under `request_code_changed_since_set` (or `[]` when clean), and never blocks the replay. Missing or unknown `source_commit` values print a clear warning and record `null` with `request_code_check_error` without failing.
- **Verification on repo case sets (no model calls):**
  - `quantifier-jev-second` (`10b094a3`): lists 11 commits including prompt-evals ticket 15's commits (`f7cea890`, `4e2625a6`, `d1530276`, `3c852f9e`, `3c6fdb40`).
  - `quantifier-fresh-main` (`cb364e75`): lists only `0ded5f9a` (`fix(prompting): remove HTML line-break tags from model answers`), which edits `sanitize_llm_output` in `src/application/prompting/sanitize.rs` and does not change requests.
- **Tests.** Added `RequestStalenessTests` in `scripts/tests/test_eval_loop.py`; `python build.py py-tests` passes.
