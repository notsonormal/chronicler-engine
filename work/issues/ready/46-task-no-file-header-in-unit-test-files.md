# A unit-test file carries no `//!` header, and a guardrail fails one that does

Source: the owner, 2026-11-29. It also absorbs [issue 25](../pending/25-bug-two-doc-rules-disagree-about-a-test-file-anchor.md), whose two defects sit in the same rule.

## Why

The header rule of the files is unclear for the unit-test files (`src/**/*_tests.rs`). The owner's intent: every production file in `src/` has the two `//!` lines at its top, and a unit-test file has none.

The reason, in the owner's words of 2026-11-29: the Structure section of `AGENTS.md` is the place to find a production file without a grep. The summary line of each file says what the file is for, which the file name alone does not. A unit-test file needs no entry there: its name puts it beside its source file, so a reader already knows where it is and what it tests. A summary line in it is therefore of no value.

What the project says today (known, at `5202a557` plus the uncommitted issue 45 work):

- `CODING_STANDARDS.md` ("Code comments") lists the two `//!` lines for every file in `src/`, "excluding `*_tests.rs` unit tests". It does not say whether a unit-test file may have them.
- The "Doc standards" guardrail (`check_doc_standards`, `tests/infrastructure/guardrails/structure.rs`) fails a `[DOC: …]` anchor in a test file. Its message then says: "Test files must use a plain `//! <summary>` line only." So the guardrail itself tells the writer to add a summary.
- The result: 47 of the 92 unit-test files in `src/` start with a `//!` line, and 45 do not.
- The structure index (`scripts/generate_structure_index.py`) leaves `*_tests.rs` out, so these lines feed nothing.

The lesson: a standard that only says "excluded" leaves the question open, and the guardrail message filled the gap the wrong way. A rule should state what is forbidden as plainly as what is required, and its error message must say the same as the standard.

## What to build

1. **The standard.** In `CODING_STANDARDS.md` ("Code comments"), say plainly that a unit-test file (`src/**/*_tests.rs`) starts with no `//!` line, and give the reason above in one or two sentences: the summary line exists for the Structure index of production files, and a unit-test file is found by its source file. A file under `tests/` keeps its one-line `//! <summary>` header, because `tests/AGENTS.md` is generated from it. Check the other docs that state the header rule (`docs/diataxis/reference/coding_standards/`, `docs/agents/`, the skills under `.agents/skills/`) and make them say the same.
2. **The guardrail.** In `check_doc_standards`, a unit-test file in `src/` whose first non-blank line starts with `//!` is an error. The message names the file, says unit-test files carry no `//!` header, and says a needed note can be a plain `//` comment that gives a reason. Fix the message for files under `tests/` so it no longer speaks for unit-test files. Add the detection test in `structure_tests.rs`: one `//!` summary in a `*_tests.rs` file fails, one with no header passes.
3. **The 47 files.** Remove the `//!` lines at the top of each unit-test file. Where the text is a reason a reader needs (for example the "SCOPE GUARD" note of `src/application/ports/text_checker_tests.rs`), keep it as a plain `//` comment. Drop a line that only restates the file name, such as "Tests for `PromptPresetService`."
4. **Issue 25, part 1.** `test_module_header` (`structure.rs`) parses a `[DOC: …]` anchor off the first line of a file under `tests/`. The anchor check above it already fails such a file, so that branch can never run. Delete the branch, so one rule owns the anchor question.
5. **Issue 25, part 2.** `is_module_doc_exempt` (`structure.rs`) matches by substring, so `src/domain/mylib.rs` is exempt because it contains `lib.rs`. Compare exact paths (`lib.rs`, `main.rs`) and a path prefix (`test_support/`). Add a test that `src/domain/mylib.rs` is not exempt.

Then move issue 25 to `closed/` with `python scripts/move_issue.py 25 closed`, with a comment that names this issue.

## Checks

- Before the change: a probe `//! summary` at the top of one unit-test file passes `python build.py guardrails`. After: it fails with the new message.
- `python build.py guardrails` and `python build.py clippy` pass, then `python build.py --no-browser`.
- `python build.py structure` (or the full gate) shows that the structure block of `AGENTS.md` does not change. Unit-test files are not in it.

## Not in scope

- The header rule of production files and of `src/test_support/`.
- The `//!` header of files under `tests/`.
- Any comment inside a test body.

Do not commit.
