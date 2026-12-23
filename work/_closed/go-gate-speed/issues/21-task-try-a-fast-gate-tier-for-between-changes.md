# Task: try a fast gate tier for between changes

Type: task
Status: resolved
Blocked by: 01, 16, 17

## Question

What should an agent run between changes, so that it gets a safe answer in about 30 s, while the full gate runs only before a merge, or on a timer for `main`?

## Context

- Read the map's [Notes](../map.md#notes) first. Four of the five second-opinion advisors on 2026-12-21 put gate tiers ahead of a faster full gate: the job an agent needs between changes is "did I break what I touched", and the full gate is paid once per merge. This is a **coverage trade** for the owner.
- What exists: `scripts/gate.sh --no-browser`, and the Go repo's `AGENTS.md` and `ENVIRONMENT.md`. Read what they tell agents to run today. `go test` already skips packages whose inputs did not change. [Ticket 16](16-task-run-only-the-browser-tests-a-change-can-reach.md) (reachable browser tests) and [ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md) (reuse a pass) may supply parts of the tier.
- Design one tier, for example: `gofmt`, `golangci-lint` on the changed packages, `go test` of the changed packages and their dependents, and the browser specs that reach the changed files. Measure it on realistic changes: a small Go edit, a template or `assets/` edit, a test-only edit and a docs edit. For each, record the time, and whether the tier would have run the checks that failed in the history that [ticket 20](20-research-find-what-each-gate-step-has-caught.md) collects, if ticket 20 is done.
- Also sketch the place of the full gate: before each merge into `main`, and a timed full run of `main` (a recurring job) that reports a failure to the owner.

## Done when

The experiment branch is pushed with the tier as a script option, and the Answer follows the map's Answer rules, with a row per change type.

## Answer

**Drop: the fast tier exists (coordinator, 2026-12-23).** `scripts/changed.sh` tests the changed packages and all that depend on them. It took 35, 32 and 27 s for a small edit in `internal/domain/ident` (which 33 test packages use), `internal/adapters/http/render` and `internal/adapters/llm/mock`, at a load of 5 to 7. `golangci-lint run ./...` took 15, 9 and 17 s after the same edits [K, one run each]. It runs no browser test. [Ticket 16](16-task-run-only-the-browser-tests-a-change-can-reach.md) showed that a selection of browser tests does not pay, so a tier has nothing to add. A timed full run of `main` was not set up: the gate before each merge covers it. Label: same coverage.
