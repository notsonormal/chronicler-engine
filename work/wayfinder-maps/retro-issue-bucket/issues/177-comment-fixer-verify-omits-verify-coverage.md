# `chronicler-comment-fixer` Verify step omits `verify_coverage.py` for `coverage.toml` functions

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `.agents/skills/chronicler-comment-fixer/SKILL.md` §3 (`Verify`) instruct `.rs` comment passes to run `python scripts/verify_coverage.py check` (and `record --function <name>` when only comments inside a listed function changed)?

## Context

- **Source:** Retro of issue 91 (`68614873`, 2026-12-14) and its comment-fixer session (`4f794d88`).
- Under Decision 146, `/chronicler-comment-fixer` runs after code review and edits whole `.rs` files, including files whose functions are hashed in `.agents/skills/verify-gate/coverage.toml` (`gate.rs`, `job.rs`, `driver.rs`, `catalogue.rs`, `active.rs`).
- `chronicler-comment-fixer/SKILL.md` §3 (`Verify`, lines 43–50) tells `.rs` passes to run only `python build.py clippy`, where `verify_coverage.py` prints a warning in the epilogue without failing the step; the coordinator had to manually add the `verify_coverage.py` instruction to the prompt.
