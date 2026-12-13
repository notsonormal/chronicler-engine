# Guardrail value and runtime audit (wayfinder ticket 04)

Read-only audit of every check in `tests/infrastructure/`. Nothing is deleted, edited or
committed. This note gives the owner the evidence to approve cuts.

Labels: **known** = measured in the build log of this run, or read in the cited code.
**inferred** = reasoned from code and measurements, not proven by a probe. **guessed** = a
rough estimate. Issue 27 showed that claims from reading code alone can be wrong, so probe
each `inferred` row before you act on it (the probe rule of issue 45).

## 1. Summary

| Fact | Value | Label |
|---|---|---|
| Modules inventoried | 29 (28 files in `tests/infrastructure/guardrails/` + `tests/infrastructure/architecture.rs`) | known |
| Lines | 8,586 in `guardrails/` + 292 in `architecture.rs` = **8,878** | known |
| Rule and framework lines ("prod") | **3,672** in `guardrails/` (+ `architecture.rs`) | known |
| Self-test lines | **4,914** in `guardrails/` | known |
| Tests | **269** passed, 0 failed | known |
| Test run, wall | **9.65 s** | known |
| Test run, summed CPU | **28.55 s** over 269 tests | known |
| Guardrails step | **34.14 s**, of which 23.32 s is compiling the two test targets | known |
| Slowest test | `guardrails_sweep_src` at **3.61 s**; it sets the wall floor | known |
| Checks registered | 44 `check_*` functions (42 rules), 30 sweep rules, 6 walker rows | known |

The test run is **9.65 s**, shorter than the 13.08 s that issue 45 recorded in the final gate,
although the tier grew by 19 tests (see §2). The 34.14 s step is mostly the 23.32 s compile of
the two test targets in this run. Note that each test is its own process: 269 tests at about
23 ms of process baseline is already ~6 s of the 28.55 s summed CPU (known for the per-test
times, inferred for the baseline).

**Top savings candidates**, by measured CPU:

1. **The `regex` crate runs unoptimised in the test profile.** Nearly all of the hottest
   tests are regex work: `screen_tests` 8.86 s and the 16 `mod.rs` tests 5.00 s, where the
   slowest single snippet test is 1.58 s for 11 short strings. `Cargo.toml` optimises
   `harper-core` and `fst` and not `regex`. One `[profile.dev.package.regex]` entry is the
   cheapest change in the file (inferred; see §4.1).
2. **25 of the 36 `Regex::new` sites compile on every call**, inside rules that run once per
   file. Only 11 are `static LazyLock` (known).
3. **`check_sleep_has_reason` is the only full-AST traversal in the `tests/` sweep** and buys
   a rule that a 20-line line scan also enforces (inferred, ~0.9 s of `sweep_tests`).
4. **The three registry meta-tests re-parse all 28 guardrail files, five times per file**
   (2.32 s, known); one merged test keeps all three assertions (inferred, ~1.5 s saved).
5. **The walker layer is 1,720 lines for 6 rules**, four table shapes for what is really
   two shapes plus two single rules (known by line count).

## How this was measured

One run of `python build.py guardrails` at this tree: step 34.14 s,
log `logs/build_20261212_230531_2559780.log`, nextest's `junit.xml` in
`logs/nextest/default/`. Wall time 9.646 s, 269 tests, summed test time 28.55 s. Per-test
times come from that `junit.xml`; per-module times are the sum of their tests. Nothing else was
run, and no file in `src/`, `tests/` or `Cargo.toml` was touched.

## 2. What changed since the issue 44 audit

The audit of 2026-11-29 covered 61 rows. The tier then held ~8,200 lines and 309 tests and ran
in 25.4 s. Issue 45 applied it: 9 rules deleted, 10 moved, parse-once sweeps, 13 s.

Since then (known, `git log --since=2026-11-29 -- tests/infrastructure/guardrails/`):

- `core_boundaries.rs` + `core_boundaries_tests.rs`, **607 lines, 11 tests, 0.22 s**: the
  synchronous-core rule and the application storage-importer allowlist.
- `sources.rs` + `sources_tests.rs`, **236 lines, 9 tests, 0.38 s**: the clippy deny
  rationales and the "every guardrail check has a doc comment" meta-rule.
- `check_task_references` in `style.rs` (~40 lines): the ban on task references in comments.
- The `_tests.rs` header rule (issue 46) landed inside `check_doc_standards`.
- The screen rules hoisted five patterns to `LazyLock` (issue 25 / commit `8c055b4d`); 18 of the
  file's 26 `Regex::new` sites still compile on every call.

The growth is therefore additive and small in time (0.6 s), but it is +843 lines of the same
kind as before: one more module per incident, each with its own tests and allowlists.

## 3. The table

Columns: **prod** = rule and framework lines; **test** = self-test lines (a `*_tests.rs` file,
or the inline `#[cfg(test)] mod tests` at the end of the rule file). **CPU** = summed test time
from this run. A rule that runs inside the sweep has no separate time: the sweep parses its tree
once and runs every rule on it, so its cost is "inside" the sweep row. Splitting the sweep per
rule is not measured, and the per-rule shares below are marked inferred.

### 3.1 Framework

| Module | prod | test | CPU (tests) | Bug or slop class prevented | Overlap | Verdict |
|---|---|---|---|---|---|---|
| `sweep.rs` | 84 | 94 (`sweep_tests`) | 0.10 s + inside the 6.59 s sweeps | Repeated `syn` parses, one per rule (issue 44's cost), and a silent pass when a rule names a scope that matches no file | None | **Keep.** It is the reason a new whole-tree rule costs nothing extra |
| `mod.rs` (registry, snapshots, severity, 16 `guardrails_*` tests) | 36 | 684 | 5.00 s / 16 tests + the two sweeps | A rule that is written but never registered, and the screen/answer-words rules that need files, the shell and the router | None | **Simplify.** Hoist regexes, merge the snapshot tests, and settle `Severity` (§5, items 1, 3, 8) |
| `architecture.rs` + `arch-lint.toml` | 292 | (3 tests in it) | **2.01 s** (1.95 s in `arch_lint_check`) | A wrong layer dependency (`server → storage`, `model → outer`, …): 15 `deny-scope-dep` rules + the model purity `restrict-use` rule | Duplicates nothing; the custom `WiredApp`, `SwipeState` and `Storage` rules cover `use` forms arch-lint 0.4.3 misses (proven by issue 45's probes) | **Keep.** The only check of layer direction. The 1.95 s is the crate's own glob over the checkout, not our code |

### 3.2 Structure and style rules (each with its detection tests)

| Module | prod | test | CPU (tests) | Bug or slop class prevented | Overlap | Verdict |
|---|---|---|---|---|---|---|
| `structure.rs`: doc standards, `mod.rs` purity, file length, browser htmx settle | 258 | 330 | 0.87 s / 34 tests + inside `sweep_src`/`sweep_tests` | A missing `//! [DOC: …]` anchor (the doc index reads it), code hidden in `mod.rs`, a file too long for an agent to read, a browser click that fires before htmx attaches its listener (a silently lost interaction) | None. `missing_docs` covers public items only; `too_many_lines` is per function | **Keep.** Fifty episodes of catches in issue 44, no cheaper owner for any of the four |
| `style.rs`: long comment runs + separator comments, task references | 167 | 100 | 0.35 s / 10 tests + inside both sweeps | Comment bloat against `CODING_STANDARDS.md` (65 episodes, the top catcher), `// ===` noise, a comment that cites a ticket that will rot | None | **Keep.** Cheapest rules in the tier per catch |
| `enums.rs`: enum variant docs + `[TRIVIAL_ENUM]` + the `failure_kinds!` macro body | 141 | 66 (inline) | 0.14 s / 7 tests + a full-AST pass in `sweep_src` | An undocumented variant in a private enum, which `missing_docs` never sees | None | **Keep.** **Simplify:** move the inline `#[cfg(test)] mod tests` to `enums_tests.rs` (the tier's own convention) |
| `free_fn.rs`: free-fn location | 72 | 64 | 0.16 s / 7 tests + inside `sweep_src` | Behaviour placed in a loose `pub async fn` instead of on its type: 39 episodes in issue 44, the main blocker of any handler flattening | None | **Keep.** 136 lines for 39 catches is the best ratio in the tier |
| `inherent_impl.rs`: inherent impl locality | 213 | 192 | 0.20 s / 15 tests + 2 AST passes in `sweep_src` | An impl hidden in another module, where a reader does not look (2 episodes) | None | **Keep.** The `cfg(test)`/`cfg(all(test))`/`cfg(any(test))` handling is subtle and pinned by 6 tests |
| `nesting.rs`: control-flow depth ≤ 3 | 158 | 329 (inline) | 0.16 s / 16 tests + a full-AST pass in `sweep_src` | A function nested too deep to read (8 episodes) | Clippy `excessive_nesting` counts nested blocks, not control flow; issue 45 probed it and **no threshold both passes the tree and fails a 4-deep free fn** | **Keep.** **Simplify:** inline tests to `nesting_tests.rs` |
| `core_boundaries.rs`: synchronous core, application storage importers | 306 | 301 | 0.22 s / 11 tests + 2 AST passes in `sweep_src` | `async fn`/`.await` in `application/`, `domain/` or `storage/` (which forces a runtime into a unit test), and a new `application/` file that reaches `Storage` without a review decision | arch-lint denies `model → tokio`; it cannot see `async fn` syntax, and it has no allowlist shape | **Keep.** **Simplify:** two allowlist-staleness helpers and two visitors could share one (§5, item 9) |
| `test_hygiene.rs`: bare `sleep` in a test | 56 | 30 | 0.06 s / 2 tests + **the only full-AST pass in `sweep_tests`** (inferred ~0.9 s) | A bare `sleep` that makes a test flaky (8 episodes, all in the week it was added) | None | **Simplify.** A line scan for `sleep(` with the comment on the line above is 20 lines and finds the same calls (§5, item 4) |
| `sources.rs`: clippy deny rationales, guardrail `check_*` doc comments | 110 | 126 | 0.38 s / 9 tests + inside `sweep_tests` | A denied lint with no stated reason (the `src/lib.rs` block is the tier's first layer), and a new `check_*` with no `///` doc | Partly the deleted arch-lint `require-doc-comments`; this one is narrower and points at one folder | **Keep.** New, cheap, no overlap |

### 3.3 Screen rules (`screen.rs` + `screen_tests.rs`)

| Rule group | prod | test | CPU | Bug or slop class prevented | Overlap | Verdict |
|---|---|---|---|---|---|---|
| S1–S4, S14, S15: shell parts, part table, shell↔server names, stub arms, dialog title, exception liveness | ~300 | ~210 | 0.22 s in `mod.rs` tests + inside `sweep_src`/`sweep_tests` | The dashboard shell and the server disagree about which parts exist (a part that never renders), the page tests' hand table drifts, a dialog without its accessible name, a dead exception row | The browser stub tier reads `screen_part_table::PARTS`, but a part the server never renders only shows up as a silent hole there | **Keep.** Cheap text and regex work, no other owner |
| S5–S8: scripts write no part, listen to no part swap, write no `disabled`, fetch only the screen reads | ~330 | ~470 | **4.02 s** (`scripts_write_no_part` 1.24 + the 11-write test 1.58 + fetch 0.35 + listen 0.28 + disabled 0.25 + others) | A script that writes a part element (the server owns parts), ties logic to a swap that never fires, or sets a control state the server renders (3+2+1+1 episodes) | Browser tests would catch a write only where a test happens to look | **Simplify.** Same protection from an explicit write-target allowlist and hoisted regexes (§4.1, §5 items 1–2) |
| S9: no source aborts a request or times one out | 38 | 3 tests | **1.24 s** (6 regexes per file, over every script and template) | An `htmx:abort`/`hx-sync:abort`/timeout that makes status 0 read as "engine unreachable" | None, but **0 catches in issue 44** | **Simplify or Drop.** Two patterns cover `htmx:abort` and `timeout`; the other four find no code today (§5, item 6) |
| S10–S13: handler headers, template targets, no `hx-swap-oob`, draft controls only in dialog forms | ~230 | ~180 | inside `sweep_src` (5 rules) | An answer that steers the page (retarget into a part, refresh header, out-of-band swap) and a draft erased by a part load (2 episodes for S13) | None | **Keep.** All are text scans inside the one `src/` sweep; three of the four never fired but cost nothing |
| `screen_tests.rs` (whole file) | — | 862 | **8.86 s / 74 tests** (31 % of the CPU) | A screen rule that no longer fires, or fires on the wrong element | None | **Simplify.** 74 tests at ~23 ms of process baseline each; trim to ~2 tests per rule (§4.2) |

### 3.4 Layers, answer words, design walkers

| Module | prod | test | CPU | Bug or slop class prevented | Overlap | Verdict |
|---|---|---|---|---|---|---|
| `layers.rs`: `WiredApp` scope, form fields urlencoded-safe, HTTP `SwipeState`, HTTP `Storage` leak | 253 | 279 (inline) | 0.34 s / 27 tests + inside `sweep_src` | The composition root reached from a service; a `Vec`/`bool` form field that makes the `Form` extractor answer 422 (one silent dashboard failure, 1 episode + the holes of Part 5); HTTP code reading whole game state or `Storage` | arch-lint ALD003 reads only `use` items that start with `crate::`, so it misses a full path in code; issue 45 probed this | **Keep.** It is the only owner of the full-path forms. **Simplify:** inline tests to `layers_tests.rs` |
| `answer_words.rs`: every `post` route and every `hx-*` path has words, rows are routes, `post` handlers can answer an error | 184 | 186 | 0.65 s / 15 tests + 3 `mod.rs` tests (0.37 s) | A failed request with no sentence of what was not done, a dead words row, a `post` handler that can only answer 200 | AW1↔AW3 cross-check each other; no lint equivalent | **Keep.** 4+1+2+2 episodes in issue 44. **Simplify:** 7 `Regex::new` sites, all per call |
| `walkers.rs` + `walker_rows.rs` (the four table shapes and the 6 rows) | 675 | (in `walker_tests`) | inside `sweep_src`: 5 whole-AST traversals for the call-site rows, 2 for inherent impls | Rule 1: a second hidden Game id in the storage adapter (1 real catch). Rule 3: a `TxToken` opened outside the writer (0). Rule 7: a record type passed through `job.rs` (5 episodes, the only walker rule that caught anything after its intro week). Rule 13: a second route to a model call (1, at intro). Rule 18: `hold` taken twice (0) | `lock`/`get` are already `pub(super)` after issue 45 (rule 2 is gone) | **Keep.** **Simplify** the shape: two table kinds for 6 rows, one traversal per row (§4.3) |
| `walker_tests.rs` (31 fixture cases in 4 tables) | — | 664 | 0.12 s / 6 tests | A walker kind that stops seeing a form (import, trait bound, receiver, macro body) | `registry_tests` requires one case per row | **Simplify.** 17.5 lines per case; the plumbing (generic `WalkerCase<Row>`, `run_cases`) is right, the four near-identical tables are not (§4.3) |
| `registry_tests.rs` (meta-rules) | (counted in test) | 381 | **2.32 s / 10 tests**; the three folder-wide tests re-parse the 28 files 5× per file | A rule that nothing calls, a rule with no detection test, a walker table that no test runs, one design-rule number used twice | None | **Simplify.** Merge the three folder-wide scans into one test with three assertions (§5, item 5) |

**Totals:** 3,672 prod + 4,914 test = 8,586 lines in `guardrails/`, plus 292 in
`architecture.rs`; 269 tests; 9.65 s wall; 28.55 s summed CPU.

Overlap checked and found empty (known):

- **Clippy** owns none of these rules except what `src/lib.rs` already denies. `clippy.toml`
  holds `disallowed-methods` for `std::thread` and thresholds, which no guardrail repeats.
  `too_many_lines` is per function; `missing_docs` sees public items only.
- **arch-lint** owns layer direction only. Issue 45 proved by probe that it misses
  `use super::super::…` and full paths in code, which is why `WiredApp`, `SwipeState` and
  `Storage` stay homegrown.
- **HTTP and browser tests** observe behaviour, not structure. A missing part or a steered
  answer shows up there only if a test happens to fetch that part or click that control.

## 4. Deep dives

### 4.1 `screen.rs` (893 prod) and `screen_tests.rs` (862 test): 8.86 s for 15 rules

What it is: four different analyzers in one file.

1. **An HTML start-tag scanner** (`shell_tags` + `value_in`, ~50 lines) used by S1–S4, S11.
2. **A quoted-literal matcher** (`PartNames`, ~60 lines) that turns a script or template string
   into "does this literal name a part", with the `[data-part]` selector as a wildcard.
3. **A mini JavaScript resolver** (`ScriptDeclarations` + `resolves_to_part`, ~90 lines): it
   indexes `const`/`let`/`var` declarations and follows identifiers up to 3 levels, so
   `const CONTAINERS = "…[data-part]"` makes `el.closest(CONTAINERS).appendChild(x)` a write
   into a part.
4. **A Rust raw-string lexer** (`raw_string_literals`, ~35 lines) and a template-syntax stripper,
   so markup inside `r#"…"#` and `{% if %}` is read as markup.

What it costs, measured: `screen_tests` 8.86 s (31 % of the CPU), `scripts_write_no_part`
1.24 s, the eleven-write test **1.58 s for 11 strings of ~45 characters**, `fetch` 0.35 s,
`listen` 0.28 s, `disabled` 0.25 s. The one rule with 0 catches, `no_abort_or_timeout`,
costs **1.24 s** and compiles six regexes per file.

Why it is slow, in order of certainty:

- **Known:** 25 of the 36 `Regex::new` sites in the tier are inside the per-file function:
  18 in `screen.rs` (only 8 of its 26 are `static LazyLock`) and all 7 in `answer_words.rs`.
  `check_no_abort_or_timeout_source` alone builds 6 patterns for every file it reads.
- **Known:** `Cargo.toml` optimises `harper-core` and `fst` only. The `regex` crate, and its
  `regex-automata` engine, run at `opt-level = 0` in every test binary.
- **Inferred:** those two together explain 1.58 s for eleven 45-character strings, where the
  only work is pattern construction and matching. A probe that hoists the two patterns and
  re-times the test decides it.

Does a simpler form exist? Two, in this order:

1. **Hoist every pattern** (mechanical, no behaviour change). The file already has the pattern
   to copy in 3 rules and 1 helper; 18 sites to go. Estimated: −4 to −7 s of CPU, −1 to −2 s
   of wall (inferred from the per-test times).
2. **Replace the JavaScript resolver with an explicit allowlist of write targets.** Today the
   rule fails **open**: a write through a helper parameter, or a name built at run time, passes
   silently — the doc comment says so (`check_scripts_write_no_part`, "An element that reaches
   a helper as a parameter is not resolved"). An allowlist of the elements a script may write
   (`#action-preview`, `#action-status`, …) fails **closed**: a new write target fails until
   someone writes the reason. That deletes `PartNames`' selector half and all of
   `ScriptDeclarations` (~140 lines, ~8 tests), and it is strictly more protective. It also
   makes the screen rules' failing message actionable, which today's "is a part element" is
   not. This is a design change, so it needs the owner's decision first.

Not worth cutting: S1–S4 (shell and server agree on 13 part names) and S13 (draft controls).
They are text scans, they cost nothing, and the browser tier only sees the symptom.

### 4.2 `screen_tests.rs`: 74 tests, 8.86 s, 31 % of the CPU

The rules are covered 4.9 tests per rule, in 862 lines — about 12 lines per test, which is
tight. The cost is not the assertions, it is that each test is its own process (nextest) and
each test calls a rule that recompiles its patterns. The `free_fn_tests` group shows the floor:
7 tests, 0.16 s, i.e. ~23 ms of process baseline each. Seventy-four tests therefore spend
~1.7 s on process start alone (inferred).

Simplification that keeps the same protection: fold the 11-write loop and the four "each
attribute of this kind" loops into one case table per rule, the way `walker_tests.rs` runs 31
cases in 6 tests. That is ~30 fewer processes (~0.7 s) and ~120 fewer lines, and it turns
"which case failed" into an assert message rather than a test name. Keep the edge cases: the
split `setAttribute` call, the string-literal identifier, the conditionally disabled control —
each pins a fix that already landed.

### 4.3 The walker layer (1,720 lines for 6 rules): `walkers.rs` 587, `walker_rows.rs` 88, `walker_tests.rs` 664, `registry_tests.rs` 381

What it is: four table shapes over `syn` visitors.

| Shape | Rows | What it prevents |
|---|---|---|
| `BannedNameRow` (static item, name prefix, name contains) | 2 (rules 1, 6) | A hidden Game id in the storage adapter; a narrator or Agent named in `gate.rs`, which would call a model under the guard |
| `CallSiteRow` (callee + caller allowlist) | 2 (rules 3, 13) | A `TxToken` opened outside the writer; a second route to a model call |
| `TypeCheckRow` (banned type in fields/parameters) | 1 (rule 7) | A record passed between Job steps, where it can go stale |
| `CallCountRow` (max calls per function) | 1 (rule 18) | `hold` taken twice, so a check and its writes are no longer one critical section |

Cost, measured: the call-site rows walk the whole `src/` tree **five times** (one traversal per
callee: 1 for rule 3, 4 for rule 13), the inherent-impl rule twice, and the meta-tests parse the
28 guardrail files four times. Rule 7 is the only walker rule with catches after its intro week
(5 episodes; the others caught once, at intro, or never).

Does a smaller form give identical protection? In three steps:

1. **One traversal per row, not per callee.** `check_call_site_rows` loops `row → callee →
   scan_row`, and `scan_row` visits every file. A `CallCollector` that holds all callees of a
   row, matching each call against the row's list, does the same work in one pass. ~20 lines,
   ~0.3–0.5 s of the `src/` sweep (inferred).
2. **Collapse the two single-row shapes.** Rule 18 is "the function that calls `hold` calls it
   once": a plain function over `gate.rs`, not a table with `rule`, `reason`, `scope`,
   `file: Option<&str>` (never `Some` today) and a dead-path check. Rule 7 can stay a table if
   a second record rule arrives; today it is one row. Together: `TypeCheckPosition`'s
   `Fields` and `Parameters` variants are never constructed, `CallCountRow.file` is never
   `Some`, and the row metadata is 12 fields of which 6 are only read to print a message.
   Estimated −350 to −400 lines across the four files, −0.1 s.
3. **Put the rule text back in the doc comments.** Every row carries `reason` so a violation
   prints it, and `sources.rs` separately requires a `///` doc on every `check_*`. Two copies
   of the same sentence. One is enough (the doc comment), and `registry_tests` already
   guarantees that a row cannot exist without a case.

What the layer gets right and should keep: `WalkerCase` + `run_cases` (31 fixture cases in 6
tests, 0.12 s), the dead-path check, and `registry_tests`' "a row with no case fails" — the
last one turns a forgotten edit into a loud failure.

### 4.4 The sweep (84 lines, 6.59 s for 30 rules)

The `src/` sweep parses 313 files once and runs 21 rules (3.61 s); the `tests/` sweep parses
144 files once and runs 5 rules (2.99 s). Parsing is ~1.6 s per tree (issue 45 measured 1.57 s
and 1.54 s), so rule work is ~4.9 s in total, and the traversal, not the parse, is the cost:

- the call-site rows: 5 traversals (above);
- `enum_variant_docs`, `nesting_depth`, `synchronous_core`, `application_storage_importers`,
  `inherent_impl` ×2: one or two each;
- `sleep has a reason`: the only traversal in the `tests/` sweep (inferred ~0.9 s there).

Two structural roughenesses to fix while the sweep is young:

- **`scope` is declared twice.** Every `SweepRule` names a `scope` for the dead-scope check,
  and then 22 of the 30 checks filter by path themselves (`check_form_fields_urlencoded_safe`
  returns early unless the file is under the HTTP adapter, `check_application_storage_importers`
  filters `application/`, `check_mod_purity` matches `mod.rs`, and so on). Let the sweep select
  the files and pass only those; the rule then reads every file it is given. One mechanism, and
  a rule cannot forget its own filter.
- **`Texts`/`Trees` clone the tree.** Four screen rules call `template_sources_of(files)` inside
  their closure, two of them also read `shell_parts()` from `index.html` for every file, and two
  more build their own `PartNames`, because a `SweepCheck` holds a plain `fn` and cannot capture.
  One shared context (`&PartNames`, built once) removes ~20 lines and the repeated work.

## 5. Ranked follow-up cuts

Ranked by saving over risk. Line and time savings are estimated from the measurements above;
every row carries the label of its evidence.

| # | Cut | Lines | Runtime | Evidence | Risk |
|---|---|---|---|---|---|
| 1 | `[profile.dev.package.regex] opt-level = 3` (and `regex-automata`) in `Cargo.toml` | +3 | −4 to −8 s CPU, −1 to −2 s wall (guessed) | The tier's CPU is regex work in an unoptimised crate (`harper-core`/`fst` already take this trade) | Low. Costs one regex rebuild per cold target dir; measure it with the same run |
| 2 | Hoist the 25 per-call `Regex::new` sites to `static LazyLock` (18 in `screen.rs`, 7 in `answer_words.rs`) | ~+10 (statics) | −3 to −6 s CPU (inferred) | 1.58 s for eleven 45-character strings; 11 sites already do this | None. Same patterns, same messages |
| 3 | Give the sweep one scope selector and one shared `PartNames`; drop the per-rule path filters and the `template_sources_of` clones | −60 | −0.1 s (inferred) | 22 of 30 rules filter twice; 5 rules rebuild the part names | Low. The dead-scope check must keep working (it has its own test) |
| 4 | Turn `check_sleep_has_reason` into a line scan (`sleep(` + the line above) | −36 | −0.9 s CPU in `sweep_tests` (inferred) | It is the only full-AST pass in the `tests/` sweep | Low. Its two tests pin the behaviour; a probe with `tokio::time::sleep(` confirms |
| 5 | Merge `registry_tests`' three folder-wide scans into one test with three assertions (one parse per file instead of five) | −60 | −1.5 s CPU (inferred) | 0.97 + 0.65 + 0.60 s in three separate processes | Low. Failure messages stay separate per assertion |
| 6 | Cut `check_no_abort_or_timeout_source` to `htmx:abort` + `timeout`, or drop it | −25 | −1.2 s CPU (known measure of its test) | 0 catches in issue 44; 6 regexes per file at 0 catches | Medium. A real abort would then show only as "engine unreachable" in the browser |
| 7 | Collapse `walker_rows` to two table shapes; make rule 18 a plain function; drop `CallCountRow.file`, `TypeCheckPosition::{Fields, Parameters}`, and the duplicated row `reason` | −350 to −400 | −0.2 s (inferred) | 1,720 lines for 6 rules; two shapes hold one row each | Medium. Rules 7 and 18 must stay; `registry_tests` keeps a row from being forgotten |
| 8 | One `CallCollector` per row instead of one traversal per callee | −20 | −0.3 to −0.5 s in `sweep_src` (inferred) | The call-site rows walk the tree 5× | Low. The 11 call-site cases already cover the receiver and path forms |
| 9 | Wire `Severity` to behaviour (a `warn` reports and does not fail) or delete it | −30 | 0 | Issue 24 (open): five rules print `WARN` and fail the gate anyway, so `Severity`, `Violation::warn` and `severity_label` are 30 lines of a claim the code does not keep | Medium. This is a behaviour decision, not a refactor |
| 10 | Unify the five "this rule guards nothing" mechanisms (`dead_scope_violation`, `dead_path_violation`, `stale_allowed_files`, `check_*_exceptions_are_used`, the inline `parts == 0` / "no `screen_part_html`" errors) | −60 | 0 | Five spellings of one idea | Low |
| 11 | Move the inline `#[cfg(test)] mod tests` of `layers.rs`, `nesting.rs`, `enums.rs` to `*_tests.rs` | 0 (−/+) | 0 | 674 lines that break the tier's own convention (only `check_test_structure.py` for `src/` enforces it, so nothing catches the drift) | None |
| 12 | Fold the four "each attribute" loops and the 11-write loop into one case table per screen rule | −120 | −0.7 s (inferred, 30 fewer processes) | 74 tests at ~23 ms of process baseline | Low. Keep the edge cases that pin landed fixes |
| 13 | Replace the JavaScript resolver with a write-target allowlist (fails closed) | −140 prod, −150 test | −1.5 s (inferred) | The rule fails open today; its own doc comment says which writes escape | **High.** A design change; owner decision first |
| 14 | Delete the 8 screen rules with no catches (S1, S2, S9–S12, S14, S15) | −575 (315 prod, 260 test), 22 tests | −1.4 s | Issue 44's episode counts | **High.** Each is cheap and guards a silent failure; prefer 1–2 and 6 |

Do not touch: `free_fn`, `inherent_impl`, `layers`, `core_boundaries`, `nesting`, `structure`,
`style`, `sweep`, `architecture`, and the shell/part/answer-words rules. Their cost is a few
tens of milliseconds each, and issue 44 measured their catches.

## 6. What this audit does not settle

- **Per-rule time inside a sweep is not measured.** The sweep reports one number for 21 rules
  (`src/`) and 5 (`tests/`). The per-rule shares above are inferred from the AST passes each
  rule performs. A one-off instrumented sweep (print elapsed per rule) would replace every
  `inferred` in §4.4 with a measurement.
- **Catch counts are issue 44's, up to 2026-11-29.** Nothing has been re-measured since. The
  three new rules (`synchronous core`, `application storage importers`, clippy deny rationales)
  have no catch history at all.
- **The 1.95 s `arch_lint_check`** is inside the arch-lint crate (it globs the checkout before
  filtering). A crate upgrade or an `exclude` fix would remove it; nothing in this tier can.
- **No code was changed.** Every cut in §5 needs its row probed first, per the rule that issue
  45 wrote: make the rule fire on purpose, then cut.
