# Build output and worktrees live outside the checkout, and `tmp/` holds only scratch files

Source: the owner, 2026-11-29.

## Why

On 2026-11-29 `tmp/` held 9.3 GB in 767 entries, 460 of them older than 3 days. About 7 GB of it was build output and worktrees, not scratch files:

- `tmp/mut-wt`: a git worktree of a mutation run (3.7 GB, 3.6 GB of it its own `target/`).
- `tmp/cog-wt-target`: the build output of a worktree that no longer existed (2.7 GB, deleted by the owner's decision on 2026-11-29).
- `tmp/hex-compare` (clones of other projects), `tmp/work-records-backup` and `tmp/mut-run`: about 0.5 GB each.

`target/` itself held 14 GB inside the checkout. Inside the checkout, `find` and the arch-lint test walk all of this. `rg` and git skip it only because it is in `.gitignore`.

Three causes (known):

- **No document says where a worktree goes.** `AGENTS.md`, `ENVIRONMENT.md`, `docs/agents/`, the skills and the scripts name no place. In October the implementers used `/workspace/ce-wt/<name>/` beside the checkout (retro ticket 97). Lately agents chose `tmp/`.
- **The cleanup of `tmp/` keeps folders.** `clean_tmp_dirs` (`build.py`, run by the full gate) deletes files older than 30 days and never a folder. A worktree built in the last 30 days survives whole, and empty folders pile up.
- **Cargo puts `target/` in the checkout by default.** That is normal for Rust. It can move with `build.target-dir` in `.cargo/config.toml` or `CARGO_TARGET_DIR`.

## What to build

1. **The rule.** In `AGENTS.md` (Development Loop) and `ENVIRONMENT.md`: a linked worktree goes in `/workspace/ce-wt/<name>/`, never in the checkout. A clone of another project for research goes in a shared folder outside the checkout. `tmp/` holds short scratch files only. Check the skills that create worktrees or clones (search `.agents/skills/` for `worktree add` and `git clone`) and make them follow the rule.
2. **The build output.** Move `target/` of each checkout to one shared root outside the checkout, one folder per checkout, for example `~/.cache/chronicler-targets/<checkout>/`. Two checkouts must not share one folder: they block each other on the Cargo lock and rebuild each other's files. Before the move, check each place that assumes `target/` in the checkout, and fix it:
   - `scripts/target_seed.py` (it seeds a cold checkout from a warm sibling);
   - `scripts/remove_worktrees.py` (it prunes stale target folders, and says a target dir outside the tree is out of scope);
   - `scripts/build_report.py` and `.config/nextest.toml`: nextest writes `junit.xml` under `<workspace root>/target/nextest/` whatever `CARGO_TARGET_DIR` says;
   - `build.py` `_target_paths`, the asset copy, and the dev server: it keeps its SQLite databases in `<target-dir>/debug/` (`ENVIRONMENT.md`). Carry the existing databases over, so no local Game is lost;
   - the docs that cite `target/` paths.
3. **The cleanup.** `clean_tmp_dirs` also removes empty folders. It removes nothing that a live process or a git worktree uses.
4. **Existing worktrees.** Move a finished worktree with `git worktree move`, or remove it with `scripts/remove_worktrees.py`. Never touch a locked worktree (on 2026-11-29 `tmp/mut-wt` was locked by a running mutation run).

## Checks

- `python build.py` passes, and the build output appears under the shared root, not in the checkout.
- A second checkout or worktree builds into its own folder of the shared root.
- `python build.py run` finds the existing dev databases.
- `find . -name '*.rs' | wc -l` in the checkout counts only source files.

## Not in scope

- The arch-lint search: [issue 47](../closed/47-task-arch-lint-searches-only-src.md), which comes first.

Do not commit.
