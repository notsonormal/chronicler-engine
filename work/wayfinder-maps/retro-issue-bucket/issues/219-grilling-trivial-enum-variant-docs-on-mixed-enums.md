# Allow `/// [TRIVIAL_ENUM]` enums to carry variant docs on non-obvious variants only

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

When an enum mixes obvious variants with one variant that needs a non-obvious scope comment, should `check_enum_variant_docs` allow `///` docs on individual variants of a `/// [TRIVIAL_ENUM]` enum, or should agents hoist that note onto the enum doc comment?

## Context

Source: `/retro` 2026-12-16 of the `character-and-persona-editor` batch (`91d5ab8e`, Slice 2 `b3618ff7` step 175, Slice 2 review `e3b2b51c` step 52).

- **Known:** On `DeletedSeedKey` (`src/adapters/driven/storage/deleted_seeds.rs:9-19`), `CODING_STANDARDS.md:15` required removing restating doc comments from `World` and `Character` while keeping the scope clarification on `Persona`.
- **Known:** `tests/infrastructure/guardrails/enums.rs:86-113` (`check_enum_variant_docs`) rejects both states: omitting `/// [TRIVIAL_ENUM]` flags undocumented `World` and `Character`, while adding `/// [TRIVIAL_ENUM]` flags the doc comment on `Persona`. Slice 2 had to mark the enum `[TRIVIAL_ENUM]` and hoist the `Persona` explanation into the enum-level doc comment.

## Options

- **(A)** Relax `check_enum_variant_docs` so `/// [TRIVIAL_ENUM]` exempts undocumented variants while permitting `///` docs on individual non-obvious variants.
- **(B)** Keep the strict guardrail rule and document the hoist-to-enum-doc pattern in `.agents/skills/chronicler-comment-fixer/SKILL.md`.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. A Rust guardrail. Go has no such marker. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
