# Research: find what each gate step has caught

Type: research
Status: resolved

## Question

Which failures has each step of the Go gate caught since the Go repo started, and which steps have never caught a failure that another step would have missed?

## Context

- Read the map's [Notes](../map.md#notes) first. A step that never catches anything costs its full time in every gate. Removing it, or running it less often, may save more than making it faster (second opinion, via negativa and jobs to be done, 2026-12-21). Removing a step is a **coverage trade** for the owner.
- Sources: the agent sessions that worked in the Go repo (use the `session_search` and `session_read` tools; sessions of the `wsl` machine are under `~/.pi/agent/sessions-remote/wsl/`), the Go repo's `git log` (fix commits after a gate failure), and the Answers of the go-port tickets in `work/wayfinder-maps/go-port/issues/`.
- The steps are in `scripts/gate.sh` of the Go repo: the drift check, the public check, `gofmt` and `go vet`, `golangci-lint`, `go test -race`, the rapid suites, the diagram check, trace validation and the browser tests.

## Steps

1. For each gate failure you can find, record: the date, the step, the cause, whether a cheaper step or a later step would also have caught it, and whether it was a flake.
2. Per step, sum: real failures caught, failures only that step caught, flakes, and its time from [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md).
3. For each step with few unique catches, propose where it could run instead (a fast tier, before a merge only, or a nightly run), and what the trade loses.

Mark each claim known, inferred or guessed.

## Done when

The table is in `../assets/gate-step-catches.md`, and the Answer gives the per-step sums and the proposals.

## Answer

Table and evidence: [gate-step-catches.md](../assets/gate-step-catches.md). Scan of all 524 agy transcripts and 87 pi sessions since 2026-12-19 for gate banners (141 failure records, 51 distinct texts, 63 parsed gate runs), the Go `git log`, and the Answers of the go-port tickets. Labels: K known, I inferred, G guessed.

| Step | Median time | Distinct failures | Real | Unique | Flakes or test timing |
|---|---|---|---|---|---|
| Drift check | 1 s | 1 | 1 | 0 (also run inside `go test`) | 0 |
| Public check | 2 s | 0 in the gate (2 on hand runs) | 2 | 2 | 0 |
| `gofmt` + `go vet` | 1 s | 9 | 7 (+2 scratch files) | gofmt 6, vet 0 | 0 |
| `golangci-lint` | 3 s | 11 | 10 (+1 scratch file) | 10 | 0 |
| `go test -race` | 10 s | about 16 | about 16 | about 12 | 1 possible |
| Rapid suites | 21 s | 1 | 1 | 1 | 0 |
| Diagram check | 0 s | 0 | 0 | 0 | 0 |
| Trace validation | 5 s (213 s once) | 2 | 2 | 2 | 0 |
| Browser tests | 162 s | 6 (+1 setup error) | 2 | 2 [I] | 4 |

- **No step is dead weight except the `-race` flag.** The race detector reported no data race in three days [K]. Every `go test -race` failure also fails without `-race` [I].
- **Duplicates:** the drift check is a test that `go test -race ./...` runs again [K]. `go vet` is covered by `govet` in `golangci-lint` for the same compile errors [K/I].
- **Steps with no gate catch:** the public check (0 in 54 passes; two hand-run catches, `f2e0056` and agy `91341271`) and the diagram check (0 in 5 runs, 0 s). Both are cheap.
- **Browser step:** 6 incidents: 1 real product bug in the shared JS (go-port ticket 01 Answer, `2b5d7c2`), 1 stale-test catch, 4 timing or harness slips, 1 of them unclear. It is 162 s of about 300 s.
- **Three examples:** `golangci-lint` `exhaustive`, 12-20 16:28 agy `f8844e7c` (4 switches missed new `story.Kind` values); full-run rapid `TestRapid/Differential`, 12-21 04:21 agy `f3253787` (`ListImageHashes` nil against empty, fixed in `23873ed`); TLC trace refusal `TestScreenSyncRapid/TLC`, 12-21 15:07 agy `187f402c`.

Proposals (all coverage trades except P2; details in the asset):

1. **P1:** run `-race` only on packages with goroutines or locks, the full `-race` at merge or nightly. Loses a race in a package that the list misses until the merge run.
2. **P2:** run the 4 guardrail tests alone first and drop the separate drift step. Same coverage; moves failures about 60 s earlier.
3. **P3:** drop `go vet` and keep `gofmt -l`. Saves 1-3 s, loses vet-only analyzers [G]. Probably not worth it.
4. **P4, P5, P8:** keep the public check, `gofmt`, `golangci-lint`, rapid, trace validation and the diagram check. Each has a unique catch or costs under 3 s.
5. **P6, P7:** a fast tier without browser or `-race` between changes, and browser only for changes that can reach it. These are tickets 21 and 16.

Blind spots: I see only failures that an agent logged; the gate changed during the three days; 3 or 4 failures show only a tail, so their cause is not shown.
