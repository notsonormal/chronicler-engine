# Build: `build.py` says what failed, and `clippy` runs Vale

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the fixes the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group a) for tickets 108, 153, 163, 123, 175, 119 and 87. The source tickets held the evidence; each was re-checked against the tree before the change.

## Done when

1. **Vale in `clippy`.** `python build.py clippy` runs the `vale` step (`scripts/vale_lint.py --quiet`, under 1 s) after the fmt check. The full gate still runs Vale once, not twice. The `AGENTS.md` Development loop line that lists what `clippy` runs names Vale.
2. **Vale names the sentence.** A Vale error in the Failures block shows the flagged text (Vale's `Match`, for example through `--output=JSON`) with its file and line, not only the rule message.
3. **Quiet passing Python tests.** A passing `python build.py py-tests` prints no validator violation, `argparse` error, `FAIL:` or `Asset not found` line. Each test that provokes one on purpose captures it (`contextlib.redirect_stdout` / `redirect_stderr`, as other test files in `scripts/tests/` already do), and may assert on the captured text. Known sources: `test_validate_work_records.py` (`BROKEN_RECORD_LINK`), `test_validate_data.py` (`FAIL: ctx`, `gone.png`), `test_validate_docs.py` (`argparse` errors). Run `python -m unittest discover scripts/tests` and grep its output for others.
4. **Python failures are listed.** When `py-tests` fails, the Failures block lists the unittest `FAIL:` and `ERROR:` lines (test ids) before the raw tail.
5. **No-test runs say why.** When a nextest step fails and no test failed (for example `error: no tests to run`), the Failures block shows nextest's `error:` line.
6. **"Not run" says how.** The `N not run` count of a step run that stopped at the first failure adds `(add --no-fail-fast to run them)`.
7. **`--repeat N`.** `python build.py test-pattern "<p>" --test-target <t> --repeat N` runs the matching tests N times through nextest (`--stress-count N` if the installed nextest has it; check `cargo nextest run --help`), stops at the first failure or timeout, and prints how many of N runs passed. If nextest cannot do it, stop and report before you write a loop.
8. Each behaviour above has a test in `scripts/tests/` that fails on the old code.

## Answer

Landed on branch `retro-fixes-1215/slice-a`:

1. **Vale in `clippy`**: `build.py` adds `_spec_step("vale", args)` after the fmt check in the narrow clippy plan; the full gate still runs `vale` once. `AGENTS.md` names the Vale check on the `clippy` line and documents `--repeat N` on the `test-pattern` line. Tests: `NarrowClippyStepTests.test_clippy_runs_fmt_check_vale_and_test_structure_before_clippy_and_guardrails`, `test_the_full_gate_runs_vale_once`, `test_the_documented_clippy_line_names_the_vale_check`, `RegistryTests.test_clippy_help_names_the_vale_check`.
2. **Vale names the sentence**: `scripts/vale_lint.py` always reads Vale JSON and renders the text report with a `match:` line under each error; `scripts/build_report.py` keeps that text with the file and line in `vale_failure_lines`. Tests: `ValeFailureLinesTests.test_a_match_line_puts_the_flagged_text_with_the_file_and_line`, `test_a_long_rule_message_is_trimmed_to_keep_the_match`; `RunStepReadsOutputTests.test_a_failed_vale_step_shows_the_flagged_text_with_its_file_and_line`; `MainReportTests.test_quiet_run_asks_vale_for_json_and_prints_the_match`.
3. **Quiet passing Python tests**: `test_validate_work_records.py`, `test_validate_data.py`, `test_validate_docs.py` and `test_build_cli.py` capture expected output with `contextlib.redirect_*`; `scripts/tests/test_py_tests_quiet.py` guards the known-noisy modules. Full discovery plus grep has zero forbidden lines. The quiet test adds about 3 seconds to `py-tests` (standalone run 2.910 s; full-gate `py-tests` 46.07 s).
4. **Python failures are listed**: `build_report.unittest_failure_lines` extracts `FAIL:` and `ERROR:` lines and `build.py` prints them before the raw tail for `OUTPUT_UNITTEST`. Tests: `UnittestFailureLinesTests.test_fail_and_error_lines_are_kept_once_in_order`; `RunStepReadsOutputTests.test_a_failed_python_tests_step_lists_unittest_failures_before_the_tail`.
5. **No-test runs say why**: `build_report.nextest_error_lines` and the nextest failure branch in `build.py` show nextest's `error:` line when no test failed. Tests: `NextestErrorLinesTests.test_only_error_lines_are_kept`; `RunStepReadsOutputTests.test_a_failed_nextest_run_with_no_failed_test_keeps_its_error_line`.
6. **"Not run" says how**: `Counts.line` appends `(add --no-fail-fast to run them)`. Tests: `SummaryTests.test_cancelled_run_names_the_tests_it_never_reached`; `EpilogueTests.test_counts_print_between_the_step_table_and_the_banner`, `test_a_run_that_is_not_a_whole_tier_has_no_count_change`.
7. **`--repeat N`**: `build.py` passes `--stress-count N` for `test-pattern --repeat N`; installed nextest 0.9.146 supports it. `build_report.parse_stress_summary` reads nextest's stress summary and the epilogue prints `repeat: k of N runs passed`. Tests: `ParseArgsTests.test_test_pattern_repeat_is_parsed`, `test_repeat_below_one_is_rejected`; `RepeatTests.test_repeat_adds_stress_count_and_keeps_fail_fast`; `StressSummaryTests`; `RunStepReadsOutputTests.test_a_repeated_run_keeps_the_stress_summary`, `test_a_failed_repeat_keeps_the_failed_stress_summary`; `EpilogueTests.test_a_repeat_prints_its_passed_runs_in_the_epilogue`. A real repeat of `long_comment_runs` printed `repeat: 2 of 2 runs passed`.
8. **Old-code proof**: the changed tests copied into a detached `HEAD` worktree failed or errored (15 failures, 14 errors) across the new behaviour tests. The full gate including browser tests passed.

Source tickets 108, 153, 163, 123, 175, 119 and 87 were deleted after this build. The owner accepted that Vale's `Match` is one token for `SentenceLength`.
