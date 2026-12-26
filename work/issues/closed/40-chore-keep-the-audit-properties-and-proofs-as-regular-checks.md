# Keep the passing properties and proofs of the ambition audit as regular checks

Source: the ambition audit of 2026-11-28, tracks 03 and 04 ([track 03 report](../assets/ambition-audit-2026-11-28/03-bugs-to-properties/report.md), [track 04 report](../assets/ambition-audit-2026-11-28/04-invariants/report.md))

## The change

The audit wrote checks that pass today. They live only in its patches, so nothing runs them:

- **Properties for five fixed bugs** (`03-bugs-to-properties/properties.patch`). Four fail when the old bug comes back: 5b9c6994, 99f95b07, f1521a0f and f03ee45f. One fails on a mutant of the rule: c5ba1958. Each test is named in section 2 of the track 03 report.
- **Properties for rules of the history cut and the memory entries** (`04-invariants/checks.patch`): C1/C2, C4, C5 and C7. They hold under 3,000 to 20,000 random cases.
- **Three bounded Kani proofs** (`04-invariants/kani.patch`, file `src/domain/model/kani_proofs.rs`): S2 (the active Swipe index lies inside its Swipes, at most 2 Swipes), C4 (the cover mark counts only the covered front, at most 5 Messages) and D5 (the reserve leaves the history at least half its space). The saved C4 harness uses at most 3 Messages, so a rerun proves less than the run of the audit.

## What blocks a plain merge

- The patches were written at `d0c84fc1` and call `plan_cut`, which is now `reserve_cut`.
- The audit put its tests in new files such as `invariants_audit_tests.rs`. The guardrails reject a new unit test file outside `tests/STRATEGY.md`'s rule, and `response_tests.rs` and `load_tests.rs` are on the legacy list that only shrinks. So each property needs a place that the rule allows.
- Kani needs its own toolchain (`kani` 0.68.0, nightly-2026-08-21) and up to 3.7 GB of memory per harness. Proofs take 20 to 600 s each. A decision is needed: run them in the gate, in a separate `build.py` step, or not at all. They must not hold the machine-wide build slot for long (see [retro-issue-bucket issue 129](../../wayfinder-maps/retro-issue-bucket/map.md#decisions-so-far)).
- The proptest seeds that fail go to `proptest-regressions/` at the root, which git does not ignore, and to `tests/storage/*.proptest-regressions`, which `.gitignore:223` hides. Decide whether the seeds are kept.

## Done when

- Each passing property runs in the gate, from a file that the guardrails allow.
- A decision about the Kani proofs, and, if they stay, a `build.py` step that runs them.

## Comments

- 2026-12-23: Closed on 2026-12-23 (owner): already fixed or settled. Go has its own checks of these rules. Random-case tests cover the history cut, the token budget, the active Swipe, the template filter (99f95b07) and the walk back into an added Room (c5ba1958). Other tests cover an answer that has only reasoning (5b9c6994) and a create on an existing key (f03ee45f). A re-seed cannot change a World id (f1521a0f), because Go names a World by its key. The Kani proofs are Rust only.
