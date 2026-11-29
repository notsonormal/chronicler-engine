# Audit the guardrails for value against cost

Source: the owner, 2026-11-29: "think about the slower guardrails, what value they are and whether they can be replaced with something else that would be quicker. The guardrails have been constantly added as we go, but we haven't done an audit of their value."

## Why

- The guardrails step takes 25–35 s. Most of it is repeated parsing, not the checks themselves ([the slow tests](../assets/44-guardrail-value-audit/slow-tests.md)).
- Because it is slow, `clippy` does not run it, and guardrail failures show only in the full gate ([retro-issue-bucket ticket 101](../../wayfinder-maps/retro-issue-bucket/issues/101-free-fn-guardrail-only-in-the-full-gate.md)).
- The audit of 2026-11-28 checked whether the guardrails fire correctly, not what they are worth: issues [24](../pending/24-bug-guardrail-severity-is-not-wired-to-behaviour.md), [25](../pending/25-bug-two-doc-rules-disagree-about-a-test-file-anchor.md), [26](../pending/26-chore-dead-entries-in-the-guardrail-registers.md) and [27](../pending/27-note-guardrail-audit-claims-that-did-not-hold.md).
- The "delete half" track of the ambition audit left the guardrail tier (about 8,200 lines, 309 tests) as an owner decision ([its report](../assets/ambition-audit-2026-11-28/02-delete-half/report.md), decision 2).

## Steps

1. A read-only audit writes `../assets/44-guardrail-value-audit/audit.md`: one row per guardrail with cost, catches, what it protects, and a cheaper replacement.
2. The owner decides keep, make quicker, replace or delete for each row.
3. One build ticket makes the kept guardrails quick (the fixes in the slow-tests note), and `clippy` may then run them. Ticket 101 closes on that.

## Decisions so far

- 2026-11-29, owner: delete arch-lint `require-doc-comments` (audit row A4). A rule that asks for more comments goes against the project, except for the two `//!` lines at the top of a file, which "Doc standards" (row G6) keeps. The rule came in with the first arch-lint setup, commit `c3894466` (2026-05-02), as a warning, so it never failed a build.
- 2026-11-29, owner: no flattening of the HTTP handler folders (decision 2 of the [delete-half report](../assets/ambition-audit-2026-11-28/02-delete-half/report.md), item C-flatten). The four rules that key on those folders stay: free fn location, form-field safety, the unit-test allowlist and the walker rows that name files. The form-field safety rule should key on what a struct is, not on the `/handlers/` folder, so a rename cannot turn it off without a sound.
- 2026-11-29, owner: apply the audit's recommendations for groups 1–4 (make quicker, delete, move, import ordering), and sort imports automatically in the fmt step. The build work is [issue 45](45-task-apply-the-guardrail-value-audit.md). Later on 2026-11-29 the owner deleted the import-ordering rule instead, because only nightly rustfmt sorts import groups (issue 45, Part 4).
