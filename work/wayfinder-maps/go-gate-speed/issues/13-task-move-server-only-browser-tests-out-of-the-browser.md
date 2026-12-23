# Task: move server-only browser tests out of the browser

Type: task
Status: claimed
Blocked by: 01, 03, 22

## Question

How much does the gate save when the tests that [ticket 03](03-task-classify-the-browser-tests.md) tagged `go-http`, `node-unit` or `merge` move to Go HTTP tests, Node unit tests, or into another test?

## Context

- Read the map's [Notes](../map.md#notes) first. This branch may edit `docs/specs/` and `assets/` (owner, 2026-12-21). It must never merge into Go `main` before the switch.
- `internal/guardrails/speccov.go` lets only `tests/browser/` tag a `browser_*.md` scenario, so a moved test moves its scenario to the matching non-browser spec (for example `browser_story_log.md` to `story_log.md`). Keep the scenario's words.
- Go HTTP tests go in `internal/scenarios/`. Node unit tests use `node --test` and need a step in `scripts/gate.sh`. Do not use `jsdom` or `happy-dom` for HTMX or Idiomorph.
- Ticket 03 found the classes small: 1 `go-http`, 2 `node-unit` and 7 `merge` tests, most of them unsure, plus 20 `keep-browser ?` tests that are mostly server HTML with a click path ([browser-test-classes.md](../assets/browser-test-classes.md)). Move the 10 first and measure them. Then try the 20 as a separate, labelled coverage trade. [Ticket 22](22-task-fold-browser-tests-that-share-setup.md) owns the 7 `merge` rows, so this ticket starts from the 3 others.
- The independent review in ticket 03's Comments found a third group: about 24–38 tests whose server half a Go test already covers, leaving one small browser check each. Try shrinking them to that check and merging the checks into sibling tests; it is the larger part of this ticket's saving.
- Label: a test that moves keeps its checks, but it no longer runs in a real browser. Name each moved check that the new test cannot make.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the browser time removed and the Go or Node time added.
