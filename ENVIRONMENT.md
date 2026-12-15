# Build environment

Read this when a build or test run is slow, waits, or runs out of memory. `AGENTS.md` says how to
run builds. Each number names the date and the machine of its measurement. They are single runs on a shared host, so treat gaps under 10 % as noise.

## Machines

Two machines build this repo, each with its own checkout. Your global `AGENTS.md` names the machine you run on. The build mechanics in the rest of this file are the same on both, and the limits differ.

| | `minipc` | `wsl` |
|---|---|---|
| Where | `ai-dev` container on the Linux mini PC `galway-minipc` | WSL 2 (Ubuntu) on the Windows PC |
| Checkout | `/workspace/chronicler-engine` | `~/projects/chronicler-engine` |
| CPU | 3-CPU quota, 4-thread Ryzen 3 3200U | 8 threads of an i9-12900K |
| Memory | 8 GiB container limit | 16 GB maximum, shared with Windows |
| Build slot | 1 place | 3 places |
| Browser slot | 1 place | 1 place |

A session or a measurement from the other machine names that machine's paths. Read it as the same project in another folder. Every measurement in this file dated before 2026-12-15 is from `minipc`.

### minipc

- **CPU:** the container has a 3-CPU quota on a 4-thread host, and `nproc` says 4. Cargo reads the
  quota and runs 3 jobs. nextest's thread count is set by hand in `.config/nextest.toml`.
- **Memory:** 8 GiB. This limit bites first. Three overlapping builds ran 2.1 times slower than the
  same builds one after another. `oom_kill` in `/sys/fs/cgroup/memory.events` stood at 26 on
  2026-12-07. Issue 53 traced those kills to pi instances left open.
- **Host load:** other work on the host often saturates it, so wall times vary. `nr_throttled` in
  `cpu.stat` stays low even then, so it does not show whether CPU is free.

### wsl

- **CPU:** no quota applies, so `nproc` says 8 and cargo runs 8 jobs. nextest still runs the 3
  threads that `.config/nextest.toml` sets for `minipc`. `NEXTEST_TEST_THREADS` overrides that
  value for one shell. No higher value is measured yet.
- **Memory:** `memory=16GB` in `C:\Users\moridin84\.wslconfig` is a maximum, not a reservation.
  WSL takes memory from Windows when Linux uses it, and `autoMemoryReclaim=gradual` returns idle
  page cache. Windows programs share the same 32 GB, so a full limit slows the desktop.
- **Host load:** Windows programs share the CPU, so wall times vary with desktop use.
- **Slots:** `scripts/machine_profile.py` gives `wsl` 3 build places and 1 browser place by
  default. `CHRONICLER_BUILD_SLOT_CAPACITY` and `CHRONICLER_BROWSER_SLOT_CAPACITY` override those
  counts per process.

## Where things live

- **Build output:** one cargo target dir per checkout, outside every checkout, under
  `~/.cache/chronicler-targets/`. The log names it on its `Target directory:` line.
- **Mutation runs:** the docstring of `scripts/mutation_worktree.py` says where the worktree and
  its lock live, and the docstring of `scripts/mutation_runs.py` says where the results live.
- **Evidence of the work records:** `~/.local/share/chronicler-evidence/`, one folder per map or
  one-off issue. The docstring of `scripts/evidence.py` says when the gate removes a folder.
  `wsl` and `minipc` copy this folder to each other every hour while `wsl` runs. The newer file
  wins, and a delete is not copied, so the gate on each machine removes expired folders by itself.

## Why the build works this way

Each script's docstring has its details. These are the reasons and measurements the code can't show.

- **Build slot** (`scripts/machine_slot.py`): `scripts/machine_profile.py` sets the default slot
  places per machine (`minipc` gets 1 build and 1 browser, and `wsl` gets 3 build and 1 browser).
  On `minipc`, only one cargo compile runs at a time, because overlapping builds exceed the 8 GiB
  memory cap. Check both machine-wide slots with `python scripts/machine_slot.py --status`. A build
  that gave up waiting (`CHRONICLER_BUILD_SLOT_WAIT`), or that runs with the slot disabled, holds no
  flock. So `--status` reports free while it compiles.

  Each slot serves its waiters in the order in which they asked (`scripts/machine_slot_line.py`).
  Without the order, a mutation run, which takes the build slot again for each mutant, could keep a
  waiting build out. `scripts/machine_profile.py` checks `CHRONICLER_MACHINE`, then
  `~/.config/chronicler-engine/machine`, then WSL auto-detection (`WSL_DISTRO_NAME` or a `microsoft`
  kernel release). Unrecognized or missing inputs fall back to `minipc`. Each process can still
  override the profile with `CHRONICLER_BUILD_SLOT_CAPACITY` or `CHRONICLER_BROWSER_SLOT_CAPACITY`.
- **Test runs outside the build slot** (`scripts/nextest_reuse.py`): a nextest step of `build.py`
  holds the build slot for its build only. So does the test run of a mutant. The coverage step
  (`cargo llvm-cov nextest`) holds it for its whole run, because cargo couples its build and run.
  The run of the built binaries adds 0.07–0.24 GiB, against 1.0 GiB for a small rebuild (measured
  2026-12-06 on the five binaries of a mutant run, without the browser binary). A test run uses
  3 threads on the 3-CPU quota, so a compile that overlaps it runs slower. This is inferred, not
  measured. It is accepted, because otherwise the compile waits for the whole test run.
- **Compile CPU priority** (`CHRONICLER_COMPILE_NICE`): on POSIX, `build.py` runs pure cargo
  compile commands under `nice -n 10` by default, so concurrent browser tests get CPU first.
  To change the priority, set `CHRONICLER_COMPILE_NICE` to an integer from `1` to `19`. To
  disable compile nicing, set `CHRONICLER_COMPILE_NICE=0`. Test runs,
  `cargo llvm-cov nextest`, and `sccache` daemon cache misses still run at `nice 0`.
- **Browser slot** (`scripts/machine_slot.py`): a test run that executes the browser binary holds the
  machine-wide browser slot, so browser runs from all checkouts queue. It is apart from the build
  slot, because a browser run lasts minutes (150 s alone on 2026-12-08) and must not block the
  compiles of other checkouts. A nextest run takes the browser slot after its build has freed the build slot,
  so the run never holds both slots. The coverage step holds the build slot for its whole run, so its browser
  tier holds both slots and blocks other compiles while it runs. One browser run runs 3 tests at
  once, each with its own engine server and Chromium. On 2026-12-07 one run's Chrome processes
  summed to 3.0–4.1 GB of RSS. Summed RSS counts shared pages more than once, so the real cost is
  lower by an unknown amount. That day the container sat at its 8 GiB cap
  ([host load investigation](work/wiki/reports/host-load-2026-12-07.md)). On 2026-12-08, two browser runs
  at once took 290 s each, against 150 s for one run alone. So a second concurrent browser run gave
  no gain on 3 CPUs. The slot holds 1 run, and `CHRONICLER_BROWSER_SLOT_CAPACITY` raises it once a
  measurement shows that more runs fit. Each process reads its own capacity, so set it for every
  build. `python scripts/machine_slot.py --status --slot browser` reports the slot.
- **Checkout lock** (`scripts/checkout_lock.py`): the cargo steps of one checkout run one at
  a time, test runs included. A build would relink the binaries that a test run starts, and
  nextest has one JUnit report path per checkout and profile.
- **Target seeding** (`scripts/target_seed.py`): a cold target dir copies dependency artifacts from
  another target dir of the shared root with the same build signature. A seeded new-worktree gate
  took 344 s, against 728 s unseeded.
- **Stale target pruning** (`scripts/remove_worktrees.py --prune-targets`): each target dir takes
  about 5 GiB. A busy day of worktrees can fill the disk before the idle cutoff triggers. A pruned
  target dir costs only build time, because the next build re-seeds from a warm sibling (344 s
  against 728 s cold). That low recovery cost lets the gate reclaim an idle or excess target dir
  apart from its tree's git state.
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
- **Seeded build outputs carry absolute paths:** seeding copies `build/<pkg>/output`, and the
  outputs of four C-building crates (`aws-lc-sys`, `zstd-sys`, `ring`, `libsqlite3-sys`) hold
  absolute `-L` paths into the source checkout's target dir. A relink does not read those paths.
  Each crate links its C code as a `static=` library, which rustc bundles into the crate's `.rlib`.
  A missing `-L` directory is not an error. Removing the sibling's target dir therefore leaves
  the seeded profile working. Measured 2026-10-03.
- **Mutation runs** (`scripts/mutation.py`): a build slot wait counts against the per-mutant timeout.
  Both timeouts of the 22 h full run of 2026-11 were slot waits under a 600 s timeout, so the
  timeout is now 1800 s.
- **Coverage** (`cargo-llvm-cov`, `python build.py --coverage`): it overrides `RUSTC_WRAPPER`, so
  sccache is bypassed and every crate rebuilds under instrumentation. It also runs the gate first,
  so a coverage run is a full gate plus the coverage build. It builds into its own
  `llvm-cov-target/` folder inside the target dir, so it does not invalidate the normal build.
  Two things install outside the repo, and `cargo-llvm-cov` lands in the user home (`~/.cargo/bin`),
  so a rebuilt `minipc` container drops it. Reinstall with `rustup component add llvm-tools-preview` and
  `cargo install cargo-llvm-cov --locked` (v0.9.1, installed 2026-10-03). On rustup 1.29 the
  component is reported as `llvm-tools`. The `-preview` name still resolves.
- **Tooling tests in the gate** (`py-tests`, `pi-tests`): both suites test developer tooling
  rather than Chronicler Engine, and `py-tests` took 30.6 s uncontended (94–102 s under host
  load, 1,107 tests across 40 files, measured 2026-12-13). The gate therefore skips either suite
  when its files did not change. See `build.py` for the path rules.

## Typical gate cost

| Scenario | Total | clippy | guardrails | integration | browser |
|---|---|---|---|---|---|
| Warm, no Rust change (2026-10-10) | 134 s | 1 | 10 | 24 | 92 |
| Warm target dir, no Rust change, `--no-browser` (2026-10-08) | 34 s | 1 | 9 | 17 | skipped |
| Seeded new worktree, before the test speed-ups | 344 s | 52 | 37 | 136 | 98 |
| Seed miss, before the test speed-ups | 728 s | 239 | 242 | 146 | 81 |
| `wsl`: warm, no Rust change (2026-12-15) | 119 s | 0 | 2 | 23 | 81 |

The `guardrails` column is the architecture and guardrails binaries together. The last two rows recorded only an architecture time, so their value is that time. It includes the test-tree compile.

## Diagnose a slow build

| Signal | Meaning |
|---|---|
| `Waiting for the build slot (N ahead in line; ...)` | Another build holds the slot, or N waiters asked before this one. This is normal. |
| `Waiting for the browser slot (N ahead in line; ...)` | Another checkout's browser test run holds the browser slot, or N waiters asked before this one. This is normal. |
| `Test run outside the build slot` (a mutation run's `cargo.log` says `test run starts outside the slot`) | The test run of built binaries started and holds no slot. The line says whether another checkout holds the build slot at that moment. |
| `Test run in the browser slot, outside the build slot` | The run executes browser tests and holds the browser slot. `Browser slot released at` marks its end. |
| `Test run without the browser slot (...)` | The run executes browser tests but holds no browser slot, because the slot is off or its wait limit ran out. It can overlap another browser run. |
| `Waiting for the checkout lock` | Another `build.py` cargo step of this checkout is running, maybe its test run. Use a worktree to run in parallel. |
| `Target seeding: no warm sibling ...` | This dir builds from scratch. The line names up to three rejected warm dirs and why each was rejected. |
| `oom_kill` rising | Builds exceeded the memory limit. |
| `some avg300` rising in `/sys/fs/cgroup/cpu.pressure` | On `minipc`, the host is squeezing the container. |
| `sccache --show-stats` reports `command not found` | A rebuilt home dropped the binary, so every compile is uncached. The header comment of `scripts/sccache-wrapper.sh` has the reinstall step. |

## What forces a rebuild

| Change | Effect |
|---|---|
| Toolchain bump, or an edit to `.cargo/config.toml`, `scripts/lld-linker.sh`, `rust-toolchain.toml`, or `RUSTFLAGS` | New build signature, so every seed misses once. |
| `Cargo.toml` profile or dependency change | Seeds still copy. Cargo rebuilds the affected units. |
| Moving or renaming a checkout | Its target dir name changes, so the new dir is cold (seeding warms it). |
| A raw `cargo build`/`cargo run` or IDE build in a `build.py` target dir | `build.py` exports `CARGO_TARGET_<host>_LINKER`, and cargo hashes the linker value into every unit fingerprint. A raw build sets no such variable, so it recompiles the tree, and the next `build.py` run recompiles it back. Measured 2026-10-03: raw `cargo run` recompiled 243 crates in 2m11s. The immediate second raw build was a no-op in 0.85s. |

## Dev server

Start the dev server with `python build.py run [-- <server flags>]`, from the checkout whose code you test. The server reads `data/`, `assets/`, `.env` and the DB from its working directory. A server started from the main checkout reads the main `data/` and writes to the main `logs/`. The default DB is `db/chronicler_<port>.db`.

The DB is a development file. It holds the Games, the stored API keys, the Settings and every prompt preset that the dashboard edited. `db/` is git-ignored and sits outside the target dir, so `cargo clean` and the target-dir pruning never touch it. A linked worktree has its own `db/` and loses it when the worktree is removed. An edited prompt preset has no export, so it is lost with the DB.

The boot copies a data file into the DB only when its record is missing. So an edit of a World, Character, Persona or default prompt preset file reaches a new DB only.
