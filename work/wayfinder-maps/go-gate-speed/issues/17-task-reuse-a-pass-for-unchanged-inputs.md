# Task: reuse a pass when the inputs did not change

Type: task
Status: claimed
Blocked by: 01

## Question

How much does the gate save if a step that passed before is skipped when none of its inputs changed, for example the browser step after an edit to docs only?

## Context

- Read the map's [Notes](../map.md#notes) first. This is a **coverage trade** that the owner asked to try (2026-12-21): a re-run would only catch a flake.
- `go test` already caches passing results, and `golangci-lint` caches its analysis. The steps without a cache are the browser step, the rapid suites (`-count=1`), trace validation (`-count=1`), the diagram check and the public check.
- Design the key of each step from its real inputs (for example the engine binary's build ID, `assets/`, `data/` and `tests/browser/` for the browser step), and store passes in a cache folder outside the repo, shared by the worktrees. A key that misses an input is the main risk: list the inputs and how you checked them.
- Measure on realistic sequences: a docs-only edit, a test-only edit, a Go edit, and a gate re-run after a failure fix.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the key of each step and its inputs.
