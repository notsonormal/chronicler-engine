# Go linters and mutation testing on the first slice

Measured on 2026-12-19 for [ticket 06](../issues/06-task-measure-go-linters-and-mutation-testing-on-the-slice.md), on chronicler-engine-go at commit `b986235` on `minipc`, with one copy. Full results: [lint-results.md](go-tooling/lint-results.md), [gremlins-results.md](go-tooling/gremlins-results.md), and the proposed config [golangci.recommended.yml](go-tooling/golangci.recommended.yml).

## Linters (golangci-lint 2.16.0, nilaway of 2026-12-18)

| Check | After an edit, the edited package only | After an edit, the whole repo | No change, warm | Empty cache |
|---|---|---|---|---|
| golangci-lint | 1.0–3.0 s, under 180 MiB | 4.8–7.5 s, under 340 MiB | 1.5 s | 79 s, 1.4 GiB |
| nilaway | 0.9–4.1 s, up to 1.3 GiB | 10.9–11.5 s, 2.7–2.9 GiB | 11.7 s | 13.9 s |

- **golangci-lint** found 99 issues with the strict set: 2 true problems, 95 harmless ones (mostly missing doc comments) and 2 false positives. The two true problems are an error compared with `!=` instead of `errors.Is`, and a `switch` that has no case for "the story was too long", so it falls through to a generic failure. That is exactly what Rust's exhaustive `match` prevents, and the `exhaustive` linter found it.
- **nilaway** found 23 issues, and all 23 are false positives. It also needs nearly 3 GiB for a whole-repo run. Recommendation: drop it.
- **Recommendation:** golangci-lint on the edited package in the edit loop (1–3 s), and on the whole repo in the full gate. The recommended config narrows `revive` and drops `noctx`, and it leaves 45 findings to fix once.

## Mutation testing (gremlins 0.9.2)

- **The whole slice takes 4.5 min** with 2 workers: 744 mutants, 442 killed, 157 lived, 140 not covered by any test, 5 timed out. Efficacy is 73.8 % and coverage 80.5 %.
- **Of the 157 surviving mutants, 136 are real test gaps.** 9 are equivalent mutants and 12 are not worth a test. The largest gaps are in prompt assembly (72 survivors: the sanitizing of `{{...}}`, the token budget arithmetic, the cut of the history), in the image path checks, and in the busy state's handling of the pending row.
- **Against Rust (known, from the [mutation testing report](../../../wiki/reports/mutation-testing.md)):** the full Rust run of 2026-11-29 took **22 hours** for 2,455 mutants. 8.8 % of the viable mutants survived, at 95.2 % line coverage, and a quarter of all mutants did not compile. Go runs the whole slice in minutes, so mutation testing can be a regular check and not a one-off audit. The slice's tests are weaker than Rust's today: its scenario tests check what the spec says, but leave many inner rules unpinned.
- **Caveat:** gremlins runs each package's own tests, so a mutant that only a scenario test in another package would kill counts as lived. Some of the 136 gaps are tested elsewhere (inferred).
