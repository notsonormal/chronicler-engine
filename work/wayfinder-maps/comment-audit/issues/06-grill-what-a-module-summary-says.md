# Decide what a module summary must say

Type: grilling (HITL)
Status: resolved
Blocked by: 02

## Question

What must line 2 of a `src/` file (`//! Human-readable summary`) say, and which files need one?

## Context

- **`CODING_STANDARDS.md` requires the line**, and `scripts/generate_structure_index.py` puts it in the Structure section of `AGENTS.md`.
- **Half of the summaries restate the path.** 206 of the 409 Rust summaries have 8 words or fewer, for example "LLM request building" on `request.rs`. Newer files state a contract instead, for example "The dock record reads: the offered set and the Options failure of one Game" ([report](../assets/REPORT.md), Tautology pattern 5).
- **Weigh these points:**
  - what a reader of the Structure index needs
  - whether a `mod.rs` may keep a short form
  - whether a check can enforce the rule, or only review
  - whether Python module docstrings (`scripts/check_python_docstrings.py`) follow the same rule
- **Apply the bar** from [Decide how strict the comment target is](02-grill-how-strict-is-the-target.md).

## Done when

The answer gives the rule for line 2, with good and bad examples, the files it covers, and how it is checked.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. It fed a generated index in `AGENTS.md` that is gone. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-rest.md`.
