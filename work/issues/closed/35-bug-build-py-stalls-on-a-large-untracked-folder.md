# `build.py` stalls on a large untracked folder before it writes its log

Source: the ambition audit of 2026-11-28, track 04 (seen while it ran Kani in its worktree)

## The defect

Before a run writes its log, `build.py` names the tree that the run covers (`build.py:1559`). `tree_identity` (`scripts/build_history.py:39`) hashes `git diff HEAD` and every untracked file that git does not ignore. It reads each such file through `git hash-object`. The step normally takes 0.04 to 0.10 s.

In the audit, a 4 GB cargo target folder `target-raw/` sat untracked in a worktree. `build.py` then stalled before it wrote a log (known). Another target folder there, `target-kani/` (1.4 GB), did no harm, because cargo had written its own `.gitignore` in it. `target-raw/` was filled by `scripts/target_seed.py` before cargo first used it, so it probably had no `.gitignore` (inferred). Only `target/` is in the root `.gitignore` (`.gitignore:76`).

## Impact (inferred)

Any agent that builds into its own target folder, or leaves a large file in the checkout, makes every `build.py` run slow. A run that gives no log looks like it hangs.

## Done when

- A large untracked folder does not slow down the naming of the tree. For example, `target_seed.py` writes a `.gitignore` in each target folder that it creates, and `tree_identity` identifies large untracked files by path, size and change time instead of by content.
- A test makes the tree name with a large untracked file, and it does not read the file.

## Comments

2026-11-29, fixed in the working tree (not committed yet):

- `scripts/target_seed.py`: `ignore_in_git` writes a `.gitignore` with `*` in the target folder before a seed copies into it, as cargo does when it creates the folder itself. An existing `.gitignore` is kept.
- `scripts/build_history.py`: `tree_identity` names an untracked file of 1 MiB (`LARGE_UNTRACKED_BYTES`) or more by its size and change time in nanoseconds. Only smaller files go to `git hash-object`.
- Tests: `test_a_large_untracked_file_is_named_without_being_read` records what goes to `git hash-object` (only the small file) and checks that a change of size changes the tree name. Two seed tests check the new `.gitignore`. `python build.py py-tests` passed.
- Measured on a scratch repo with a 300 MB untracked random file: 2.63 s before, 0.01 s after.
