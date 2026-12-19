# Task: measure Go linters and mutation testing on the slice

Type: task
Status: resolved
Blocked by: —

## Question

Go checks less than Rust at compile time: it has no exhaustive `switch`, no `Option`, and nothing forces an error check. How much of that gap do the usual Go tools close on the first slice, and what do they cost in the edit loop? The owner asked for golangci-lint and nilaway first, and for gremlins in the background (2026-12-19).

## Context

- The slice is chronicler-engine-go at commit `b986235`. All work goes in its git-ignored `tmp/lint/` and `tmp/gremlins/`, and no tracked file changes.
- **Linters:** golangci-lint v2 with a strict set (including `exhaustive`, `gochecksumtype`, `errcheck`, `errorlint`, `staticcheck`), and nilaway. Each is timed cold, warm, and after a one-line edit in a leaf package and in a shared package. Every finding is sorted into true problem, harmless, or false positive.
- **Mutation testing:** gremlins per package, with 2 workers at low priority. Every surviving mutant is sorted into test gap, equivalent mutant, or not worth a test.

## Done when

- `tmp/lint/results.md` and `tmp/gremlins/results.md` exist, and the coordinator copies them to `assets/go-tooling-results.md` in this map.
- The results say which checks belong in the per-edit loop, which belong only in the full gate, and which to drop.

## Answer

Resolved on 2026-12-19: [go-tooling-results.md](../assets/go-tooling-results.md). golangci-lint on the edited package costs 1–3 s and found the one missing `switch` case that Rust's `match` would have caught. Keep it in the edit loop and in the gate. nilaway gave 23 false positives out of 23 and needs nearly 3 GiB: drop it. gremlins ran the whole slice in 4.5 min, against 22 h for the last full Rust run. It found 136 real test gaps, mostly in prompt assembly, so it can be a regular check.
