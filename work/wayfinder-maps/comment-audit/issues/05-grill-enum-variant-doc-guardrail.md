# Decide the future of the enum-variant doc guardrail

Type: grilling (HITL)
Status: resolved
Blocked by: 02

## Question

What happens to `check_enum_variant_docs` (`tests/infrastructure/guardrails/enums.rs`), which requires a `///` on every enum variant unless the enum carries `/// [TRIVIAL_ENUM]`?

## Context

- **It is the largest single source of tautologies.** The audit found 42 variant docs that restate the variant name, for example "The Character was not among the Characters present and now is." on `Entered` ([report](../assets/REPORT.md), Tautology pattern 1).
- **The guardrail and the KEEP test conflict.** The comment-fixer skill says that a doc which restates the name is slop. The guardrail cannot tell a restatement from a real doc, so it forces one either way.
- **Options to weigh:**
  - drop the guardrail
  - make `[TRIVIAL_ENUM]` the default, so a doc is opt-in
  - keep the rule only for some layers, such as `domain/model/`
  - keep it as it is
- **Apply the bar** from [Decide how strict the comment target is](02-grill-how-strict-is-the-target.md).
- **Count first.** Find how many enums each option affects. That is a fact to look up, not a question for the owner.

## Done when

The answer gives the guardrail's new rule, or its removal, and what happens to the existing variant docs and `[TRIVIAL_ENUM]` markers.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. A Rust guardrail with no Go form. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-rest.md`.
