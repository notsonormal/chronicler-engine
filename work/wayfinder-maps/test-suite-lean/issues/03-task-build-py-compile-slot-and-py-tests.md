# Fix `build.py` single-tier compile, `clippy` slot, compile `nice`, and profile `py-tests`

Type: task (AFK)
Status: open

## Question

Eliminate three concrete `build.py` friction and CPU-contention issues found at `chronicler-engine@1ba2812b` and measure where `py-tests` spends 31.5–69.0 s per gate run:

1. **Single-tier binary compilation:** `python build.py integration` and `python build.py browser` currently pass only a nextest `-E` filter with no cargo target flags, so `cargo nextest list` compiles and links all 9 test/bin targets even when running one tier (and `--no-browser` still compiles `browser`). Switch `_INTEGRATION_CMD` to explicit cargo targets (`--lib --test http --test storage --test bootstrap`) and `_BROWSER_CMD` to `--test browser` (verified with `CARGO_BIN_EXE_chronicler_engine`). In `_test_tier_step`, append `--test llm` when `--include-llm` is set. Add a Python unit test that parses `Cargo.toml`'s `[[test]]` entries and fails if any test binary is absent from `build.py`'s tier target lists (`integration`, `guardrails`, `browser`, `llm`). Note: dropping `llm` from default `integration` removes its 2 `#[ignore]` tests from `build_report.Counts.size` (expected one-time `-2` delta in `build_history.txt`; `_LLM_SKIPPED_NOTE` stays accurate), and omitting `browser` lets `_runs_browser_binary` skip its extra `cargo nextest list --binaries-metadata` call automatically.
2. **Continuous `build` slot in `clippy`:** `python build.py clippy` currently releases the machine-wide `build` slot between `cargo clippy` and `guardrails`, allowing sibling worktrees to jump the queue mid-step (measured at 223 s wait on `1ba2812b`). Move `test-structure` (pure Python, reads `.rs` files only) before `clippy` in the narrow `clippy` plan (and update `REGISTRY["clippy"].help`), then hold the checkout lock and `build` slot continuously across `clippy` and `guardrails` compilation while still releasing the `build` slot before `guardrails` executes its compiled test binaries. Keep `scripts/checkout_lock.py` and `scripts/machine_slot.py` unchanged: carry the active locks in an `ExitStack` on `Ctx` (acquiring checkout lock first, `build` slot second), skip re-acquiring the checkout lock in `_checkout_lock` when `Ctx` already holds it, release the carried `build` slot in `_run_nextest` right after `_cargo_slot` exits, and always unwind the stack in `_run_plan`'s `finally:` block.
3. **Lower CPU priority (`nice`) for pure compile commands:** Run pure cargo compile commands (`^cargo (?:check|clippy|build)\b` and `^cargo nextest list\b.*--list-type binaries-only\b`) at lower CPU priority on POSIX so concurrent browser tests get CPU first. Wrap inside `_run_command` with `nice -n <N>` right before echo and `subprocess.run` (after `machine_slot.is_heavy` and `_with_json_output`, without mutating `Step.cmd` or lowering `build.py`'s own process priority). Default `N` to `10` (roughly 90%/10% CPU weight against `nice 0` browser tests), configurable via `CHRONICLER_COMPILE_NICE` (`0` disables; skip on non-POSIX or if `shutil.which("nice")` is `None`). Update `ENVIRONMENT.md` to document `CHRONICLER_COMPILE_NICE` and the `nice` behavior (including that `sccache` daemon cache misses still run at `nice 0`).
4. **Profile `py-tests`:** Measure per-module / per-test runtimes of `python build.py py-tests` (31.5–69.0 s per gate on 2026-12-13). Fix obvious accidental slowness if trivial and risk-free, or record the breakdown under `## Answer` so a follow-up ticket can decide what to change.

## What already exists

- `scripts/nextest_reuse.py` (`split_run_args`, `list_binaries_args`, `reuse_run_args`): already routes `--lib` and `--test <name>` to `build_args` and keeps `-E` / `--fail-fast` in `run_args` — reuse as-is, no changes needed.
- `build.py` (`_runs_browser_binary`, `test-pattern --test-target browser`): already invokes `--test browser` and short-circuits test listing when `browser` is not in `binaries-metadata.json`.
- `scripts/machine_slot.py`: already provides `CHRONICLER_BUILD_SLOT_HELD` in-process reentrancy and fail-open integer env parsing (`capacity()`, `wait_limit()`) to mirror for `CHRONICLER_COMPILE_NICE`.
- `scripts/tests/build_cli_support.py` (`make_ctx`, `gate_args`) and `scripts/tests/test_build_cli_locks.py` (`_held`): reuse for lock-state and command-wrapping unit tests.

## Blast radius

- `build.py`: `_INTEGRATION_CMD`, `_BROWSER_CMD`, `_test_tier_step`, `_plan`, `_run_plan`, `_run_step`, `_run_nextest`, `_checkout_lock`, `_run_command`, `Ctx`, `REGISTRY["clippy"].help`.
- Existing unit tests that assert exact command strings, `cmd.split(" ")[2]`, or `clippy` step order:
  - `scripts/tests/test_build_cli.py` (`:451–452`, `:527`, `:531`, `NarrowClippyStepTests` at `:598`).
  - `scripts/tests/test_build_cli_gate.py` (`test_gate_splits_browser_from_integration` at `:63`).
  - `scripts/tests/test_build_cli_locks.py` (`:77`, `:85`, `:144` — `nice -n 10` shifts token indices on compile commands).
  - `scripts/tests/test_build_cli_summary.py` (`:184`, `:199` — `_run_command("cargo check", {})` echo and subprocess args).
- `ENVIRONMENT.md`: document `CHRONICLER_COMPILE_NICE` and compile `nice`.

## Failure modes

- **Self-deadlock on nested `checkout_lock.hold()`:** `scripts/checkout_lock.py` opens a new fd and calls `flock(LOCK_EX)` with no reentrancy guard, so calling it twice in one process deadlocks. Handled by tracking the carried checkout lock on `Ctx` and skipping re-acquisition in `_checkout_lock`.
- **Lock leak when `clippy` fails or raises:** handled by closing the carried lock `ExitStack` in `_run_plan`'s `finally:` block so `build` slot and checkout lock always unwind in reverse order.
- **Lock-order inversion (`build` before `checkout`):** prevented because the carried hold always acquires checkout lock first and `build` slot second; `_run_nextest` releases only the `build` slot after compilation, keeping the checkout lock until `guardrails` tests finish.
- **Missing `nice` binary or non-POSIX platform:** fail open — check `os.name == "posix"` and `shutil.which("nice")`, running the command unprefixed when absent.
- **Invalid or negative `CHRONICLER_COMPILE_NICE` (e.g. `"abc"`, `"-5"`, `"99"`):** negative values fail as non-root (`nice` exit 125). Handled by falling back to `10` on parse error or negative values, clamping `> 19` to `19`, and treating `0` as disabled.
- **Future `[[test]]` binary silently dropped from `integration`:** prevented by the new unit test checking `Cargo.toml` `[[test]]` entries against `build.py`'s tier target lists.
- **`--include-llm` silently dropping `tests/llm/`:** prevented by appending `--test llm` in `_test_tier_step` and asserting it in `test_build_cli_gate.py`.

## Not in scope

- Sharing the `build` slot with browser runs (Option D) or `-j 2` compile throttling.
- Nicing `scripts/mutation.py`, the `sccache` daemon, `cargo llvm-cov nextest`, `build.py run`'s exec'd server, or test execution (`cargo nextest run`, `py-tests`).
- Holding the `build` slot across `clippy` → `guardrails` in the **full gate** (eight Python/doc/Vale/duplicates steps sit between them).
- Refactoring slow `py-tests` suites that involve design trade-offs (record the timing breakdown under `## Answer` for a follow-up ticket).

## Context

- Read `build.py`, `scripts/checkout_lock.py`, `scripts/machine_slot.py`, `scripts/nextest_reuse.py`, `ENVIRONMENT.md`, and [integration and browser test review, 2026-12-13](../../../wiki/test-suite-review-2026-12-13.md).
- Verified on this container on 2026-12-13: even with `/proc/sys/kernel/sched_autogroup_enabled = 1` and separate sessions per `pi` bash call, the container's non-root host cgroup bypasses autogrouping, so per-process `nice` works across checkouts (98.1% vs 1.9% on 1 contended CPU at `nice 19`), and incremental `-C incremental` `rustc` invocations inherit `nice` through the `sccache` client.
- Every build/test verification goes through `python build.py` with output redirected to `tmp/` per `AGENTS.md`.
- Run `/simple-after-plan` when the build finishes before reporting done.

## Done when

- `python build.py integration` builds only `lib`, `http`, `storage`, and `bootstrap` (verified from the real build log / `binaries-metadata.json`), `--include-llm` includes `--test llm`, a Python unit test checks `Cargo.toml`'s `[[test]]` list against `build.py`, and `python build.py browser` builds only `browser` (plus the engine binary for `CARGO_BIN_EXE_chronicler_engine`) and passes.
- `python build.py clippy` runs `test-structure` before `clippy`, holds the checkout lock and `build` slot once (in lock order) across `clippy` and `guardrails` compilation, and logs `Test run outside the build slot` when `guardrails` executes tests — covered by both unit tests in `test_build_cli_locks.py` and a real `python build.py clippy` log.
- Pure compile commands execute with `nice -n 10` by default on POSIX (overridable via `CHRONICLER_COMPILE_NICE`, `0` disables, invalid/negative values fail open safely), test execution and `cargo llvm-cov nextest` stay unprefixed, unit tests cover wrapping and edge cases, real build logs show `$ nice -n 10 cargo ...` on compiles and no `nice` on `cargo nextest run`, and `ENVIRONMENT.md` documents it.
- `py-tests` per-module / per-test timing breakdown (and any trivial, risk-free speedup) is recorded under `## Answer`, along with before/after verification logs.
- `python build.py py-tests`, `python build.py --no-browser`, and `python build.py browser` (or full gate) pass.
