# Task: move server-only browser tests out of the browser

Type: task
Status: resolved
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

## Answer

**Moved to the Go-port map on 2026-12-23** (owner): [move browser tests that need no browser into Go tests](../../../wayfinder-maps/go-port/issues/39-task-move-browser-tests-that-need-no-browser-into-go-tests.md). It waits for the switch, because it edits the frozen specs. Nothing was built here. The text above stays as the context that the new ticket cites.

## Comments

- 2026-12-23 (coordinator): **this waits for the switch.** It is the largest browser idea that is left: at most 25 s of wall time, and in practice clearly less. But it edits `docs/specs/` and `assets/`, which stay frozen until the switch, and a branch made now would go stale. It no longer blocks tickets 19 and 25.

### Sizing (not piloted, the ticket stays open)

Per-test times: median of the 5 runs of `d1a3fbd` in `~/.local/share/chronicler-evidence/go-gate-speed/engine-start/final-merged/`. 219 tests on 2 workers, about 82 s and 173 CPU-s [K].

| rows of ticket 03 | test-s | wall s (/ 2 workers) |
|---|---|---|
| 1 `go-http` and 2 `node-unit` | 1.7 | 0.85 |
| 20 `keep-browser ?` | 11.7 | 5.9 |
| third group, 38 × 0.96 s (mean of the panel files) | 36.6 | 18.3 |
| **all** | **50.0** | **25** |

This is a high upper bound [I]: it takes each moved test out whole, and it does not subtract the Go or Node time that replaces it. The third group keeps one small browser check each, so it saves less. The 7 `merge` rows (4.3 test-s) belong to ticket 22.

**Overlap with [ticket 22](22-task-fold-browser-tests-that-share-setup.md): 7.0 test-s** (2.3 in the first two rows, 4.7 in the third) are fixed cost that folding also removes.

It is a coverage trade, and it edits `docs/specs/` and `assets/`, so it cannot merge into Go `main` before the switch.
