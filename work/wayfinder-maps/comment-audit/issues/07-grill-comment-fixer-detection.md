# Decide the comment-fixer detection changes

Type: grilling (HITL)
Status: open
Blocked by: none

## Question

What must `chronicler-comment-fixer`'s `comment_finder.py` find that it misses today, and where does a stale-reference check live?

## Context

The audit found three gaps ([report](../assets/REPORT.md), "Gaps in the comment-fixer skill"):

1. **No `.toml` scan.** The only stale ticket reference (`Cargo.toml:68`) and 13 config tautologies are in `.toml` files.
2. **The change-word list catches the wrong things.**
   - It flags "no longer", which here usually describes runtime state ("a Message that is no longer the last one"): about 20 false hits.
   - It misses `old`, `legacy`, `ticket`, `TODO`, `previously`, `temporary` and `eventually`, which found the real problems.
3. **No stale-reference check.** The audit found both Stale comments and the dead exemption entries by checking that each backticked path or identifier in a comment still exists (`~/.local/share/chronicler-evidence/comment-audit/comment-audit-Nov/ref-check.tsv` shows the method). Decide where this check lives:
   - a finder flag
   - a guardrail that runs every build, like the existing `STALE_WORK_PATH` check in `scripts/validate_work_records.py`
   - both

Also decide: the file types and folders in scope, for example `.sh`, the harness code in `.pi/`, and `work/_closed/` HTML.

This ticket is about detection, not judgement. The keep or delete bar belongs to [Decide how strict the comment target is](02-grill-how-strict-is-the-target.md).

## Done when

The answer lists the finder changes and the new word list, and says where the stale-reference check lives, what it checks, and what it ignores (placeholders such as `foo.rs`, fixtures inside raw strings).
