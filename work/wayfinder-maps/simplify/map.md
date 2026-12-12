# Map: Simplify the codebase

Labels: wayfinder:map
Status: open

## Destination

Cut dead weight, unused layers, and piled-on scaffolding out of Chronicler Engine so the core stays small, clear, and easy to change. Tickets are added to this map as we agree on each cut.

## Notes

- **Origin.** [2026-12-audit.md](assets/2026-12-audit.md) holds the December 2026 review that started this map.
- **How this map works.** This is a lightweight bucket for simplification work decided in conversation. Each ticket carries execution directly (plan + do), one cut at a time.
- **Standing rule.** Prefer removing over editing, and editing over adding. Collapse duplicates into one source of truth instead of moving complexity elsewhere.

## Decisions so far

- [08 Fix POST /games validation and remove dead deps and duplicate images](issues/08-task-fix-games-form-validation-and-trim-dead-deps-and-images.md) (2026-12-12, `f6c83234`): added `#[serde(default)]` to `CreateGameForm` (`SCENARIO: 17.10`), deleted 5 unused duplicate `*_crop.png` files, removed `axum/ws`, and replaced `once_cell` with `std::sync::LazyLock`.
- Research reports written for owner review: [guardrails-audit.md](assets/guardrails-audit.md) ([04](issues/04-research-audit-guardrails-by-value-and-runtime.md)) and [scripts-audit.md](assets/scripts-audit.md) ([05](issues/05-research-audit-build-and-validator-sediment.md)).

## Not yet specified

- Further cuts from the December 2026 review — add as tickets only when decided. (Swipe state Character-ID bloat already lives in [Characters and Personas in the dashboard](../character-and-persona-editor/map.md).)

## Out of scope

- New gameplay features (Character editor, SillyTavern import, streaming narration). Those belong in their own maps or issues.
