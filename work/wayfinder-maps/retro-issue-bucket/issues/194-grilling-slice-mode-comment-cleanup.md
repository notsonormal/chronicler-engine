# Slice-mode comment cleanup in simple-after-plan is unfollowed and duplicated by final step 4

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should Slice mode step 1 of `.agents/skills/simple-after-plan/SKILL.md` drop "cleans its own comments" (relying solely on final step 4 `/chronicler-comment-fixer`), or explicitly require running `comment_finder.py --uncommitted` per slice?

## Context

Source: `/retro` 2026-12-15 of the `ui-review-fixes` batch run (sessions `b7a11e03`, `67cf5817`, `cc5065fc`, `4812ce9e`).

- **Known:** `.agents/skills/simple-after-plan/SKILL.md:22` says `"The implementer cleans its own comments and runs python build.py --no-browser once before it reports"` without naming `comment_finder.py`.
- **Known:** All three slice implementers in the batch (`b7a11e03`, `67cf5817`, `cc5065fc`) ran `comment_finder.py` **0 times**, even though their briefs repeated the instruction.
- **Known:** Final step 4 (`/chronicler-comment-fixer`, session `4812ce9e`) classified 661 comment lines across 64 branch files and deleted 36 + rewrote 14, including newly added comments from every slice (`presets.rs`, `prompt_presets.rs`, `worlds.css`, `dashboard-rewrite.js`, and test files).
- **Known:** Decision `146` (`work/wayfinder-maps/retro-issue-bucket/map.md:75`) already removed comment checks from Slice-mode review so final step 4 owns comment cleanup unilaterally.

## Options to decide

- **A.** Remove "cleans its own comments" from Slice mode step 1 of `.agents/skills/simple-after-plan/SKILL.md`; let final step 4 (`/chronicler-comment-fixer`) own comment cleanup once per effort (matching how step 5 already runs retro once per effort).
- **B.** Keep per-slice comment cleanup and name `comment_finder.py --uncommitted` explicitly in Slice mode step 1.
