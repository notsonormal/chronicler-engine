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

The owner decided on 2026-11-29 to keep one issue in three sections. Build them in order. Each section ends green on its own checks before the next starts.

### Section 1: worktrees outside the checkout

On 2026-11-29 the owner chose this layout. A linked worktree goes in `/workspace/worktrees/chronicler-engine/<name>/`, outside the checkout. The checkout holds a symlink `worktrees/` to that folder, so an agent finds the worktrees by listing the project root. State the rule in `AGENTS.md` (Development Loop) and `ENVIRONMENT.md`. A clone of another project for research goes in a shared folder outside the checkout. `tmp/` holds short scratch files only. At `8c055b4d` no skill or script ran `git worktree add` or `git clone`. The worktrees under `tmp/` came from delegate briefs that the chief of staff wrote (`tmp/mut-wt`, `tmp/wt-36`, `tmp/main-wt`). So the rule goes in `AGENTS.md`, which every subagent reads. A research clone goes in `/tmp/research/<name>/`, as the research briefs already did. Remove the empty `/workspace/ce-wt/` folder of the October layout.
   - **The symlink is made by a script, not by hand.** `python build.py install-hooks` (which the full gate runs) creates it when it is missing, so a new clone gets it too.
   - **Git ignores it as `/worktrees`, with no trailing slash.** Git sees a symlink as a file, so the pattern `worktrees/` does not match it.
   - **Searches skip it by default.** Measured on 2026-11-29: `rg`, `find`, `grep -r`, Python `os.walk` and `Path.rglob` did not follow a symlinked folder; `grep -R` and Python `glob.glob(..., recursive=True)` did. No script under `scripts/` or `build.py` used the two that follow it at `8c055b4d`.
   - **jscpd follows symlinks by default.** `scripts/healthcheck.py` `run_jscpd` scans the whole checkout with `--ignore target,report,tmp,docs/external_applications`. Add `worktrees` to that list, or pass `--noSymlinks`. Otherwise the duplicate-code gate reports every file of a worktree as a clone of the checkout. Prove it with a worktree in place: `python build.py duplicates --all` lists no clone under `worktrees/`.
### Section 2: `tmp/` holds only scratch files

- `clean_tmp_dirs` also removes empty folders. It removes nothing that a live process or a git worktree uses.
- Move a finished worktree with `git worktree move`, or remove it with `scripts/remove_worktrees.py`. Never touch a locked worktree (on 2026-11-29 `tmp/mut-wt` was locked by a mutation run; at 18:55 that day its process 843089 had ended, but the lock was still in place).

- The owner decided on 2026-11-29: move the research clones `tmp/hex-compare`, `tmp/marinara` and `tmp/unclebob` to `/tmp/research/<name>/`. Delete `tmp/work-records-backup` (git has the work records). Delete `tmp/mut-run` after checking that ticket 11 records the results of the mutation run. Keep `tmp/mut-wt` for now. Update (chief of staff, 2026-11-29 19:20): another session works on ticket 11, and its sorting step reads `tmp/mut-run/` and `tmp/mut-sort/`. Leave `tmp/mut-run`, `tmp/mut-sort` and `tmp/mut-wt` untouched.

### Section 3: build output

The owner decided on 2026-11-29: one target dir per checkout, and no named target dirs. The named dirs (`target/ui-investigator`, `target/test-police`) gave a probe server or a test run its own build while the code changed under it. Worktrees now give that isolation, and each named dir cost one more cold build of about 7 GB. The setting a caller gives is a **database location**, not a target dir:

- The server takes its database location from a flag, with a default outside the build output. At `8c055b4d` it put the database next to its binary (`src/bootstrap/run.rs:46`), so `cargo clean` deleted the Games, the API keys and the edited presets.
- The database file name keeps the port, so a probe server on another port gets its own file.
- The integration tests pass the database location of each test instead of deriving it from the target dir (`tests/test_utils/server.rs:267`, `:566`).
- `build.py --target-dir`, the UI-investigator skill and `scripts/trial.py` move to the new flag. Carry the existing databases in `target/*/debug/` over, so no local Game is lost.
- **Default location (owner, 2026-11-29):** a git-ignored `db/` folder in each checkout, so a worktree has its own databases and loses them with the worktree.
- **A second database:** the file name keeps the port, so the UI investigator's probe on port 3001 gets `db/chronicler_3001.db` beside the dev server's file. The flag also takes an explicit path for a caller that wants a named copy. The test-police skill needs no database of its own: it used `--target-dir target/test-police` only to keep its coverage build apart, and `cargo-llvm-cov` already builds into its own folder. Remove that flag from the skill.
- **No data copy (owner, 2026-11-29):** the full gate stops copying `data/` and `assets/` into `target/debug` (`build.py` `_copy_deployment_assets`). Its only stated reason was a deployment package ("copy target/debug/ folder to your target machine"), and that package never worked from another folder, because the server serves `assets/` from its working directory (`router.rs:203`). The server reads `data/` from its working directory only: remove the lookup of `<exe dir>/data` in `resolve_engine_data_path` (`src/utils/cli.rs:45`), so a stale copy cannot win. The data files only seed the database.

The owner asked on 2026-11-29 to rethink the target dirs before moving them: a named dir such as `target/ui-investigator` is a target dir inside a target dir. The earlier research on this is [target-dir-dependencies.md](../../wayfinder-maps/weekly-retro-2026-11-04/assets/target-dir-dependencies.md) (2026-11-04), and its decision is still open in [retro ticket 04](../../wayfinder-maps/weekly-retro-2026-11-04/issues/04-grilling-tooling-trial-harness-target-dirs.md). The list below is the places that assume `target/` in the checkout, whatever the decision.

Move `target/` of each checkout to one shared root outside the checkout, one folder per checkout, for example `~/.cache/chronicler-targets/<checkout>/`. Two checkouts must not share one folder: they block each other on the Cargo lock and rebuild each other's files. Before the move, check each place that assumes `target/` in the checkout, and fix it:
   - `scripts/target_seed.py` (it seeds a cold checkout from a warm sibling);
   - `scripts/remove_worktrees.py` (it prunes stale target folders, and says a target dir outside the tree is out of scope);
   - `scripts/build_report.py` and `.config/nextest.toml`: nextest writes `junit.xml` under `<workspace root>/target/nextest/` whatever `CARGO_TARGET_DIR` says;
   - `build.py` `_target_paths`, the asset copy, and the dev server: it keeps its SQLite databases in `<target-dir>/debug/` (`ENVIRONMENT.md`). Carry the existing databases over, so no local Game is lost;
   - `tests/test_utils/server.rs:202`, `:267` and `:566`: the integration tests find the server binary and its DB at `$CARGO_TARGET_DIR` or `target`, relative to the checkout;
   - `scripts/trial.py:40` (`DEFAULT_DB`), the defaults of `scripts/parse_coverage.py`, and the `target/ui-investigator` paths in `.agents/skills/chronicler-ui-investigator/SKILL.md`;
   - `scripts/target_seed.py:129` looks for a warm sibling at `<worktree root>/target` only;
   - `.cargo/config.toml` is tracked, so every worktree reads the same file. A `build.target-dir` there cannot give each checkout its own folder;
   - the docs that cite `target/` paths.
## Checks

- `python build.py` passes, and the build output appears under the shared root, not in the checkout.
- A second checkout or worktree builds into its own folder of the shared root.
- `python build.py run` finds the existing dev databases.
- `find . -name '*.rs' | wc -l` in the checkout counts only source files, with a worktree present under `worktrees/`.
- `git status` shows no `worktrees` entry.

## What already exists

- `scripts/remove_worktrees.py`: removes a linked worktree only when it is clean, pushed and has no live process inside, and prunes stale target folders.
- `scripts/install_git_hooks.py`, run by `python build.py install-hooks` and the full gate: the place to create the symlink.
- `git worktree move`: moves a worktree and updates git's records.

## Failure modes

- **The symlink target folder is missing.** A dangling `worktrees/` link must not break the gate. The script creates the folder before the link.
- **A worktree is removed.** Its build output outside the checkout must not stay behind. `remove_worktrees.py --prune-targets` covers the new location.
- **jscpd follows the symlink.** Covered in step 1.

## Outside check

`find /workspace/chronicler-engine | wc -l` before and after, with one worktree present. After the change, the count is about the size of the source tree (on 2026-11-29 the checkout held about 94,000 entries).

## Not in scope

- The arch-lint search: [issue 47](../closed/47-task-arch-lint-searches-only-src.md), which comes first.

Do not commit.

## Comments

- 2026-11-29 (implementer): all three sections are built, in order. Nothing is committed. The issue stays in `in-progress` for the owner's review.

  **Section 1, worktrees.** `python build.py install-hooks` makes the `worktrees` link to `/workspace/worktrees/chronicler-engine/`. It makes the folder first, so the link never dangles. `.gitignore` holds `/worktrees`, and the duplicate-code scan ignores `worktrees`. `AGENTS.md` (Development Loop) and `ENVIRONMENT.md` (Where things live) name the places. `/workspace/ce-wt` is removed.

  **Section 2, `tmp/`.** The gate's tmp cleanup is now `scripts/tmp_cleanup.py`. It also removes empty folders. It never touches a folder with `.git`, a folder that holds a live process's working directory, or a file that a live process holds open. Without `/proc`, it removes nothing. The old cleanup could have deleted the sources of a git worktree under `tmp/`. `tmp/hex-compare`, `tmp/marinara` and `tmp/unclebob` moved to `/tmp/research/`. `tmp/work-records-backup` is deleted.

  **Section 3, build output.** Each checkout builds into `~/.cache/chronicler-targets/<folder name>-<hash of its path>/` (`scripts/target_dir.py`). `build.py --target-dir` is removed. The nextest store is `logs/nextest`. Target seeding reads the other folders of the shared root. `remove_worktrees.py` deletes the target dir of a removed tree, and `--prune-targets` also prunes the target dir of a checkout that is gone. The server takes `--db` (default `db`, git-ignored). The data copy and the `<exe dir>/data` lookup are removed. The integration tests start the binary from `CARGO_BIN_EXE_chronicler_engine` with their own temporary `--db`.

  **Databases (known).** No `target/*/debug/chronicler_*.db` existed. The 45 `chronicler_30xx.db` files in the old `target/` were test databases in `deps/` folders. They are copied to `tmp/db-backup-48/`, so `db/` starts empty.

  **Removed (no longer used).** The gate's dump of `<target>/debug/data/chronicler.db` to `tmp/db_dumps`. That file only existed in the data copy.

  **Old `target/`.** Deleted after the full gate passed (`logs/build_20261129_213502_3957856.log`). It held 15.4 GB: `target/test-police` 7.47 GB and `target/debug` 7.96 GB.

  **Left as they were.** `tmp/mut-run` and `tmp/mut-sort` are kept, because the sorting step of ticket 11 reads them. `tmp/mut-wt` was removed by another session at 21:36. The gate refused to remove it ("dirty working tree"). `tmp/wt-13` is a worktree that another session made in `tmp/` at 21:37. Some dated evidence docs under `work/_closed/` and `work/wayfinder-maps/unclebob-quality-tools/` still name the old `tmp/` paths of the clones.
- 2026-11-29 (chief of staff): the spec review found Games in `tmp/` that section 3 had not carried over, and that the `tmp/` cleanup would delete by age: `tmp/db-backup-20261031/` (8 databases, 14 Games) and `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/main-db-before-new-trial.db` (8 Games). They are copied to `db/saved/`, where no server opens them. The originals stay in `tmp/`, because work records cite them. The worktree rule is stated in `AGENTS.md` only, not also in `ENVIRONMENT.md`: the doc review removed the second copy, under the one-owner-per-fact rule.
