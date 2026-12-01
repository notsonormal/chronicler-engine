# Build environment

Read this when a build or test run is slow, waits, or runs out of memory. `AGENTS.md` says how to
run builds. Numbers are single runs from 2026-10-02 on a shared host, so treat gaps under 10 % as noise.

## Limits

- **CPU:** the container has a 3-CPU quota on a 4-thread host, and `nproc` says 4. Cargo reads the
  quota and runs 3 jobs. nextest's thread count is set by hand in `.config/nextest.toml`.
- **Memory:** 8 GiB. This limit bites first. Three overlapping builds ran 2.1 times slower than the
  same builds one after another, and `oom_kill` in `/sys/fs/cgroup/memory.events` stands at 8.
- **Host load:** other work on the host often saturates it, so wall times vary. `nr_throttled` in
  `cpu.stat` stays low even then, so it does not show whether CPU is free.

## Where things live

- **Build output:** one cargo target dir per checkout, in a shared root outside every checkout:
  `~/.cache/chronicler-targets/<checkout folder name>-<hash of its path>/` (`scripts/target_dir.py`).
  `build.py` sets `CARGO_TARGET_DIR` to the checkout's target dir, and the log names it on the
  `Target directory:` line. A build that must not share a checkout's files runs in its own
  worktree.
- **Databases:** `db/`, git-ignored (see *Dev server* below).
- **Mutation runs** (`python build.py mutants`, `scripts/mutation.py`): the code under test is the
  linked worktree `mutants` beside the other linked worktrees, with its own target dir in the
  shared root. The run lock `mutants.lock` sits beside the worktree, so only one run uses it at
  a time. The results go to `<root>/runs/<run id>/`. The root is `$CHRONICLER_MUTANTS_ROOT`,
  else `$XDG_STATE_HOME/chronicler-mutants`, else `~/.local/state/chronicler-mutants`. The newest
  10 changed-form runs and the newest 3 full runs are kept. Each run folder holds `run.log`,
  `run.json` (the commit and each copied file with its hash) and cargo-mutants' `mutants.out/`.

## Why the build works this way

Each script's docstring has its details. These are the reasons and measurements the code can't show.

- **Build slot** (`scripts/build_slot.py`): one heavy cargo step runs at a time, because overlapping
  builds exceed the memory limit. Check the slot with `python scripts/build_slot.py --status`. A
  build that gave up waiting (`CHRONICLER_BUILD_SLOT_WAIT`), or that runs with the slot disabled,
  holds no flock. So `--status` reports free while it compiles.
- **Target seeding** (`scripts/target_seed.py`): a cold target dir copies dependency artifacts from
  another target dir of the shared root with the same build signature. A seeded new-worktree gate
  took 344 s, against 728 s unseeded.
- **Stale target pruning** (`scripts/remove_worktrees.py --prune-targets`): a pruned target dir
  costs build time, not correctness. The next build re-seeds from a warm sibling, 344 s against
  728 s cold. That recovery cost is why the gate reclaims on idleness alone, without the git-level
  vetoes that guard worktree removal.
- **lld linker** (`build.py`, `scripts/lld-linker.sh`): it links about 4 times faster than GNU ld.
  It is set through an environment variable, not `.cargo/config.toml`, because cargo hashes the
  linker's absolute path into every unit.
- **sccache** (`scripts/sccache-wrapper.sh`): it shares Rust compiles across worktrees, with about
  84 % hits on a cold build. It does not cache the C code that `aws-lc-sys` and `libsqlite3-sys`
  compile, because the `cc` crate only uses a wrapper whose file name is exactly `sccache`. This is
  inferred from the `cc` source, not measured.
- **Two compiles per dependency:** clippy compiles dependencies in check mode, and the tests compile
  them again in build mode. On a cold dir, the ~117 s C build in `aws-lc-sys` runs twice. Cargo has
  no setting to share them. Seeding avoids both.
- **Browser concurrency:** nextest runs `test-threads / threads-required` browser tests at once. In a
  trial of four runs each, 2 at once took 75 s, 3 took 66 s, and 4 took 65 s. Four hit the memory
  limit in every run, so the setting is 3. `test-threads` is global, so the integration tier also
  runs three test processes at once.
- **Seeded build outputs carry absolute paths:** seeding copies `build/<pkg>/output`, and the
  outputs of four C-building crates (`aws-lc-sys`, `zstd-sys`, `ring`, `libsqlite3-sys`) hold
  absolute `-L` paths into the source checkout's target dir. A relink does not read those paths.
  Each crate links its C code as a `static=` library, which rustc bundles into the crate's `.rlib`.
  A missing `-L` directory is not an error. Removing the sibling's target dir therefore leaves
  the seeded profile working. Measured 2026-10-03. The evidence is in
  `old-docs/archived-plans/target-seed-absolute-paths-plan.md`.
- **Mutation runs** (`scripts/mutation.py`): a run tests one mutant at a time. Each cargo build
  and test call takes the build slot, so a run never overlaps another build. A slot wait counts
  against the per-mutant timeout, so the timeout is 1800 s. Both timeouts of the 22 h full run of
  2026-11 were slot waits under a 600 s timeout. The first run in a new `mutants` worktree seeds its target dir.
- **Per-test cost:** nextest runs each test in its own process, so an in-process cache never carries
  across tests. Each Harper text-check test builds its own dictionary, which `Cargo.toml` speeds up.
- **Coverage** (`cargo-llvm-cov`, `python build.py --coverage`): it overrides `RUSTC_WRAPPER`, so
  sccache is bypassed and every crate rebuilds under instrumentation. It also runs the gate first,
  so a coverage run is a full gate plus the coverage build. It builds into its own
  `llvm-cov-target/` folder inside the target dir, so it does not invalidate the normal build.
  Two things install outside the repo, and `cargo-llvm-cov` lands in the user home (`~/.cargo/bin`),
  so a rebuilt container drops it. Reinstall with `rustup component add llvm-tools-preview` and
  `cargo install cargo-llvm-cov --locked` (v0.9.1, installed 2026-10-03). On rustup 1.29 the
  component is reported as `llvm-tools`. The `-preview` name still resolves.

## Typical gate cost

| Scenario | Total | clippy | guardrails | integration | browser |
|---|---|---|---|---|---|
| Warm, no Rust change (2026-10-10) | 134 s | 1 | 10 | 24 | 92 |
| Warm target dir, no Rust change, `--no-browser` (2026-10-08) | 34 s | 1 | 9 | 17 | skipped |
| Seeded new worktree, before the test speed-ups | 344 s | 52 | 37 | 136 | 98 |
| Seed miss, before the test speed-ups | 728 s | 239 | 242 | 146 | 81 |

The `guardrails` column is the architecture and guardrails binaries together. The last two rows recorded only an architecture time, so their value is that time. It includes the test-tree compile.

## Diagnose a slow build

| Signal | Meaning |
|---|---|
| `Waiting for the build slot` | Another checkout holds the slot. This is normal. |
| `Target seeding: no warm sibling ...` | This dir builds from scratch. The line names up to three rejected warm dirs and why each was rejected. |
| `oom_kill` rising | Builds exceeded the memory limit. |
| `some avg300` rising in `/sys/fs/cgroup/cpu.pressure` | The host is squeezing the container. |
| `sccache --show-stats` reports `command not found` | A rebuilt home dropped the binary, so every compile is uncached. The header comment of `scripts/sccache-wrapper.sh` has the reinstall step. |

## What forces a rebuild

| Change | Effect |
|---|---|
| Toolchain bump, or an edit to `.cargo/config.toml`, `scripts/lld-linker.sh`, `rust-toolchain.toml`, or `RUSTFLAGS` | New build signature, so every seed misses once. |
| `Cargo.toml` profile or dependency change | Seeds still copy. Cargo rebuilds the affected units. |
| Moving or renaming a checkout | Its target dir name changes, so the new dir is cold (seeding warms it). |
| A raw `cargo build`/`cargo run` or IDE build in a `build.py` target dir | `build.py` exports `CARGO_TARGET_<host>_LINKER`, and cargo hashes the linker value into every unit fingerprint. A raw build sets no such variable, so it recompiles the tree, and the next `build.py` run recompiles it back. Measured 2026-10-03: raw `cargo run` recompiled 243 crates in 2m11s. The immediate second raw build was a no-op in 0.85s. |

## Dev server

Start the dev server with `python build.py run [-- <server flags>]`. The step builds the binary in this same environment and links it with lld. It then replaces the `build.py` process with the binary. Switching between a build step and the server recompiles nothing. Ctrl-C and stdio behave as with `cargo run`, because the server is the same process.

The server reads the API keys that a Connection does not store from `.env`, in its working directory or a parent folder. In a linked worktree with no `.env`, `build.py run` links the main checkout's `.env` into the worktree. Start the server from the worktree itself. A server started from the main checkout reads the main `data/` and writes to the main `logs/`.

The server flag `--db` sets the SQLite DB location. A path that ends in `.db` is the DB file. Any other path is a folder that holds `chronicler_<port>.db`. The default is `db`, so the dev server on port 3000 opens `db/chronicler_3000.db` and a probe server on port 3001 opens `db/chronicler_3001.db`, both relative to the working directory.

The server reads `data/` and serves `assets/` from its working directory only. It writes only the DB and `logs/`.

The DB is a development file. It holds the Games, the stored API keys, the Settings and every prompt preset that the dashboard edited. `db/` is git-ignored and sits outside the target dir, so `cargo clean` and the target-dir pruning never touch it. A linked worktree has its own `db/` and loses it when the worktree is removed. An edited prompt preset has no export, so it is lost with the DB.

The boot copies a data file into the DB only when its record is missing. So an edit of a World, Character, Persona or default prompt preset file reaches a new DB only.
