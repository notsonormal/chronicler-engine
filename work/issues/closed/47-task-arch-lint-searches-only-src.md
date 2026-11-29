# The arch-lint test searches only `src/`, not the whole checkout

Source: the owner, 2026-11-29, after [issue 45](../closed/45-task-apply-the-guardrail-value-audit.md) left the guardrails step at about 13 s.

## Why

The test `arch_lint_check` (`tests/infrastructure/architecture.rs`, one line: `arch_lint::check!();`) takes 7–11 s. It alone sets the time of the guardrails step, which `python build.py clippy` runs since issue 45. All other 249 guardrail tests together take about 21 s of CPU time, and they finish on 4 cores while arch-lint still runs (measured 2026-11-29, `target/nextest/default/junit.xml`).

Its real work is small: 15 layer rules on about 330 files. The time goes to the search for files (inferred from the code of arch-lint 0.4.3, measure it first):

- `Analyzer::discover_files` (`arch-lint-core-0.4.3/src/analyzer.rs`) globs `<root>/**/*.rs` and drops excluded paths only afterwards. `discover_cargo_files` does the same for `Cargo.toml`.
- The issue 45 implementer reports that the test ignores `analyzer.root = "./src"` of `arch-lint.toml` and globs the whole checkout. The checkout held `target/` (14 GB) and `tmp/` (9.3 GB, with whole worktrees and their build output) on 2026-11-29.

## What to build

1. Measure: the time of `arch_lint_check` alone, and the number of paths its glob visits. Find out why `analyzer.root` does not take effect: the `check!` macro (`arch-lint-macros-0.4.3/src/lib.rs`), the working directory nextest gives the test, or the builder.
2. Make the test search only `src/`. Prefer, in this order:
   - a setting of `arch-lint.toml` or an argument of `check!` that the crate already supports;
   - replacing the one-line macro with a short test that builds the `Analyzer` itself with `.root(<manifest dir>/src)`, the same config and the same failure output.
   Do not fork or patch the crate.
3. Before and after, a probe that breaks one layer rule must fail the test. Use the probe list of issue 45 (`tmp/probes45/`) if it still exists.
4. Update the `guardrails` and `clippy` rows of the Development Loop table in `AGENTS.md` and the wiki page `work/wiki/guardrail-step-cost.md` with the new times, from your own runs.

## Checks

- `arch_lint_check` takes under 2 s alone (target, not measured).
- `python build.py guardrails`, `python build.py clippy`, then `python build.py --no-browser` pass.

## Not in scope

- The rules of `arch-lint.toml`.
- Moving `target/` or the worktrees: [issue 48](../ready/48-task-build-output-and-worktrees-outside-the-checkout.md).

Do not commit.

## Closing comment (2026-11-29)

Built. `arch_lint_check` now searches only `src/`. The check "under 2 s alone" holds: 0.9–1.0 s (3 runs, was 2.5–7.6 s). The guardrails step did not get quicker (about 12 s before and after), so the premise of the issue was wrong: the test was not the floor. `guardrails_sweep_src` (9.3 s) is.

- Cause: `run_check` of arch-lint 0.4.3 (`runner.rs`) calls `Analyzer::builder().root(<project root>)`. An explicit `.root()` wins over `config.analyzer.root`, so the `./src` of `arch-lint.toml` was never used. `check!()` has no argument for the root (only `preset`, `config`, `fail_on`).
- Change: `tests/infrastructure/architecture.rs` builds the `Analyzer` itself with the root `src/`, the same config, the same preset rules, the same declarative rules and the same `format_test_report` failure. New dev-dependency `toml = "0.8"` (already in `Cargo.lock`).
- A catch: with the root `src/`, the crate computes the path of a file as `domain/model/x.rs`, while the import side resolves `crate::domain::x` to `src/domain/x.rs` (hard-coded in `resolve_target_scopes`). A scope pattern must match both forms. The test adds the form without `src/` to each pattern at load time. `arch-lint.toml` is unchanged. The test also asserts `analyzer.root == ./src` and that at least one file was checked, so a wrong root cannot pass silently.
- Probes (`tmp/probes47/probe.py`, 7 files, one per layer-rule family: model→server, model→storage, agent-edge→storage, application→server, server→storage, storage→application, driven-llm→text-check): all 7 fail the test before (`check!()`) and after. Output: `tmp/probes47/before.txt`, `tmp/probes47/after.txt`.
- The `guardrails` row of `AGENTS.md` and `work/wiki/guardrail-step-cost.md` carry the measured times. The `clippy` row is unchanged: two warm runs with no Rust change took 14.1 and 14.8 s in total, which does not compare with its median of 39 s.

- 2026-11-29 (chief of staff): step 1 asked for the number of paths the glob visits. It was not counted: reading the crate source found the cause first (`run_check` passes the project root to `.root()`). The checkout held about 94,000 entries and `src/` about 400 at the time.
- 2026-11-29 (chief of staff): the new check that at least one file was checked fails in a worktree under `tmp/`, because the exclude `**/tmp/**` matches the absolute path. With `check!()` such a run passed silently. Issue 48 moves worktrees out of `tmp/`, which removes the case.
