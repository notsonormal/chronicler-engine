# Map: Comment audit

Labels: wayfinder:map
Status: open

## Destination

A decided set of changes to the comment rules: the `## Code comments` section of `CODING_STANDARDS.md`, the guardrails that force a comment, the `chronicler-comment-fixer` skill, and a decision on each backward-compatibility path that a comment defends. The map ends when nothing is left to decide. The edits and the repo-wide cleanup run after it as normal work.

## Notes

- **Origin (owner, 2026-11-21).** The November comment audit: [report](assets/REPORT.md), with one labelled row per comment block in [comment-audit.tsv](assets/comment-audit.tsv). The full working files are in `~/.local/share/chronicler-evidence/comment-audit/comment-audit-Nov/`, outside the checkout.
- **What the audit found (known).** 3,454 comment blocks. 2 are Stale, 2 are Excuse and 173 are Tautology. 840 are labelled Decision Record, but a sample shows that about 550–600 of those are real. The rest are machine-read tags (`SCENARIO`, `CASE`), module summaries, test-intent notes and behaviour docs.
- **Main finding (inferred).** The rules cause most of the tautologies. The enum-variant doc guardrail (`check_enum_variant_docs`) and the module-summary rule each force a comment where the code already says enough.
- **Plan only, with one exception (owner, charting).** Every ticket decides, except [Fix the four bad comments](issues/01-task-fix-the-four-bad-comments.md). That ticket does the work, because the fixes need no decision.
- **Backward compatibility is in scope (owner, charting).** `CODING_STANDARDS.md` says "Do not preserve backward compatibility unless the user asks for it". About ten comments defend code that does exactly that. This map decides each case.
- **The outside check (owner, charting).** There are two checks, both in [Check the decided rules](issues/08-task-check-the-decided-rules.md):
  1. Two fresh agents apply the decided rules to the same random sample of 60 comments. The rules pass when the two agents agree on at least 90 % of them.
  2. The owner reviews a before-and-after diff of 3 dense files.
- **Rules of judgement.** Label known, inferred or guessed. The comment-fixer skill's KEEP test is the current rule. A ticket may change it, but must not ignore it.
- **Skills.** `/grilling`, `/domain-modeling`, `/chronicler-comment-fixer` (read it, do not run it on the repo), `/codebase-design`.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- **Closed on 2026-12-23 (owner), from the retro of 2026-12-22.** Already fixed or settled: [02](issues/02-grill-how-strict-is-the-target.md); only in the Rust version, which the Go port replaces: [01](issues/01-task-fix-the-four-bad-comments.md), [05](issues/05-grill-enum-variant-doc-guardrail.md), [06](issues/06-grill-what-a-module-summary-says.md), [08](issues/08-task-check-the-decided-rules.md). Each ticket's Answer has the reason.

## Not yet specified

- **The final wording of `## Code comments`.** This depends on [Decide how strict the comment target is](issues/02-grill-how-strict-is-the-target.md) and on the guardrail decisions.
- **Python function docstrings and tool-config comments.** The audit found 35 tautological function docstrings in `scripts/` and 13 comments in the `*.toml` config files that restate the setting. Probably settled by the strictness decision, perhaps as a short rule of its own.
- **Test-intent comments.** There are 475 of them, mostly in the browser tests, and some are decision records in disguise. Is the KEEP test enough for them, or do they need their own rule?
- **One home for the rules.** The rules sit in both `CODING_STANDARDS.md` and the comment-fixer skill, and the skill must not restate the standard. Decide which text owns which rule once the rules are known.
  - *Candidate split (2026-12-12):* `chronicler-comment-fixer/SKILL.md` mixes ~80 lines of comment policy (KEEP test, negative framing, terse rewrites, reshape-over-comment, carve-outs, worked examples) with ~70 lines of cleanup procedure (`comment_finder.py`, clippy verify, report format). A short summary alone in `CODING_STANDARDS.md` drops the parts that actually set the bar, while dumping all 80 lines into `CODING_STANDARDS.md` bloats it. Split policy from procedure: move the full comment policy to a standalone reference doc beside `integration_test_standards.md` (for example `docs/diataxis/reference/coding_standards/comment_standards.md`), keep a short summary + pointer in `CODING_STANDARDS.md`, keep `chronicler-comment-fixer/SKILL.md` as procedure pointing to that doc, and point `/code-review` (Standards reviewer) and `simple-after-plan` at the same doc. Caveat from the 2026-12-04 agent-text audit: coding agents do not always follow links out of `CODING_STANDARDS.md` on their own, so this reduces excess comments at write time and aligns reviewers/lead, while the fixer remains the backstop.

## Out of scope

- **Running the repo-wide cleanup.** It runs after the map ends, as normal work with the decided rules.
