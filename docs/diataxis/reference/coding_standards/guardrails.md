---
diataxis: reference
title: Architecture Guardrails
---

## Overview

The Chronicler Engine enforces coding standards through five complementary layers. Clippy lints work at compile time. Declarative `arch-lint` rules work at test time. Custom `syn`-based convention walkers also work at test time. A duplicate-code gate in `build.py` fails on a new production clone. A coverage exclusion policy (`cargo-llvm-cov` with `--ignore-filename-regex`) keeps the wiring/lifecycle code from being unit-tested separately from its integration tests.

Mutation testing is not one of the five layers. It is a check that never fails a build (see [Mutation Testing](#mutation-testing-never-a-gate)).

## 1. Clippy (Compile-Time)

Clippy lints are denied at the crate root in `src/lib.rs` via `#![deny(...)]`. Tests are exempt via `#![cfg_attr(test, allow(...))]`. Lint thresholds live in `clippy.toml`.

`clippy.toml` also lists `std::thread::spawn` and `std::thread::sleep` under `disallowed-methods`, so async code uses the Tokio equivalents. The test exemption above does not cover this ban, because `build.py clippy` runs `--all-targets`. Each test site that needs a real thread carries `#[allow(clippy::disallowed_methods)]` and a comment that gives the reason.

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
Scan scope: `root = "./src"`, excluding `**/tests/**`, `**/*_tests.rs`.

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

Only the layer rules above run. `arch-lint.toml` switches off each built-in rule of the arch-lint `recommended` preset. Clippy's `unwrap_used` and `expect_used` lints cover `no-unwrap-expect`, and the other preset rules only warned, so they could not fail a build.

## 3. Custom syn-Based Convention Tests

`tests/infrastructure/guardrails/` holds the AST walkers and the registered convention set (see `tests/infrastructure/guardrails/mod.rs` for the current rule count and per-rule registration). Per-rule details (which patterns are checked, which scopes apply, which exemptions exist) live in the individual rule files alongside the walker code. The walker code is the source for each rule's standard and severity — this section is a navigation pointer, not a content restatement.

Four table-driven walkers enforce the design rules of the game-state lifecycle: banned name in a scope, call-site allowlist, type check, and call count. Their rows live in `tests/infrastructure/guardrails/walker_rows.rs`, one row per rule, and each row carries its reason on the comment lines above it. The Rule column holds the design rule's number. The two tables below are generated from those rows and from the `pub fn check_*` docs.

A row with no reason or no `rule:` field fails the generator. It fails `build.py guardrails-doc`, which the full gate runs. It also fails `build.py guardrails-doc-check`, which `--no-fmt` runs.

<!-- AUTO-GUARDRAILS: syn START -->
| Rule | Kind | Reason | Source |
|------|------|--------|--------|
| 1 | banned name | Rule 1: every read and write names its Game. The active-Game pointer lives in `ActiveGame`, so a `static` item or an `Atomic*` type in the storage adapter would be a second hidden Game id. | `tests/infrastructure/guardrails/walker_rows.rs:13` |
| 6 | banned name | Rule 6: the guard never spans a model call. `gate.rs` holds the guard for one check and its writes. A narrator or an Agent named in it would call under it. | `tests/infrastructure/guardrails/walker_rows.rs:20` |
| 3 | call site | Rule 3: only `GameWriter` writes game records, and `gate.rs` is the one place that opens a unit with a `TxToken`. The storage tests get their token from `test_support`, because their crate cannot call a crate-only constructor. | `tests/infrastructure/guardrails/walker_rows.rs:44` |
| 13 | call site | Rule 13: only `job.rs` calls the narrator, the Agent runner hooks and the story memory writer. So no second route to a model call grows beside the Job. The row sees files, and `job.rs` holds only Job code. A method call is matched through the receiver's name (`narrator`, `agent_runner`, `story_memory_writer`). `JobDeps` keeps those names. | `tests/infrastructure/guardrails/walker_rows.rs:55` |
| 7 | type check | Rule 7: between steps, pass ids. A record that a step loads can go stale in another step's hands, so `job.rs` holds no record field and takes no record parameter. | `tests/infrastructure/guardrails/walker_rows.rs:76` |
| 18 | call count | Rule 18: each writer takes the guard once, so a check and its writes are one critical section. A second lock, a weak-ordering atomic in the write path, or a background Agent save that checks "this Swipe is still active" outside `hold` earns a `loom` model test. | `tests/infrastructure/guardrails/walker_rows.rs:89` |

| Rule | Description | Source |
|------|-------------|--------|
| post routes have words | A route without a row would answer a failure with no sentence of what was not done. | `tests/infrastructure/guardrails/answer_words.rs:12` |
| words rows are router routes | The layer finds a row by the matched route, written as the router writes it: a row with | `tests/infrastructure/guardrails/answer_words.rs:40` |
| request paths have words | A value that is wholly a placeholder names its route in a Rust string, so only the | `tests/infrastructure/guardrails/answer_words.rs:86` |
| post handlers can answer an error | A handler that returns `Html<String>` cannot answer an error status, so the answer | `tests/infrastructure/guardrails/answer_words.rs:132` |
| enum variant docs | Requires every enum variant to have a `///` doc unless the enum is marked `/// [TRIVIAL_ENUM]`. | `tests/infrastructure/guardrails/enums.rs:119` |
| free fn location | Restricts top-level free functions to allowlisted category folders or exempt paths. | `tests/infrastructure/guardrails/free_fn.rs:30` |
| inherent impl locality | Checks all files in `src/` for inherent impls that violate the module-per-type rule. | `tests/infrastructure/guardrails/inherent_impl.rs:15` |
| wiredapp scope | Restricts `WiredApp` imports to composition-root, HTTP, test-support, and test scopes. | `tests/infrastructure/guardrails/layers.rs:14` |
| form fields urlencoded safe | Flags collection-typed fields on the structs the HTTP adapter deserializes. | `tests/infrastructure/guardrails/layers.rs:68` |
| server layer boundaries | Prevents HTTP-layer files from referencing the whole-state types directly. | `tests/infrastructure/guardrails/layers.rs:143` |
| http storage leak | Prevents HTTP layer files from directly referencing the driven `Storage` namespace. | `tests/infrastructure/guardrails/layers.rs:180` |
| nesting depth | Fails when function-body control-flow nesting exceeds `MAX_NESTING_DEPTH`. | `tests/infrastructure/guardrails/nesting.rs:12` |
| parts in shell | Checks the dashboard shell, `assets/index.html`. A part element has a `data-part` | `tests/infrastructure/guardrails/screen.rs:51` |
| shell parts match the server | Checks the part names of the shell against the names that the server renders | `tests/infrastructure/guardrails/screen.rs:150` |
| stub answers the parts of the server | Checks the source of the stub server against the names that the server renders | `tests/infrastructure/guardrails/screen.rs:194` |
| part table matches shell | Checks a hand-written table of parts against the parts of the shell: each part of | `tests/infrastructure/guardrails/screen.rs:243` |
| scripts write no part | Checks one `assets/dashboard-*.js` script other than `dashboard-screen.js`, the | `tests/infrastructure/guardrails/screen.rs:401` |
| scripts fetch only the screen reads | A control sends its request through htmx, so the one answer reader hears it and the end of the | `tests/infrastructure/guardrails/screen.rs:443` |
| no abort or timeout source | htmx fires `htmx:afterRequest` with status 0 for an abort and a timeout as well as for | `tests/infrastructure/guardrails/screen.rs:467` |
| handler headers | Checks one handler file of the HTTP adapter. A handler answers its own element | `tests/infrastructure/guardrails/screen.rs:507` |
| template targets | Checks one template source: a file of the HTTP adapter that renders markup, or | `tests/infrastructure/guardrails/screen.rs:539` |
| no out of band swaps | Checks one template source for out-of-band swaps. An element that shows data | `tests/infrastructure/guardrails/screen.rs:602` |
| draft controls only in dialog forms | Checks one source file of the HTTP adapter. A draft control is a form control | `tests/infrastructure/guardrails/screen.rs:698` |
| dialog fragments carry the title | Checks that a literal of a dialog fragment carries the title that names the | `tests/infrastructure/guardrails/screen.rs:746` |
| draft control exceptions are used | Checks the exceptions of the draft-control rule against the files they name: a | `tests/infrastructure/guardrails/screen.rs:764` |
| scripts listen no part swaps | Checks one `assets/dashboard-*.js` script. A direct morph writes each part, so an | `tests/infrastructure/guardrails/screen.rs:805` |
| scripts write no disabled | Checks one first-party script of `assets/`. The server renders every control | `tests/infrastructure/guardrails/screen.rs:838` |
| doc standards | Enforces the module-doc standards: a DOC anchor on each production file, no anchor in a test file, and no `//!` header in a unit-test file of `src/`. | `tests/infrastructure/guardrails/structure.rs:41` |
| mod purity | Enforces mod.rs purity: only module declarations, imports, and module docs are allowed. | `tests/infrastructure/guardrails/structure.rs:152` |
| browser interactions use htmx settle | Full-stack browser tests must interact only through htmx-settled helpers. | `tests/infrastructure/guardrails/structure.rs:208` |
| file length | Enforces a maximum of 2000 non-blank lines per file. | `tests/infrastructure/guardrails/structure.rs:257` |
| long comment runs | Warns when five or more countable comment lines appear consecutively, and on each | `tests/infrastructure/guardrails/style.rs:72` |
| sleep has reason | Rejects a `sleep(..)` call in a test that has no `//` comment on the line above it. | `tests/infrastructure/guardrails/test_hygiene.rs:10` |
| banned name rows | Runs the banned-name table: each row's scope must not name a banned name. | `tests/infrastructure/guardrails/walkers.rs:157` |
| call site rows | Runs the call-site table: only what a row allows may call its callees. | `tests/infrastructure/guardrails/walkers.rs:381` |
| type check rows | Runs the type-check table: no listed field or parameter holds a banned type. | `tests/infrastructure/guardrails/walkers.rs:413` |
| call count rows | Runs the call-count table: no function calls a row's callee more than the row allows. | `tests/infrastructure/guardrails/walkers.rs:504` |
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

## Mutation Testing (Never a Gate)

`python build.py mutants` runs cargo-mutants (`scripts/mutation.py`). It changes the production code one small step at a time, and runs the tests against each change, which is a mutant. A mutant that no test catches is a survivor. The command is never part of the full gate or of any other build step, and a survivor never fails a build.

- `mutants start` tests the functions that the uncommitted and untracked changes touch, in `src/` only. For committed work on a branch, `--base <ref>` counts from the merge-base with that ref. It tests every mutant of each function that a changed line touches, not only the mutants on the changed lines. A change that touches no production function gets no run.
- `mutants start --all` with no `--file` and no `--function` tests all production code of a commit (`--commit <sha>`, default `HEAD`). This unlimited run takes about a day. Run it only when the owner asks.
- `mutants start --all --file <glob>` and `mutants start --all --function <name>` limit the full form. Each flag is optional and repeatable. `--function` alone selects the named functions in every file, and `--file` alone selects every function of the matching files. Both together select the named functions of the matching files. A run limited this way is short. It proves a test written for a survivor, because a change that adds only tests changes no function. The owner need not ask for it.
- `mutants` keeps the newest 10 short runs (changed runs and limited full runs together) and the newest 3 unlimited full runs.
- `mutants status` prints the progress. Once the run ends, it lists each survivor with its file and line, function and mutation.
- `mutants stop` ends the run.

`start` returns at once, and only one run is live at a time. The build environment doc (see Document References) says where a run keeps its worktree and its results.

**When a run ends.** `mutants status` names the end state of the run.

- Only a run that ends `finished` gives a full survivor list.
- For any other end state (`stopped`, `baseline failed`, `failed`, `died`), read `run.log`, fix the cause and start the run again. `baseline failed` means that the tree fails its tests without a mutant.
- Run each listed timeout again with `python build.py mutants start --file <its file>`, or with `python build.py mutants start --all --file <its file>` after a full run. Handle its result the same way.
- Each survivor and each timeout gets a test that catches it or an `[[accepted]]` entry. The effort can be committed before the run ends. The tests and entries then go in a follow-up commit.

**The config.** `.config/mutation.toml` holds the standing exclusions and the accepted survivors. Each entry carries a reason, and the command refuses an entry without one.

- An `[[exclude]]` entry keeps cargo-mutants from making mutants of a file (`file`, a glob), a function (`function`, its exact name) or a set of functions (`function_pattern`, a regex). `.config/mutation.toml` lists the standing ones.
- An `[[accepted]]` entry names one survivor by its file, function and mutation, without a line. The run still tests it, and `status` leaves it out of the survivor list. Accept a survivor when no test can tell it apart (an equivalent mutant), or when a test of it costs more than it protects. Say which in the reason.

## Document References

- [`../../explanation/architecture.md`](../../explanation/architecture.md) — [§Architectural commitments](../../explanation/architecture.md#architectural-commitments) lists the guarantees the static guardrails enforce.
- [`../../../../ENVIRONMENT.md`](../../../../ENVIRONMENT.md) — where a mutation run keeps its worktree and its results, and why its timeout is long.
- [`../game_flow.md#trigger-evaluation`](../game_flow.md#trigger-evaluation) — the order in which the game rules apply a Quantifier result, which the game-rules tests observe.
- `work/_closed/turn-state-model/assets/sketch-25-new-design.md` §6.2 — the design rule numbers the four table-driven walkers enforce.
