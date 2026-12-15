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

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- `comment_finder.py --branch main` on `test-suite-lean/integration`: 70 files, 1,050 lines, 252 of them `SCENARIO:` tags. The parent and its sub-agents wrote `tmp/comments-before.txt` and `tmp/ctx.py` to filter them.

## Comments

- 2026-12-15: the owner chose a fix; [Build: the comment finder reads Python, spec tags and `.mjs` correctly](189-build-comment-finder-fixes.md) builds it.
