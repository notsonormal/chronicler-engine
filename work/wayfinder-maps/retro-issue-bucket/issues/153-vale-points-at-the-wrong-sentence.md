# Vale points at the wrong sentence, so an agent bisects the file to find a long one

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The Vale step reports a sentence-length error at a line and column that can belong to the sentence before the long one. Must `scripts/vale_lint.py` print the sentence it flags?

## Context

Source: `/retro` 2026-12-08, the coordinator session of issue 68 (`01a25333`, branch `browser-slot`) and its subagent sessions (strong-implementer `01a25334`, comment fixer `01a25356-09ca`, code-review fixer `01a2535d`).

- **known** The issue 68 gate failed with `ENVIRONMENT.md:46:26 error STE 6.3: this sentence has more than 25 words`. Column 26 of line 46 was inside the previous sentence; the 27-word sentence began at line 50.
- **known** The strong-implementer spent 10 tool calls and about 50 s bisecting with `sed -n 42,{n}p` and scratch `tmp/v.md` files. Twice it trusted `grep -c error`, which also counted the "0 errors" summary line.
- **inferred** Vale reports where the sentence token starts, and the start of a sentence that follows a list item or a wrapped code span can land on the line before.
- **known** `scripts/vale_lint.py` prints Vale's text report as it is (`print_text_report`).

## Options to decide

- **A.** `vale_lint.py` reads Vale's JSON output and prints, under each `SentenceLength` or `Semicolon` error, the flagged text (Vale's `Match`, or the line span) with its word count.
- **B.** The Failures block of `build.py` prints the flagged text for a Vale error.
- **C.** Nothing: the cost is under a minute per case.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.
