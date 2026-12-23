# Decide how strict the comment target is

Type: grilling (HITL)
Status: resolved
Blocked by: none

## Question

Which comments does the repo keep? Choose the bar that every other rule ticket applies.

## Context

- **Option A, strict.** The comment-fixer KEEP test applies everywhere. Delete by default, and remove the guardrails that force a comment.
- **Option B, moderate.** Keep the machine-read tags and the module summaries. Every other kept comment must state a contract or a reason.
- **Other options.** The owner may name one.
- **Evidence.** The [report](../assets/REPORT.md): totals, the Tautology patterns, and the hand sample of Decision Records (about 8 of 25 were weaker than their label). Use [comment-audit.tsv](../assets/comment-audit.tsv) to show real examples of each class.
- **Decide explicitly** what happens to these classes, which the audit labelled "Other": contract docs (590), test-intent notes (475) and module summaries (477). The strictness decision is mostly about them.
- **Read first:** `CODING_STANDARDS.md` `## Code comments`, and `.agents/skills/chronicler-comment-fixer/SKILL.md`.

## Done when

The answer gives the bar in one paragraph, and a keep or delete verdict with one example for each comment class in the report.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The Go standards state the bar in two sentences. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-rest.md`.
