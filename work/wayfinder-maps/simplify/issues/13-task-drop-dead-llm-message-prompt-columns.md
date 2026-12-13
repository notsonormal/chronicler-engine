# Drop dead system_prompt and user_prompt columns from llm_messages

Type: task (AFK)
Status: open
Blocked by: —

## Question

Remove the unused `system_prompt` and `user_prompt` columns and struct fields from `llm_messages` and `LlmMessage`.

## Context

- Every saved `llm_messages` row writes empty strings into `system_prompt` and `user_prompt` (`src/application/llm_recorder.rs`, `src/application/ports/llm_provider.rs`).
- The full prompt lives in `raw_request_json`. `LlmMessage::sent_parts()` (`src/domain/model/llm_message.rs`) only reads those two fields as a legacy fallback for rows written before `raw_request_json` existed.
- [Simplify ticket 02](02-task-squash-storage-migrations-into-base-schema.md) squashed all migrations to `BASE_VERSION = 38`, so no pre-`raw_request_json` database can open now.

## Scope

1. Drop `system_prompt` and `user_prompt` from `src/adapters/driven/storage/utils/schema.sql`, `src/adapters/driven/storage/llm_messages.rs`, `src/adapters/driven/storage/models/llm_message.rs`, and `src/adapters/driven/storage/mappers/llm_message.rs`.
2. Decide cleanly between adding migration step `v39` (`ALTER TABLE llm_messages DROP COLUMN ...`) or bumping `BASE_VERSION` per `docs/diataxis/reference/storage.md`, and keep checked-in `db/*.db` files consistent if needed.
3. Remove `system_prompt`, `user_prompt`, and the legacy fallback branch in `LlmMessage::sent_parts()` (`src/domain/model/llm_message.rs`) plus all test fixtures that set empty strings.
4. Update `docs/diataxis/reference/storage.md` and any affected tests (`src/domain/model/llm_message_tests.rs`, `src/application/llm_recorder_tests.rs`, `scripts/tests/test_trial.py` if it reads those columns).

## Done when

- `llm_messages` stores only `raw_request_json` for sent prompt content.
- `python build.py --no-browser` passes cleanly.
