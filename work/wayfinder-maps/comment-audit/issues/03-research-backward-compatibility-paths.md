# List the backward-compatibility paths

Type: research (AFK)
Status: open
Blocked by: none

## Question

Which code paths keep old data readable, and what old data does each one still read?

## Context

- **The audit found about ten paths through their comments** ([report](../assets/REPORT.md), "A theme across categories: legacy compatibility"):
  - the duplicate-tolerant scan in `src/adapters/driven/storage/presets.rs`
  - legacy-row normalisation in `src/domain/model/settings.rs`
  - the `npcs` alias in `src/domain/model/scenario.rs`
  - the `npcs_in_room` alias in `src/application/agents/quantifier/utils/parser.rs`
  - the pre-`raw_request_json` rows in `src/domain/model/llm_message.rs`
  - the defaults in the migrations in `src/adapters/driven/storage/utils/plumbing.rs`
  - the old Swipe-state keys (`CASE story-swipe-state-old-keys` in `tests/storage/story_storage.rs`)
  - the `tests/http/requires_migration/` quarantine
- **Find the rest too**, including paths that have no comment: `serde(alias`, `serde(rename` to an old name, migrations, "legacy", "old", fallback parses.
- **For each path, find:**
  - what old data it reads
  - whether that data exists in `data/`, in the test fixtures, or in the dev DB (`ENVIRONMENT.md` says where the dev DB is)
  - what breaks if the path goes away
  - whether a work record shows the owner asked for it (search `work/` and `git log`)
- **This is fact-finding only.** Do not judge whether a path should stay.

## Done when

A table is linked as an asset of this ticket, with one row per path: file, what it reads, where that data exists, what breaks without it, and the evidence that the owner asked for it (or "none found"). Label each fact known or inferred.
