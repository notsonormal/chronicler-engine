# Research: what a mutation run over all production code finds

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Run mutation testing over every production file and sort each surviving mutant. How many surviving mutants show a missing test, how many are equivalent, and how many show dead code, file by file?

## Context

The owner's decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 1 (2026-11-28): the value decision rests on the whole production code, not on a sample. [Ticket 03](./03-research-mutation-engines.md) ran only `parser.rs` and `gate.rs`, the two best-tested files, so it shows that an engine works here, not whether mutation testing finds problems.

- **known** `cargo mutants --list` over the tree at `0c0a83d1`: 2,724 mutants, 2,455 in production code (153 files, `*_tests.rs` and `src/test_support/` left out).
- **known** 11–24 s per mutant (ticket 03); the machine has 4 cores and 8 GiB, and memory bites first (`ENVIRONMENT.md`), so the run is serial: about 8–16 hours.
- Shared-checkout rules (ticket 07's ground): the run happens in a linked worktree, never in the main checkout; each mutant's cargo step takes the machine-wide build slot and releases it between mutants; the browser test binary is never run.

## Done when

- Every production mutant has an outcome (killed, survived, timeout, unviable), with the commit the run used.
- Each surviving mutant is sorted as missing test, equivalent or dead code, with a one-line reason and, for a missing test, the kind of test that would kill it (example, property or model), in an asset `assets/11-full-mutation-run.md`, plus a per-file summary.
- The asset states the run's cost (wall time, slot wait) and the share of unviable mutants.

## Run (started 2026-11-28)

- Worktree `tmp/mut-wt`, detached at `0c0a83d1`, locked with `git worktree lock` so the full gate's worktree removal refuses it; unlock it when the run ends.
- Command: `tmp/mut-run/run.sh`; output `tmp/mut-run/mutants.out/`; log `tmp/mut-run/run.log`; slot shim log `tmp/mut-run/shim.log`. Setup session `b09ee98e-9d83-4d4c-8775-142ddd991e90`.
- Test binaries: lib, `storage`, `bootstrap`, `http`, `llm` (the integration tier without `architecture`, `guardrails` and `browser`), nextest with `--fail-fast`, `--timeout 600`.
- Pace from the first 11 mutants: about 32–39 s per mutant, so about 22–24 hours (inferred). A slot wait counts against the 600 s timeout, so re-run timeouts before sorting them.
- Stop cleanly: `kill -TERM <pid>`. Never `kill -9` while a mutant is applied.

## Run result (2026-11-29)

- Finished in 22 h: 2,455 mutants, 1,712 caught, 166 missed, 575 unviable, 2 timeouts. Machine time by outcome: caught 16.7 h, missed 3.4 h, unviable 1.7 h, timeout 0.4 h.
- The 2 timeouts (`GameViewQuery::dock`, `GameViewQuery::autoplay_holds`) were re-run with `--timeout 1800` (`tmp/mut-run/retry.sh`, output `tmp/mut-run/retry/`): all caught. They were slot waits, not hangs.
- The worktree is unlocked and has no tracked change; proptest wrote an untracked `proptest-regressions/` there.
- Survivors fall in 58 files. The two `plumbing.rs:81`/`87` survivors sit in the compile-time step-order assertion, where a mutant only empties the check on a correct list.
- Sorting (owner choice, 2026-11-29): a new session runs three read-only scouts in parallel from `tmp/mut-sort/BRIEF.md`, one per list in `tmp/mut-sort/part-*.txt`, then merges `tmp/mut-sort/sorted-*.md` into `assets/11-full-mutation-run.md`.

## Answer

Full table and per-file summaries: [asset 11](../assets/11-full-mutation-run.md).

- **known** 2,455 mutants in 22 h: 1,714 caught, 166 survived, 575 unviable. Survival is 8.8 % of viable mutants, against 95.2 % line coverage.
- **inferred** (read, not run) Of the 166 survivors: 92 missing-test, 50 low-value (log lines, `Debug`, mock and test-support code), 12 dead-code, 12 equivalent. The 92 missing tests split into 68 example, 24 property and 0 model tests.
- The survivors sit in code that matters to play: the Swipe state a generation reads, prompt fitting and the history cut, the prompt sanitizer, preset rules, Character storage and seeding, the HTTP picker lists and forms.
- **known** Reading behind one survivor found a live defect: `response.rs:149` slices an error body at byte 500 and panics on a multi-byte character there.
- Ticket 03's two-file result (no missing test) did not hold for the rest of the code.
