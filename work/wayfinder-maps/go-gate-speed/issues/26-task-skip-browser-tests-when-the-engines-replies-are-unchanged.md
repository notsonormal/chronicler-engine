# Task: skip browser tests when the engine's replies are unchanged

Type: task
Status: claimed
Blocked by: 01, 08, 24

## Question

After a change to Go code, can the gate replay each browser test's recorded requests against the new engine, with no browser, and skip the test when every reply is the same as before? How much time does that save, and does it ever skip a test that would have failed?

## Context

- Read the map's [Notes](../map.md#notes) first. The owner picked this idea on 2026-12-21 from a round of unusual ideas.
- The reasoning: a browser test's result depends on the page scripts, the test code, the browser, the engine's replies, and timing. If the first four are unchanged, only timing can change the result. Tickets [16](16-task-run-only-the-browser-tests-a-change-can-reach.md) and [17](17-task-reuse-a-pass-for-unchanged-inputs.md) look at which files changed. This ticket looks at what the page receives, so it can also skip after a Go change that touches the server but leaves its replies alone.
- Sources of difference between two recordings of the same commit [K, Go `229f16a`]: `crypto/rand` in `internal/application/revision`, `presets` and `settings`; the clocks in `internal/wiring`, `internal/bootstrap` and the SQLite adapter; and `modified` in `internal/adapters/http/server/server.go`. The page also asks for changes on a timer, so the number of these requests differs from run to run [I].
- [Ticket 08](08-task-replace-mock-delays-with-hold-gates.md) comes first, because fixed reply delays make the order of requests depend on speed.

## Steps

1. **Can it work at all?** Record the requests and replies of the whole browser suite twice at one commit, mask ids, stamps and times, and compare. If more than about a quarter of the tests still differ, record why and stop.
2. Replay the recordings against an engine with no browser. Measure the wall time and the CPU-seconds for all tests.
3. Make the rule: skip a test only if its replies match, and `assets/`, `tests/browser/`, `data/`, the Playwright version and the browser build are unchanged. A missing or old recording means the test runs. Store recordings outside the repo, like the passes of ticket 17.
4. **Outside check.** Collect changes that made a browser test fail: the real ones in [gate-step-catches.md](../assets/gate-step-catches.md) and in the Go history, plus at least 20 faults that you plant in the server code. For each, compare the tests that fail with the tests that the rule skips. One failing test that the rule skips is a defect: explain it, and fix the rule or drop the idea.
5. Replay the Go history as ticket 16 does, and compare the time saved by tickets 16, 17 and this one on the same commits.

## Failure modes

- A mask that is too wide hides a real change. List each mask and what it hides.
- The rule cannot see a change in the timing between page and engine. Say which existing tests check that, and run them always.

## Done when

The experiment branch is pushed (or the early stop is recorded), and the Answer follows the map's Answer rules, with the masks, the result of the outside check, and the comparison with tickets 16 and 17. Label: **coverage trade** (it loses timing between page and engine).
