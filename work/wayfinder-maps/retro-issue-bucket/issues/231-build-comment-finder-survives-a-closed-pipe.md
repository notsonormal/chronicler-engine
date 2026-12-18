# `comment_finder.py` prints a traceback when its output pipe closes

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `comment_finder.py` exit quietly when the reader of its output closes the pipe, such as `| head`?

## Context

Source: `/retro` 2026-12-18 of the issue 100 session (main checkout session `01a28511-…`).

- **known** `python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --branch main | head -3` ended in a 10-line `BrokenPipeError` traceback from `print_results` (`comment_finder.py:411`). The traceback cost tokens and hid nothing useful.
- **inferred** Agents often page a long output with `head`. The fix is the usual one for a Python CLI: catch `BrokenPipeError` around the output, or reset `SIGPIPE` to its default.

## Done when

1. `comment_finder.py --all | head -1` prints one line and no traceback.
2. A test in `scripts/tests/` or the skill's own tests covers it.
3. The Python tests pass.
