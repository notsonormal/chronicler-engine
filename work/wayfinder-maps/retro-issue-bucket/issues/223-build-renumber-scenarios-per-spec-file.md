# Renumber the scenarios of each spec file as plain whole numbers

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can every spec file under `docs/specs/` number its scenarios 1, 2, 3, … (no `N.` prefix), with every tag and reference moved to the new numbers by a script that is safe to run again?

## Context

Source: `/retro` 2026-12-17 of the character-and-persona-editor integration session (`01a284c7-a900-707f-8198-7f3984f4eb29`), branch `character-and-persona-editor/integration`. Rewritten on 2026-12-17 after a grilling with the owner. The first version asked for a check that each Feature number is unique across spec files.

- **known** Answers 8, 11 and 12 of [Decide the spec-to-test contract](../../../_closed/test-suite-lean/issues/01-grilling-spec-to-test-contract.md) settled that a scenario number is unique per spec file, and every reference names its spec file. The cross-file check of the first version reverses that. It would also fail on `main` at once: `settings.md` and `games.md` both use prefix 20, by that decision.
- **known** The first version's premise "every spec file holds one Feature number" is false: as of `chronicler-engine@8b7831ce`, `actions.md` uses 1, 2, 3, 6; `games.md` 17–20; `swipe_new.md` 9, 10, 11, 22; `retrigger.md` 13, 14.
- **known** On `character-and-persona-editor/integration` at `15109268`, two parallel slices (tickets 18 and 20) each gave a new spec file "the next free" prefix, 51 and 52, which other files already used. That was legal under the contract. A merge agent renumbered them to 55 and 56 in `b50cb9a1` because reports quoted bare numbers.
- **inferred** The cause is the data, not the docs. Almost every file has its own prefix, so agents read the prefix as a global Feature number. `tests/STRATEGY.md` "Numbering" says how a new scenario in an existing file is numbered, but not what a new file takes. Plain whole numbers per file leave no prefix to choose.
- **Owner decisions (2026-12-17).** Plain whole numbers, not `1.M`: a new `1.4` would look like an old `1.4` of `actions.md`. Drop "never reuse its number": with numbers unique per file it earns nothing, and no process rule about when to renumber replaces it. If a stale tag ever silently binds to a moved number, the fix is a check (for example, tags that name the heading), not a rule.

## Scope

- `scripts/renumber_scenarios.py` (new): for each spec file, numbers its scenario headings 1, 2, 3, … in file order and rewrites, from the old-to-new map:
  - the headings in `docs/specs/`;
  - each `// [<spec>] SCENARIO: <n>` tag in `tests/` (the tag names its file, so the map is exact);
  - each scenario reference in `tests/`, `docs/specs/`, `tests/STRATEGY.md` and `.agents/skills/` (for example `verify-gate/SKILL.md` lines 17 and 143), including lists and ranges such as `45.1, 45.3` or `46.32-46.34`, `41.x`.
  It writes the old-to-new table to `work/wayfinder-maps/retro-issue-bucket/assets/223-scenario-renumbering.md`, so citations in `work/` stay readable. A second run on a renumbered tree changes nothing. A reference it cannot map is reported, not guessed.
- `scripts/validate_feature_spec.py`: `SCENARIO_RE`, `SCENARIO_MENTION_RE`, `SCENARIO_COMMENT_RE` and the messages take a whole number; the module docstring drops `X.Y` / `N.N`.
- `scripts/validate_docs.py`: `SPEC_SCENARIO_CITATION` matches `Scenario <n>`.
- `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py` (its `SCENARIO:` skip), `scripts/tests/test_comment_finder.py` and `.agents/skills/chronicler-comment-fixer/SKILL.md` lines 31 and 112: the new tag form.
- The tests of these scripts in `scripts/tests/`, including a test of the renumbering script (renumber, then a second run that changes nothing).
- `tests/STRATEGY.md`: the tag format line; "Numbering" becomes one sentence, "A new scenario takes the highest number in its file plus one."; the references paragraph takes a whole number; "Removing a scenario" drops "Never reuse its number" and "That a number is never reused is review-only".
- Not in scope: `work/` and `old-docs/` (history), the cross-file check of the first version.

## Done when

1. Every scenario heading in `docs/specs/` is `Scenario <n>`, numbered from 1 in each file, and every tag and reference outside `work/` and `old-docs/` uses the new numbers.
2. The renumbering script reports nothing to change on the result, and its test covers that.
3. The old-to-new table is in the asset named above.
4. `python build.py` passes.

Run it after `character-and-persona-editor/integration` merges, or run the script on that branch as well. Its spec files are not on `main` as of `8b7831ce`.
