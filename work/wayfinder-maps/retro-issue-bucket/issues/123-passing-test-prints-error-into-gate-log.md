# A passing Python test prints an error line into every gate log

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Must `test_validate_docs.py` silence the `argparse` error it provokes on purpose?

## Context

Source: `/retro` 2026-11-13, the long-term-memory-and-state session `01a1cc56` (base story memory, ticket 14, and its `/simple-after-plan` pass), with the build session `a09ca82b`.

- **known** Every gate log holds "python -m unittest: error: unrecognized arguments: --no-anchors" from a passing test (`scripts/tests/test_validate_docs.py:414-415`). An agent's search of the log for a failure landed there first.

## Options to decide

- **A.** Wrap the call in `contextlib.redirect_stderr`.
- **B.** Nothing.

## Recurrence (2026-11-29, unclebob ticket 22, implementer session `7634d3a3`)

- **known** A failed `py-tests` step showed `work/wiki/page.md:1: BROKEN_RECORD_LINK` in its `--- Failures ---` block. That line was the print of a passing test. The real cause, `FAIL: test_full_gate_has_21_steps…`, was 60 lines earlier in the log. It cost the agent two calls.
- **inferred** `_print_failures` in `build.py` prints the raw tail of a failed plain step. A fix there (show the `FAIL:` and `ERROR:` lines of a unittest run first) helps every Python failure, not only this test's print.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.
