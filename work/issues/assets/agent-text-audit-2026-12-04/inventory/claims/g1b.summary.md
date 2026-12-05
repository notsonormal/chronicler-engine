# g1b: claim classes of seven agent-facing files

Source: `g1b.jsonl` (237 claims). Read-only audit of the worktree `agent-text-audit`.

## Counts per file

| File | Bytes | RESTATES | ENFORCED | ENFORCEABLE | JUDGMENT | PROCESS-FACT | STALE |
|---|---|---|---|---|---|---|---|
| tests/STRATEGY.md | 8514 | 15 | 9 | 6 | 9 | 2 | 4 |
| docs/diataxis/reference/coding_standards/integration_test_standards.md | 11591 | 24 | 5 | 6 | 6 | 3 | 2 |
| docs/diataxis/reference/coding_standards/guardrails.md | 19185 | 18 | 5 | 1 | 3 | 5 | 2 |
| CONTEXT.md | 10179 | 11 | 0 | 6 | 35 | 0 | 0 |
| docs/diataxis/explanation/rust_idioms.md | 2374 | 6 | 0 | 3 | 3 | 0 | 0 |
| docs/diataxis/explanation/architecture.md | 4077 | 4 | 0 | 3 | 2 | 1 | 5 |
| docs/diataxis/reference/architecture_system.md | 5392 | 17 | 7 | 5 | 2 | 0 | 2 |
| **Total** | 61312 | 95 | 26 | 30 | 60 | 11 | 15 |

The three AUTO-GUARDRAILS blocks in guardrails.md count as one RESTATES claim each. Together they are about 60% of that file's bytes.

CONTEXT.md: most term entries are JUDGMENT, because the types they name have no doc comment that defines them. 11 entries are RESTATES, because a module doc or type doc already gives the same definition.

## Top 10 ENFORCEABLE conversions

Value means how often an agent would break the rule, times the cost of a break.

1. **Tier-1 tests read no storage directly** (STRATEGY.md:55-58, integration_test_standards.md:19-20). M.
   Add a `Tree` rule in `tests/infrastructure/guardrails/test_hygiene.rs` and register it in `guardrails_sweep_tests`.
   - Scope: `http/`, minus `http/support/` and `http/requires_migration/`.
   - Flag a call to `.stories()`, `.docks()`, or a `Storage` method named `get_*`, `load_*` or `list_*` when its value feeds `assert!`, `assert_eq!` or `assert_ne!` in the same fn.
   - Seeding calls and wait helpers stay allowed.
   - About 15 storage uses in tests/http need triage first. Put the ones you keep into an allowlist.
2. **The application imports `Storage` only from known files** (architecture_system.md:21). S.
   Add a fifth walker kind, `ImportAllowlistRow { rule, scope: "application/", path_prefix: "crate::adapters::driven::storage", allowed: &[...9 files] }`, in `walker_rows.rs` and `walkers.rs`. This turns "review decides the boundary" into a list. Editing the list is a visible decision.
3. **The domain is pure** (architecture.md:18, :75). S. Make two edits in `arch-lint.toml`:
   - Add `driven-llm, driven-text-check, bootstrap, test-support` to the `model` deny row.
   - Add `[[restrict-use]] scope="model"`, which denies `tokio`, `axum`, `std::fs`, `std::net`, `reqwest` and `rusqlite`. `architecture.rs` already reads `restrict-use`.
   Both have zero hits today.
4. **The application code is synchronous** (rust_idioms.md:10). S.
   Add a `Tree` rule in `guardrails/layers.rs`: no `async fn` and no `.await` under `application/`, `domain/` or `adapters/driven/storage/`. Allowlist `application/generation/job_tasks.rs`, which is the one exception today.
5. **The quarantine pin must go down** (STRATEGY.md:141-142). S.
   In `scripts/validate_feature_spec.py:307`, change `>` to `!=`. The message tells the agent to set `REQUIRES_MIGRATION_TEST_COUNT` to the new count.
6. **Spec vocabulary** (STRATEGY.md:71-75). M.
   In `validate_feature_spec.py`, scan the scenario blocks of `docs/specs/*.md` for:
   - backticked tokens that contain `::` or `.rs`
   - a `snake_case.snake_case` field path
   - a CamelCase word that equals a `pub struct|enum` name under `src/`
   Fail on new hits, and pin a baseline count.
7. **A CONTEXT.md entry has at most two sentences** (CONTEXT.md:205). S.
   In `scripts/validate_docs.py`, take each line that follows a `**Term**:` heading in CONTEXT.md and count the sentence ends. Fail above 2. Today 6 entries fail: Story memory, Autoplay run, Connection, Connection slot, State writer and Swipe state.
8. **No settings handle that lives long** (rust_idioms.md:20, architecture_system.md:27). S.
   Add a `TypeCheckRow { rule: <n>, scope: "application/", banned_types: &["AppSettings"], position: Fields }`. This needs a `Fields`-only position, or reuse `FieldsAndParameters` with a field-only flag. It passes today.
9. **Unit tests fake only the ports, through ScriptedModel** (STRATEGY.md:41-43). S.
   Add a `Texts` rule that counts the `src/**/*_tests.rs` files that name `MockBackend`, and fail when the count is above 6. This stops new unit tests from using the lenient fake.
10. **No `networkidle` waits and no caught wait-helper panics** (integration_test_standards.md:141-143, :197-198). S.
    Add one `Text` rule in `guardrails_sweep_tests` that bans these strings:
    - `networkidle`, `NetworkIdle` and `wait_for_load_state`, anywhere in tests/
    - `catch_unwind`, outside `browser/stub/support.rs` and `test_utils/`
    Both have zero or one known use today.

Smaller conversions are in the JSONL:
- `gate.rs` has no child modules (a `BannedName::ModItem` variant).
- No busy column in the storage models.
- GameViewQuery writes nothing.
- Each browser test file cites its own spec.
- A reason comment on each `allow(clippy::disallowed_methods)`.
- Deprecated terms as identifiers. `fn turn` is at `src/test_support/scripted_model.rs:116`.
- A ratchet on the XSS assertions.
- Lock-poison recovery at every site.

## STALE claims

1. STRATEGY.md:9-11 says that every directory under tests/ has a row. `tests/http/autoplay/` and `tests/test_utils/stub_server/` have none.
2. STRATEGY.md:36-37 says "one test covers" each scenario. 17 scenario ids have more than one tag. Line 63 of the same file says "at least one".
3. STRATEGY.md:126-127 says "one tag" per scenario. This is false for the same 17 ids.
4. STRATEGY.md:140 says spec-coverage fails when the quarantine count "differs" from the pin. The code fails only when the count is above the pin (`validate_feature_spec.py:307`).
5. integration_test_standards.md:93-96 says that Pattern 7 is "arch-lint rule self-tests". The tested functions are syn guardrail walkers. arch-lint rules are declarative and have no self-tests.
6. integration_test_standards.md:168-170 is about `SettingsTestGuard` (inferred). No settings state is global, because each app has its own `:memory:` Storage. `tests/http/answer_words.rs:494` posts `/connections/add` with no guard and passes.
7. guardrails.md:8 says that the coverage-exclusion "layer" keeps the wiring code out. It excludes main.rs, logging.rs, the transport client.rs and test_support only. It runs only with `--coverage` and never fails.
8. guardrails.md:121 says that the excluded coverage files have a reason each in `_generate_coverage_report`. `build.py:1118-1121` gives no reasons.
9. architecture.md:8 says that domain and application "never import an adapter". 9 application files import `adapters::driven::storage`.
10. architecture.md:10 says that the persistence seam is a trait. `Storage` is concrete (`storage/core.rs:24`, and line 60 of the same doc).
11. architecture.md:14 says that the application reaches storage through port traits. It reaches `Storage` directly.
12. architecture.md:18 says that the application imports port traits only and that arch-lint enforces this. Application files import Storage, and no rule covers application→driven-llm or application→driven-text-check.
13. architecture.md:76 says "no `std::thread::spawn` anywhere in src/". There is one at `src/test_support/chat_completions_mock.rs:55`, under `#[allow]`.
14. architecture_system.md:12 says that domain and application depend on port traits only. This is false for the same 9 Storage importers. Line 21 of the same doc states the exception.
15. architecture_system.md:17 says that the invariant is "enforced by `[[deny-scope-dep]]`". The deny rows for app→LLM and model→LLM do not exist, and app→storage is allowed.

## A mismatch between code and glossary (not a STALE doc claim)

The doc comment of `MessageKind::ImpersonateInput` (`src/domain/model/state/message_types.rs:21`) says "The player dictating their own Persona's Message". CONTEXT.md:47-49 and :77-79 say that the narrator writes the Impersonate Input. The code comment is probably the stale side (inferred).
