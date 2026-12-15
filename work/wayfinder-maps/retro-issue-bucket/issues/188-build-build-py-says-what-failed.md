# Build: `build.py` says what failed, and `clippy` runs Vale

Type: build (AFK)
Status: open
Blocked by: —

## Question

Build the fixes the owner chose on 2026-12-15 (see [the 2026-12-15 audit](../audit-2026-12-15.md), group a) for these tickets: [Vale runs only in the gate](108-vale-runs-only-in-the-gate.md), [Vale points at the wrong sentence](153-vale-points-at-the-wrong-sentence.md), [a passing test prints a work-record violation](163-a-passing-test-prints-a-work-record-violation.md), [a passing Python test prints an error line](123-passing-test-prints-error-into-gate-log.md), [`test-pattern` hides why no test ran](175-test-pattern-hides-why-no-test-ran.md), [a step run stops at the first failure silently](119-step-run-stops-at-first-failure-silently.md) and [repeat a test until it fails](87-repeat-a-test-until-it-fails.md). Each source ticket holds its evidence; re-check it against the tree before you change code.

## Done when

1. **Vale in `clippy`.** `python build.py clippy` runs the `vale` step (`scripts/vale_lint.py --quiet`, under 1 s) after the fmt check. The full gate still runs Vale once, not twice. The `AGENTS.md` Development loop line that lists what `clippy` runs names Vale.
2. **Vale names the sentence.** A Vale error in the Failures block shows the flagged text (Vale's `Match`, for example through `--output=JSON`) with its file and line, not only the rule message.
3. **Quiet passing Python tests.** A passing `python build.py py-tests` prints no validator violation, `argparse` error, `FAIL:` or `Asset not found` line. Each test that provokes one on purpose captures it (`contextlib.redirect_stdout` / `redirect_stderr`, as other test files in `scripts/tests/` already do), and may assert on the captured text. Known sources: `test_validate_work_records.py` (`BROKEN_RECORD_LINK`), `test_validate_data.py` (`FAIL: ctx`, `gone.png`), `test_validate_docs.py` (`argparse` errors). Run `python -m unittest discover scripts/tests` and grep its output for others.
4. **Python failures are listed.** When `py-tests` fails, the Failures block lists the unittest `FAIL:` and `ERROR:` lines (test ids) before the raw tail.
5. **No-test runs say why.** When a nextest step fails and no test failed (for example `error: no tests to run`), the Failures block shows nextest's `error:` line.
6. **"Not run" says how.** The `N not run` count of a step run that stopped at the first failure adds `(add --no-fail-fast to run them)`.
7. **`--repeat N`.** `python build.py test-pattern "<p>" --test-target <t> --repeat N` runs the matching tests N times through nextest (`--stress-count N` if the installed nextest has it; check `cargo nextest run --help`), stops at the first failure or timeout, and prints how many of N runs passed. If nextest cannot do it, stop and report before you write a loop.
8. Each behaviour above has a test in `scripts/tests/` that fails on the old code.
