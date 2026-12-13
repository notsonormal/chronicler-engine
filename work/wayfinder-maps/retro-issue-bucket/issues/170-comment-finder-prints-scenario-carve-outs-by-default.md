# Comment finder prints `SCENARIO:` carve-outs by default, overflowing read limits on test branches

Type: grilling (HITL)
Status: open

## Question

Should `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py` skip machine-enforced `SCENARIO:` tag lines (reporting `Skipped SCENARIO: N` in its header) instead of printing hundreds of untouchable tag lines?

## Context

- **Source:** Retro of `test-suite-lean` tickets 04 and 05 (`T04 Comment Fixer` and `T05 Comment Fixer`, 2026-12-13).
- On `test-suite-lean/04-batch-tier-2-runners`, `comment_finder.py --branch main` returned 459 lines (`48,764` bytes), hitting the 46,080-byte file-read cap; 210 of those 459 lines (46 %) were `SCENARIO:` carve-out tags, forcing an ad-hoc Python filter script.
- On `test-suite-lean/05-remove-settings-test-guard`, `comment_finder.py --branch main` returned 176 lines (152 of which were `SCENARIO:` tags), prompting two ad-hoc `grep -v "SCENARIO:"` pipes.
- Printing `Skipped SCENARIO: N` in the header (or providing a `--skip-scenarios` / default filter) keeps Step 3 (`Verify`) drop counts accurate while keeping the output compact.
