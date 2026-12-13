# A guardrail marked as a warning still fails the build, and one marked as a warning is never enforced

Source: the guardrail audit of 2026-11-28, re-verified at HEAD `e42069cf`

## The defect

The guardrail suite has two severity systems, and in both of them the severity does not change what happens.

**The custom suite ignores severity.** `assert_violations` (`tests/infrastructure/guardrails/mod.rs:154-172`) panics on any non-empty list. It never looks at `Violation::severity`. There are 16 `Violation::warn(` call sites: 12 in `structure.rs`, 3 in `style.rs`, 1 in `nesting.rs`. Every one of them fails the build exactly as an error does, while the rule message and `docs/diataxis/reference/coding_standards/guardrails.md` say "Warns when…".

**arch-lint drops the other half.** `arch-lint.toml:9` sets `fail_on = "error"`, and `[rules.require-doc-comments]` (`:40-42`) sets `severity = "warning"`. The rule therefore never fails anything. A run over the tree today reported `1 error(s), 148 warning(s), 0 info(s) in 238 file(s)` and passed. So 148 doc-comment findings are computed on every guardrail run and then thrown away.

## Impact

A reader of `guardrails.md` gets the wrong contract in both directions. The rules they are told only warn stop their work. The rule that produces 148 findings never stops anything. The cost is small. The problem is that the document a person reads to know what the gate does is wrong.

## Done when

- `assert_violations` either filters on `Severity::Warning` or the message text and `guardrails.md` say "fails".
- `require-doc-comments` either fails something or is deleted.
- A test proves the chosen behaviour: one warning-only violation passes, one error violation fails.

## Answer

Closed by [simplify ticket 09](../../wayfinder-maps/simplify/issues/09-task-speed-up-and-shrink-guardrails.md) (merge `99d126c3`) and [issue 45](45-task-apply-the-guardrail-value-audit.md). Every guardrail violation fails the build through `Violation::new`, `guardrails.md` states that contract, and `assert_violations_fails_on_a_violation` covers it.
