# A passing test prints a work-record violation, and agents report it as a real problem

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`python build.py py-tests` passes, but its output holds the line `work/wiki/page.md:1: BROKEN_RECORD_LINK: nowhere.md` and `1 work-record violation(s).` Agents read it as a fault in the checkout. Should the test keep the validator's output to itself?

## Context

Source: `/retro` 2026-12-12 of prompt-evals ticket 07, coordinator session `01a25c6f`.

- **known** The line comes from `MainTests.test_exit_code_follows_the_violations` in `scripts/tests/test_validate_work_records.py:254-260`. It writes `work/wiki/page.md` with a broken link into a temporary folder and calls `validate_work_records.main`, which prints each violation (`scripts/validate_work_records.py:284-287`). The test asserts only the exit code.
- **known** Two agents in one session reported the line as an environment problem: the comment pass (`a9`) wrote that "the checker is reading the main checkout's work records", and the fix agent (`a13`) reported "the known main-checkout line". Neither is true. The coordinator had to find the source.
- **known** It is not the only one. The same passing run prints `FAIL: ctx` and `Asset not found: 'data/images/gone.png'` from another test (log of 2026-12-12 11:16, `main` at `dbd186d0`). Option A then applies to each test that prints a failure it expects.
- **inferred** Each agent that runs the Python tests can pay the same cost, and a real work-record failure can hide among lines that agents have learned to ignore.

## Options to decide

- **A.** The test sends the output of `main` to a buffer (`contextlib.redirect_stdout`) and asserts that the buffer names the violation. The output goes, and the test gets stronger.
- **B.** `main` takes an output stream, and the test passes a buffer.
- **C.** Nothing.

Recommended: A, a one-file edit.

## Recurrence (2026-12-13, session `01a26f72`)

- **known** `python build.py py-tests` printed `work/wiki/page.md:1: BROKEN_RECORD_LINK: nowhere.md` and `1 work-record violation(s).` during a passing run, and the coordinator recorded it in session notes as a pre-existing work-record violation until reading this ticket revealed it came from `test_validate_work_records.py`.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.
