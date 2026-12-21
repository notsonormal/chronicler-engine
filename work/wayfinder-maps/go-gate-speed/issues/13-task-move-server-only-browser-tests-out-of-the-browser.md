# Task: move server-only browser tests out of the browser

Type: task
Status: open
Blocked by: 01, 03

## Question

How much does the gate save when the tests that [ticket 03](03-task-classify-the-browser-tests.md) tagged `go-http`, `node-unit` or `merge` move to Go HTTP tests, Node unit tests, or into another test?

## Context

- Read the map's [Notes](../map.md#notes) first. This branch may edit `docs/specs/` and `assets/` (owner, 2026-12-21). It must never merge into Go `main` before the switch.
- `internal/guardrails/speccov.go` lets only `tests/browser/` tag a `browser_*.md` scenario, so a moved test moves its scenario to the matching non-browser spec (for example `browser_story_log.md` to `story_log.md`). Keep the scenario's words.
- Go HTTP tests go in `internal/scenarios/`. Node unit tests use `node --test` and need a step in `scripts/gate.sh`. Do not use `jsdom` or `happy-dom` for HTMX or Idiomorph.
- If the classes are large, move one spec file first, measure it, and estimate the rest from it. Say so in the Answer.
- Label: a test that moves keeps its checks, but it no longer runs in a real browser. Name each moved check that the new test cannot make.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the browser time removed and the Go or Node time added.
