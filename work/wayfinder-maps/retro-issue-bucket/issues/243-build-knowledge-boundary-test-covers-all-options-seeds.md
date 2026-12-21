# `template_tests.rs` omits `OPTIONS_SEEDS[2]` from the knowledge-boundary check

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `options_and_impersonate_seeds_state_the_knowledge_boundary_rule` iterate all entries of `OPTIONS_SEEDS` so no built-in Options seed can drift from the shared knowledge-boundary rule?

## Context

Source: `/retro` 2026-12-21 of the `new-worlds` integration after-plan pass (`9c2dc486-dfcb-40e0-8c44-da98a8340bdf`, reviewers `56a5be49` and `cfb34935`).

- **known** `src/domain/model/template_tests.rs:5-17` lists all three built-in Options seeds in `OPTIONS_SEEDS` (`default.json`, `if_default.json`, `roadway_domains.json`).
- **known** `options_and_impersonate_seeds_state_the_knowledge_boundary_rule` (`src/domain/model/template_tests.rs:315-353`) checks only `OPTIONS_SEEDS[0]` and `OPTIONS_SEEDS[1]`, omitting `OPTIONS_SEEDS[2]`.
- **known** Because of that omission, `data/prompt_presets/options/roadway_domains.json` kept retired `<Objective>` tags after Ticket 39 and passed `clippy` and `integration` until Step 2 code review caught it.

## Done when

1. `options_and_impersonate_seeds_state_the_knowledge_boundary_rule` in `src/domain/model/template_tests.rs` checks every entry in `OPTIONS_SEEDS` plus both Impersonate seeds.
2. `python build.py test-pattern options_and_impersonate_seeds_state_the_knowledge_boundary_rule --test-target lib` and `python build.py clippy` pass.
