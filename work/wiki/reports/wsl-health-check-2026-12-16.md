# WSL health check, 2026-12-16

On 2026-12-16 at 18:48 UTC, a read-only investigation checked how the `wsl` machine held up under its configuration as of `chronicler-engine@4d642e0b` (see `ENVIRONMENT.md` and `scripts/machine_profile.py`). Related effort: [Build and test speed](../work-streams/build-and-test-speed.md). Earlier `minipc` comparison: [Host load investigation, 2026-12-07](host-load-2026-12-07.md).

## Configuration measured

- **WSL:** Kernel `6.18.33.2-microsoft-standard-WSL2`, uptime `2h21m`, `/etc/wsl.conf` (`systemd=true`), `C:\Users\moridin84\.wslconfig` (`memory=16GB`, `swap=4GB`, `processors=8`, `autoMemoryReclaim=gradual`).
- **Hardware exposed to WSL:** 8 logical CPUs (4 cores × 2 threads, i9-12900K, no cgroup CPU quota), `15.62 GiB` Linux RAM, `4.0 GiB` swap (`/dev/sdc`).
- **Windows host:** `31.76 GiB` physical RAM with `6.57 GiB` free (~79 % used). `vmmemWSL` held `9.77 GiB` working set and `16.05 GiB` private memory. `C:\` had `102 GiB` free of `465 GiB` (79 % used); WSL `/` had `86 GiB` used of `1007 GiB` (9 %).
- **Repo profile (`chronicler-engine@4d642e0b`):** `wsl` set `build_slot_capacity = 3` and `browser_slot_capacity = 1` in `scripts/machine_profile.py`. Cargo defaulted to 8 jobs (`nproc`). `.config/nextest.toml` kept `test-threads = 3` from `minipc`.

## What held up well

- **Zero OOM kills and zero slot/test timeouts** across `dmesg`, `journalctl -b`, `/var/log/{syslog,kern.log}`, and 132 build logs from 2026-12-15 to 2026-12-16.
- **No leaked processes:** Zero orphaned headless Chrome or `chronicler_engine` processes, zero `rust-analyzer` processes, and one `sccache` daemon (`10 MB` RSS). `pi-session-search` (local repo at `3eab584`, including `a0e429f`) held exactly 1 database handle (3 FDs: `.db`, `-shm`, `-wal`) per `pi` and `mcp.js` process.
- **Solo build speed beat the 2026-12-15 baseline:** Warm full gates finished in `84.8 s`–`97.9 s` (against `119 s` on 2026-12-15 in `ENVIRONMENT.md`). Warm `--no-browser` runs took `15.5 s`–`15.6 s` solo; warm `browser` runs took `56.7 s`–`67.8 s`. No build waited on the build slot, browser slot, or checkout lock.

## Strains and risks found

- **Page-cache and I/O reclaim pressure:** Anonymous memory stayed modest (`3.25–3.52 GiB` `AnonPages`, `174–194 MiB` swap used), while page cache sat at `10.56–10.59 GiB`, pushing `MemFree` down to `305–385 MiB`. Over `2h21m` uptime, `/proc/vmstat` recorded `1,205` direct allocation stalls (`allocstall_normal = 45`, `allocstall_movable = 1,160`), `3.62 M` file page refaults (`~13.8 GiB`), and `~35.5 GiB` scanned by `kswapd`. `systemd-journald` logged `Under memory pressure, flushing caches.` at `18:06:14 UTC`. Under concurrent build and disk-scan activity, memory PSI reached `some avg10=24.40` and I/O PSI reached `some avg10=56.28` while CPU PSI stayed near zero (`0.02–0.83`). On the Windows side, `vmmemWSL` private memory exceeded its working set by `~6.4 GiB` (inferred: Windows trimmed idle WSL backing pages under host memory pressure).
- **3-way compile oversubscription:** With 3 build slots and 8 Cargo jobs each, up to 24 compile jobs compete for 4 physical cores (8 threads) and `15.62 GiB` RAM. During a 3-worktree overlap (`17:38–17:41`), `issue-88`'s full gate slowed to `169.4 s` (~2× solo) with `Blocking waiting for file lock on build directory` (`issue-88`) and `Blocking waiting for file lock on package cache` (`issue-89`).
- **Target directory churn:** `~/.cache/chronicler-targets/` held `31 GiB` across 9 directories, including 4 orphaned directories (`~11.5 GiB`) from worktrees removed the same day that `remove_worktrees.py --prune-targets` kept under its 24 h idle floor. Cold worktree seeding copied `2.3 GiB` per new worktree (4 seeds across 2026-12-15–16).
- **Unadjusted `nextest` threads:** `.config/nextest.toml` still ran 3 test threads on `wsl`, leaving 5 logical CPUs idle during solo `integration` runs.

## Tuning options noted on 2026-12-16

- Lower `wsl` `build_slot_capacity` from `3` to `2` (or cap `CARGO_BUILD_JOBS` when multiple slots are active) instead of raising the `16 GB` WSL RAM cap, because Windows physical RAM is already at ~79 % used.
- Measure higher `NEXTEST_TEST_THREADS` (for example `6` or `8`) for non-browser tests on `wsl`, keeping `browser` at `3` for Chromium memory safety.
- Prune target directories immediately when their git worktree is gone (or shorten the idle cutoff) to reduce `ext4.vhdx` growth and page-cache churn.

## Update, 2026-12-16

- On 2026-12-16, the owner decided to lower `wsl` `build_slot_capacity` from `3` to `2` without running an A/B benchmark first. Applied in `chronicler-engine@2764698a` (`scripts/machine_profile.py`, `scripts/machine_slot.py`, `scripts/tests/`, and `ENVIRONMENT.md`).
- On 2026-12-16, the owner decided to prune orphaned target directories immediately when their recorded checkout path no longer exists, excluding them from `--keep-targets`. Applied in `chronicler-engine@10496d9c` (`scripts/remove_worktrees.py`, `scripts/tests/test_remove_worktrees.py`, `build.py`, and `ENVIRONMENT.md`). Benchmarking higher `NEXTEST_TEST_THREADS` on `wsl` remains open.
