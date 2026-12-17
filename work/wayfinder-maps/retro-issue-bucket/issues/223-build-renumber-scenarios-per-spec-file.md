# Renumber the scenarios of each spec file as plain whole numbers

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can every spec file under `docs/specs/` number its scenarios 1, 2, 3, … (no `N.` prefix), with every tag and reference moved to the new numbers, and no test bound to a different scenario than before?

## Context

Source: `/retro` 2026-12-17 of the character-and-persona-editor integration session (`01a284c7-a900-707f-8198-7f3984f4eb29`), branch `character-and-persona-editor/integration`. Rewritten on 2026-12-17 after a grilling with the owner. The first version asked for a check that each Feature number is unique across spec files.

- **known** Answers 8, 11 and 12 of [Decide the spec-to-test contract](../../../_closed/test-suite-lean/issues/01-grilling-spec-to-test-contract.md) settled that a scenario number is unique per spec file, and every reference names its spec file. The cross-file check of the first version reverses that. It would also fail on `main` at once: `settings.md` and `games.md` both use prefix 20, by that decision.
- **known** The first version's premise "every spec file holds one Feature number" is false: as of `chronicler-engine@8b7831ce`, `actions.md` uses 1, 2, 3, 6; `games.md` 17–20; `swipe_new.md` 9, 10, 11, 22; `retrigger.md` 13, 14.
- **known** On `character-and-persona-editor/integration` at `15109268`, two parallel slices (tickets 18 and 20) each gave a new spec file "the next free" prefix, 51 and 52, which other files already used. That was legal under the contract. A merge agent renumbered them to 55 and 56 in `b50cb9a1` because reports quoted bare numbers.
- **inferred** The cause is the data, not the docs. Almost every file has its own prefix, so agents read the prefix as a global Feature number. `tests/STRATEGY.md` "Numbering" says how a new scenario in an existing file is numbered, but not what a new file takes. Plain whole numbers per file leave no prefix to choose.
- **Owner decisions (2026-12-17).** Plain whole numbers, not `1.M`: a new `1.4` would look like an old `1.4` of `actions.md`. Drop "never reuse its number": with numbers unique per file it earns nothing, and no process rule about when to renumber replaces it. If a stale tag ever silently binds to a moved number, the fix is a check (for example, tags that name the heading), not a rule.

### Facts checked at `chronicler-engine@33c274ec` (plan review, 2026-12-17)

- **known** 738 scenario headings in 36 files; 738 `SCENARIO:` tags in `tests/`. 15 files declare their scenarios out of numeric order (for example `actions.md`, `games.md`, `screen.md`).
- **known** Old numbers are unique across all files except five that `settings.md` and `games.md` share: 20.9, 20.61, 20.78, 20.79, 20.80. On `character-and-persona-editor/integration` at `0bb2f439`, the six new files use prefixes 51–56, which no `main` file uses. So an old number names its file by itself, except those five. That also keeps every old citation in `work/` resolvable through the table.
- **known** References take forms the `Scenario N.M` regular expressions do not see:
  - a spec file name and a number with no word "Scenario": `games.md 20.37` (`docs/diataxis/reference/coding_standards/integration_test_standards.md:107-110`), `actions.md 3.5` (`.agents/skills/verify-gate/SKILL.md:17` and the table at `:128-143`), `spec: "dashboard.md 39.5"` (`.agents/skills/verify-gate/diagrams/scenarios.mjs`), `autoplay.md 41.17` (`.agents/skills/verify-gate/model/two-runs.cfg:1`);
  - a bare number whose file the test file implies: `(30.23)` (`tests/browser/stub/story_log.rs:135`);
  - ranges and wildcards: `46.32-46.34`, `41.x`, `Scenarios 41.18 to 41.22`.
- **known** Many old numbers also appear as plain decimals in code: `cycles=2.5` (`tests/http/autoplay/run.rs:575`) is not `actions.md` 2.5. A token-wide replace corrupts them.
- **known** `scripts/validate_feature_spec.py` already parses headings (`parse_spec_scenarios`, `:85`), tags (`scan_test_file`, `:121`) and the reference texts (`read_reference_texts`, `:289`). The conversion reuses them.
- **known** `verify-gate/check.py` does not read the `spec:` field of `scenarios.mjs`, and the generated diagrams in `docs/diataxis/reference/diagrams/` hold no scenario numbers. The verify-gate edits are text only. No model run is needed.

## Scope

**The conversion.** A one-off script, `work/wayfinder-maps/retro-issue-bucket/assets/223-scenario-renumbering/renumber.py` (owner, 2026-12-17: it lives with the ticket, not in `scripts/`, and has no tests in `scripts/tests/`; the outside check in Done when proves its result). It converts the old numbers once:

- It numbers the headings of each spec file 1, 2, 3, … in file order. File order, not old numeric order: the reader sees the file in that order.
- It rewrites an old number only where its context marks it as a scenario:
  - a heading;
  - a tag;
  - after `Scenario` / `Scenarios`;
  - after a spec file name;
  - a bare number in parentheses in a test file that mirrors one spec.
  The file is the one named on the line. If no file is named, the file is the only one that declares that old number. A bare number gets its spec file name added, so it does not become a meaningless whole number.
- It reports, and does not change:
  - each old number it cannot place, such as one of the five shared numbers with no file named;
  - each declared old number it saw outside those contexts.
- It writes the old-to-new table to `work/wayfinder-maps/retro-issue-bucket/assets/223-scenario-renumbering/table.md`.
- Run on a tree that has no `N.M` heading, it changes nothing.
- It covers `docs/specs/`, `tests/`, `docs/diataxis/`, `.agents/skills/` and `tests/STRATEGY.md`. It does not touch `work/` and `old-docs/`, which are history and are read through the table.

**The checks.**

- `scripts/validate_feature_spec.py`:
  - `SCENARIO_RE`, `SCENARIO_MENTION_RE` and `SCENARIO_COMMENT_RE` take a whole number, and the messages and the docstring drop `X.Y` / `N.N`.
  - No special check for the old `N.M` form (owner, 2026-12-17): this ticket converts every number, and a branch that merges later is converted with the same script.
- `scripts/validate_docs.py`: `SPEC_SCENARIO_CITATION` matches `Scenario <n>`.
- `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py` (`SCENARIO_TAG_PATTERN`, `:62`) and its `SKILL.md` (`:31`, `:112`): the new tag form.
- The script tests, rewritten to whole numbers:
  - `scripts/tests/test_validate_feature_spec.py`;
  - `scripts/tests/test_validate_docs.py`;
  - `scripts/tests/test_comment_finder.py`.

**The docs.** `tests/STRATEGY.md`:

- the tag format line;
- "Numbering" becomes one sentence: "A new scenario takes the highest number in its file plus one.";
- the references paragraph takes a whole number;
- "Removing a scenario" drops "Never reuse its number" and "That a number is never reused is review-only".

## Not in scope

- `work/` and `old-docs/`. The table resolves their citations.
- A check across spec files (the first version of this ticket).
- Any later renumbering to close gaps. Gaps are allowed.
- Tags that name the heading instead of a number.

## Failure modes

- **A plain decimal is taken for a scenario.** The conversion acts only in scenario contexts. It lists each other match for review instead of changing it.
- **A reference cannot be placed** (one of the five shared numbers with no file, or a number no file declares). The script reports it and does not write. The person running the script fixes the line by hand, then runs the script again.
- **A test is bound to a different scenario after the run.** The outside check below catches it.
- **A branch in flight still uses `N.M`.** After it merges, the script runs again on the result (owner, 2026-12-17). If that is forgotten, its tags no longer match the tag pattern, so `spec-coverage` reports its tests as untagged.

## Done when

1. Every scenario heading in `docs/specs/` is `Scenario <n>`, numbered from 1 in each file, and every tag and reference outside `work/` and `old-docs/` uses the new numbers.
2. **Outside check:** a list of (spec file, heading title) for every tag, taken before and after the run, is identical. The run records both lists.
3. The script reports nothing it could not place. A second run changes nothing.
4. The script and the old-to-new table are in the asset folder named above.
5. `python build.py` passes.

Timing (owner, 2026-12-17): build it now on `main`'s tree. When `character-and-persona-editor/integration` merges, run the script again on the merged tree as a second migration, and add the new rows to the table.
