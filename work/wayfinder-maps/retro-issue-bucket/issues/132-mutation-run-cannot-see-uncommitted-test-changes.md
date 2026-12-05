# A mutation run cannot test uncommitted work that touches `tests/`

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

How should `python build.py mutants start` test an uncommitted change that also edits files outside `src/`?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../unclebob-quality-tools/map.md)).

- **known** The changed-function form copies only `src/` changes into the `mutants` worktree (`copy_caller_changes` in `scripts/mutation.py`). Ticket 26's run `20261205-001914-changed` failed its baseline: `tests/http/actions.rs` still called a deleted function.
- **known** `--all` tests a commit. Three runs this session worked around it with a snapshot commit on no branch: a dangling commit built with a temporary index (ticket 26), and `git stash create` (tickets 29 and 26 again), passed as `--all --commit <sha> --file …`. That form tests whole files, not the changed functions: 182 mutants instead of about 25.
- **known** `copy_caller_changes` also fails on an untracked file in a new folder: it does not make the parent folder. Ticket 26 moved its test baseline into an existing folder for that reason.
- **known** `guardrails.md` §Mutation Testing and the after-plan skills assume one `mutants start` covers the change.

## Options to decide

- **A.** `mutants start` snapshots the working tree itself (`git stash create`, untracked files included) and runs the changed-function form on that commit. One fix covers both faults.
- **B.** Copy every changed file, not only `src/`, and make parent folders.
- **C.** Document the snapshot workaround in `guardrails.md`.

## Decision (owner, 2026-12-05)

Option **A**: `mutants start` tests a snapshot commit of the caller's working tree. Option B was dropped: its list of build inputs outside `src/` (`_BUILD_INPUTS_OUTSIDE_SRC`, `scripts/mutation.py:95`) already misses `.config/` (the nextest config), `.cargo/`, `styles/` and `tools/`. A snapshot holds the whole tree by construction, and it lets the copy code go. The run time was not the reason: today's hours came from the `--all --file` workaround (182 mutants against 25 for ticket 26's changed functions). The owner asked for the implementation plan here instead of in a new ticket.

## Plan (reviewed with `/improve-ai-plan`, 2026-12-05)

**Goal.** A `mutants start` on uncommitted work tests exactly the caller's working tree (tracked edits, deletions, untracked files that git does not ignore, in any folder), and still picks only the functions changed in `src/`.

**Facts checked in the code.**
- The `mutants` worktree shares the object store with every checkout, so a commit object made in the caller can be checked out there (`prepare_worktree`, `scripts/mutation_worktree.py:151`).
- `prepare_worktree` and `release_worktree` reset to the run's `commit`. While the snapshot is the worktree's detached HEAD, git's garbage collection keeps it.
- No script makes a snapshot commit today (`rg 'write-tree|commit-tree|GIT_INDEX_FILE' scripts` finds only a hook comment). `build_history.py` hashes the tree, but it gives a digest, not a commit.
- `git commit-tree` runs no hook, moves no ref and touches no file.

**Steps.**
1. **`snapshot_commit(caller) -> str`** in `scripts/mutation.py`. It copies the caller's index (`git rev-parse --git-path index`) to a temporary file, so `git add -A` hashes only what changed. It runs `git add -A` against the temporary file through `GIT_INDEX_FILE`, then `write-tree`. If that tree equals the tree of `HEAD`, it returns `HEAD` (a clean tree makes no new object). Otherwise it returns `git commit-tree <tree> -p HEAD -m "mutation snapshot"`. The temporary file is removed in a `finally`.
2. **Changed form.** `start` makes the snapshot and uses it as `commit`. The `--in-diff` text is `git diff --no-renames <merge-base> <snapshot> -- src/`. New files appear as new by construction.
3. **Full form (owner chose the snapshot default, 2026-12-05).** `--commit` defaults to the snapshot instead of `HEAD`. Then `--all --file` proves an uncommitted test written for a survivor, which `guardrails.md` §Mutation Testing says it does but which today tests only the committed HEAD. An explicit `--commit <sha>` still pins a commit.
4. **Subtract.** Delete `copy_caller_changes`, `_sha256`, the untracked part of `changes_diff`, `_warn_outside_src`, `_BUILD_INPUTS_OUTSIDE_SRC`, and the fields `uncommitted`, `untracked`, `deleted` and `outside_src` of `CallerChanges`. `read_caller_changes` keeps `head`, `merge_base` and `since_base`, which the no-run check needs. It reads `since_base` from the snapshot, so an untracked `src/` file counts with no special case.
5. **Run record.** `RunRecord` loses `copied` and `deleted` and gains `snapshot_of: str | None`, the caller's `HEAD` when `commit` is a snapshot. `RunRecord.load` drops `copied` and `deleted` from an older `run.json`, because `status` reads the newest 10 kept runs. `render_status` prints `commit <sha> (snapshot of the working tree on <head>)`. The start message prints the same, in place of "Copied N and deleted M".
6. **Docs.** The module docstring of `scripts/mutation.py`, `guardrails.md` §Mutation Testing line 147 (the run covers the whole working tree; a run tests the tree as it was at start), the full-form bullet if decision 1 holds, and `ENVIRONMENT.md:29` (`run.json` names the snapshot, not copied files).

**Tests** (`scripts/tests/test_mutation.py`, `scripts/tests/test_mutation_runs.py`; Python tier of `tests/STRATEGY.md`, in a temporary git repo as `GitRepoTestCase` already does):
- The snapshot holds an edited file, an untracked file in a new folder, an edit under `tests/`, and no deleted file. A git-ignored file stays out.
- The caller's `HEAD`, its index (`git diff --cached` unchanged) and its files are untouched afterwards.
- A clean tree gives `HEAD` itself.
- The changed-form diff holds an untracked `src/` file as new, and nothing outside `src/`.
- `RunRecord.load` reads an older `run.json` that has `copied` and `deleted`.
- The existing tests of `read_caller_changes`, `changes_diff` and the record are rewritten or deleted with the code they test.

**Outside check.** Replay ticket 26: a scratch worktree at `7644e899` with the ticket 26 diff (`git diff 7644e899 21ee22a1`) applied uncommitted, and the main checkout's `tmp/compact-report-nov/` copied in (ticket 135). Run `python build.py mutants start --list` there: about 25 mutants, the ticket 26 changed functions, against 182 with the workaround. Then start the run itself. Its baseline must pass, where run `20261205-001914-changed` failed. The run goes on detached, and nothing waits for it.

**Gate.** The full gate `python build.py` (`clippy` runs neither the Python tests nor the docs checks). No `src/` change, so no mutation run of this change.

**Not in scope.**
- Making each mutant cheaper, for example running only the test binaries that reach the mutated file. That is a separate ticket, not measured yet.
- Ticket 135 (`tmp/` links in a work record), except as the setup step of the outside check.
- The empty function label of `_mutant_line` in `scripts/mutation_runs.py`.

**What already exists, to reuse.** `git()` and `MutationError` (`scripts/mutation_worktree.py:38`); `GitRepoTestCase` (`scripts/tests/test_mutation.py`); `prepare_worktree` and `release_worktree` work with any commit and need no change.

**Failure modes.**
- `git add -A` or `commit-tree` fails, for example with no author identity or with a broken index: `git()` raises `MutationError`. `start` makes the snapshot before it takes the run lock, so nothing needs cleaning up apart from the temporary index, which the `finally` removes.
- The caller is mid-merge with conflicts: the temporary index takes the working-tree file, which is what the caller has. Acceptable.
- A large untracked file that git does not ignore is hashed into the object store. That is the same cost as `git add`, and today's copy step copied only `src/`. Acceptable; `start` prints the snapshot so the caller can see it.
- The caller edits files while the run goes on: the run keeps testing the tree as it was at start. That is intended; the docs say so.

## Outcome (2026-12-05)

- Built as planned, with review fixes: `snapshot_commit` reads `HEAD` once and returns `Snapshot(commit, parent)`, refuses unmerged files, and uses a fixed identity (`chronicler-mutants`) so it works with no git identity configured. `RunRecord` has `snapshot_parent` and `touched_functions`, and `load` skips fields it does not know, because checkouts at different commits share one runs folder (an old checkout crashed on the new field during this work).
- Outside check: the ticket 26 diff, uncommitted on `7644e899`, listed 29 mutants (182 with the whole-file workaround). Run `20261205-133236-changed` passed its baseline (29 s build, 65 s tests) and finished with 22 caught, 7 unviable, 0 survivors.
- Full gate green: `build_20261205_155403_3445168` (py-tests 763 passed).
- Retro: the plan's gate line was wrong (`clippy` checks no Python or Markdown); the Spec review caught it. A session reload killed the review-fix implementer mid-edit; a new one resumed from the diff (evidence for ticket 134).
