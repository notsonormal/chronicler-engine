# Fail the spec check when two spec files use the same Feature number

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `scripts/validate_feature_spec.py` fail when two files under `docs/specs/` declare scenarios with the same Feature number (the part before the dot of `Scenario N.M`)?

## Context

Source: `/retro` 2026-12-17 of the character-and-persona-editor integration session (`01a284c7-a900-707f-8198-7f3984f4eb29`), branch `character-and-persona-editor/integration`.

- **known** `find_duplicate_declarations` (`scripts/validate_feature_spec.py:100`) and its caller (`:323-328`) look for a repeated scenario id inside one spec file only. Ticket 165 of this map settled "scenario numbers are unique per spec file".
- **known** On `character-and-persona-editor/integration` at `15109268`, `docs/specs/triggers.md` (51.1-51.8) shared Feature 51 with `characters.md`, and `browser_triggers.md` (52.1-52.2) shared Feature 52 with `browser_characters.md`. Two parallel slices (tickets 18 and 20) picked the next free number. The full gate passed. A merge agent found it by hand and renumbered Triggers to 55 and 56 in `b50cb9a1`.
- **inferred** Every spec file today holds one Feature number, so a test tag such as `SCENARIO: 51.3` names a scenario only with its spec path. A shared number confuses a reader who quotes the number alone (the merge and review reports did).

## Done when

1. `validate_feature_spec.py` reports each Feature number that scenarios of more than one spec file use, names the files, and fails the gate step that runs it.
2. A test in `scripts/tests/` covers a clash and a clean set.
3. `python build.py` passes on `main`.
