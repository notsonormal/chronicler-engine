# 02-delete-half — phase 1 inventory

**Track:** delete half the codebase without breaking anything.
**Worktree read:** `/workspace/chronicler-engine/tmp/ambition-wt/delete-half`
**Base commit:** `d0c84fc1` ("Split the long sentence of rule 13 for the Vale gate (issue 28, section 6)"), detached HEAD, clean tree (`git status --short` empty).
**Author of this file:** read-only scout. No repo file was edited. No compile step was run. The only `build.py` call is `duplicates --all`, which is jscpd only.

## Conclusion first

1. **The gate is not the constraint. The spec suite is.** 590 spec scenarios, 590 covered, 0 gaps (`python scripts/validate_feature_spec.py`, exit 0). 48 of the 52 route literals in `router.rs` are named verbatim in `docs/specs/`. Every HTTP behaviour is pinned. So "delete half without breaking anything" cannot come from removing a feature. (known)
2. **77% of the code is test code.** 68,580 of 89,053 code lines live in `src/**/*_tests.rs`, `src/test_support/` and `tests/`. Half of the codebase is 44,527 code lines. You cannot reach it in the production tier alone: production is 18,790 code lines, less than half of half. (known)
3. **The one large, rule-sanctioned block is the browser tier.** `tests/browser/` alone is 13,009 code lines plus about 3,200 lines of browser-only helpers. It covers 210 of the 590 scenarios, so removing it also means deleting 14 `browser_*.md` spec files. That is an owner decision, not an experiment. (known)

## 1. Size

Counted with `scripts/../count_lines.py` (a small python file written for this audit, at
`/home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/02-delete-half/count_lines.py`). It classifies each
Rust line as code, plain comment (`//`, `/* */`), doc comment (`///`, `//!`), or blank. Block
comments are tracked. Command:

```
python3 /home/node/.local/share/chronicler-evidence/issues/40/ambition-audit/02-delete-half/count_lines.py .
```

| Tree | Files | Code | Comment | Doc | Blank | All lines |
|---|---|---|---|---|---|---|
| `src/` | 332 | 41,383 | 460 | 1,711 | 5,321 | 48,875 |
| `tests/` | 138 | 47,670 | 1,200 | 1,046 | 4,985 | 54,901 |
| **Total** | **470** | **89,053** | **1,660** | **2,757** | **10,306** | **103,776** |

Split of `src/` (known, same counter):

| Part of `src/` | Code lines |
|---|---|
| Production (every file that is not `*_tests.rs` and not `src/test_support/`) | 18,790 |
| Unit tests (`src/**/*_tests.rs`) | 20,910 |
| `src/test_support/` (compiled in by the default `testing` feature) | 1,683 |

By area (code lines, unit tests included):

| Directory | Code | Directory | Code |
|---|---|---|---|
| `src/adapters/driven` | 9,350 | `tests/http` | 19,940 |
| `src/domain/model` | 8,177 | `tests/browser` | 13,009 |
| `src/adapters/driving` | 8,124 | `tests/infrastructure` | 7,059 |
| `src/application/agents` | 3,682 | `tests/test_utils` | 3,920 |
| `src/application/prompting` | 2,465 | `tests/storage` | 3,443 |
| `src/application/games` | 1,322 | `tests/llm` | 154 |
| `src/test_support` | 1,683 | `tests/bootstrap` | 111 |
| `src/bootstrap` | 1,667 | `tests/helpers` | 34 |

Production vs unit-test inside a few big areas (this matters: a "module" is often more test than
code):

| Area | Production | Unit tests |
|---|---|---|
| `src/adapters/driven` | 4,782 | 4,568 |
| `src/domain/model` | 3,300 | 4,877 |
| `src/adapters/driving` | 4,701 | 3,423 |
| `src/application/agents` | 1,048 | 2,634 |
| `src/application/prompting` | 873 | 1,592 |

Test functions: 2,129 (`grep -rn '#\[test\]\|#\[tokio::test'`, 1,134 in `src/**/*_tests.rs`, 995 in
`tests/`). Tier split: `tests/http` 474, `tests/infrastructure` 328, `tests/storage` 142,
`tests/browser` 44 (each drives many `check_*` functions), `tests/llm` 3, `tests/bootstrap` 4.

### Top 40 files by code lines

| Code | File |
|---|---|
| 1,592 | `src/application/prompting/assembler_tests.rs` |
| 884 | `src/adapters/driven/storage/utils/plumbing.rs` |
| 871 | `src/domain/model/settings_tests.rs` |
| 812 | `src/adapters/driven/storage/utils/plumbing_tests.rs` |
| 807 | `src/application/generation/gate.rs` |
| 743 | `src/domain/model/utils/game_rules_tests.rs` |
| 703 | `src/adapters/driven/llm/providers/chat_completions_tests.rs` |
| 695 | `src/application/narration/narrator_tests.rs` |
| 650 | `src/domain/model/generation_tests.rs` |
| 645 | `src/application/games/catalogue_tests.rs` |
| 632 | `src/adapters/driven/storage/settings_tests.rs` |
| 581 | `src/test_support/fixtures.rs` |
| 576 | `src/bootstrap/run_tests.rs` |
| 550 | `src/application/agents/memory/agent_tests.rs` |
| 537 | `src/domain/model/settings.rs` |
| 527 | `src/adapters/driving/http/templates_tests.rs` |
| 527 | `src/application/prompting/assembler.rs` |
| 521 | `src/application/pipeline/job.rs` |
| 509 | `src/application/agents/quantifier/utils/orchestration_tests.rs` |
| 503 | `src/adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs` |
| 477 | `src/application/agents/quantifier/agent_tests.rs` |
| 438 | `src/adapters/driving/http/settings/handlers/settings_tests.rs` |
| 427 | `src/application/agents/options/agent_tests.rs` |
| 391 | `src/test_support/scripted_model.rs` |
| 388 | `src/adapters/driven/storage/transaction.rs` |
| 380 | `src/adapters/driving/http/settings/handlers/settings.rs` |
| 375 | `src/adapters/driving/http/builders/presets_tests.rs` |
| 372 | `src/adapters/driven/storage/stories.rs` |
| 370 | `src/application/llm_recorder_tests.rs` |
| 342 | `src/adapters/driven/storage/llm_messages_tests.rs` |
| 341 | `src/adapters/driving/http/settings/templates/settings.rs` |
| 337 | `src/adapters/driven/storage/worlds.rs` |
| 311 | `src/adapters/driven/llm/transport/utils/request_tests.rs` |
| 299 | `src/adapters/driving/http/view_models.rs` |
| 286 | `src/adapters/driving/http/action/handlers/actions_tests.rs` |
| 281 | `src/adapters/driving/http/games/templates/games.rs` |
| 281 | `src/bootstrap/load_tests.rs` |
| 273 | `src/domain/model/generation.rs` |
| 268 | `src/adapters/driven/llm/providers/mock_tests.rs` |
| 261 | `src/domain/model/prompt_preset_tests.rs` |

Largest `tests/` files: `tests/test_utils/stub_server.rs` 1,729; `tests/http/prompt_presets.rs`
1,429; `tests/http/swipe_new.rs` 1,399; `tests/browser/stub/failure_display.rs` 1,204;
`tests/storage/story_storage.rs` 1,202.

Outside Rust (reported because "codebase" is ambiguous): `work/` 1,152 markdown files / 119,575
lines, `docs/` 73 files / 11,133 lines, `scripts/` 17,078 Python lines, `.pi/` extensions 19,239
TS/JS lines. If the owner means all tracked text, half is a different and much larger number.

## 2. Candidates

### a. Dead code

Method: `deadcode2.py` (in this folder) parses every `pub` item declaration in `src/` (1,114 items:
967 functions/structs/enums/traits/consts), then greps the name across all 470 Rust files and
classifies each item by who references it:

| Class | Items |
|---|---|
| References exist in production code | 967 |
| Referenced only from a test file (`*_tests.rs`, `tests/`, `src/test_support/`) | 143 |
| No reference anywhere | 4 |

`#[allow(dead_code)]` appears 4 times and only in test code (`tests/infrastructure/guardrails/mod.rs:18`,
`tests/infrastructure/guardrails/test_hygiene_tests.rs:39`, `tests/test_utils/mod.rs:3`,
`tests/helpers/storage_ext.rs:3`). Known: there is no Rust-visible dead code, because the gate
compiles with warnings as errors (`.pi`-declared `build.py clippy`). The only dead code left is code
the compiler cannot see is unused: a `pub` item that only a test calls.

Truly unreferenced (4 items, 18 code lines, no test loss at all):

| File:line | Item | Lines |
|---|---|---|
| `src/test_support/fixtures.rs:56` | `fn with_rule` | 4 |
| `src/test_support/fixtures.rs:324` | `fn create_test_world` | 8 |
| `src/test_support/test_data_builder.rs:192` | `fn find_character` | 3 |
| `src/test_support/test_data_builder.rs:200` | `fn player_name` | 3 |

Production API that only its own unit test calls (28 items, 201 code lines). These are the real
dead-code list. Each one carries 1-4 unit tests, so the test must go with it. Nothing here touches a
spec scenario (all are unit-level).

| File:line | Item | Lines | Unit tests that call it |
|---|---|---|---|
| `src/adapters/driven/storage/characters.rs:29` | `get_character` | 20 | 4 (`test_get_character_*`, `test_seed_character_sqlite`) |
| `src/adapters/driven/storage/worlds.rs:303` | `get_world_by_id` | 5 | 1 |
| `src/adapters/driven/storage/settings.rs:96` | `save_settings` | 5 | 22 |
| `src/adapters/driven/storage/transaction.rs:361` | `clear_dock` | 5 | 2 |
| `src/adapters/driven/storage/core.rs:278` | `backend_layer_info` | 7 | 2 |
| `src/domain/model/message.rs:109` | `is_input_or_narration` | 3 | 1 |
| `src/domain/model/message.rs:113` | `is_guided` | 3 | 3 |
| `src/domain/model/message.rs:124` | `update_active_swipe_text` | 6 | 2 |
| `src/domain/model/message.rs:160` | `set_event_header` | 5 | 1 |
| `src/domain/model/message.rs:166` | `set_stored_inputs` | 12 | 1 |
| `src/domain/model/action.rs:44` | `is_steering` | 3 | 2 |
| `src/domain/model/trigger.rs:87` | `is_currently_meeting` | 6 | 2 |
| `src/application/games/view_query.rs:190` | `story_messages` | 3 | 1 |
| `src/application/ports/llm_provider.rs:12` | `const AGENT_TRIGGER` | 1 | 1 |
| `src/application/autoplay/pause.rs:72` | `wait_paused` | 9 | 4 |
| `src/adapters/driving/http/app_state.rs:67` | `with_connection_test_provider` | 9 | 3 |
| `src/bootstrap/wiring.rs:169` | `build_app_graph_for_tests` | 42 | 1 |
| `src/adapters/driven/llm/providers/mock.rs:36-62` | 6 `MockBackend` builder methods | 24 | 6 |
| `src/adapters/driven/storage/test_support.rs:36,50` | `set_write`, `clear_all` | 16 | 11 |
| `src/adapters/driven/storage/core.rs:133-146` | `new_in_memory`, `with_failure`, `with_test_failures` | 18 | 57 |

**Careful:** `new_in_memory`, `with_failure`, `with_test_failures`, `set_write` and `save_settings`
are used by 10-57 tests each. They are the storage test double. Deleting them is not a code
deletion, it is a redesign of the storage seam. Split them off from the list above.

Realistic total for (a): 18 lines with no cost, plus about 130 lines if you also remove the tests
that keep the domain helpers alive (`is_steering`, `is_guided`, and friends). No spec scenario is
touched. Risk: low, except `save_settings` (see d — it is the second settings write path).

### b. Shallow modules

Method: every `mod.rs` under `src/` (66 files, 504 code lines) was classified as "declarations
only" or "holds logic". Result: **55 of 66 are pure declaration files, 372 declaration lines.** 11
files hold logic (largest: `src/adapters/driven/storage/mod.rs`, 41 code lines).

The repeated chain is visible 11 times under `src/adapters/driving/http/`:

```
http/<area>/mod.rs            (1-2 lines: only `pub mod handlers;`)
http/<area>/handlers/mod.rs   (declares exactly one handler module + its test module)
http/<area>/handlers/<area>.rs
```

Areas: `action`, `autoplay`, `chat_window`, `debug`, `games`, `history`, `layout`, `prompt_presets`,
`screen`, `settings`, `worlds`. Six further files are `templates/mod.rs` of the same shape.

Flattening one area to `http/<area>.rs` + `http/<area>_tests.rs` removes 2 files and about 5 code
lines per area: **22 files and about 55 code lines** for all 11 areas. The real cost is path churn:
each move touches the guarded structure indexes (`AGENTS.md`, `tests/AGENTS.md`), the
`//! [DOC: ...]` rule and `docs/diataxis/reference/frontend/http_routes.md`. Sibling modules such as
`src/adapters/driven/utils/` (one child after `mock.rs` moved) are the same pattern at a smaller
scale.

No spec scenario is touched: a `mod.rs` declares no behaviour. Risk: low mechanically, but the
guardrails binary checks module structure (`tests/infrastructure/guardrails/structure.rs`,
`nesting.rs`), so the experiment must expect edits there. This is a **file-count** win (66 → ~35
`mod.rs`), not a line-count win.

### c. Traits with one production implementation

Method: `grep -rEn '^\s*(pub\s+)?trait\s+\w+' src` then count `impl ... for`.

| Trait | Definition | Production impls | Test impls | How it is held |
|---|---|---|---|---|
| `LlmProvider` | `src/application/ports/llm_provider.rs:80` | 1 (`chat_completions.rs:135`) | 2 (`mock.rs:104`, `test_support/scripted_model.rs:320`) | `Arc<dyn LlmProvider>` in 6 places |
| `TextChecker` | `src/application/ports/text_checker.rs:53` | 1 (`harper_text_checker.rs:51`) | 0 | `Arc<dyn TextChecker>` in `text_check_service.rs:11` |
| `BeforeNarrationAgent` | `src/application/agents/trait_def.rs:10` | 1 (`memory/agent.rs:28`) | 0 | `Arc<dyn ...>` in `pipeline/job.rs:49,74` |
| `AfterNarrationAgent` | `trait_def.rs:21` | 1 (`quantifier/agent.rs:28`) | 0 | `Box<dyn ...>` in `agents/runner.rs:16` |
| `EndOfJobAgent` | `trait_def.rs:30` | 1 (`options/agent.rs:25`) | 0 | `Box<dyn ...>` in `agents/runner.rs:17` |
| `DatabaseContext<T>` | `error.rs:228` | 1 (blanket impl) | 0 | method-call sugar |

Cost of the three Agent hook traits: `trait_def.rs` is 33 code lines, and the runner is 101 lines
that dispatches through three `dyn` boxes for exactly one concrete type each (`runner.rs:44-67`
matches the config string `"quantifier"` / `"options"`, then boxes the one agent). The trait buys a
second implementation that does not exist. Two recorders and one `AgentSettings` are the real
seam. Cost of `TextChecker`: 45-line port file for one impl. `LlmProvider` pays for itself: the
test fake is a real alternative implementation, so keep it.

Est.**: trait_def 33 + about 40 lines of `impl` headers and boxing = **~75 lines**. No spec scenario
is touched. Risk: medium (touches `job.rs`, `runner.rs`, `wiring.rs`, and every unit test that builds
these boxes). Value is mostly name-level: three traits that say "hook" where the code has one agent
per hook.

### d. Repeated representations of one concept

Method: line counts per layer, and the `models/` ↔ `mappers/` ↔ `domain/` ↔ `view_models` chain.

| Layer | Code lines | Where |
|---|---|---|
| DB row structs | 24 files, inside 664 | `src/adapters/driven/storage/models/` |
| Row ↔ domain mappers | (same 664) | `src/adapters/driven/storage/mappers/` |
| Domain types | 3,300 production | `src/domain/model/` |
| View models + view mappers | 411 | `http/view_models.rs` 299, `http/utils/view_models.rs` 45, `http/utils/view_mappers.rs` 26 |
| Askama templates with struct fields | 1,300 in 10 files | `http/*/templates/` |
| Hand-built HTML builders | 1,168 | `http/builders/` 1,168 incl. `http/templates.rs` 220 |

Concrete repeated concepts, each counted:

- **`LlmMessage`** appears three times: `src/domain/model/llm_message.rs` (the domain DTO),
  `src/adapters/driven/storage/models/llm_message.rs:4` (`DbLlmMessage`), and
  `src/adapters/driven/storage/mappers/llm_message.rs`. jscpd finds 12 identical lines between
  `DbLlmMessage` and `LlmMessage` (log `logs/build_20261128_224524_1706707.log`, clone 2).
- **Settings has two write paths.** `src/application/settings_service.rs` writes through
  `Storage::update_settings`; `src/adapters/driven/storage/settings.rs:96` also exposes
  `save_settings`, a write-through save that production never calls (22 test call sites, 0
  production call sites). One concept, two APIs.
- **Two HTML rendering systems** for one dashboard: 25 `#[template]` askama structs (1,300 code
  lines) and hand-built `format!` HTML in `builders/` + `templates.rs` (1,168 code lines). Both are
  reachable from `router.rs`.

Est.**: models+mappers 664 + view models 411 = **1,075 lines of pure translation**, of which maybe
400-600 is removable only by changing how records are stored (serde JSON column instead of
decomposed rows) or by deleting one rendering system. Both are architectural, not mechanical. No
spec scenario names a storage column, so the spec gate does not block it. Risk: **high** for storage
(migrations, `plumbing.rs` 884 lines of schema work); **medium** for the renderer.

### e. Duplicated code

Command run in the worktree (jscpd only, no cargo, 3.5 s):

```
cd /workspace/chronicler-engine/tmp/ambition-wt/delete-half
python build.py duplicates --all
# Full build log: logs/build_20261128_224524_1706707.log
```

From `report/jscpd-report.json` (written by that run): **2,630 clones, 18,243 duplicated lines of
103,516 (17.6%), 429 sources.** Split by side (first-file attribution):

| Side | Duplicated lines |
|---|---|
| Test code (`*_tests.rs`, `tests/`, `src/test_support/`) | **17,174** |
| Production code | **1,069** |

So duplication is a test-suite problem, not a production problem. The gate already passes ("no new
production clone of 8+ lines"; 79 production clones in scope, all 5-13 lines).

Most-duplicated files (own duplicated lines): `tests/http/actions.rs` 1,079; `tests/http/prompt_presets.rs`
525; `tests/http/swipe_new.rs` 519; `tests/http/autoplay/run.rs` 505;
`src/adapters/driven/llm/providers/chat_completions_tests.rs` 461; `tests/http/dashboard.rs` 422;
`tests/http/options.rs` 392; `src/application/agents/options/agent_tests.rs` 377.

The largest single test clone is 73 lines inside `src/adapters/driven/storage/settings_tests.rs`
(lines 214-286 vs 287-359), then 43 lines `src/domain/model/generation_tests.rs:53` vs
`tail_tests.rs:45`, then 41 lines in `tests/storage/world_storage.rs:433` vs `662`.

99 function names are defined in more than one test file (helpers and trait-impl methods both counted). Examples: `new_game` in 5 files,
`mock_connection` in 5, `state_in` in 3, and the same test name
`test_a_good_call_is_recorded_with_its_prompts` written 4 times (once per Agent:
`src/application/narration/narrator_tests.rs:427`, `agents/options/agent_tests.rs`,
`agents/quantifier/agent_tests.rs`, `agents/memory/agent_tests.rs`).

Est.**: **8,000-11,000 test lines** recoverable by extracting the repeated setup per file group. No
spec scenario loses a test if each cluster keeps one test. Risk: low-medium (the tests must still
fail when the behaviour breaks; a shared fixture that hides the failing line is a worse test).

### f. Test-only code compiled into production

`Cargo.toml:56-58` sets `default = ["testing"]`, and `build.py:445` builds the binary with
`cargo build --bin chronicler_engine`, i.e. with default features. So the default binary contains:

| Item | Lines | Evidence |
|---|---|---|
| `src/test_support/` (9 modules: `fixtures`, `scripted_model`, `test_app_builder`, `test_data_builder`, `context`, `chat_completions_mock`, `env_guard`, `http`, `quantifier`) | 1,683 | `src/lib.rs:46-52` `#[cfg(feature = "testing")] pub mod test_support;` |
| Storage failure injection | 83 | `src/adapters/driven/storage/test_support.rs` |
| Injection plumbing inside `Storage` | ~90 | `src/adapters/driven/storage/core.rs:79-97, 131-190, 231` |
| Autoplay pause point | 94 | `src/application/autoplay/pause.rs` |
| Test-only constructors on `AppState` / wiring | ~50 | `src/adapters/driving/http/app_state.rs:66`, `src/bootstrap/wiring.rs:168` |

The important part is not the line count, it is the call path: `WriteGuard::write` calls
`self.writes.fail_if_injected(write)?` on **every** committed write in the default build
(`src/adapters/driven/storage/write_guard.rs:33`, `core.rs:103`). A test double sits inside the
production write path.

Could it move? Known: `cargo build --no-default-features` would exclude 1,683 + ~300 lines from the
binary, and **delete no source line**. Moving `test_support` to a dev-dependency requires the tests
to stop being `lib` consumers; the integration test binaries import
`chronicler_engine::test_support::*` (`tests/http/actions.rs:16-20`). No spec scenario is touched
either way. Risk: medium-high (this is the test harness for 474 http tests).

### g. Features VISION.md does not list and no spec covers — owner decisions

VISION.md lists exactly five chosen differences (World/Game, engine-held state, two Narrator Modes,
Autoplay, dashboard). Everything else "was not chosen". Checked against `docs/specs/` and
`router.rs`:

| Feature | Size | Spec coverage | Owner decision |
|---|---|---|---|
| Harper text check (spelling/grammar engine) | prod 177 (`harper_text_checker.rs` 99, `utils/harper.rs` 54, `text_check_service.rs` 23) + 390 unit test + 227 quarantined test lines; dependency `harper-core` (with `opt-level = 2` overrides in `Cargo.toml:86-92`) | only the dashboard card is spec'd (`docs/specs/settings.md` scenarios 20.1, 20.12, 20.13, 20.22); the grammar result itself is not a scenario | **Keep or cut.** Cutting removes a heavy dependency and about 800 lines, but 5 spec files mention the card, so specs change too. |
| `/debug/state`, `/debug/is_busy`, `/debug/backend` | prod 65 (`http/debug/handlers/debug.rs` 35, `application/debug/dto.rs` 21) + 26 test + 159 quarantined test | **spec'd** (`docs/specs/dashboard.md:8-9,104`, `docs/specs/settings.md:15,144`, `docs/specs/changes.md:77`) | Not deletable without breaking specs. Listed only to close the question. |
| Connection test (`POST /connections/test`, `/connections/:id/test`) | prod 102 (`connection_test_service.rs` 79 + wiring) + 130 test | spec'd (`docs/specs/settings.md` 20.19, 20.20) | Not deletable. |
| `diagnostics` feature (`assert_state_consistency`) | ~30 | none | **Candidate.** `game_rules.rs:17,223,244-271`. Not in the default feature set, so it ships in the dev/test graph only. |
| `requires_migration` quarantine | 2,049 lines, 67 tests (`tests/http/requires_migration/`) | by design untagged; count pinned at 67 (`scripts/validate_feature_spec.py:96`, "the count may only go down") | **Candidate.** See h. |
| `war`/`tools`/`old-docs` | `old-docs/` 7 files; `tools/` 28 KB | none | **Candidate**, but not Rust and not counted above. |

Of the 52 route literals, 48 are named verbatim in a spec. One more (`/connections/:id/test`) is
named as `POST /connections/{id}/test`, so 3 routes have no spec text: `/fragment/connections/:id/edit`,
`/assets` and `/data` (static file serving). There is no unused HTTP surface.

### h. The tests side

`tests/` is 47,670 code lines; `src/**/*_tests.rs` adds 20,910.

1. **Duplication is the bulk** — 17,174 duplicated test lines (see e).
2. **Same scenario twice is rare.** 611 scenario tags over 590 distinct `(spec, scenario)` pairs: 16
   pairs carry 2-4 tests, i.e. 21 tags beyond one. Largest: `docs/specs/worlds.md` 25.5 (4 tests),
   `screen.md` 45.17 (3), `autoplay.md` 41.9 (3), `browser_autoplay.md` 42.5 (3). Method: scan of
   `// [spec] SCENARIO: X.Y` comments, the same regex as `scripts/validate_feature_spec.py:52`.
   So an experiment may delete at most 21 integration tests for duplication of scenario coverage.
3. **The quarantine is the one unpinned block.** `tests/http/requires_migration/` = 2,049 lines, 67
   tests, no scenario tag, no scenario requirement. The pin exists to force the count down. Files:
   `fragment.rs` 654, `worlds_fragment_handlers.rs` 494, `connections.rs` 348, `text_check.rs` 227,
   `debug.rs` 159, plus 5 small files. Whether their behaviour is covered elsewhere is **not known**;
   each needs a per-test check before deletion, and `text_check.rs` has no spec at all.
4. **Very long files** are listed in section 1. `tests/test_utils/stub_server.rs` (1,729 lines) is a
   second server implementation next to `tests/test_utils/server.rs` (628 lines, used by
   `tests/bootstrap/run_branches.rs` only). Two ways to get "a server to talk to" is a repeated
   representation. `stub_server` serves the browser tier.
5. **The guardrails/architecture tier** is 8,238 lines and 328 tests. No spec covers it. It enforces
   the coding standards this repo depends on, so deleting it is an owner decision, not an experiment.
6. **The browser tier** is 13,009 code lines (+ about 3,200 lines of browser-only helpers:
   `tests/test_utils/stub_server.rs` 1,729, `browser.rs` 534, `htmx_settle.rs` 326, `wait.rs` 305,
   `screen.rs` 92, `convergence.rs` 55, `stub_fixtures/`). It covers 210 of 590 scenarios through 44
   runner tests and about 250 `check_*` functions. This is the single largest removable block, and
   the only one that requires deleting specs.

Deleting a test only counts when another test covers the same scenario. The only such pairs are the
21 extra tags in item 2, plus whatever case-by-case proof the quarantine work produces.

### i. Dependencies used by one small piece of code

`Cargo.toml` dependencies, with a reference count over `src/` and `tests/`:

| Dependency | Files that use it | Note |
|---|---|---|
| `parking_lot` | **0** (no `parking_lot` in `src/`, `tests/`, or `build.py`) | **Unused.** Removable with no code change. (known) |
| `harper-core` | 3 production files | Only the text check feature (see g). Pulls its own dictionaries. `Cargo.toml:86-92` optimises `harper-core` and `fst`. |
| `pulldown-cmark` | 2 (`http/utils/view_models.rs`, its test) | One 45-line file. |
| `once_cell` | 2 (`prompting/sanitize.rs`, `options/utils/parser.rs`) | `std::sync::LazyLock` exists in the pinned Rust 1.88, so this is replaceable. |
| `clap` | 1 (`src/utils/cli.rs`) | CLI only. |
| `futures-util` | 0 in `src/`, 1 test file (`tests/browser/stub/support.rs:6`) | Dev-only in practice, declared as a runtime dependency. |
| `dotenv`, `tracing-appender`, `tower-http`, `uuid`, `regex` | 1-3 files each | Small surface each. |
| `playwright-rs`, `libc`, `walkdir`, `urlencoding`, `arch-lint`, `syn`, `quote`, `proptest`, `tempfile` | test-only | Already in `[dev-dependencies]`. `libc` and `urlencoding` are each used by exactly one test file. |

Line win: 0 (Cargo.toml only). Value: compile time and binary size, which is track 01's subject.
`parking_lot` is a free deletion.

### j. Comment and doc-comment volume

| Tree | Plain comment | Doc comment |
|---|---|---|
| `src/` | 460 | 1,711 |
| `tests/` | 1,200 | 1,046 |
| **Total** | **1,660** | **2,757** |

4,417 lines are not code. Of that, 664 doc lines are forced by the `CODING_STANDARDS.md` rule that
every `src/` file carries `//! [DOC: ...]` + `//! summary` (2 lines × 332 files). So the removable
comment volume is at most about **3,750 lines**, and removing the mandated headers would break
`scripts/validate_docs.py`. No spec scenario is touched. Risk: low for lines, but this is deleting
knowledge, not duplication.

## 3. Ranked candidates

| # | Category | Candidate | Est. lines (src / tests) | Confidence | Risk | Cheapest experiment that proves it |
|---|---|---|---|---|---|---|
| 1 | e/h | Deduplicate test setup (99 repeated helper names, 17,174 duplicated test lines) | 0 / 8,000-11,000 | known size, guessed recovery | low-med | Rewrite one cluster (`tests/http/actions.rs`, 1,079 dup lines) onto the existing `tests/http/support/` helpers, delete the copies, run `python build.py integration` |
| 2 | h (owner) | Delete the browser tier and its 14 `browser_*.md` specs | 0 / ~15,500 | known size | owner decision | Remove `tests/browser/` + `[[test]] browser` + `browser_*.md`, then `python build.py --no-browser`, then `integration` and `browser` removal from `build.py` |
| 3 | h | Retire `tests/http/requires_migration/` (67 tests, pin may go down) | 0 / 2,049 | size known, coverage unknown | med | For each of the 67 tests, find the spec scenario that covers it; delete only proven duplicates; lower `REQUIRES_MIGRATION_TEST_COUNT` in `scripts/validate_feature_spec.py:96`; run `python build.py integration` |
| 4 | a | Delete the 4 fully unreferenced helpers | 18 / 0 | known | none | Delete, `python build.py clippy` |
| 5 | a | Delete the 28 production API items that only their own unit test calls | ~130 / ~30 test lines | known | low | Delete item + its unit test; `python build.py clippy` then `test-pattern <name> --test-target lib` |
| 6 | b | Flatten the `http/<area>/handlers/` chain (11 areas, 22 files) | ~55 / 0 | known | low-med | Flatten `http/action/` to `http/action.rs`, run `python build.py clippy` and `guardrails` |
| 7 | c | Collapse the 3 Agent hook traits to concrete fields on `AgentRunner` | ~75 / 0 | known | med | Remove `trait_def.rs`, hold `Option<QuantifierAgent>` / `Option<OptionsGeneratorAgent>`; `python build.py clippy` + `test-pattern agent` |
| 8 | d | Delete the second settings write path (`save_settings`) | ~5 / 22 call sites | known | low | Move 22 test call sites to `update_settings`; delete; `python build.py integration` |
| 9 | d | Delete one of the two HTML rendering systems (askama vs `format!`) | ~400-600 / 0 | inferred | med | Convert `http/builders/presets.rs` (the file jscpd pairs with an askama template) to askama, measure; `python build.py integration` |
| 10 | d | Replace `models/` + `mappers/` with serde JSON columns | ~500 of 664 / 0 | guessed | high | Prototype on one table (`worlds`) behind the same `Storage` methods; `python build.py test-pattern world --test-target storage` |
| 11 | i | Remove `parking_lot` from `Cargo.toml` | 0 | known (0 refs) | none | Delete the line, `python build.py clippy` |
| 12 | f | Stop shipping `test_support` in the default binary (`--no-default-features`) | 0 (1,683 leaves the binary, not the tree) | known | med | `cargo build --no-default-features` in a raw target dir; check what the tests still need |
| 13 | j | Trim comments beyond the mandated headers | ~1,500 / ~1,500 | inferred | low | Strip paraphrase comments in `src/domain/model/`; `python build.py clippy` + `vale` |

## How far from half

Half is 44,527 code lines. Honest sum of the rows above, counting only what survives a gate run:

| Block | Lines |
|---|---|
| Test deduplication (#1) | ~9,000 (mid estimate) |
| Browser tier (#2, owner decision) | ~15,500 |
| Quarantine retirement (#3) | ~2,000 |
| Dead code + traits + shallow modules + one renderer + settings path (#4-9) | ~1,000 |
| Comments (#13) | ~1,500 |
| **Total** | **~29,000 of 44,527 (65% of half, 33% of all code)** |

- **Without the owner decisions** (browser tier, comments-as-code): about **12,000 lines, 13% of the
  codebase, 27% of half.**
- **The remaining 15,000 lines cannot come from deletion at all.** They would have to come from
  deleting behaviour that `docs/specs/` requires: 590 scenarios, 48 of 52 routes named in a spec.
  That is a product decision, not a refactor.

The structural cause is the test tier: 68,580 of 89,053 code lines are tests, and the spec gate
requires every one of 590 scenarios to keep a covering test. So the codebase is half-tests and the
tests are half-duplicated setup. Any credible route to "half" starts with a smaller test design
(fewer, shared fixtures; more property-based coverage; one browser tier instead of two), not with
deleting production modules.

## Owner decisions (out of scope for experiments)

1. **Does the browser tier stay?** ~15,500 lines, 210 of 590 scenarios, 44 tests. Cutting it is the
   single biggest deletion available and breaks nothing except 14 spec files.
2. **Does Harper text check stay?** ~800 lines and a heavy dependency, with only its dashboard card
   spec'd.
3. **Do the guardrails/architecture tests stay?** 8,238 lines and 328 tests that enforce
   `CODING_STANDARDS.md`. No spec covers them.
4. **Does `tests/http/requires_migration/` get retired on a schedule?** The pin only ever goes down;
   the block is the one place the spec gate does not reach.
5. **Is the `diagnostics` feature still wanted?** About 30 lines, no spec, not in the default set.
6. **Are `old-docs/` (7 files), `work/` (1,152 markdown files, 119,575 lines) and `tools/` part of
   the codebase for this target?** If yes, the number to delete changes by an order of magnitude.

## Proof of work

Every number above came from one of these commands, run in
`/workspace/chronicler-engine/tmp/ambition-wt/delete-half`:

```
git log --oneline -1                      # d0c84fc1
git status --short                        # empty
python3 <audit>/count_lines.py .          # per-file code/comment/doc/blank -> lines.json
python3 <audit>/deadcode2.py . <audit>/dead2.json
python3 <audit>/spans.py <audit>/dead_sel.json
python build.py duplicates --all          # logs/build_20261128_224524_1706707.log + report/jscpd-report.json
python3 scripts/validate_feature_spec.py  # 590 declared, 590 covered, exit 0
grep -rEn '^\s*(pub\s+)?trait\s+\w+' src
find src -name mod.rs | ...               # 66 mod.rs, 55 pure declarations
grep -rn '#\[test\]\|#\[tokio::test'     # 1,134 in src, 995 in tests
grep -c '^#\+ Scenario' docs/specs/*.md  # 621 headings, 590 ids after the .X filter
```

Scripts written for this audit (kept next to this file): `count_lines.py`, `deadcode.py`,
`deadcode2.py`, `spans.py`, and the jscpd aggregation snippet recorded in section e.
