---
diataxis: reference
title: Architecture Guardrails
---

## Overview

The Chronicler Engine enforces coding standards through four complementary layers. Clippy lints work at compile time. Declarative `arch-lint` rules work at test time. Custom `syn`-based convention walkers also work at test time. A duplicate-code gate in `build.py` fails on a new production clone. A coverage exclusion policy (`cargo-llvm-cov` with `--ignore-filename-regex`) keeps the wiring/lifecycle code from being unit-tested separately from its integration tests.

## 1. Clippy (Compile-Time)

Clippy lints are denied at the crate root in `src/lib.rs` via `#![deny(...)]`. Tests are exempt via `#![cfg_attr(test, allow(...))]`. Lint thresholds live in `clippy.toml`.

<!-- AUTO-GUARDRAILS: clippy START -->
| Lint | Rationale |
|------|-----------|
| `clippy::unwrap_used` | Prevent panics in production. Propagate errors with `?`. |
| `clippy::expect_used` | No "should never happen" assumptions in production. |
| `clippy::dbg_macro` | No debug prints in committed code. |
| `clippy::todo` | No unfinished code in production. |
| `clippy::unimplemented` | No stubs in production. |
| `clippy::print_stdout` | No `println!` in library code. |
| `clippy::print_stderr` | No `eprintln!` in library code. |
| `clippy::panic` | No explicit panics in production. |
| `clippy::let_underscore_must_use` | No silently dropped `#[must_use]` result. Propagate or log it. |
<!-- AUTO-GUARDRAILS: clippy END -->

## 2. arch-lint (Test-Time)

Declarative architecture rules in `arch-lint.toml`.

<!-- AUTO-GUARDRAILS: arch-lint START -->
Scan scope: `root = "./src"`, excluding `**/target/**`, `**/tests/**`, `**/*_tests.rs`, `**/.pi/**`, `**/work/**`, `**/tmp/**`.

| From Scope | To Scope(s) | Rationale |
|------------|-------------|----------|
| `model` | `server, narrative, application` | Model layer must be pure. It cannot depend on outer layers. |
| `model` | `storage` | Model layer must be pure. The game rules cannot depend on the storage adapter. |
| `application` | `server` | Application layer must not depend on server layer. |
| `agent-edge` | `storage` | Agents and the narrator get values. The step owns the storage reads and writes. |
| `model` | `storage-models` | Model layer must not depend on storage DB models/mappers. |
| `narrative` | `storage-models` | Narrative layer must not depend on storage DB models/mappers. |
| `application` | `storage-models` | Application layer must not depend on storage DB models/mappers. |
| `server` | `storage-models` | Server layer must not depend on storage DB models/mappers. |
| `bootstrap` | `storage-models` | Bootstrap layer must not depend on storage DB models/mappers. |
| `test-support` | `storage-models` | Test support must not depend on storage DB models/mappers. |
| `server` | `storage` | Server layer must not import from storage directly. Use ApplicationService instead. |
| `ports` | `driven-llm, driven-text-check, narrative, server, storage, storage-models, bootstrap, test-support` | Port traits must not depend on adapter impls, application services, or outer layers. |
| `driven-llm` | `driven-text-check` | driven-llm adapter must not depend on driven-text-check adapter. |
| `driven-text-check` | `driven-llm` | driven-text-check adapter must not depend on driven-llm adapter. |
| `storage` | `application` | Storage adapter must not depend on the application layer. Depend on domain models only. |
<!-- AUTO-GUARDRAILS: arch-lint END -->

Deferred rules and the `DebugPort` exemption live in `arch-lint.toml`'s inline comments and the hexagonal-reorganization superplan. The four arch-lint rules (`no-unwrap-expect`, `require-doc-comments`, `require-tracing`, `no-sync-io`) are configured in the same file with their severities (`error`, `warning`, `disabled`, `disabled`). Two are disabled. The project logs through `tracing` with no `log` or `env_logger` dependency. Startup performs sync I/O by design.

## 3. Custom syn-Based Convention Tests

`tests/infrastructure/guardrails/` holds the AST walkers and the registered convention set (see `tests/infrastructure/guardrails/mod.rs` for the current rule count and per-rule registration). Per-rule details (which patterns are checked, which scopes apply, which exemptions exist) live in the individual rule files alongside the walker code. The walker code is the source for each rule's standard and severity — this section is a navigation pointer, not a content restatement.

Four table-driven walkers enforce the design rules of the game-state lifecycle: banned name in a scope, call-site allowlist, type check, and call count. Their rows live in `tests/infrastructure/guardrails/walker_rows.rs`, one row per rule, and each row carries its reason on the comment lines above it. The Rule column holds the design rule's number. The two tables below are generated from those rows and from the `pub fn check_*` docs.

A row with no reason or no `rule:` field fails the generator. It fails `build.py guardrails-doc`, which the full gate runs. It also fails `build.py guardrails-doc-check`, which `--no-fmt` runs.

<!-- AUTO-GUARDRAILS: syn START -->
| Rule | Kind | Reason | Source |
|------|------|--------|--------|
| 1 | banned name | Rule 1: every read and write names its Game. The active-Game pointer lives in `ActiveGame`, so a `static` item or an `Atomic*` type in the storage adapter would be a second hidden Game id. | `tests/infrastructure/guardrails/walker_rows.rs:13` |
| 6 | banned name | Rule 6: the guard never spans a model call. `gate.rs` holds the guard for one check and its writes. A narrator or an Agent named in it would call under it. | `tests/infrastructure/guardrails/walker_rows.rs:20` |
| 2 | call site | Rule 2: `GameCatalogue` is the one reader and writer of the active-Game pointer. `CurrentGame` reads through it. | `tests/infrastructure/guardrails/walker_rows.rs:43` |
| 3 | call site | Rule 3: only `GameWriter` writes game records, and `gate.rs` is the one place that opens a unit with a `TxToken`. The storage seam contract gets its token from `test_support`, because its crate cannot call a crate-only constructor. | `tests/infrastructure/guardrails/walker_rows.rs:52` |
| 13 | call site | Rule 13: only `job.rs` calls the narrator, the Agent runner hooks and the story memory writer. So no second route to a model call grows beside the Job. The row sees files, and `job.rs` holds only Job code. A method call is matched through the receiver's name (`narrator`, `agent_runner`, `story_memory_writer`). `JobDeps` keeps those names. | `tests/infrastructure/guardrails/walker_rows.rs:63` |
| 7 | type check | Rule 7: between steps, pass ids. A record that a step loads can go stale in another step's hands, so `job.rs` holds no record field and takes no record parameter. | `tests/infrastructure/guardrails/walker_rows.rs:84` |
| 18 | call count | Rule 18: each writer takes the guard once, so a check and its writes are one critical section. A second lock, a weak-ordering atomic in the write path, or a background Agent save that checks "this Swipe is still active" outside `hold` earns a `loom` seam contract. | `tests/infrastructure/guardrails/walker_rows.rs:97` |

| Rule | Description | Source |
|------|-------------|--------|
| post routes have words | A route without a row would answer a failure with no sentence of what was not done. | `tests/infrastructure/guardrails/answer_words.rs:12` |
| words rows are router routes | The layer finds a row by the matched route, written as the router writes it: a row with | `tests/infrastructure/guardrails/answer_words.rs:40` |
| request paths have words | A value that is wholly a placeholder names its route in a Rust string, so only the | `tests/infrastructure/guardrails/answer_words.rs:86` |
| post handlers can answer an error | A handler that returns `Html<String>` cannot answer an error status, so the answer | `tests/infrastructure/guardrails/answer_words.rs:132` |
| enum variant docs | Requires every enum variant to have a `///` doc unless the enum is marked `/// [TRIVIAL_ENUM]`. | `tests/infrastructure/guardrails/enums.rs:119` |
| free fn location | Restricts top-level free functions to allowlisted category folders or exempt paths. | `tests/infrastructure/guardrails/free_fn.rs:31` |
| inherent impl locality | Checks all files in `src/` for inherent impls that violate the module-per-type rule. | `tests/infrastructure/guardrails/inherent_impl.rs:15` |
| wiredapp scope | Restricts `WiredApp` imports to composition-root, HTTP, test-support, and test scopes. | `tests/infrastructure/guardrails/layers.rs:9` |
| handler return type | Requires server handlers to return `Response<Body>` instead of `(StatusCode, String)`. | `tests/infrastructure/guardrails/layers.rs:58` |
| form fields urlencoded safe | Flags collection-typed fields on HTTP form structs. | `tests/infrastructure/guardrails/layers.rs:100` |
| server layer boundaries | Prevents HTTP-layer files from referencing the whole-state types directly. | `tests/infrastructure/guardrails/layers.rs:166` |
| http storage leak | Prevents HTTP layer files from directly referencing the driven `Storage` namespace. | `tests/infrastructure/guardrails/layers.rs:203` |
| test file naming | Rejects unit-test files with the singular `_test.rs` suffix in favor of `_tests.rs`. | `tests/infrastructure/guardrails/location.rs:7` |
| test file pairing | Requires every `_tests.rs` file in `src/` to have a matching source file or module directory. | `tests/infrastructure/guardrails/location.rs:42` |
| test file location | Combines test-file naming and pairing checks for `src/` test files. | `tests/infrastructure/guardrails/location.rs:86` |
| nesting depth | Fails when function-body control-flow nesting exceeds `MAX_NESTING_DEPTH`. | `tests/infrastructure/guardrails/nesting.rs:12` |
| parts in shell | Checks the dashboard shell, `assets/index.html`. A part element has a `data-part` | `tests/infrastructure/guardrails/screen.rs:48` |
| shell parts match the server | Checks the part names of the shell against the names that the server renders | `tests/infrastructure/guardrails/screen.rs:147` |
| stub answers the parts of the server | Checks the source of the stub server against the names that the server renders | `tests/infrastructure/guardrails/screen.rs:191` |
| part table matches shell | Checks a hand-written table of parts against the parts of the shell: each part of | `tests/infrastructure/guardrails/screen.rs:240` |
| scripts write no part | Checks one `assets/dashboard-*.js` script other than `dashboard-screen.js`, the | `tests/infrastructure/guardrails/screen.rs:344` |
| scripts fetch only the screen reads | A control sends its request through htmx, so the one answer reader hears it and the end of the | `tests/infrastructure/guardrails/screen.rs:384` |
| no abort or timeout source | htmx fires `htmx:afterRequest` with status 0 for an abort and a timeout as well as for | `tests/infrastructure/guardrails/screen.rs:408` |
| handler headers | Checks one handler file of the HTTP adapter. A handler answers its own element | `tests/infrastructure/guardrails/screen.rs:448` |
| template targets | Checks one template source: a file of the HTTP adapter that renders markup, or | `tests/infrastructure/guardrails/screen.rs:478` |
| no out of band swaps | Checks one template source for out-of-band swaps. An element that shows data | `tests/infrastructure/guardrails/screen.rs:538` |
| draft controls only in dialog forms | Checks one source file of the HTTP adapter. A draft control is a form control | `tests/infrastructure/guardrails/screen.rs:631` |
| dialog fragments carry the title | Checks that a literal of a dialog fragment carries the title that names the | `tests/infrastructure/guardrails/screen.rs:675` |
| draft control exceptions are used | Checks the exceptions of the draft-control rule against the files they name: a | `tests/infrastructure/guardrails/screen.rs:693` |
| scripts listen no part swaps | Checks one `assets/dashboard-*.js` script. A direct morph writes each part, so an | `tests/infrastructure/guardrails/screen.rs:734` |
| scripts write no disabled | Checks one first-party script of `assets/`. The server renders every control | `tests/infrastructure/guardrails/screen.rs:766` |
| doc standards | Enforces module-level doc-anchor standards on production files and rejects DOC anchors in test files. | `tests/infrastructure/guardrails/structure.rs:38` |
| mod purity | Enforces mod.rs purity: only module declarations, imports, and module docs are allowed. | `tests/infrastructure/guardrails/structure.rs:128` |
| empty rust file | Flags `.rs` files that contain only comments and blank lines. | `tests/infrastructure/guardrails/structure.rs:204` |
| no std thread all | Exposes the internal no-std-thread check for use outside the standard walker. | `tests/infrastructure/guardrails/structure.rs:238` |
| browser interactions use htmx settle | Full-stack browser tests must interact only through htmx-settled helpers. | `tests/infrastructure/guardrails/structure.rs:259` |
| file length | Enforces a maximum of 2000 non-blank lines per file. | `tests/infrastructure/guardrails/structure.rs:309` |
| test module header | Test files must have a single-line `//!` summary on the first non-blank line: | `tests/infrastructure/guardrails/structure.rs:333` |
| import ordering | Enforces import ordering: std/core/alloc, then external crates, then crate/super/self. | `tests/infrastructure/guardrails/style.rs:9` |
| long comment runs | Warns when five or more countable comment lines appear consecutively. | `tests/infrastructure/guardrails/style.rs:125` |
| template raw strings | Flags `r#"` raw-string literals in askama template sources. | `tests/infrastructure/guardrails/style.rs:166` |
| separator comments | Warns on visual separator comments such as `// === ... ===`. | `tests/infrastructure/guardrails/style.rs:245` |
| single letter vars | Warns on single-letter variable names in functions with more than ten statements. | `tests/infrastructure/guardrails/style.rs:260` |
| no ignored tests | Rejects every `#[ignore]`d fn, also through `cfg_attr`. The caller exempts `tests/llm/`. | `tests/infrastructure/guardrails/test_hygiene.rs:12` |
| sleep has reason | Rejects a `sleep(..)` call in a test that has no `//` comment on the line above it. | `tests/infrastructure/guardrails/test_hygiene.rs:37` |
| unit test allowlist | Fails a unit test outside the one rule, and a list entry that names no file. | `tests/infrastructure/guardrails/unit_test_allowlist.rs:181` |
| banned name rows | Runs the banned-name table: each row's scope must not name a banned name. | `tests/infrastructure/guardrails/walkers.rs:168` |
| call site rows | Runs the call-site table: only what a row allows may call its callees. | `tests/infrastructure/guardrails/walkers.rs:395` |
| type check rows | Runs the type-check table: no listed field or parameter holds a banned type. | `tests/infrastructure/guardrails/walkers.rs:427` |
| call count rows | Runs the call-count table: no function calls a row's callee more than the row allows. | `tests/infrastructure/guardrails/walkers.rs:518` |
<!-- AUTO-GUARDRAILS: syn END -->

## 4. Coverage Exclusion Policy

Coverage is measured via `cargo-llvm-cov` with file-level exclusions configured through the `--ignore-filename-regex` flag in `build.py`. The flag is used in preference to `#[coverage(off)]` attributes because the latter requires nightly Rust (feature `coverage_attribute`) and stable Rust compatibility is required. The excluded files and the reason for each are in `_generate_coverage_report` in `build.py`.

## 5. Duplicate-Code Gate (Build-Time)

The `duplicates` step of the full gate runs jscpd on the Rust files of the repository. It fails the build on a new production clone, on a broken accept mark, or when jscpd cannot run.

**The rule.** A clone fails the step when it is long enough, it has a production side, and that side is new. A side is new when it overlaps a line that the branch adds against `main`. Old clones do not fail the step, but an edit inside the span of an old clone makes it new. The length floor is `NEW_CLONE_MIN_LINES` in `scripts/healthcheck.py`.

Test code is the integration tests, the test-support modules and the unit-test sibling files. Everything else is production code. A clone with one production side is a production clone. A new clone on the test side alone does not fail the step.

**The accept mark.** An intended duplicate is marked with jscpd's own comments, with the reason on the first one:

```rust
// jscpd:ignore-start the two agents get different retry rules next
...
// jscpd:ignore-end
```

jscpd then leaves the marked lines out of its report. A broken mark in a changed Rust file also fails the step. A mark is broken when the start has no reason or no end, or an end has no start.

`--all` widens the printed list and does not change the rule. When the step finds no base to compare the branch with, it skips the rule and passes.

## Document References

- [`../../explanation/architecture.md`](../../explanation/architecture.md) — [§Architectural commitments](../../explanation/architecture.md#architectural-commitments) lists the guarantees the static guardrails enforce.
- [`../game_flow.md#trigger-evaluation`](../game_flow.md#trigger-evaluation) — the order in which the game rules apply a Quantifier result, which the game-rules tests observe.
- `work/_closed/turn-state-model/assets/sketch-25-new-design.md` §6.2 — the design rule numbers the four table-driven walkers enforce.
