# Structural diff of `src/` — three checkpoints

- **T0** `cdc8c590` (2026-10-21) — end of the Rust rebuild review response
- **T1** `06375654` (2026-12-05) — commit of the 2026-12-05 architecture review
- **T2** `d86983f3` (2026-12-12) — current main (tip at time of analysis)

Build-free measurement: `git archive` of each commit, read with a Python source reader. No `cargo`, no `rustc`, no `python build.py`. Every number here is reproducible with `python3 tmp/arch-drift-2026-12-12/arch_diff.py` on the same three hashes. Raw numbers: `structure-diff.json`.

**Definitions.**

- *Production file*: `src/**/*.rs` except `*_tests.rs` and `src/test_support/`.
- *LOC*: non-blank lines after blanking comments and removing inline `#[cfg(test)]` items, so the number is production code only. A comment-only line is blanked and therefore not counted; a trailing comment on a code line leaves that line counted.
- *`pub` item*: `pub fn|struct|enum|trait|type|const` at line start, matching the six kinds the brief names. `pub mod` and `pub use` (module plumbing and re-exports) are excluded; `pub(crate)`/`pub(super)` are counted separately as *restricted* and kept out of the `pub` column. Cross-check: the T2 open count is 923, equal to `grep -rE "^\s*pub (fn|struct|enum|trait|type|const) " src --include=*.rs` over the same file set.
- *Subsystem*: `src/<layer>/<subsystem>`; adapters keep a third segment (`adapters/driven/storage`, `adapters/driving/http`). `(root)` is `src/lib.rs`, `src/main.rs`, `src/error.rs`.
- *pub per 100 LOC*: open `pub` items / production LOC × 100 — an interface-to-body ratio; higher means more surface per unit of logic.

## Executive summary

1. `src/` grew 14,541 → 18,069 → 18,648 production LOC (206 → 230 → 233 files). T0→T1 (+3,528 LOC, +24 %) went to `domain/model` +794, `adapters/driving/http` +701, `adapters/driven/storage` +620, `application/generation` +325 plus the new `application/autoplay` (4 files, 215 LOC); T1→T2 (+579 LOC, +3.2 %) went to `adapters/driving/http` +311, `adapters/driven/storage` +137, `domain/model` +55.
2. Interface surface: open `pub` items per 100 LOC 4.6 → 5.0 → 4.9 tree-wide; `domain/model` 9.4 → 10.09 → 10.38, `application/agents` 2.65 → 3.26 → 3.21, `adapters/driven/storage` 3.74 → 3.45 → 3.38, `application/games` 7.01 → 6.97 → 6.43, `application/pipeline` 0.81 → 0.75 → 0.75 (deepest: 5 open `pub` items over 666 LOC). `pub trait`s went 5 → 6 → 6 with 9 → 11 → 11 methods in total: ports did not widen.
3. Cross-subsystem edges: 74 → 83 → 83 distinct `(from, to)` pairs. T0→T1 added 10 (6 of them into or out of `application/autoplay`) and removed 1; T1→T2 added 0, removed 0 and re-weighted 14 existing pairs, the largest `adapters/driven/storage -> domain/model` 69→77 and `adapters/driving/http -> domain/model` 70→78.
4. `#[cfg(feature = "testing")]` sites in production files: 24 → 23 → 39 (exclusive `#[cfg(feature = "testing")]` form 22 → 21 → 37), in 8 → 9 → 19 files; T1→T2 added 16 sites in 10 files, 6 in `domain/model/message.rs`, and removed none.
5. Guardrails: `arch-lint.toml` scopes identical at all three checkpoints; `deny-scope-dep` pairs 24 → 30 → 30 (6 added at T0→T1, none ever removed) and one `restrict-use` rule appeared at T0→T1. Allowlist entries in `tests/infrastructure/guardrails/` went 143 → 70 → 71 while the array count rose 20 → 23 → 24; T1→T2 added one entry (`WRITES_DISABLED_ALLOWED` in `guardrails/mod.rs`) and removed none.
6. Struct shapes: `Game` 18 → 18 → 11 fields (eight separate mode, preset and options fields collapsed into one `settings: GameSettings` of 6 fields, and `NewGame` fell 13 → 7); `DbCharacter` 16 → 7 (its eight sheet columns became `DbCharacterSheet`, 8 fields) and `DbPersona` 13 → 4; `AppState` held 10 fields at every checkpoint and `Job` 5 → 6.

---

## 1. Top-level module map and growth

### 1a. Files and production LOC

| subsystem | files T0 | T1 | T2 | LOC T0 | T1 | T2 | ΔLOC T0→T1 | ΔLOC T1→T2 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `adapters/driving/http` | 56 | 66 | 69 | 3,665 | 4,366 | 4,677 | +701 | +311 |
| `adapters/driven/storage` | 31 | 33 | 33 | 2,912 | 3,532 | 3,669 | +620 | +137 |
| `domain/model` | 36 | 42 | 42 | 2,436 | 3,230 | 3,285 | +794 | +55 |
| `application/agents` | 17 | 22 | 22 | 906 | 1,011 | 1,027 | +105 | +16 |
| `application/generation` | 3 | 3 | 3 | 550 | 875 | 885 | +325 | +10 |
| `application/prompting` | 10 | 9 | 9 | 584 | 845 | 870 | +261 | +25 |
| `application/pipeline` | 2 | 2 | 2 | 371 | 666 | 666 | +295 | +0 |
| `bootstrap` | 6 | 6 | 6 | 644 | 670 | 666 | +26 | -4 |
| `adapters/driven/llm` | 11 | 9 | 9 | 681 | 617 | 619 | -64 | +2 |
| `application` | 9 | 9 | 9 | 537 | 581 | 586 | +44 | +5 |
| `application/games` | 4 | 4 | 4 | 485 | 531 | 544 | +46 | +13 |
| `(root)` | 3 | 3 | 3 | 242 | 265 | 265 | +23 | +0 |
| `application/narration` | 2 | 2 | 2 | 157 | 245 | 251 | +88 | +6 |
| `application/autoplay` | 0 | 4 | 4 | 0 | 215 | 216 | · | +1 |
| `application/ports` | 3 | 3 | 3 | 92 | 121 | 123 | +29 | +2 |
| `adapters/driven/text_check` | 2 | 2 | 2 | 101 | 101 | 101 | +0 | +0 |
| `utils` | 2 | 2 | 2 | 83 | 84 | 84 | +1 | +0 |
| `adapters/driven/utils` | 3 | 3 | 3 | 64 | 83 | 83 | +19 | +0 |
| `application/debug` | 2 | 2 | 2 | 23 | 23 | 23 | +0 | +0 |
| `adapters/driven` | 1 | 1 | 1 | 4 | 4 | 4 | +0 | +0 |
| `adapters` | 1 | 1 | 1 | 2 | 2 | 2 | +0 | +0 |
| `adapters/driving` | 1 | 1 | 1 | 1 | 1 | 1 | +0 | +0 |
| `domain` | 1 | 1 | 1 | 1 | 1 | 1 | +0 | +0 |
| **total** | **206** | **230** | **233** | **14,541** | **18,069** | **18,648** | **+3,528** | **+579** |

### 1b. Interface surface: `pub` items and `pub` per 100 LOC

| subsystem | pub T0 | T1 | T2 | pub/100LOC T0 | T1 | T2 | restricted `pub` T2 |
|---|---:|---:|---:|---:|---:|---:|---:|
| `adapters/driving/http` | 110 | 157 | 166 | 3 | 3.6 | 3.55 | 17 |
| `adapters/driven/storage` | 109 | 122 | 124 | 3.74 | 3.45 | 3.38 | 28 |
| `domain/model` | 229 | 326 | 341 | 9.4 | 10.09 | 10.38 | 7 |
| `application/agents` | 24 | 33 | 33 | 2.65 | 3.26 | 3.21 | 17 |
| `application/generation` | 28 | 47 | 47 | 5.09 | 5.37 | 5.31 | 0 |
| `application/prompting` | 20 | 36 | 38 | 3.42 | 4.26 | 4.37 | 10 |
| `application/pipeline` | 3 | 5 | 5 | 0.81 | 0.75 | 0.75 | 0 |
| `bootstrap` | 5 | 5 | 5 | 0.78 | 0.75 | 0.75 | 6 |
| `adapters/driven/llm` | 25 | 18 | 18 | 3.67 | 2.92 | 2.91 | 1 |
| `application` | 50 | 51 | 51 | 9.31 | 8.78 | 8.7 | 0 |
| `application/games` | 34 | 37 | 35 | 7.01 | 6.97 | 6.43 | 6 |
| `(root)` | 11 | 11 | 11 | 4.55 | 4.15 | 4.15 | 0 |
| `application/narration` | 7 | 12 | 12 | 4.46 | 4.9 | 4.78 | 0 |
| `application/autoplay` | 0 | 13 | 13 | · | 6.05 | 6.02 | 0 |
| `application/ports` | 12 | 15 | 15 | 13.04 | 12.4 | 12.2 | 0 |
| `adapters/driven/text_check` | 2 | 2 | 2 | 1.98 | 1.98 | 1.98 | 0 |
| `utils` | 5 | 6 | 6 | 6.02 | 7.14 | 7.14 | 0 |
| `adapters/driven/utils` | 0 | 0 | 0 | 0 | 0 | 0 | 6 |
| **total** | **675** | **897** | **923** | **4.6** | **5.0** | **4.9** | **98** |

Subsystems with fewer than 25 LOC at every checkpoint are left out of 1b: `adapters`, `adapters/driven`, `adapters/driving`, `domain` (1–4 LOC module roots each). Their LOC is still in 1a.

### 1c. Files added and removed

**T0→T1** — 30 added, 6 removed.

| added | LOC at the later checkpoint |
|---|---:|
| `src/adapters/driving/http/utils/answer_words.rs` | 253 |
| `src/adapters/driven/storage/changes.rs` | 170 |
| `src/domain/model/change.rs` | 149 |
| `src/adapters/driven/llm/providers/chat_completions.rs` | 142 |
| `src/domain/model/history_cut.rs` | 124 |
| `src/application/autoplay/driver.rs` | 114 |
| `src/application/agents/memory/parser.rs` | 106 |
| `src/adapters/driving/http/screen/handlers/parts.rs` | 89 |
| `src/adapters/driving/http/screen/handlers/screen.rs` | 79 |
| `src/application/prompting/builders/story_memory.rs` | 76 |
| `src/application/agents/room_context.rs` | 72 |
| `src/application/autoplay/pause.rs` | 72 |
| `src/application/agents/memory/prompt.rs` | 56 |
| `src/domain/model/memory_entry.rs` | 54 |
| `src/domain/model/prompt_part.rs` | 54 |
| `src/domain/model/generation_parameters.rs` | 52 |
| `src/application/agents/memory/agent.rs` | 44 |
| `src/adapters/driving/http/layout/handlers/action_controls.rs` | 42 |
| `src/adapters/driving/http/utils/request_layers.rs` | 39 |
| `src/adapters/driven/storage/write_guard.rs` | 34 |
| `src/adapters/driving/http/autoplay/handlers/autoplay.rs` | 28 |
| `src/application/autoplay/budget.rs` | 26 |
| `src/domain/model/state/event_record.rs` | 16 |
| `src/domain/model/saved_games_page.rs` | 15 |
| `src/adapters/driving/http/screen/handlers/mod.rs` | 4 |
| `src/application/agents/memory/mod.rs` | 4 |
| `src/application/autoplay/mod.rs` | 3 |
| `src/adapters/driving/http/autoplay/handlers/mod.rs` | 2 |
| `src/adapters/driving/http/autoplay/mod.rs` | 1 |
| `src/adapters/driving/http/screen/mod.rs` | 1 |

| removed | LOC at the earlier checkpoint |
|---|---:|
| `src/application/prompting/utils/context.rs` | 77 |
| `src/adapters/driven/llm/providers/ollama.rs` | 73 |
| `src/adapters/driven/llm/providers/openrouter.rs` | 59 |
| `src/adapters/driven/llm/providers/deepseek.rs` | 39 |
| `src/domain/model/state/trigger_context.rs` | 15 |
| `src/application/prompting/utils/mod.rs` | 1 |

**T1→T2** — 3 added, 0 removed.

| added | LOC at the later checkpoint |
|---|---:|
| `src/adapters/driving/http/games/templates/game_settings.rs` | 278 |
| `src/adapters/driving/http/games/forms.rs` | 95 |
| `src/adapters/driving/http/games/templates/header.rs` | 9 |

### 1d. Files that grew or shrank by ≥ 100 LOC

| file | Δ T0→T1 | Δ T1→T2 | LOC T0 | T1 | T2 |
|---|---:|---:|---:|---:|---:|
| `src/application/generation/gate.rs` | +318 | · | 515 | 833 | 842 |
| `src/application/pipeline/job.rs` | +295 | · | 370 | 665 | 665 |
| `src/adapters/driven/storage/utils/plumbing.rs` | +225 | · | 430 | 655 | 693 |
| `src/application/prompting/assembler.rs` | +194 | · | 310 | 504 | 501 |
| `src/adapters/driving/http/games/templates/games.rs` | · | -129 | 155 | 200 | 71 |
| `src/domain/model/settings.rs` | +113 | · | 414 | 527 | 550 |
| `src/adapters/driven/storage/transaction.rs` | +108 | · | 274 | 382 | 393 |

No other production file moved by 100 LOC or more in either transition.

---

## 2. Cross-module dependency graph (`use crate::…`)

Distinct `(from_subsystem, to_subsystem)` pairs after dropping self-subsystem imports: **74 at T0, 83 at T1, 83 at T2**. Each pair counts expanded `use` paths, so one braced multi-item `use` counts one per item. `(root)` as a target is only ever `crate::error::…` (103 imports at T2), so read it as "the shared error module". The full matrix is in `structure-diff.json` → `imports`.

### 2a. New and removed edges

| edge | change | count |
|---|---|---:|
| `application/autoplay -> application/generation` | **new** in T0→T1 | 7 |
| `application/autoplay -> domain/model` | **new** in T0→T1 | 4 |
| `application/agents -> application/prompting` | **new** in T0→T1 | 3 |
| `application/autoplay -> application/pipeline` | **new** in T0→T1 | 3 |
| `adapters/driven/utils -> domain/model` | **new** in T0→T1 | 2 |
| `adapters/driving/http -> application/autoplay` | **new** in T0→T1 | 2 |
| `application -> application/generation` | **new** in T0→T1 | 1 |
| `application/generation -> application` | **new** in T0→T1 | 1 |
| `application/pipeline -> application/autoplay` | **new** in T0→T1 | 1 |
| `bootstrap -> application/autoplay` | **new** in T0→T1 | 1 |
| `application/agents -> test_support` | **gone** in T0→T1 | was 2 |

### 2b. Edges that grew by ≥ 50 % and ≥ 3 imports

| edge | T0 | T1 | T2 | growth |
|---|---:|---:|---:|---|
| `application/prompting -> domain/model` | 15 | 27 | 28 | T0→T1: 15→27 (+80.0 %) |
| `application/narration -> domain/model` | 12 | 18 | 19 | T0→T1: 12→18 (+50.0 %) |
| `adapters/driven/llm -> domain/model` | 3 | 12 | 12 | T0→T1: 3→12 (+300.0 %) |
| `application/agents -> (root)` | 6 | 11 | 11 | T0→T1: 6→11 (+83.3 %) |
| `application/agents -> application/ports` | 3 | 8 | 8 | T0→T1: 3→8 (+166.7 %) |
| `application/narration -> application/prompting` | 5 | 8 | 8 | T0→T1: 5→8 (+60.0 %) |
| `adapters/driving/http -> application/generation` | 2 | 7 | 7 | T0→T1: 2→7 (+250.0 %) |
| `application/ports -> domain/model` | 3 | 5 | 6 | T0→T1: 3→5 (+66.7 %) |
| `application/pipeline -> application/prompting` | 2 | 4 | 4 | T0→T1: 2→4 (+100.0 %) |
| `application/games -> application/generation` | 2 | 3 | 4 | T0→T1: 2→3 (+50.0 %) |
| `adapters/driven/llm -> adapters/driven/utils` | 1 | 3 | 3 | T0→T1: 1→3 (+200.0 %) |
| `application/pipeline -> application/narration` | 2 | 3 | 3 | T0→T1: 2→3 (+50.0 %) |
| `application/ports -> (root)` | 2 | 3 | 3 | T0→T1: 2→3 (+50.0 %) |

No edge met that threshold in T1→T2. The largest T1→T2 re-weightings are `adapters/driving/http -> domain/model` 70→78 (+11 %) and `adapters/driven/storage -> domain/model` 69→77 (+12 %).

### 2c. Heaviest edges at T2

| # | edge | T0 | T1 | T2 |
|---:|---|---:|---:|---:|
| 1 | `adapters/driving/http -> domain/model` | 61 | 70 | 78 |
| 2 | `adapters/driven/storage -> domain/model` | 56 | 69 | 77 |
| 3 | `application/agents -> domain/model` | 33 | 48 | 50 |
| 4 | `adapters/driven/storage -> (root)` | 39 | 40 | 40 |
| 5 | `application/pipeline -> domain/model` | 23 | 32 | 32 |
| 6 | `application/generation -> domain/model` | 24 | 28 | 28 |
| 7 | `application/prompting -> domain/model` | 15 | 27 | 28 |
| 8 | `application/games -> domain/model` | 21 | 24 | 25 |
| 9 | `application/narration -> domain/model` | 12 | 18 | 19 |
| 10 | `adapters/driving/http -> application` | 13 | 17 | 18 |
| 11 | `application -> domain/model` | 14 | 17 | 18 |
| 12 | `bootstrap -> domain/model` | 17 | 18 | 18 |
| 13 | `adapters/driven/llm -> domain/model` | 3 | 12 | 12 |
| 14 | `adapters/driving/http -> (root)` | 10 | 12 | 11 |
| 15 | `application/agents -> (root)` | 6 | 11 | 11 |
| 16 | `bootstrap -> application` | 11 | 11 | 11 |
| 17 | `application -> (root)` | 10 | 10 | 10 |
| 18 | `domain/model -> (root)` | 8 | 9 | 9 |
| 19 | `application/agents -> application/ports` | 3 | 8 | 8 |
| 20 | `application/narration -> application/prompting` | 5 | 8 | 8 |

### 2d. `#[cfg(feature = "testing")]` sites in production files

Sites (any `cfg`/`cfg_attr` naming `feature = "testing"`): **24 at T0, 23 at T1, 39 at T2**; the exclusive `#[cfg(feature = "testing")]` form: 22 / 21 / 37.

| file | T0 | T1 | T2 |
|---|---:|---:|---:|
| `src/adapters/driven/storage/core.rs` | 12 | 12 | 12 |
| `src/domain/model/message.rs` | 0 | 0 | 6 |
| `src/lib.rs` | 3 | 3 | 3 |
| `src/adapters/driven/llm/providers/mock.rs` | 0 | 0 | 2 |
| `src/adapters/driven/storage/mod.rs` | 2 | 2 | 2 |
| `src/adapters/driven/storage/settings.rs` | 0 | 0 | 1 |
| `src/adapters/driven/storage/stories.rs` | 0 | 1 | 1 |
| `src/adapters/driving/http/app_state.rs` | 1 | 1 | 1 |
| `src/application/autoplay/pause.rs` | 0 | 0 | 1 |
| `src/application/connection_test_service.rs` | 1 | 1 | 1 |
| `src/application/games/catalogue.rs` | 0 | 0 | 1 |
| `src/application/games/view_query.rs` | 0 | 1 | 1 |
| `src/application/generation/job_tasks.rs` | 0 | 0 | 1 |
| `src/application/narration/narrator.rs` | 0 | 1 | 1 |
| `src/application/prompting/token_budget.rs` | 0 | 0 | 1 |
| `src/bootstrap/wiring.rs` | 1 | 1 | 1 |
| `src/domain/model/game.rs` | 0 | 0 | 1 |
| `src/domain/model/prompt_part.rs` | 0 | 0 | 1 |
| `src/domain/model/trigger.rs` | 0 | 0 | 1 |
| `src/application/agents/options/agent.rs` | 2 | 0 | 0 |
| `src/application/agents/quantifier/agent.rs` | 2 | 0 | 0 |
| **total** | **24** | **23** | **39** |

**T0→T1** — 3 added, 4 removed, in 5 files.

| file | site | line | decorated declaration |
|---|---|---:|---|
| `src/adapters/driven/storage/stories.rs` | **new** | 115 | `fn messages(&self, game: GameId) -> Result<Vec<Message>, EngineError>` |
| `src/application/agents/options/agent.rs` | removed | 12 | `use crate::application::ports::llm_provider::LlmProvider` |
| `src/application/agents/options/agent.rs` | removed | 39 | `fn with_provider(name: String, provider: Arc<dyn LlmProvider>) -> Self` |
| `src/application/agents/quantifier/agent.rs` | removed | 12 | `use crate::application::ports::llm_provider::LlmProvider` |
| `src/application/agents/quantifier/agent.rs` | removed | 42 | `fn with_provider(name: String, provider: Arc<dyn LlmProvider>) -> Self` |
| `src/application/games/view_query.rs` | **new** | 185 | `fn story_messages(&self, game_id: GameId) -> Result<Vec<Message>, Appl` |
| `src/application/narration/narrator.rs` | **new** | 125 | `fn recorder(&self) -> &Arc<LlmCallRecorder>` |

**T1→T2** — 16 added, 0 removed, in 10 files.

| file | site | line | decorated declaration |
|---|---|---:|---|
| `src/adapters/driven/llm/providers/mock.rs` | **new** | 31 | `fn with_fail(mut self) -> Self` |
| `src/adapters/driven/llm/providers/mock.rs` | **new** | 37 | `fn with_prompt_responses(mut self, v: Vec<String>) -> Self` |
| `src/adapters/driven/storage/settings.rs` | **new** | 95 | `fn save_settings(&self, settings: &AppSettings) -> Result<(), EngineEr` |
| `src/application/autoplay/pause.rs` | **new** | 69 | `fn wait_paused(&self, timeout_ms: u64) -> bool` |
| `src/application/games/catalogue.rs` | **new** | 153 | `fn active_game(&self) -> Result<Option<Game>, ApplicationError>` |
| `src/application/generation/job_tasks.rs` | **new** | 25 | `fn running(&self) -> usize` |
| `src/application/prompting/token_budget.rs` | **new** | 34 | `const fn fallback() -> Self` |
| `src/domain/model/game.rs` | **new** | 89 | `fn set_preset_id(&mut self, preset_type: PresetType, id: String)` |
| `src/domain/model/message.rs` | **new** | 75 | `fn swipe_count(&self) -> usize` |
| `src/domain/model/message.rs` | **new** | 88 | `fn event_header(&self) -> Option<&str>` |
| `src/domain/model/message.rs` | **new** | 93 | `fn impersonated(&self) -> bool` |
| `src/domain/model/message.rs` | **new** | 98 | `fn guide_text(&self) -> Option<&str>` |
| `src/domain/model/message.rs` | **new** | 103 | `fn impersonate_direction(&self) -> Option<&str>` |
| `src/domain/model/message.rs` | **new** | 109 | `fn is_guided(&self) -> bool` |
| `src/domain/model/prompt_part.rs` | **new** | 51 | `fn assistant(text: impl Into<String>) -> Self` |
| `src/domain/model/trigger.rs` | **new** | 86 | `fn is_currently_meeting(&self, character_id: &str) -> bool` |

---

## 3. Architecture guardrails and exemptions

### 3a. `arch-lint.toml`

- Scopes: 12 at T0, 12 at T1, 12 at T2 — the same set.
- `restrict-use` rules: 0 → 1 → 1.
- Built-in rules switched off: 2 → 7 → 7 (`no-unwrap-expect`, `no-sync-io`, `no-error-swallowing`, `no-silent-result-drop`, `require-thiserror`, `require-tracing`, `tracing-env-init`).

`[[deny-scope-dep]]` rules, decomposed into one row per `(from, to)` pair: **24 at T0, 30 at T1, 30 at T2**.

| from | to | T0 | T1 | T2 | note |
|---|---|:--:|:--:|:--:|---|
| `agent-edge` | `storage` | ✓ | ✓ | ✓ |  |
| `application` | `driven-llm` | — | ✓ | ✓ | **added T0→T1** |
| `application` | `driven-text-check` | — | ✓ | ✓ | **added T0→T1** |
| `application` | `server` | ✓ | ✓ | ✓ |  |
| `application` | `storage-models` | ✓ | ✓ | ✓ |  |
| `bootstrap` | `storage-models` | ✓ | ✓ | ✓ |  |
| `driven-llm` | `driven-text-check` | ✓ | ✓ | ✓ |  |
| `driven-text-check` | `driven-llm` | ✓ | ✓ | ✓ |  |
| `model` | `application` | ✓ | ✓ | ✓ |  |
| `model` | `bootstrap` | — | ✓ | ✓ | **added T0→T1** |
| `model` | `driven-llm` | — | ✓ | ✓ | **added T0→T1** |
| `model` | `driven-text-check` | — | ✓ | ✓ | **added T0→T1** |
| `model` | `narrative` | ✓ | ✓ | ✓ |  |
| `model` | `server` | ✓ | ✓ | ✓ |  |
| `model` | `storage` | ✓ | ✓ | ✓ |  |
| `model` | `storage-models` | ✓ | ✓ | ✓ |  |
| `model` | `test-support` | — | ✓ | ✓ | **added T0→T1** |
| `narrative` | `storage-models` | ✓ | ✓ | ✓ |  |
| `ports` | `bootstrap` | ✓ | ✓ | ✓ |  |
| `ports` | `driven-llm` | ✓ | ✓ | ✓ |  |
| `ports` | `driven-text-check` | ✓ | ✓ | ✓ |  |
| `ports` | `narrative` | ✓ | ✓ | ✓ |  |
| `ports` | `server` | ✓ | ✓ | ✓ |  |
| `ports` | `storage` | ✓ | ✓ | ✓ |  |
| `ports` | `storage-models` | ✓ | ✓ | ✓ |  |
| `ports` | `test-support` | ✓ | ✓ | ✓ |  |
| `server` | `storage` | ✓ | ✓ | ✓ |  |
| `server` | `storage-models` | ✓ | ✓ | ✓ |  |
| `storage` | `application` | ✓ | ✓ | ✓ |  |
| `test-support` | `storage-models` | ✓ | ✓ | ✓ |  |

T0→T1: added 6 pairs, removed 0. T1→T2: added 0, removed 0.

`[[restrict-use]]` rules added at T0→T1: `model-has-no-runtime-or-io` on scope `model` denying `axum::**`, `reqwest::**`, `rusqlite::**`, `std::fs::**`, `std::net::**`, `tokio::**`.

### 3b. Guardrail allowlists (`tests/infrastructure/guardrails/`)

Guardrail files present: T0: 7 files / 20 allowlist arrays / 143 entries, T1: 8 files / 23 allowlist arrays / 70 entries, T2: 9 files / 24 allowlist arrays / 71 entries. An allowlist entry is one element of the array, so a row with a reason string counts once.

**T0→T1** — 35 entries added, 108 removed, across 20 arrays (an entry counts as added or removed when its text or its allowlist changed, so a rewritten reason shows in both columns).

| allowlist | entries before → after | added | removed |
|---|---|---|---|
| `answer_words.rs::HTML_ANSWER_ALLOWED` | 0 → 2 | `( "test_form_connection_handler", "its result is content that is not stored: a failed Test is a result, not a failed request", )`<br>`( "test_saved_connection_handler", "its result is content that is not stored: a failed Test is a result, not a failed request", )` | — |
| `core_boundaries.rs::APPLICATION_STORAGE_IMPORTERS` | 0 → 9 | `AllowedFile { path: "application/games/active.rs", reason: "the active-Game pointer touches the `updated_at` of the Game it switches to", }`<br>`AllowedFile { path: "application/games/catalogue.rs", reason: "the Game lifecycle lists, reads, creates and renames the saved Games", }`<br>`AllowedFile { path: "application/games/view_query.rs", reason: "the read-side queries read the Game, its world, its story, its dock records \ and its LLM messages", }`<br>`AllowedFile { path: "application/generation/gate.rs", reason: "the writer opens every game-record transaction with its `TxToken`", }`<br>`AllowedFile { path: "application/persona_catalogue.rs", reason: "the persona catalogue lists the stored personas", }`<br>`AllowedFile { path: "application/pipeline/job.rs", reason: "the Job reads the settings, the Game, its world bundle and its story \ between its steps", }`<br>`AllowedFile { path: "application/prompt_preset_service.rs", reason: "the preset service reads, saves and deletes the prompt presets", }`<br>`AllowedFile { path: "application/settings_service.rs", reason: "the settings service reads and updates the stored settings", }`<br>`AllowedFile { path: "application/world_catalogue.rs", reason: "the world catalogue lists, saves and deletes the stored worlds", }` | — |
| `core_boundaries.rs::ASYNC_ALLOWED` | 0 → 1 | `AllowedFile { path: "application/generation/job_tasks.rs", reason: "a tier-1 test awaits the tokio `JoinHandle` of each Job task, \ which only an async wait can do", }` | — |
| `core_boundaries.rs::SYNCHRONOUS_CORE_SCOPES` | 0 → 3 | `"adapters/driven/storage/"`<br>`"application/"`<br>`"domain/"` | — |
| `layers.rs::UNSAFE_COLLECTIONS` | 6 → 6 | `"BTreeMap"`<br>`"HashMap"`<br>`"HashSet"`<br>`"LinkedList"`<br>`"Vec"`<br>`"VecDeque"` | `"BTreeMap<"`<br>`"HashMap<"`<br>`"HashSet<"`<br>`"LinkedList<"`<br>`"Vec<"`<br>`"VecDeque<"` |
| `location.rs::SPECIAL_FILES` | 4 → 0 | — | `"e2e"`<br>`"integration"`<br>`"mod"`<br>`"system"` |
| `screen.rs::DRAFT_CONTROL_EXCEPTIONS` | 0 → 1 | `DraftControlException { path: "adapters/driving/http/builders/forms.rs", reason: "the field builder: its literals hold no form, and the screen sweep checks where the fields render", }` | — |
| `screen.rs::DRAFT_FORM_MARKERS` | 0 → 2 | `"data-dialog-form"`<br>`"data-shell-form"` | — |
| `structure.rs::MODULE_DOC_EXEMPTIONS` | 3 → 0 | — | `"lib.rs"`<br>`"main.rs"`<br>`"test_support/"` |
| `structure.rs::MODULE_DOC_EXEMPT_FILES` | 0 → 2 | `"lib.rs"`<br>`"main.rs"` | — |
| `structure.rs::MODULE_DOC_EXEMPT_PREFIXES` | 0 → 1 | `"test_support/"` | — |
| `unit_test_allowlist.rs::LEGACY_UNIT_TEST_FILES` | 78 → 0 | — | `"adapters/driven/llm/providers/deepseek_tests.rs"`<br>`"adapters/driven/llm/providers/mock_tests.rs"`<br>`"adapters/driven/llm/providers/ollama_tests.rs"`<br>`"adapters/driven/llm/providers/openrouter_tests.rs"`<br>`"adapters/driven/llm/transport/utils/request_tests.rs"`<br>`"adapters/driven/llm/transport/utils/response_tests.rs"`<br>`"adapters/driven/storage/characters_tests.rs"`<br>`"adapters/driven/storage/core_tests.rs"`<br>`"adapters/driven/storage/db_tests.rs"`<br>`"adapters/driven/storage/games_tests.rs"`<br>`"adapters/driven/storage/llm_messages_tests.rs"`<br>`"adapters/driven/storage/mappers/llm_message_tests.rs"`<br>`"adapters/driven/storage/personas_tests.rs"`<br>`"adapters/driven/storage/presets_tests.rs"`<br>`"adapters/driven/storage/settings_tests.rs"`<br>`"adapters/driven/storage/utils/plumbing_tests.rs"`<br>`"adapters/driven/storage/worlds_tests.rs"`<br>`"adapters/driven/text_check/harper_text_checker_tests.rs"`<br>`"adapters/driven/utils/harper_tests.rs"`<br>`"adapters/driving/http/action/handlers/actions_tests.rs"`<br>`"adapters/driving/http/app_state_tests.rs"`<br>`"adapters/driving/http/builders/presets_tests.rs"`<br>`"adapters/driving/http/chat_window/handlers/chat_window_tests.rs"`<br>`"adapters/driving/http/debug/handlers/debug_tests.rs"`<br>`"adapters/driving/http/error_tests.rs"`<br>`"adapters/driving/http/games/handlers/games_tests.rs"`<br>`"adapters/driving/http/history/handlers/history_tests.rs"`<br>`"adapters/driving/http/layout/handlers/endpoints_tests.rs"`<br>`"adapters/driving/http/mod_tests.rs"`<br>`"adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs"`<br>`"adapters/driving/http/prompt_presets/templates/prompt_presets_tests.rs"`<br>`"adapters/driving/http/settings/handlers/settings_tests.rs"`<br>`"adapters/driving/http/settings/templates/settings_tests.rs"`<br>`"adapters/driving/http/templates_tests.rs"`<br>`"adapters/driving/http/utils/handler_helpers_tests.rs"`<br>`"adapters/driving/http/utils/response_tests.rs"`<br>`"adapters/driving/http/utils/template_helpers_tests.rs"`<br>`"adapters/driving/http/utils/view_mappers_tests.rs"`<br>`"adapters/driving/http/utils/view_models_tests.rs"`<br>`"adapters/driving/http/view_models_tests.rs"`<br>`"adapters/driving/http/worlds/handlers/worlds_tests.rs"`<br>`"application/agents/options/prompt_tests.rs"`<br>`"application/agents/options/utils/parser_tests.rs"`<br>`"application/agents/quantifier/prompt_tests.rs"`<br>`"application/agents/quantifier/utils/orchestration_tests.rs"`<br>`"application/agents/quantifier/utils/parser_tests.rs"`<br>`"application/agents/runner_tests.rs"`<br>`"application/connection_test_service_tests.rs"`<br>`"application/games/catalogue_tests.rs"`<br>`"application/games/view_query_tests.rs"`<br>`"application/llm_recorder_tests.rs"`<br>`"application/persona_catalogue_tests.rs"`<br>`"application/ports/llm_provider_tests.rs"`<br>`"application/ports/text_checker_tests.rs"`<br>`"application/prompt_preset_service_tests.rs"`<br>`"application/settings_service_tests.rs"`<br>`"application/text_check_service_tests.rs"`<br>`"application/world_catalogue_tests.rs"`<br>`"bootstrap/load_tests.rs"`<br>`"bootstrap/run_tests.rs"`<br>`"bootstrap/wiring_tests.rs"`<br>`"domain/model/action_tests.rs"`<br>`"domain/model/agent_tests.rs"`<br>`"domain/model/character_tests.rs"`<br>`"domain/model/game_tests.rs"`<br>`"domain/model/llm_backend_tests.rs"`<br>`"domain/model/map_tests.rs"`<br>`"domain/model/message_tests.rs"`<br>`"domain/model/prompt_preset_tests.rs"`<br>`"domain/model/scenario_tests.rs"`<br>`"domain/model/settings_tests.rs"`<br>`"domain/model/state/generation_status_tests.rs"`<br>`"domain/model/template_tests.rs"`<br>`"domain/model/trigger_tests.rs"`<br>`"domain/model/utils/xml_tests.rs"`<br>`"domain/model/world_tests.rs"`<br>`"error_tests.rs"`<br>`"utils/cli_tests.rs"` |
| `unit_test_allowlist.rs::SEAM_CONTRACT_FILES` | 3 → 0 | — | `"application/agents/options/agent_tests.rs"`<br>`"application/agents/quantifier/agent_tests.rs"`<br>`"application/narration/narrator_tests.rs"` |
| `unit_test_allowlist.rs::TEST_MARKERS` | 7 → 0 | — | `"#[rstest]"`<br>`"#[test]"`<br>`"#[tokio::test"`<br>`"proptest!"]; const PURE_DOMAIN_PREFIX: &str = "domain/model/"; fn first_test_line(content: &str) -> Option<usize> { content .lines() .position(|line| { TEST_MARKERS .iter() .any(|marker| line.trim_start().starts_with(ma…`<br>`) -> Vec<Violation> { let mut violations = Vec::new(); for listed in legacy { if !files.iter().any(|file| file.path == *listed) { violations.push(Violation::error( listed, 1, "this legacy unit-test entry names no file: d…`<br>`legacy: &[&str]`<br>`seam_contracts: &[&str]` |
| `walker_rows.rs::BANNED_NAME_ROWS` | 2 → 2 | `BannedNameRow { rule: 1, reason: "Every read and write names its Game. The active-Game pointer lives in \ `ActiveGame`, so a `static` item or an `Atomic*` type in the storage adapter \ would be a second hidden Game id.",…`<br>`BannedNameRow { rule: 6, reason: "The guard never spans a model call. `gate.rs` holds the guard for one \ check and its writes. A narrator or an Agent named in it would call under it.", scope: "application/generation/gat…` | `BannedNameRow { rule: 1, scope: "adapters/driven/storage/", banned: &[StaticItem, NamePrefix("Atomic")], }`<br>`BannedNameRow { rule: 6, scope: "application/generation/gate.rs", banned: &[NamePrefix("Narrator"), NameContains("Agent")], }` |
| `walker_rows.rs::CALL_COUNT_ROWS` | 1 → 1 | `CallCountRow { rule: 18, reason: "Each writer takes the guard once, so a check and its writes are one \ critical section. A second lock, a weak-ordering atomic in the write path, or \ a background Agent save that checks …` | `CallCountRow { rule: 18, scope: "application/generation/gate.rs", file: None, callee: "hold", max_calls: 1, }` |
| `walker_rows.rs::CALL_SITE_ROWS` | 3 → 2 | `CallSiteRow { rule: 13, reason: "Only `job.rs` calls the narrator, the Agent runner hooks and the \ story memory writer. So no second route to a model call grows beside the Job. \ The row sees files, and `job.rs` holds o…`<br>`CallSiteRow { rule: 3, reason: "Only `GameWriter` writes game records, and `gate.rs` is the one place \ that opens a unit with a `TxToken`. The storage tests get their token from \ `test_support`, because their crate can…` | `CallSiteRow { rule: 13, scope: "", callees: GENERATION_CALLEES, allowed: GENERATION_CALLERS, }`<br>`CallSiteRow { rule: 2, scope: "", callees: &["ActiveGame::get", "ActiveGame::set"], allowed: &["application/games/catalogue.rs"], }`<br>`CallSiteRow { rule: 3, scope: "", callees: &["TxToken::new"], allowed: &["application/generation/gate.rs", "test_support/"], }` |
| `walker_rows.rs::GENERATION_CALLEES` | 3 → 4 | `"StoryMemoryWriter::run"` | — |
| `walker_rows.rs::JOB_RECORD_TYPES` | 6 → 7 | `"NarrationLoad"` | — |
| `walker_rows.rs::TYPE_CHECK_ROWS` | 1 → 1 | `TypeCheckRow { rule: 7, reason: "Between steps, pass ids. A record that a step loads can go stale in \ another step's hands, so `job.rs` holds no record field and takes no record \ parameter.", scope: "application/pipeli…` | `TypeCheckRow { rule: 7, scope: "application/pipeline/job.rs", banned_types: JOB_RECORD_TYPES, position: TypeCheckPosition::FieldsAndParameters, }` |

**T1→T2** — 1 entries added, 0 removed, across 1 arrays (an entry counts as added or removed when its text or its allowlist changed, so a rewritten reason shows in both columns).

| allowlist | entries before → after | added | removed |
|---|---|---|---|
| `mod.rs::WRITES_DISABLED_ALLOWED` | 0 → 1 | `( "assets/dashboard-game-settings.js", "the Save of the open Game settings form follows the `data-run-held` marker of its Game", )` | — |

---

## 4. Hotspots of change, T1→T2 (`06375654..d86983f3`)

29 commits touch a production file in `src/` (`git log --oneline 06375654..d86983f3 -- src/`), and 79 production files changed. For scale, T0→T1 had 124 such commits and 236 changed files. Top 20 by churn (insertions + deletions):

| # | churn | + | − | file | commits touching it |
|---:|---:|---:|---:|---|---|
| 1 | 618 | 305 | 313 | `src/adapters/driving/http/games/handlers/games.rs` | `e89bdbce` chore: comment pass over the follow-ups<br>`c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`aa623b09` refactor(games): remove the Game menu; the header names the active Game as plain text<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>… 2 more |
| 2 | 611 | 486 | 125 | `src/adapters/driving/http/games/templates/game_settings.rs` | `c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`9115fa45` feat(dashboard): show the Cycles label and explain each Narrator Mode (issues 70, 67)<br>`5981f3e4` feat(games): an Author's Note for each Game<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`3f37da51` fix(games): the Game settings dialog follows the run, dims a disabled Save and keeps its actions in view<br>… 2 more |
| 3 | 423 | 213 | 210 | `src/domain/model/game.rs` | `e89bdbce` chore: comment pass over the follow-ups<br>`c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`5981f3e4` feat(games): an Author's Note for each Game<br>… 2 more |
| 4 | 421 | 222 | 199 | `src/application/games/catalogue.rs` | `c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`bd6bea54` refactor: delete Message::set_active_swipe and mark the test seams<br>`bad465e2` fix(http): read the active Game once per request, and refuse a stale reset<br>`aa623b09` refactor(games): remove the Game menu; the header names the active Game as plain text<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>… 4 more |
| 5 | 250 | 125 | 125 | `src/adapters/driving/http/games/templates/game_menu.rs` | `aa623b09` refactor(games): remove the Game menu; the header names the active Game as plain text<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab |
| 6 | 219 | 17 | 202 | `src/adapters/driving/http/games/templates/games.rs` | `92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`3f37da51` fix(games): the Game settings dialog follows the run, dims a disabled Save and keeps its actions in view<br>`1c5cd3a3` feat(games): a Reset keeps the Display name and the Game settings<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab<br>`05c8bc08` fix(games): one reading measure, a Narrator Mode hint, Saved after a Save, placeholder contrast |
| 7 | 210 | 114 | 96 | `src/adapters/driven/storage/transaction.rs` | `c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`5981f3e4` feat(games): an Author's Note for each Game<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`1c5cd3a3` feat(games): a Reset keeps the Display name and the Game settings |
| 8 | 135 | 70 | 65 | `src/adapters/driving/http/builders/router.rs` | `bad465e2` fix(http): read the active Game once per request, and refuse a stale reset<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| 9 | 130 | 98 | 32 | `src/adapters/driven/storage/models/game.rs` | `c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| 10 | 127 | 81 | 46 | `src/adapters/driven/storage/llm_messages.rs` | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80) |
| 11 | 117 | 113 | 4 | `src/adapters/driving/http/games/forms.rs` | `92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`5981f3e4` feat(games): an Author's Note for each Game |
| 12 | 98 | 73 | 25 | `src/adapters/driven/storage/utils/plumbing.rs` | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`5981f3e4` feat(games): an Author's Note for each Game<br>`10b094a3` feat(quantifier): remove the prompt lines that a trial showed do nothing; migration 37 updates a stored default preset (prompt-evals ticket 05) |
| 13 | 97 | 49 | 48 | `src/application/pipeline/job.rs` | `e89bdbce` chore: comment pass over the follow-ups<br>`c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| 14 | 91 | 43 | 48 | `src/adapters/driving/http/view_models.rs` | `c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`65500ed8` feat: show the World description and images in the story text (#63, #64)<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| 15 | 74 | 48 | 26 | `src/domain/model/settings.rs` | `e89bdbce` chore: comment pass over the follow-ups<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`9115fa45` feat(dashboard): show the Cycles label and explain each Narrator Mode (issues 70, 67)<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`1154f3e5` fix: document review findings of the follow-ups (story-log pin, first-load scenarios, Mode words)<br>… 1 more |
| 16 | 71 | 61 | 10 | `src/adapters/driving/http/utils/current_game.rs` | `f6fdfaf4` docs(diataxis): apply the docs audit: cut mechanism text, fix false claims, merge two docs<br>`bad465e2` fix(http): read the active Game once per request, and refuse a stale reset |
| 17 | 63 | 29 | 34 | `src/bootstrap/load.rs` | `17f9194c` fix(bootstrap): skip a malformed seed file and go on seeding |
| 18 | 58 | 53 | 5 | `src/adapters/driving/http/utils/view_models.rs` | `65500ed8` feat: show the World description and images in the story text (#63, #64) |
| 19 | 55 | 20 | 35 | `src/adapters/driven/storage/games.rs` | `c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`5981f3e4` feat(games): an Author's Note for each Game<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| 20 | 51 | 23 | 28 | `src/application/prompting/assembler.rs` | `5981f3e4` feat(games): an Author's Note for each Game |

### 4b. The 8 candidates of the 2026-12-05 review, and whether their files moved

The review (`architecture-review-20261205-2114.html`) names files per candidate. Only paths that resolve to a production file are followed; bare filenames it also mentions (`settings.rs`, `models/game.rs`) are not resolved here.

| # | candidate | files named | files changed T1→T2 | churn |
|---:|---|---:|---:|---:|
| 1 | One author for the sentence of a failed answer | 2 | 2 | 21 |
| 2 | A read model for one screen load | 4 | 4 | 84 |
| 3 | The cut plan answers with the writer calls | 4 | 3 | 156 |
| 4 | The Connection slot becomes its own value, with a read and a write | 5 | 3 | 179 |
| 5 | Tx owns which Swipe a write lands on | 3 | 2 | 247 |
| 6 | Collapse the change numbers into one revision | 4 | 2 | 38 |
| 7 | One record reader for the accept and the Job | 3 | 2 | 134 |
| 8 | The composition root builds the HTTP adapter's state and activates the boot Game | 5 | 4 | 461 |

**Candidate 1 — One author for the sentence of a failed answer**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/adapters/driving/http/utils/answer_words.rs` | 253 → 250 | -3 | 11 | `bad465e2` fix(http): read the active Game once per request, and refuse a stale reset<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| `src/adapters/driving/http/utils/error.rs` | 90 → 94 | +4 | 10 | `bad465e2` fix(http): read the active Game once per request, and refuse a stale reset |

**Candidate 2 — A read model for one screen load**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/adapters/driving/http/app_state.rs` | 156 → 147 | -9 | 22 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`65500ed8` feat: show the World description and images in the story text (#63, #64)<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab |
| `src/adapters/driving/http/screen/handlers/parts.rs` | 89 → 84 | -5 | 19 | `92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab |
| `src/adapters/driving/http/screen/handlers/screen.rs` | 79 → 79 | +0 | 2 | `bad465e2` fix(http): read the active Game once per request, and refuse a stale reset |
| `src/application/games/view_query.rs` | 231 → 225 | -6 | 41 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`65500ed8` feat: show the World description and images in the story text (#63, #64)<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab |

**Candidate 3 — The cut plan answers with the writer calls**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/application/narration/narrator.rs` | 243 → 249 | +6 | 8 | `65500ed8` feat: show the World description and images in the story text (#63, #64)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| `src/application/pipeline/job.rs` | 665 → 665 | +0 | 97 | `e89bdbce` chore: comment pass over the follow-ups<br>`c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| `src/application/prompting/assembler.rs` | 504 → 501 | -3 | 51 | `5981f3e4` feat(games): an Author's Note for each Game |
| `src/domain/model/history_cut.rs` | 124 → 124 | +0 | — | — |

**Candidate 4 — The Connection slot becomes its own value, with a read and a write**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/adapters/driving/http/settings/handlers/settings.rs` | 377 → 377 | +0 | — | — |
| `src/application/narration/narrator.rs` | 243 → 249 | +6 | 8 | `65500ed8` feat: show the World description and images in the story text (#63, #64)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| `src/application/pipeline/job.rs` | 665 → 665 | +0 | 97 | `e89bdbce` chore: comment pass over the follow-ups<br>`c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| `src/bootstrap/wiring.rs` | 183 → 183 | +0 | — | — |
| `src/domain/model/settings.rs` | 527 → 550 | +23 | 74 | `e89bdbce` chore: comment pass over the follow-ups<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`9115fa45` feat(dashboard): show the Cycles label and explain each Narrator Mode (issues 70, 67)<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`1154f3e5` fix: document review findings of the follow-ups (story-log pin, first-load scenarios, Mode words)<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab |

**Candidate 5 — Tx owns which Swipe a write lands on**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/adapters/driven/storage/transaction.rs` | 382 → 393 | +11 | 210 | `c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`5981f3e4` feat(games): an Author's Note for each Game<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`1c5cd3a3` feat(games): a Reset keeps the Display name and the Game settings |
| `src/application/generation/gate.rs` | 833 → 842 | +9 | 37 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`bad465e2` fix(http): read the active Game once per request, and refuse a stale reset<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| `src/domain/model/tail.rs` | 52 → 52 | +0 | — | — |

**Candidate 6 — Collapse the change numbers into one revision**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/adapters/driven/storage/changes.rs` | 170 → 169 | -1 | 36 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| `src/adapters/driven/storage/core.rs` | 233 → 233 | +0 | 2 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| `src/adapters/driven/storage/write_guard.rs` | 34 → 34 | +0 | — | — |
| `src/domain/model/change.rs` | 149 → 149 | +0 | — | — |

**Candidate 7 — One record reader for the accept and the Job**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/application/generation/gate.rs` | 833 → 842 | +9 | 37 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`bad465e2` fix(http): read the active Game once per request, and refuse a stale reset<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game |
| `src/application/pipeline/job.rs` | 665 → 665 | +0 | 97 | `e89bdbce` chore: comment pass over the follow-ups<br>`c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`c034a831` fix: code review findings of the follow-ups (story-log pin after a load, one option view, one preset lookup)<br>`5981f3e4` feat(games): an Author's Note for each Game |
| `src/domain/model/state/generation_status.rs` | 168 → 168 | +0 | — | — |

**Candidate 8 — The composition root builds the HTTP adapter's state and activates the boot Game**  

| file | LOC T1 → T2 | ±LOC | churn | commits T1→T2 |
|---|---|---:|---:|---|
| `src/adapters/driving/http/app_state.rs` | 156 → 147 | -9 | 22 | `c33a416a` feat(storage): link each LLM message to its Game and keep the newest 1,000 (issue 80)<br>`65500ed8` feat: show the World description and images in the story text (#63, #64)<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab |
| `src/application/games/catalogue.rs` | 252 → 271 | +19 | 421 | `c9b558f2` refactor(games): a Game holds its Game settings as one value (issue 71)<br>`bd6bea54` refactor: delete Message::set_active_swipe and mark the test seams<br>`bad465e2` fix(http): read the active Game once per request, and refuse a stale reset<br>`aa623b09` refactor(games): remove the Game menu; the header names the active Game as plain text<br>`92d84706` refactor(games): branch review fixes; a create always takes the Game settings<br>`6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings<br>`57af9fe1` feat(games): one Game settings dialog for New Game and a Game<br>`1c5cd3a3` feat(games): a Reset keeps the Display name and the Game settings<br>`1154d530` feat(games): the Game menu in the header; create, switch and reset show the Game tab<br>`07f5141e` feat(games): Worlds and Personas by name; New Game opens on the active Game's World |
| `src/bootstrap/init_game.rs` | 20 → 20 | +0 | 2 | `6ced0835` feat(games): create with a Display name and Game settings; one Save for the Game settings |
| `src/bootstrap/run.rs` | 245 → 244 | -1 | 16 | `17f9194c` fix(bootstrap): skip a malformed seed file and go on seeding |
| `src/bootstrap/wiring.rs` | 183 → 183 | +0 | — | — |

---

## 5. Public traits and struct shapes

### 5a. Every `pub trait` in production `src/`, with method count

| trait | file | methods T0 | T1 | T2 | Δ T1→T2 |
|---|---|---:|---:|---:|---:|
| `LlmProvider` | `src/application/ports/llm_provider.rs` | 3 | 3 | 3 | +0 |
| `AfterNarrationAgent` | `src/application/agents/trait_def.rs` | 2 | 2 | 2 | +0 |
| `BeforeNarrationAgent` | `src/application/agents/trait_def.rs` | · | 2 | 2 | +0 |
| `EndOfJobAgent` | `src/application/agents/trait_def.rs` | 2 | 2 | 2 | +0 |
| `DatabaseContext` | `src/error.rs` | 1 | 1 | 1 | +0 |
| `TextChecker` | `src/application/ports/text_checker.rs` | 1 | 1 | 1 | +0 |
| **total** | | **9** | **11** | **11** | **+0** |

### 5b. Top 15 `pub struct`s by field count

The rows are the union of each checkpoint's own top 15; the counts are read from the full struct list, so a `·` means the struct is absent at that checkpoint, not that it fell out of the top 15.

| struct | file | fields T0 | T1 | T2 | Δ T1→T2 |
|---|---|---:|---:|---:|---:|
| `DbGame` | `src/adapters/driven/storage/models/game.rs` | 18 | 18 | 19 | +1 |
| `Game` | `src/domain/model/game.rs` | 18 | 18 | 11 | -7 |
| `WorldFormTemplate` | `src/adapters/driving/http/worlds/templates/worlds.rs` | 15 | 18 | 18 | +0 |
| `DbCharacter` | `src/adapters/driven/storage/models/character.rs` | 16 | 7 | 7 | +0 |
| `DbWorld` | `src/adapters/driven/storage/models/world.rs` | 14 | 14 | 14 | +0 |
| `ConnectionFormTemplate` | `src/adapters/driving/http/settings/templates/settings.rs` | 9 | 13 | 13 | +0 |
| `DbPersona` | `src/adapters/driven/storage/models/persona.rs` | 13 | 4 | 4 | +0 |
| `DbPromptPreset` | `src/adapters/driven/storage/models/prompt_preset.rs` | 11 | 13 | 13 | +0 |
| `DebugStateView` | `src/application/debug/dto.rs` | 13 | 13 | 13 | +0 |
| `LlmConnection` | `src/domain/model/settings.rs` | · | 13 | 13 | +0 |
| `NewGame` | `src/domain/model/game.rs` | 13 | 13 | 7 | -6 |
| `PromptContext` | `src/application/prompting/assembler.rs` | 11 | 12 | 13 | +1 |
| `WorldManifest` | `src/domain/model/world.rs` | 13 | 13 | 13 | +0 |
| `DbLlmMessage` | `src/adapters/driven/storage/models/llm_message.rs` | 11 | 11 | 12 | +1 |
| `DbSettings` | `src/adapters/driven/storage/models/settings.rs` | 11 | 12 | 12 | +0 |
| `LlmMessage` | `src/domain/model/llm_message.rs` | 11 | 11 | 12 | +1 |
| `StoryRowView` | `src/adapters/driving/http/view_models.rs` | 12 | 12 | 12 | +0 |
| `ConnectionForm` | `src/adapters/driving/http/settings/handlers/settings.rs` | 7 | 11 | 11 | +0 |
| `LlmMessageView` | `src/adapters/driving/http/view_models.rs` | 11 | · | · | · |

### 5c. Named watch list

| struct | file | fields T0 | T1 | T2 |
|---|---|---:|---:|---:|
| `AppState` | `src/adapters/driving/http/app_state.rs` | 10 | 10 | 10 |
| `Game` | `src/domain/model/game.rs` | 18 | 18 | 11 |
| `AppSettings` | `src/domain/model/settings.rs` | 8 | 9 | 9 |
| `GameSettings` | `src/domain/model/game.rs` | · | · | 6 |
| `Job` | `src/application/pipeline/job.rs` | 5 | 6 | 6 |
| `WiredApp` | `src/bootstrap/wiring.rs` | 11 | 11 | 11 |
| `PromptContext` | `src/application/prompting/assembler.rs` | 11 | 12 | 13 |
| `LlmConnection` | `src/domain/model/settings.rs` | · | 13 | 13 |
| `DbGame` | `src/adapters/driven/storage/models/game.rs` | 18 | 18 | 19 |
| `GameWriter` | `src/application/generation/gate.rs` | 3 | 4 | 4 |
| `JobWriter` | `src/application/generation/gate.rs` | 3 | 3 | 3 |

---

## Environment notes

- **`main` tip vs the brief.** `d86983f3` (2026-12-12) is not the tip of `main` when this ran: `main` is `90b53aac` (a merge of `rewrite-01-spec`), 4 commits later. All T2 numbers are measured at `d86983f3` exactly as briefed.
- **Trees were extracted, not checked out.** `git archive <sha> | tar -x -C /tmp/research/arch-drift/<sha>` for each checkpoint; nothing in the working tree was touched. `python build.py` was never run.
- **`git log --numstat` on the checkout.** Only read-only git commands were used; the repository had unrelated uncommitted changes in `work/` and `.pi/agents/` from other agents while this ran. They do not enter any number here.
- **Hand-rolled Rust reader.** `use`-tree expansion, trait method counts and struct field counts come from a small regex/brace-matching reader, cross-checked against `grep` on two counts (open `pub` items, `use crate::` statements). It does not understand macro-generated items, so a `pub` item produced by a macro (none was found in a spot-check) would be invisible.
- **Line-shift noise.** Config sites and allowlist entries are matched by decorated declaration and by entry text, not by line, so a pure line shift is not reported as a change.

