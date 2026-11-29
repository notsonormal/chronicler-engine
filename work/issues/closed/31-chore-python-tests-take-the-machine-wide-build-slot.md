# The Python tests take the machine-wide build slot

Source: the ambition audit of 2026-11-28, track 01 ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), section A1; [review](../assets/ambition-audit-2026-11-28/01-faster/review.md), rows 1 to 3)

## The defect

The audit counted 32 tests in `scripts/tests/` that run a step through `build._run_step`. A step with a cargo command takes the build slot (`scripts/build_slot.py`), and the tests use the real lock of the machine. So the Python step of the gate waits whenever another checkout builds, and while it holds the slot it blocks the other checkouts.

The step does about 85 s of work. On 2026-11-28 it took 1,220.11 s in the worst run (`logs/build_20261128_234207_1878838.log`), and the Python steps of that day summed to 2,433 s, more than the browser tier. About 2,150 s of that was a wait for the slot (inferred, because the log counts a wait inside a test as test time).

## The fix

`01-faster/A1-pyslot.patch` adds 5 lines to `make_ctx` (`scripts/tests/build_cli_support.py`). Each test points `CHRONICLER_BUILD_SLOT_LOCK` at a private lock in its temp folder. `scripts/tests/test_build_slot.py` already uses a private lock, so it does not change.

Measured with another holder of the lock for 60 s: the Python step took 81.34 s before the patch and 22.44 s after it, and all 638 tests passed both times. The reviewer reran it: 71.31 s and 14.19 s. The review found that the patch weakens no test. The patch applies to `8e1f2c77`.

## Done when

- No Python test takes the machine-wide slot: the Python step ends in normal time while another process holds the real lock.
- All Python tests pass.

## Comments

- 2026-11-29 (closed): the patch is applied unchanged. With another process holding the slot lock for 90 s, the Python step took 18.67 s and all 638 tests passed (`logs/build_20261129_120308_1538076.log`).
