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

- [01 Replace ChangeCounters with one server id and revision](issues/01-task-replace-change-counters-with-one-revision.md) (2026-12-13, `d2944f20`): replaced the 8 per-kind counters with `ChangeRevision` (`server` + one revision) and simplified `GET /changes` (net -1,012 lines).
- [02 Squash storage migrations into one base schema](issues/02-task-squash-storage-migrations-into-base-schema.md) (2026-12-13, `2cd5dc79`): squashed v9..v38 into `schema.sql` at `BASE_VERSION = 38`, kept `MIGRATION_STEPS`, and refused pre-base databases (net -1,859 lines).
- [03 Simplify TextCheck wrapper and auto-ignore World names](issues/03-task-simplify-text-check-and-ignore-world-names.md) (2026-12-13, `1da60a6f`): dropped `TextChecker`, `TextCheckService`, and `enable_auto_check`, and auto-ignored active Game names (net -87 lines).
- [07 Fix keyless first-run UX, README defaults, and Test Realm seed](issues/07-task-fix-keyless-first-run-ux-and-seed-defaults.md) (2026-12-13, `f81d8980`): added `MissingApiKey` banner, Settings key warnings and badges, accurate `README.md` and `PRODUCT.md`, and `--seed-dir` for `tests/data/`.
- [08 Fix POST /games validation and remove dead deps and duplicate images](issues/08-task-fix-games-form-validation-and-trim-dead-deps-and-images.md) (2026-12-12, `f6c83234`): added `#[serde(default)]` to `CreateGameForm` (`SCENARIO: 17.10`), deleted 5 unused duplicate `*_crop.png` files, removed `axum/ws`, and replaced `once_cell` with `std::sync::LazyLock`.
- Research reports resolved: [guardrails-audit.md](assets/guardrails-audit.md) ([04](issues/04-research-audit-guardrails-by-value-and-runtime.md)), [scripts-audit.md](assets/scripts-audit.md) ([05](issues/05-research-audit-build-and-validator-sediment.md)), and [unit-tests-and-presets-audit.md](assets/unit-tests-and-presets-audit.md) ([15](issues/15-research-audit-unit-tests-and-prompt-preset-registry.md)). Guardrails speed-up and walker trim landed in [09](issues/09-task-speed-up-and-shrink-guardrails.md) (`99d126c3`), dead scripts and `build.py` cleanup landed in [10](issues/10-task-trim-dead-scripts-and-build-sediment.md) (`bbf17429`), and `validate_docs.py` cleanup landed in [11](issues/11-task-clean-up-and-deduplicate-validate-docs.md) (`196192a6`). Unit-test trim and top fixture sharing landed in [17](issues/17-task-trim-duplicated-unit-tests-and-top-fixtures.md) (`f594ddd0`), and Prompt Preset Options API cleanup landed in [18](issues/18-task-clean-up-prompt-preset-options-api.md) (`89fbb9f7`). Skipped the Bucket C guardrail cuts (moving inline test modules, folding `screen_tests.rs`, dropping `check_no_abort_or_timeout_source`, JS allowlist rewrite, and deleting zero-catch rules). Also skipped sharing the Python Rust lexer, merging the Python card-importer scripts, and the Bucket C and deferred unit-test/preset cuts (`B2`, `B3+B5`, `C1`–`C7`).

- [12 Fix narrator max tokens and boot bugs](issues/12-task-fix-narrator-max-tokens-and-boot-bugs.md) (2026-12-13, `7df08fec`, `b26e8088`): raised `DEFAULT_MAX_TOKENS` to `6_144` with a quarter-context cap for history-sharing defaults (`LlmConnection::default_max_tokens_for`), refused `user_version > up_to`, skipped unknown `agent_type` with a warning, aligned `newest_game_of_world` to `updated_at DESC, id DESC`, and closed [issue 85](../../issues/closed/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md).
- [13 Drop dead llm_messages prompt columns](issues/13-task-drop-dead-llm-message-prompt-columns.md) (2026-12-13, `755d26c9`): dropped `system_prompt` and `user_prompt` from `schema.sql`, storage, domain `LlmMessage`, and `LlmCallRecorder`, with migration `v40`.
- [14 Read busy state once per screen load and unify error answers](issues/14-task-single-screen-busy-read-and-error-answers.md) (2026-12-13, `be062578`): snapshotted `BusySnapshot` and the active `Game` once per `GET /screen` in `ScreenView` (U25, resolving [uncomplect-audit ticket 11](../uncomplect-audit/issues/11-task-one-busy-read-for-each-screen-load.md)), unified HTTP error answers around `MissingRecord`, `Refusal`, and exhaustive `answer_for_error` (U10), and added guardrail rows 19–21.
- [16 Polish keyless Settings UX and test image serving](issues/16-task-keyless-settings-ux-and-test-images-polish.md) (2026-12-13, `5d6b5baf`, `1227cad7`): ordered Narration and Quantifier Connections first in Settings, structured `MissingApiKey` status-display text (widening `#status-display` to `300px` and verifying every shipped connection in `failure_display.rs`), moved test images to `tests/data/images/` with traversal-safe seed serving, and removed the stale part count in `dashboard.md`.

## Not yet specified

- Several December 2026 review items stay owned by other maps. Swipe state Character IDs live in [character-and-persona-editor](../character-and-persona-editor/map.md). Off-map Rooms and preset text deduplication live in [prompt-evals](../prompt-evals/map.md). Remaining model-call and recorder cuts stay in [uncomplect-audit](../uncomplect-audit/map.md). Streaming narration stays open in [issue 30](../../issues/pending/30-feature-stream-the-narration-to-the-screen.md).

## Out of scope

- New gameplay features (Character editor, SillyTavern import, streaming narration). Those belong in their own maps or issues.
