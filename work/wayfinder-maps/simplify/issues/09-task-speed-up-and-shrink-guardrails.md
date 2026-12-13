# Speed up and shrink the guardrails tier

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

How do we make the guardrails tier faster and cut its overbuilt walker scaffolding without weakening any rule?

## Context

From [guardrails-audit.md](../assets/guardrails-audit.md) (ticket 04):

- The guardrails test run takes 9.65 s wall (28.55 s summed CPU across 269 tests). Most of that CPU is unoptimised regex work in `screen.rs` and `answer_words.rs`.
- 25 of 36 `Regex::new` sites compile on every call instead of using `static LazyLock`.
- 22 of 30 sweep rules filter paths themselves even though `sweep.rs` already declares a `scope`. Five rules rebuild `PartNames` or clone template sources per file.
- `check_sleep_has_reason` is the only full-AST traversal in the `tests/` sweep. Three `registry_tests` meta-tests each re-parse all 28 guardrail files separately.
- The custom AST walker layer (`walkers.rs`, `walker_rows.rs`, `walker_tests.rs`, `registry_tests.rs`) is 1,720 lines for 6 rules, with 5 tree walks for call-site rules and two single-row table shapes.
- Five rules emit `Violation::warn`, but the runner fails the build on them anyway ([issue 24](../../../issues/closed/24-bug-guardrail-severity-is-not-wired-to-behaviour.md)).

## Scope

1. Add `[profile.dev.package.regex]` and `[profile.dev.package.regex-automata]` at `opt-level = 3` in `Cargo.toml`. Hoist all 25 per-call `Regex::new` sites (18 in `screen.rs`, 7 in `answer_words.rs`) to `static LazyLock`.
2. Give `sweep.rs` one scope selector and one shared `PartNames` context. Drop the per-rule path filters and repeated `template_sources_of` clones while keeping the dead-scope check working.
3. Replace `check_sleep_has_reason`'s full-AST pass with a small line scan for `sleep(` plus a comment on the line above. Probe with a deliberate `tokio::time::sleep(` call to confirm it catches it.
4. Merge the three `registry_tests` folder-wide scans into one test with three separate assertions so each guardrail file is parsed once.
5. Shrink the walker framework: use one `CallCollector` traversal per row instead of one per callee. Collapse the two single-row table shapes (make rule 18 a plain function). Drop unused `CallCountRow.file`, `TypeCheckPosition::{Fields, Parameters}`, and duplicated row `reason` strings.
6. Unify the five "this rule guards nothing" error helpers (`dead_scope_violation`, `dead_path_violation`, `stale_allowed_files`, `check_*_exceptions_are_used`, and the inline zero-parts errors).
7. Delete `Severity`, `Violation::warn`, and `severity_label` so every guardrail violation is an error. Close [issue 24](../../../issues/closed/24-bug-guardrail-severity-is-not-wired-to-behaviour.md) after merging.

Out of scope (explicitly skipped from the audit): moving inline test modules in `layers.rs`/`nesting.rs`/`enums.rs`, folding `screen_tests.rs` loops, dropping `check_no_abort_or_timeout_source`, rewriting the JS resolver, and deleting zero-catch screen rules.

## Done when

- Every existing guardrail rule still fires on a deliberate violation.
- `Severity::Warn` and the unused walker table fields and variants are gone.
- Before/after `python build.py guardrails` timing is recorded in the commit or ticket summary.
- `python build.py --no-browser` passes cleanly.

## Answer

Merged into `main` as `99d126c3` (−353 net lines across 28 files). Guardrail nextest wall time dropped from 6.503 s to 3.725–3.876 s (warm step 5.46–7.56 s). Every violation fails the build through `Violation::new`, closing [issue 24](../../../issues/closed/24-bug-guardrail-severity-is-not-wired-to-behaviour.md).
