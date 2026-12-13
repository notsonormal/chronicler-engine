# Grilling: does the CRAP report have value here, and which CC rule?

Type: grilling (HITL)
Status: resolved
Blocked by: 01

## Question

Does a CRAP report earn a place in `build.py`, and if so with which CC rule: `?` counted (upstream) or `?` dropped? Where does its coverage come from?

## Context

Evaluation: [Research: what a CRAP report shows on this codebase](./01-research-crap-report.md), asset [01-crap-report.md](../assets/01-crap-report.md).

- Upstream rule (`?` counted): 7 of the top 20 are `from_row` column lists. 9 of the 20 are artefacts or unreachable code. 6 point at a coverage gap (inferred).
- `?`-free rule: no artefacts. 18 rows at CRAP ≥ 10, and 6 of them are complexity-only rows at 100 % coverage.
- 85.5 % of functions have 100 % line coverage, so CRAP = CC for them. The report is mostly a complexity list.
- The CC rule changes 14 of the top 20. Line vs region coverage changes 1. Branch coverage is not available (0 BRDA records).
- Cost: CRAP 4 s; LCOV export 12 s; a coverage run 487.6 s and a 6.1 GiB target dir.

## Decisions wanted

1. Value: is the list worth a place, given that the upstream rule needs a seven-entry ignore list (`from_row`, `story_row`, `migrate_up_to`, `init_logging`, `start_server`, `source`, `provider_label`)?
2. Rule: count `?` with an ignore list, or drop `?` and accept a complexity list?
3. Threshold: report-only, or a CRAP bar? At 30, 2 rows exceed it today; at 10, 18–46 rows do.
4. Coverage source: reuse the last `coverage.json` (12 s + 4 s), or run coverage on demand (~8m42s, 6.1 GiB)? This settles the map fog item *Coverage freshness for CRAP*.
5. Line or region coverage?

## Out of scope

The build of the tool. This ticket decides value and shape; a build ticket follows.

## Answer

Grilled with the owner on 2026-11-28 (HEAD `81f7462d`). Evidence beside asset 01: [05-crap-vs-cognitive-complexity.md](../assets/05-crap-vs-cognitive-complexity.md).

1. **Value: no CRAP report, and no complexity check for now.** On 2026-10-31 (`bf3b87a5`) the production code had a median CC of 1 (`?` not counted), 15 functions at CC ≥ 10 and one at CC ≥ 15: `migrate_up_to` (CC 73, 723 lines then, 799 on 2026-11-28). The nesting guardrail (depth 3) keeps deep code out but lets long flat code through. The owner judged that agents write code that stays split up, so a CC limit is not needed now. The rejected option was a `syn` CC-limit guardrail at 15 beside `nesting.rs`.
2. **The owner's framing, kept for later sessions:** CRAP is a separate thing from mutation testing; with full coverage CRAP = CC, so for Uncle Bob too it is a complexity limit (crapper `--threshold`), and the base of his three-tool set. The decision rests on our complexity, not on our coverage.
3. **CC rule, threshold, coverage source, line or region coverage:** moot.
4. **clippy `cognitive_complexity`:** not a usable limit here. The lint is in the nursery group and was never enabled, so `cognitive-complexity-threshold = 25` in `clippy.toml` did nothing. When enabled, `tracing::*` macros dominate its score (`call_chat_completions` 51 with logs, 2 without). The coordinator deleted the setting on 2026-11-28.

Graduated: [Task: split `migrate_up_to` into one function per migration step](./10-task-split-migrate-up-to.md).
