# Warn when a case set predates the code that builds its requests

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Can `scripts/eval/loop.py run` warn, before any model call, when the engine code that builds a case set's requests has changed since the set was recorded?

## Context

- **The miss (known).** `quantifier-jev-second` was recorded at `10b094a3`, before prompt-evals ticket 15 changed what the Quantifier request lists (added Rooms in `<available_rooms>`). Nothing flagged it. Its stays figure (84.6 %) read as a real loss and fed the owner's decision to put the [Jev map](../../jev-quantifier/map.md) on hold. The coordinator found the cause only by reading `src/application/agents/quantifier/` by hand ([jev ticket 06](../../jev-quantifier/issues/06-find-why-the-quantifier-moves-a-persona-that-stays.md)). On a set recorded from today's engine, the same preset reads 99.3 % ([ticket 04](04-quantifier-prompt-builder-and-fresh-cases.md)).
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
