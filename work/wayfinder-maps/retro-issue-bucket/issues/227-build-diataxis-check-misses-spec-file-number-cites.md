# The Diátaxis citation check misses a spec file name followed by a number

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `check_spec_scenario_citations` in `scripts/validate_docs.py` also fail on a Diátaxis line that cites a scenario as a spec file name and a number, such as `games.md 35`, with no word "Scenario"?

## Context

Source: `/retro` 2026-12-18 of the ticket 223 session (scenario renumbering) and its document review.

- **known** `SPEC_SCENARIO_CITATION` (`scripts/validate_docs.py:140`) matches only `Scenario <n>`. Its docstring says a Diátaxis doc cites no scenario number because "the spec renumbers".
- **known** At `chronicler-engine@2b21d057`, `docs/diataxis/reference/coding_standards/integration_test_standards.md:107-111` held five such cites (`games.md 20.37`, `browser_slash_menu.md 31.1`, …). The gate passed. The renumbering had to edit them, and the document review then removed them.
- **inferred** A match on a spec file name of `docs/specs/` followed by a whole number covers the form. The spec names are known, so a version number such as `Node 22` does not match.

## Done when

1. The check fails on `<spec>.md <n>` in a Diátaxis doc, and names the line.
2. A test in `scripts/tests/test_validate_docs.py` covers a hit and a non-spec `.md` name.
3. `python build.py clippy` and the Python tests pass.
