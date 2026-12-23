# Our stance on the speed of the Go gate

Written 2026-12-23, when the owner accepted the speed of the gate as it is for now. Read this before you try to make the gate faster.

Labels: **[K]** known (a measurement or the code), **[I]** inferred, **[G]** guessed.

## The stance

1. **About 3 minutes for a full gate is reasonable** for this application on `minipc`. We stop looking for more speed.
2. **There is one gate, and it checks everything.** It keeps the race detector, lint of all Go code, and 100 random cases for each rule.
3. **There is no second, quick gate.**
4. **The next possible saving is to move browser tests to Go tests.** It waits for the switch to Go, because it edits the frozen specs ([ticket on the Go-port map](../../../wayfinder-maps/go-port/issues/39-task-move-browser-tests-that-need-no-browser-into-go-tests.md)).

## Where the time goes

Median of 6 full gates at `158747b` after a small edit in a package that almost everything uses, without trace validation [K, `overlap-steps/split/main/runs.jsonl`]. The first column is the start of this map, at `346d68d` [K, [ticket 01](../issues/01-task-build-the-benchmark-and-measure-the-baseline.md)].

| Step | At the start | Now | What it checks |
|---|---|---|---|
| Drift check | – | 1 s | The files shared with the Rust repo are unchanged |
| Public check | – | 3 s | No secret and no private path in the repo |
| `gofmt` | – | under 1 s | Go code is formatted |
| `golangci-lint` | 16 s | 24 s | Likely mistakes in all Go code; it now does the work of `go vet` too |
| `go test -race` | 60 s | 49 s | All Go tests, with the detector for data races |
| Rapid suites | 20 s | 20 s | 100 random cases for each rule |
| Diagram check | – | under 1 s | The generated diagrams are up to date |
| Trace validation | – | about 40 s, only for some changes (59 s before [ticket 30](../issues/30-task-check-the-trace-logs-with-fewer-java-starts.md); 37–51 s measured on a busy machine) | Recorded engine runs obey the TLA+ models |
| Browser tests | 148 s | 83 s | 219 tests of the real pages |
| **Full gate** | **258 s** | **181 s** (171–194) | |

- Compare the totals and the browser step. The single Go steps ran under different loads, so their two columns do not compare well. At equal load the Go steps together take about 40 s less [K, [ticket 14](../issues/14-task-profile-and-cut-the-go-steps.md)].
- The small test pictures came later. Expect 7 to 13 s less for the browser tests [I, [ticket 04](../issues/04-task-serve-tiny-test-images.md)].
- **Final figures, on the merged code:** 171 s at the median (166–196, 20 runs), with 75 s for the browser tests [K, [ticket 25](../issues/25-task-prove-the-chosen-set-together.md)].

## Why it does not get much faster

- **The machine is the limit.** `minipc` has 2 cores (Ryzen 3 3200U), and the gate keeps about 2 CPUs busy. Steps side by side gave no proven gain ([ticket 15](../issues/15-task-run-gate-steps-at-the-same-time.md)), and neither did a third browser worker ([ticket 18](../issues/18-task-measure-the-worker-count-again.md)) [K]. A faster machine would cut the time [I]; nobody has measured one.
- **Browser tests:** the time is spread over the browsers, the Playwright runner and the pages. Starting an engine costs only about 0.05 s for each test [K, [ticket 09](../issues/09-task-start-the-next-engine-early.md)].
- **Go tests:** most of the time is the compile of the test packages and the run of the database tests [K]. A split of `internal/scenarios` could help some edits. It is not tried.
- **Lint:** an edit in a shared package makes it check every package that uses it. Without a Go change it takes 1 to 4 s [K].
- **Rapid suites:** the time follows the number of cases [K].

The map's [Decisions so far](../map.md#decisions-so-far) lists each idea that was tried and dropped, with its numbers.

## Checks that we keep, although they cost time

Measured after a small edit on a busier machine, 2 runs each [K, [ticket 14](../issues/14-task-profile-and-cut-the-go-steps.md)].

| Cut | Would save | Why not |
|---|---|---|
| No race detector | 30–42 s | It found nothing in the three days that we checked. But the engine works in parallel, and no other step looks for data races. |
| Lint only the changed package | about 36 s | It misses problems in the code that uses the package. |
| 25 random cases, not 100 | about 16 s | Three quarters fewer cases. |

## Why there is no quick gate

- **Agents use the gate to validate.** While they edit, they run single tests. A rough count since 2026-12-19: about 890 direct `go test` commands, about 175 gates, and 17 runs of `scripts/changed.sh`. It includes the speed work itself [K for the count, I for the meaning].
- **A good change would pay twice.** A quick gate without the race detector and with less lint takes about 40 s [G], and the full gate still runs after it. Go compiles separately with and without the race detector, so the two share little.
- **The full gate already fails early.** Its cheapest checks run first, and it stops at the first failure.
- **Quick runs exist.** `scripts/changed.sh` takes about 30 s and `scripts/gate.sh --no-browser` about 98 s. A second gate on unchanged files takes about 11 s with the reuse of a pass ([ticket 17](../issues/17-task-reuse-a-pass-for-unchanged-inputs.md)).

If agents need a better quick check, add lint of the changed packages to `scripts/changed.sh`. Do not add a second gate.

## When to look again

- **After the switch to Go:** move browser tests to Go tests, and find the browser tests that catch nothing of their own ([ticket on the Go-port map](../../../wayfinder-maps/go-port/issues/39-task-move-browser-tests-that-need-no-browser-into-go-tests.md)). The upper bound is about 25 s [I]; the ticket starts with a trial, because the real saving can be much smaller.
- **When the gate moves to another machine:** measure the steps side by side and the worker count again. Both results depend on the 2 cores.
- **When agents often wait for each other's gates:** test several branches in one gate run (the map's Not yet specified).
- **When a full gate on a quiet machine takes more than about 4 minutes:** find the step that grew, with the table above.
