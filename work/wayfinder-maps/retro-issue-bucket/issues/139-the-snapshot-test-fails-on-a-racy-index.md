# The snapshot test of `mutation.py` fails now and then

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`test_the_snapshot_holds_every_kind_of_change_but_a_deleted_or_ignored_file` failed once in a full gate and passed in the next four runs. Is the cause a fault in `snapshot_commit` that a real run can hit, or only in the test? What is the fix?

## Context

Source: `/retro` 2026-12-05, session `01a233a2-6e45-7196-abb8-ac780288f110` (layout-shift worktree, the full gate after the merge of `long-term-memory-2` at `06927e5a`).

- **known** The failure: `scripts/tests/test_mutation.py:116`, `AssertionError: 'fn edited() -> u32 { 1 }\n' != 'fn edited() -> u32 { 2 }\n'`. The snapshot held the committed content, not the edit.
- **known** Then three `python build.py py-tests` runs (763 tests) and the next full gate passed.
- **known** The test setup commits `src/edited.rs` as `{ 1 }` (line 63). The test then writes `{ 2 }` (line 104), with the same size, almost at once.
- **known** `snapshot_commit` (`scripts/mutation.py:122`) copies the caller's index, then runs `git add -A` with that copy.
- **inferred** This is git's "racy index" case. The copied index has the stat data of the `{ 1 }` file. The new file has the same size, and its mtime can be equal to the time recorded in the index. Then `git add -A` can take the file as unchanged. Git guards against this inside one index file, but a copy of the index to another file can defeat that guard. I did not reproduce it.
- **inferred** A real run can hit it only when a file changes within the same second as the last index write and keeps its size. That is rare, but the snapshot then tests the wrong code and says nothing.

## Options to decide

- **A.** In `snapshot_commit`, run `git update-index --really-refresh` with the copied index before `git add -A`. Then the test, run in a loop, proves the fix.
- **B.** Start from a fresh index (`git read-tree HEAD` into the scratch index) instead of a copy. Every file is then hashed again: slower on a big tree, but no stat data is trusted.
- **C.** Fix only the test: set the mtime of `src/edited.rs` back after the write. This hides a fault that a real run can hit.
