# The Failures block of a failed Vale step can show a warning and hide the error

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When the Vale step fails, the `--- Failures ---` block of `build.py` prints the last lines of the step's output. When a warning comes after the error, the block shows the warning and the summary line, not the error. Must the block show the lines that made the step fail?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a24b6a`, ticket-02 implementer `01a24bb3-5d04`, in the worktree `game-management`.

- **known** `logs/build_20261206_141733_1573914.log:1175-1181` (in that worktree): Vale printed the error `narrator_mode.md 31:26 error STE 6.3: this sentence has more than 25 words`, then the warning `reset.md 72:48 warning Past-tense deletion history is Sediment`, then `✖ 1 error, 1 warning`.
- **known** The Failures block of the same run (`:1206-1210`) showed only the `reset.md` warning and the `✖` line.
- **known** The implementer fixed `reset.md:72` ("no longer exists" became "is not in storage") and ran `--no-browser` again (26 s). It failed again on the `narrator_mode.md` error, which the block now showed. A third run passed.
- **known** `build.py:1455` `_print_failures` prints `r.tail` for a step that is not a nextest run. Decision 67 and 78 set it to the last 1–3 lines.

## Options to decide

- **A.** `scripts/vale_lint.py --quiet` prints the errors only (or the errors last), so the tail holds them.
- **B.** `_print_failures` takes, for a non-nextest step, the lines that contain `error` before it falls back to the tail.
- **C.** Nothing: the full log holds the error.
