# Apply the guardrail value audit: make the slow rules quick, delete 9 rules and move 10

Source: [issue 44](../closed/44-task-guardrail-value-audit.md) and [its audit](../assets/44-guardrail-value-audit/audit.md). The owner decided on 2026-11-29 to apply all four groups of changes as the audit recommends. For import ordering, the owner first chose an automatic sort in the fmt step, then on 2026-11-29 chose to delete the rule, because only nightly rustfmt can sort import groups. Row ids (A2, G5, W13 and so on) refer to the table in the audit.

## Why

The guardrails step takes 25–35 s. Nearly all of that time is repeated `syn` parsing: one test process per check, about 5,200 parses per run ([the slow-tests note](../assets/44-guardrail-value-audit/slow-tests.md)). Because the step is slow, `clippy` does not run it, so a guardrail failure shows only in the full gate ([retro-issue-bucket ticket 101](../../wayfinder-maps/retro-issue-bucket/issues/101-free-fn-guardrail-only-in-the-full-gate.md)). Some rules never fired, some repeat clippy, and some belong in a tool that already runs.

## The rule before each delete or move

Before you delete or move a rule, make it fire on purpose. Add a probe that breaks the rule, run the rule, see it fail, then remove the probe. After a move, the same probe must fail in the new tool. [Issue 27](../pending/27-note-guardrail-audit-claims-that-did-not-hold.md) lists five audit claims that did not hold, so do not trust a row only because the audit says so. When a probe shows that a row is wrong, stop work on that row and report it.

## Part 1: make the slow rules quick, then let `clippy` run the guardrails

| Row | Rule | Today | Fix |
|---|---|---|---|
| W13 (and the other call-site rows) | Call-site walker | 10.9 s | `check_call_site_rows` (`tests/infrastructure/guardrails/walkers.rs`) parses each file once and runs every callee on that one tree. `scan_row` takes the parsed `syn::File` |
| S5 | Scripts write no part | 4.5 s | `resolves_to_part` (`screen.rs`) compiles its three regexes once, and indexes the `const`/`let`/`var` declarations once per script |
| G4 | Inherent impl locality | 1.7 s | Parse once |
| G14 | Enum variant docs | 1.5 s + 1.5 s | Parse once. Drop the `tests/` half |
| G18 | Sleep has a reason | 1.4 s | Parse once |

- Add one sweep that parses each tree (`src/`, `tests/`) once and runs every whole-tree `check_*` on it. Then a new whole-tree rule no longer costs another 1.5 s. Keep the detection test of each `check_*` on its inline snippet (`registry_tests.rs` requires one per rule).
- The sweep reports a file that does not parse as a violation. Today some checks skip such a file without a word (`check_nesting_depth` returns no violations on a parse error, `nesting.rs`). One parse failure must fail the sweep once, with the file and the error.
- The sweep reports each rule by name, so a failure still says which rule failed.
- After the steps above, decide on evidence whether `[profile.dev.package.syn] opt-level = 3` still pays for its cold rebuild. Either way, correct the stale comment in `Cargo.toml` that says an optimised `syn` "would save ~3s per gate".
- When the guardrails step takes a few seconds, `python build.py clippy` also runs it. Update the `clippy` and `guardrails` rows of the Development Loop table in `AGENTS.md`, with timings measured from your runs.
- Then close ticket 101: set `Status: resolved`, and add an `## Answer` section that names this issue.

## Part 2: delete 8 rules

| Row | Rule | Reason |
|---|---|---|
| A2 | arch-lint `no-unwrap-expect` | Clippy already covers it. It fired only in `src/test_support/`, where `expect` is allowed on purpose. Remove the suppression comments that existed only for this rule |
| A3 | The rest of arch-lint's `recommended` preset (AL003, AL005, AL007, AL013) | It never fired. Keep the 15 `deny-scope-dep` layer rules (A1) |
| A4 | arch-lint `require-doc-comments` | It is a warning, so it never fails a build. The owner rejects a rule that asks for more comments. "Doc standards" (G6) keeps the two `//!` lines at the top of each file |
| G11 | Empty Rust files | Never fired |
| G12 | Single-letter variables | Never fired. It costs 1.6 s per run |
| G13 | `r#"` in templates | The compiler catches a raw string that ends too early |
| G21 | Handler return type `(StatusCode, String)` | Its only two hits were false |
| G24 | HTTP storage leak | The arch-lint layer rules (A1) cover it. Prove that with the probe |

Remove each deleted rule from `docs/diataxis/reference/coding_standards/guardrails.md` through its generator, and remove its rule text from `CODING_STANDARDS.md` where it has one.

## Part 3: move 10 rules into tools that already run

| Row | Rule | Goes to |
|---|---|---|
| G2 | Separator comments `// ===` | Merge into "Long comment runs" (G1) |
| G7 | Test module header | Merge into "Doc standards" (G6) |
| G9 | No `std::thread` | Clippy `disallowed-methods` in `clippy.toml` for `std::thread::spawn` and `std::thread::sleep`. See the note on G9 below |
| G15 | Nesting depth | Clippy `excessive_nesting`, if a threshold matches. See the note on G15 below |
| G16 | Test file location | `scripts/check_test_structure.py` |
| G17 | No `#[ignore]` tests | `scripts/check_test_structure.py` |
| G20 | WiredApp scope | An arch-lint scope rule |
| G23 | `SwipeState` in HTTP | An arch-lint scope rule |
| W6 | Rule 6: no narrator or Agent names in `gate.rs` | An arch-lint scope rule for `gate.rs` |
| W2 | Rule 2: only `catalogue.rs` reads the active Game | Make `ActiveGame::get` (and `lock`, if the rule covers it) `pub(super)`, so the compiler refuses other callers |

A moved rule keeps its exact scope and its exceptions. If the new tool cannot express the rule, leave that row as it is and report why.

- **G9.** Today the rule skips test files, `#[cfg(test)]` blocks and every path that contains `mock.rs`. `python build.py clippy` runs `cargo clippy --all-targets`, so a `clippy.toml` entry also reaches the test code. Five calls exist outside production code at `5202a557`: `src/test_support/chat_completions_mock.rs:53`, `tests/test_utils/server.rs:182`, `:249`, `:256` and `:475`, and `tests/storage/preset_storage.rs:656`. Each gets an `#[allow(clippy::disallowed_methods)]` with a reason, or its test crate root gets one. Production code gets none.
- **G15.** G15 counts control-flow nesting (`if`, `match`, loops, closures, `async`) deeper than 3 (`nesting.rs`). Clippy's `excessive_nesting` counts nested blocks, which is a different measure (inferred from the lint's description). Find a threshold at which today's tree passes and a probe with four nested `if`s fails. If no threshold does both, G15 stays and runs in the sweep.
- **G23.** G23 flags any line of an HTTP file that names `SwipeState`, and skips `mod.rs` and `debug.rs`. arch-lint checks imports. The probe must cover both a `use` and a full path in code (`crate::domain::model::state::swipe_state::SwipeState`), and the `debug.rs` exception must still hold.

## Part 4: delete the import-ordering rule (G5)

The order of the import groups has no effect on what the code does. Stable rustfmt cannot sort imports into groups (`group_imports` is nightly-only), and the owner decided on 2026-11-29 not to depend on nightly. So the rule goes, like the rules of Part 2: make it fire once, then delete it from `style.rs`, `mod.rs`, the generated `guardrails.md` and `CODING_STANDARDS.md`.

## Part 5: form-field safety keys on what a struct is

Today the form-field safety rule (`check_form_fields_urlencoded_safe`, `layers.rs`) has two holes (known, at `5202a557`):

- It checks only paths that contain `/handlers/`. So a rename of such a folder turns the rule off, and the build stays green.
- It reads lines that start with `pub `, so it never sees a private field. `LastMessageForm` (`src/adapters/driving/http/utils/handler_helpers.rs`) is outside `handlers/`, and its field is private, so the rule checks it twice over not at all.

Parse with `syn` instead. Check every field, public or private, of every struct that derives `Deserialize` under `adapters/driving/http/`. Add a detection case for a private `Vec` field and one for a struct outside `handlers/`. The owner decided on 2026-11-29 that the HTTP handler folders are not flattened. This part only removes the hidden way the rule can switch off.

## What already exists

- `scan_row` and `check_call_site_rows` (`walkers.rs`) already take the files as `&[SourceFile]`. The parse-once change goes inside them, not into a new module.
- `check_test_structure.py` already walks `src/` and `tests/` for the inline-test and registration rules. G16 and G17 join its walk.
- `arch-lint.toml` already holds 15 `deny-scope-dep` rules and their scopes. G20, G23 and W6 become rows there.
- `scripts/generate_guardrails_doc.py` builds `guardrails.md` from the `check_*` functions. Run `python build.py guardrails-doc` after each part, and the Python tests check that each rule has a row.

## Failure modes

| New code | When it fails | Handled by |
|---|---|---|
| The sweep | A file does not parse | It fails once with the file and the error (Part 1) |
| The sweep | One check panics | The test fails and names the rule. Do not catch the panic |
| A clippy or arch-lint replacement | It is weaker than the rule it replaces | The probe of that rule must fail in the new tool |
| `clippy` running the guardrails | The step gets slow again | Part 1 records the time of the step in the `AGENTS.md` table, from your runs |

## The outside check

Before Part 2, write one probe for each rule the audit keeps, makes quicker or moves. A probe is a short snippet that breaks the rule. Run all the probes against today's guardrails, and save the list of rules that fire in `tmp/`. After Part 1, run the same probes again. Every probe must still fail, in its new tool where it moved. Only the probes of the deleted rules may pass. Give both lists in the closing comment.

## Order

Do the parts in the order 2, 3, 4, 5, 1. Deletes and moves come before the speed work, so no time goes into making a rule quick that then leaves. Part 1 measures the final step time.

## Checks

- After each part, run `python build.py guardrails` and `python build.py clippy`.
- At the end, run `python build.py --no-browser` once.
- In the closing comment, give the guardrails step time before and after, with the log paths.
- Do not commit.

## Not in scope

- Any change of the 15 arch-lint layer rules (A1), apart from the new scope rows of Part 3.
- The four folder rules (free fn location, form-field safety, the unit-test allowlist, the walker rows that name files). They stay, because the owner decided on 2026-11-29 not to flatten the handler folders. Only the hole of Part 5 changes.
- The severity of `Violation::warn` in the custom suite ([issue 24](../pending/24-bug-guardrail-severity-is-not-wired-to-behaviour.md), first half). Only its arch-lint half is settled here, by deleting A4.
- The dead entries of the guardrail exception lists ([issue 26](../pending/26-chore-dead-entries-in-the-guardrail-registers.md)).
- Any rule the audit marks keep, apart from the speed fixes above.

## Comments

- 2026-11-29 (implementer): all five parts are done, in the order 2, 3, 4, 5, 1. Nothing is committed. Five rows stay as they were (see "Rows left as they were"): four because arch-lint cannot express them, and G15 because no clippy threshold fits.

  **Guardrails step time.** Before: 25.44 s, 309 tests (`logs/build_20261129_151348_2667362.log`). After: 14.52 s, 250 tests (`logs/build_20261129_161916_3027119.log`), and 13.08 s in the final gate (`logs/build_20261129_164030_3159288.log`). `python build.py clippy` now runs the guardrails after the lint: 40.88 s in total (`logs/build_20261129_163740_3144138.log`, clippy 17.78 s, guardrails 19.59 s).

  **What sets the step time now (known).** `arch_lint_check` takes 7–9 s, alone or in the step. The slowest guardrails test is the `src/` sweep at about 2.4 s. arch-lint 0.4.3 passes the project root to its analyzer builder, and the builder prefers it to `analyzer.root = "./src"`. So it globs `**/*.rs` over the whole checkout, `target/` and `tmp/` included, and filters only after the walk. A fix needs a change in the crate, so it is not part of this issue.

  **`syn` opt-level (decided: stays unoptimised).** A probe test timed one parse of each tree in the debug build: 332 `src/` files in 1.57 s, 138 `tests/` files in 1.54 s. The two sweeps run in parallel, so an optimised `syn` saves at most about 1.5 s per run. That does not pay for a rebuild of `syn` and every proc-macro crate in each cold target dir. The `Cargo.toml` comment now gives these numbers.

  **The outside check.** The harness is `tmp/probes45/probes.py`. The lists are `tmp/probes45/before.txt` (with `before-only.txt` for the G20 `super::` and multi-line probes) and `tmp/probes45/after.txt`. The after run restored the tree, and `git status` was the same as before it.

  | Probe | Before | After |
  |---|---|---|
  | A1 layer rules | fires, arch-lint | fires, arch-lint |
  | A2, A3a–d, A4 (deleted) | A2 fires. A3 fires only at `fail_on = "warning"`. A4 never fires, because the preset does not build the rule | A2 quiet. A3 and A4 are switched off |
  | G5, G11, G12, G13, G21 (deleted) | fire, each in its own test | the tests are gone, and nothing reports the probes |
  | G14t (tests half dropped) | fires | quiet |
  | G1, G3, G4, G6, G6t, G8, G10, G10t, G14, G18, G18t, G19, G22 | fire, each in its own test | fire, in the sweep of `src/` or `tests/`, under the rule name |
  | G2 → G1, G7 → G6 | fire in their own tests | fire under "long comment run" and "doc standards (tests)" |
  | G9 → clippy | fires | fires in clippy: `use of a disallowed method std::thread::sleep` |
  | G15 (stays) | fires | fires in the sweep. No clippy threshold passes the tree and fails a free fn with four nested `if`s |
  | G16a, G16b, G17, G17t → `check_test_structure.py` | fire in guardrails | fire in `check_test_structure.py` |
  | G22p, G22o (the Part 5 holes) | not checked | fire |
  | G20, G20s, G23u, G23p, G24u, G24p, W6u, W6p (stay) | fire in guardrails. arch-lint catches only the `use` forms | fire in the sweep. G24u also fires in arch-lint |
  | G20m (multi-line `use`, stays) | quiet in guardrails, fires in a candidate arch-lint row | quiet |
  | W2 → `pub(super)` | fires in the walker | the compiler refuses the call: `error[E0624]: method get is private` |
  | W1, W3, W7, W13, W18, M2 | fire in the walker tests | fire in the sweep |
  | G25, M1, S1–S15, AW1–AW4, P1–P4 | fire | fire |

  **Rows left as they were (known, from probes).**
  - G24 (HTTP storage leak) is not deleted. arch-lint's `deny-scope-dep` rule (ALD003) reads only `use` items that start with `crate::`. So the A1 layer rules miss a full path in code, such as `&crate::adapters::driven::storage::Storage`. The G24 rule catches it.
  - G23 and W6 stay text scans, for the same reason: their full-path probes fire only in the homegrown rule.
  - G20 stays. ALD003 misses `use super::super::bootstrap::wiring::WiredApp`, which G20 catches. G20 misses a grouped multi-line `use crate::bootstrap::{wiring::WiredApp}`, which arch-lint catches. The tree has no `super::super::` import today.
  - G15 stays, and runs in the sweep. Threshold 4 fails 16 places in `src/`. Threshold 5 passes `src/`, but it does not fire on a free fn with four nested `if`s, and it fails `tests/test_utils/server.rs:464`.

  **Open (not silenced).** Every build since the W2 change warns that the TLA+ model of the verify-gate skill may not match `ActiveGame::get`. The change is visibility only, so the model still holds (inferred). I did not run `python scripts/verify_coverage.py record`, because `.agents/skills/verify-gate/coverage.toml` is outside the scope of this issue.

  Final gate: `python build.py --no-browser`, all steps `[OK]`, 131.33 s, guardrails 250 passed, integration 1763 passed (`logs/build_20261129_164030_3159288.log`).
- 2026-11-29 (chief of staff): after the implementer finished, a separate verify-gate run checked the TLA+ model against the `pub(super)` change. All 7 configs and 25 mutants pass, and it recorded the new hash of `ActiveGame::get` in `.agents/skills/verify-gate/coverage.toml`. So the sentence above about not running `verify_coverage.py record` no longer holds.
- 2026-11-29 (chief of staff): W2 is wider than the walker row it replaces, by the owner's choice. `pub(super)` lets every file of `application/games/` call `get` and `lock`: `view_query.rs`, `mod.rs` and their test files, as well as `catalogue.rs`. None of them calls it at `5202a557`. The narrow `clippy` step also runs `check_test_structure.py`, so G16 and G17 still fail before the full gate.
