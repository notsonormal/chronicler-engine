# Measure build memory before reshaping the build slot

Type: research
Blocked by: —

## Question

How much memory does each kind of heavy step use, and how much faster is a mutant with the `mold` linker? The answer decides how the machine-wide build slot (`scripts/build_slot.py`) should change.

## Context

On 2026-12-06 the owner raised three concerns: mutation runs are slow, a mutation run takes the build slot, and one slot for the whole machine may disrupt more than it protects.

Known on 2026-12-06, from `cargo.log` of three runs under `~/.local/state/chronicler-mutants/runs/` (`20261205-014601-all`, `20261205-110132-all`, `20261205-210944-all`):

- Per mutant: the build (`nextest run --no-run`, a small rebuild plus links of five test binaries) has a median of 13–19 s. The test run has a median of 10–12 s.
- Waits for the slot were 15–25 % of a run. The run takes the slot once per cargo call, so twice per mutant, and other builds take turns with it ([retro 129](../../wayfinder-maps/retro-issue-bucket/issues/129-build-slot-has-no-order.md)).
- The cgroup limit is 8 GiB, `memory.peak` reached it, and `oom_kill` stood at 26 (8 in `ENVIRONMENT.md` on 2026-10-02). The single slot does not prevent out-of-memory kills.
- `.cargo/config.toml` sets no linker. `mold` and `lld` are not installed.

Reshape options, smallest first, chosen after the measurement:

- A. The test run of a mutant (and maybe every test run) stops taking the slot. Only compiles and links take it.
- B. Weighted slots: the memory budget becomes tokens, and each kind of step takes its measured share.
- C. A fair queue for the slot (retro 129).
- Plus: `mold` as linker; then parallel mutants (`cargo-mutants --jobs`) if memory allows.

Recommended order on 2026-12-06: measure, then A and `mold`, then B only if A is not enough, then parallel mutants.

The history is on the wiki page [Mutation testing](../../wiki/mutation-testing.md).

## Answer

Measured on 2026-12-06 at `cd2d40e3` by a scout. Raw data, the sampling script and a README: `~/.local/share/chronicler-evidence/issues/53/`. No out-of-memory kill happened during the measurements (`oom_kill` 26 before and after).

Correction to the context: lld is installed. It is in the rustup toolchain, `build.py` links with it through `scripts/lld-linker.sh`, and `python build.py mutants` passes the same linker variable to the run (as of `cd2d40e3`). Only mold was missing.

| Step | Wall (median) | Memory added (cgroup anon peak) |
|---|---|---|
| Mutant rebuild, lld | 11.4 s | 1.0 GiB |
| Mutant rebuild, mold | 12.1 s | 1.0 GiB |
| Mutant rebuild, GNU ld | 18.3 s | 2.2 GiB |
| Test run of the five binaries | 28–29 s | 0.07–0.24 GiB |
| Two mutant rebuilds at once | 22.2 s for the pair | 1.4 GiB |
| `build.py integration`, first build in a target dir | 66 s | 1.7 GiB |

Findings:

- Known: a test run uses 6–13 % of the memory of a rebuild. Option A is safe for memory.
- Known: two rebuilds at once fit in memory, but take as long as two in a row (22.2 s against 2 × 11.4 s). Inferred: on 3 CPUs, the slot costs no throughput for small rebuilds, only fairness and latency. A second slot (option B) would not make anything faster. Parallel mutants (`--jobs`) would not either.
- Known: mold saves nothing over lld. The link is about 1.2 s of an 11 s rebuild. Recompiling the one crate is the larger part.
- Inferred: the memory reason for the slot is cold or first builds and GNU ld links, not small rebuilds. The 26 `oom_kill` events are not explained by build steps alone.

## Comments

- 2026-12-06, owner: the out-of-memory kills came from pi instances that were started and never closed, because of how the owner connected to the machine. That cause is solved. The owner chose options A and C ([issue 54](../in-progress/54-test-runs-leave-the-build-slot.md), [issue 55](../in-progress/55-the-build-slot-serves-its-waiters-in-order.md)) and a study of fewer tests per mutant ([issue 56](56-run-fewer-tests-per-mutant.md)). Option B, mold and parallel mutants are dropped.
