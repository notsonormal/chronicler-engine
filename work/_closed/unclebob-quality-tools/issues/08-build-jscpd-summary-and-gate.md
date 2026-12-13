# Build: production-first jscpd summary and a gate on new production duplicates

Type: task (AFK)
Status: resolved
Blocked by: 04

## Question

Change the `duplicates` step (`scripts/healthcheck.py duplicates`, wired in `build.py`) so that a reader of the build output sees the production duplicates, and the full gate fails on a new production duplicate.

## Decided (ticket 04)

- Summary order: production clones first, cross-file and same-file. Then at most 10 test clones, only for changed test files. Test clones = `tests/`, `src/test_support/`, `*_tests.rs`, `src/adapters/driven/storage/test_support.rs`.
- Gate: fail when a changed production file has a new clone of 8 or more lines, measured against `main`. Existing clones do not fail it.
- An intended duplicate can be marked as accepted, with a reason, in a short and explicit way.
- jscpd and its settings stay. dryer is not used.

## Open for this ticket (coordinator decides; use `/codebase-design`)

- The rule for "new" (suggested: a clone whose span overlaps lines added in the diff against `main`), and the behaviour when `main` does not resolve.
- The accept mechanism (suggested: jscpd's `jscpd:ignore-start` / `jscpd:ignore-end` comments with a reason on the line before; check that jscpd 5.4.2 honours them for Rust).
- Whether `duplicates --all` stays report-only.

## Done when

- Python tests cover the summary order, the test-clone cap, the "new" rule and the accept mark.
- A demo on a scratch change shows the gate fail on a new 8-line production clone and pass when it is marked accepted. Paste the output.
- `python build.py` passes. `ENVIRONMENT.md` / docs that describe the step are updated.
- `/code-review` run on the diff.

Context: [asset 02](../assets/02-duplicate-report.md), section *The gate's own jscpd run*.

## Answer

Built on 2026-11-28 (HEAD `81f7462d`, uncommitted). Files: `scripts/healthcheck.py`, `scripts/tests/test_healthcheck.py`, `build.py`, `scripts/tests/test_build_cli_gate.py`, `AGENTS.md`, `docs/diataxis/reference/coding_standards/guardrails.md` (new section *Duplicate-Code Gate (Build-Time)*), and one line in each of the two `chronicler-after-plan-workflow*` skills.

**What the step does now.** `python build.py duplicates` (and the full gate) runs jscpd with unchanged settings. It then prints the verdict, the new production clones, every production clone in a changed file (same-file and cross-file), and at most 10 test clones of changed test files. The full gate step is no longer report-only. It fails the build on a new production clone, on a broken accept mark, or when jscpd cannot run (no npx, a timeout, a jscpd error). Each failure message names the cause and the fix.

**Design choices.**
- **"New".** A clone of `NEW_CLONE_MIN_LINES` (8) or more lines is new when one of its production sides overlaps a `.rs` line that the branch adds. The added lines come from `git diff -M -U0` against the merge-base of `main` and `HEAD`, with working-tree edits and untracked files included. Why the merge-base: commits that land on `main` later do not count as changes of the branch. Why overlap with added lines: it needs no second jscpd run on the base tree. The cost is that an edit inside an old clone makes it new. The owner may want "absent from the merge-base report" instead. That rule needs a second jscpd run on a checkout of the base.
- **No base.** The step lists the whole repository, prints `Gate: SKIPPED (…)` with the reason and passes in four cases: git is missing, neither `main` nor `origin/main` resolves, the `--ref` ref does not resolve, or there is no common ancestor. The review carries one verdict, `GateJudged` or `GateSkipped(reason)`, so the code checks the base in one place.
- **Accept mark.** jscpd's own `// jscpd:ignore-start <reason>` … `// jscpd:ignore-end`. Checked on jscpd 5.4.2 with Rust, with the reason on the same line: jscpd drops the marked lines from its report. The step also fails on a broken mark in a changed `.rs` file: no reason, no end, or an end with no start.
- **`--all`.** It widens only the listing. The gate still judges the branch, so `--all` cannot hide a new clone.
- Removed flags `--top-pairs`, `--top-clusters` and `--include-self`. The new layout makes them unnecessary.

**Demo** (scratch file `src/domain/model/zz_dup_demo.rs`, which copies 8 lines of `drop_to_free` from `history_cut.rs`; `--ref HEAD`, so only the scratch counts as new):

```text
$ python scripts/healthcheck.py duplicates --ref HEAD   # scratch clone, no mark
[FAIL] duplicates: 1 new production clone(s) of 8+ lines against HEAD; see the summary above
# Duplicate Summary

- Scope: changed files only (2 in scope)
- Base: HEAD (merge-base 81f7462d90)
- Gate: FAIL (1 new production clone(s) of 8+ lines)
- Production clones in scope: 2 (min-lines=5, same-file and cross-file)
- Test clones in scope: 0 (showing at most 10)

## New production clones of 8+ lines (fail the gate)

### 8L  src/domain/model/history_cut.rs:53-60  <->  src/domain/model/zz_dup_demo.rs:2-9

```rust
pub fn drop_to_free(&mut self, entry_sizes: &[usize], excess: usize) {
        let block_start = self.kept_from;
        let mut freed = 0;
        while freed < excess && self.kept_from < self.entry_  ... [truncated]
```

Remove the duplicate, or mark an intended one as accepted:
`// jscpd:ignore-start <reason>` on the line before it,
`// jscpd:ignore-end` on the line after it.

## Production clones
exit code: 1

$ python scripts/healthcheck.py duplicates --ref HEAD   # clone marked accepted
# Duplicate Summary

- Scope: changed files only (2 in scope)
- Base: HEAD (merge-base 81f7462d90)
- Gate: PASS (no new production clone of 8+ lines)
- Production clones in scope: 1 (min-lines=5, same-file and cross-file)
- Test clones in scope: 0 (showing at most 10)

## Production clones
exit code: 0

$ git status --short | grep -c zz_dup_demo   # scratch removed
0
```

**Full build.** `logs/build_20261128_122818_399421.log`: every step passed. The tree had no accept mark anywhere, and the coordinator's `parser.rs` fix was in place.
