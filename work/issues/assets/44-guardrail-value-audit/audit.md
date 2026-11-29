# Guardrail value audit (issue 44, step 1)

Read-only audit of every guardrail for value against cost. It covers the `guardrails` and `architecture` test binaries, `arch-lint.toml`, and the four Python guardrail steps of `build.py`. Written 2026-11-29 at the tree of that day.

Labels: **K** = known (seen in a log, a session transcript, a commit or the code). **I** = inferred (reasoned, not tested by making the rule fire). Issue 27 showed that claims from reading code alone can be wrong. So check each **I** in a "Replace" or "Delete" row with a probe before you act on it.

## Summary

Counts per recommendation, over 61 rows:

| Recommendation | Rows |
|---|---|
| Keep | 37 |
| Make quicker | 5 |
| Replace | 11 |
| Delete | 8 |

Three rules decide the wall time of the step. They are `guardrails_walker_call_site` (10.86 s), `arch_lint_check` (4.60 s) and `guardrails_scripts_write_no_part` (4.47 s) (K, slow-tests note). The changes below also remove three full parses of `src/`: single-letter variables (1.56 s), nesting depth (1.47 s) and no ignored tests (1.44 s) (K for the times, I for the saving).

The five decisions that matter most:

1. **Make the two slow walkers quick, then run the guardrails in `clippy`.** The rules that fire most are style rules: long comment runs (65 episodes), free fn location (39), import ordering (31) and test module header (26) (K). Today they fail only in the full gate and cost a second gate run (K, retro ticket 101). The fix of the call-site walker (parse once) and of `resolves_to_part` (compile the regexes once) removes about 13.5 s and loses no rule (I, slow-tests note). This decision has more value than any deletion.
2. **Cut arch-lint to its 15 `deny-scope-dep` layer rules.** `no-unwrap-expect` (AL001) duplicates clippy `unwrap_used` / `expect_used`. All of its 17 failure episodes were in `src/test_support/`, which allows `expect` on purpose for clippy, or in scratch folders (K). It costs 31 suppression comments (K). The other preset rules never fired (K). `require-doc-comments` is a warning, so it never fails, and it prints 140–171 warnings each run (K).
3. **Stop import ordering from failing a gate.** It is a style point with 31 failure episodes on 15 days (K). rustfmt cannot do it on stable, because `group_imports` is nightly-only (K). Use an auto-sorter in the fmt step, or delete the rule.
4. **Move rules into the tools that already run.** Nesting depth goes to clippy `excessive_nesting`, and no-std-thread goes to clippy `disallowed-methods` (I). Rule 2 of the walkers becomes `pub(super)` on `ActiveGame::get` (I). The WiredApp scope, `SwipeState` in HTTP and the rule-6 names in `gate.rs` become arch-lint scopes (I). Test file location and the `#[ignore]` ban go to `check_test_structure.py` (I). Each move removes a Rust guardrail, its detection tests and, for three of them, a full parse.
5. **Decide the folder rules before any flattening.** Four rules tie code to folder names or file paths. They are free fn location, form-field safety, the unit-test allowlist and the file-scoped walker rows (see *Rules that block a structural simplification*). Make free fn location and form-field safety independent of the `handlers/` folder name (I), or keep the folders. The delete-half report puts the flattening gain at about 90 lines (K).

### Evidence and how far back it goes

- **Build logs (K).** `logs/build_*.log` covers only 2026-11-28 02:14 to 2026-11-29, about 36 hours, 220 logs. `logs/worktree/` adds 45 logs from 2026-10-04. `logs/` is git-ignored, so `rg` needs `-uu`.
- **`logs/build_history.txt` (K).** 1,000 rows, 2026-10-31 to 2026-11-29. It has no rule names. Of 94 full-gate runs, 9 ended at the guardrails step.
- **Session transcripts (K).** `~/.pi/agent/sessions`, 2026-08-11 to 2026-11-29, 2,100 session files. 133 sessions show a nextest `FAIL` of a guardrail or architecture test. This source carries the counts below.
- **Git (K).** `git log -S` dates each rule. The first batch landed on 2026-08-11 in `d8644394`, the walkers on 2026-10-17 in `977ba3f7`, and the screen rules on 2026-10-26 in `577c358a`. Commit messages do not name the failures, so git gives no per-rule catch count.

**How Catches is counted.** An episode is one (date, set of failing files) for one test in the session transcripts. Probe runs are left out: files or messages with `probe`, `tmp_` or `zz_`, and the 2026-11-28/29 rule probes of issues 27 and the delete-half audit. The counts are lower bounds. A failure counts only if the agent's tool output printed it (I). "At intro" means that the rule fired only in the week it was added, usually on the code that the same work had changed.

## Rules that block a structural simplification

Example: flatten `http/action/handlers/actions.rs` into `http/action.rs`.

- **Free fn location (G3), K.** An axum handler is a free `pub async fn`. `ALLOWED_FREE_FN_FOLDERS` allows free fns only in folders named `mappers`, `utils`, `builders`, `test_support`, `bootstrap` or `handlers`. So the flattened file fails. This is the main blocker.
- **Form fields urlencoded safe (G22), K.** It checks only paths that contain `/handlers/` (`layers.rs:114`). After a flattening it switches off and says nothing.
- **Unit-test allowlist (G25), K.** `LEGACY_UNIT_TEST_FILES` names handler test paths, for example `adapters/driving/http/action/handlers/actions_tests.rs`. A move needs a list edit, and the rules forbid an allowlist edit that only makes a deletion pass.
- **File-scoped walker rows (W2, W3, W6, W7, W13, W18), K.** They name `job.rs`, `gate.rs`, `catalogue.rs` and `narrator_tests.rs`. A rename needs a row edit. The dead-scope check (M2) makes a missed edit fail loudly, which is good.
- **Test file location (G16), I.** A `_tests.rs` file must sit beside its source. A move must move both files.
- **Inherent impl locality (G4), I.** An impl must sit in the file of its type or in a folder named after the type. So a merge or split of files that hold impls must follow the type.
- **File length (G10), I.** A merged file over 2,000 non-blank lines fails.

## Table

Columns: **Cost** = time of the test alone from the slow-tests note, or "< 0.5 s". **Catches** = non-probe episodes / days, first–last date. "ep" = episodes.

### arch-lint (`tests/infrastructure/architecture.rs`, `arch-lint.toml`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| A1 | 15 `deny-scope-dep` layer rules | Part of 4.60 s (one parse of `src/`) (K) | 1 real: `deny-scope-dep:application [ALD003] at src/application/pipeline/test_support/helpers.rs:3:37`, 2026-08-13. 2 probe episodes left out (K) | A wrong layer dependency. Costly when it slips (K) | G24 repeats `server → storage` (I) | None | **Keep.** It is the only check of layer direction |
| A2 | `no-unwrap-expect` (AL001) | Part of 4.60 s | 17 ep / 12 days, 2026-08-30 to 2026-11-09. All in `src/test_support/`, plus 1 false hit on `.scratch/` and `.pi/**/node_modules` files (K) | `unwrap` in production code | clippy `unwrap_used` and `expect_used`, denied in `src/lib.rs` (K) | Already done by clippy | **Delete.** It fails only on code that clippy allows on purpose, and it needs 31 suppression comments (K) |
| A3 | Rest of the `recommended` preset: AL003, AL005, AL007, AL013 | Part of 4.60 s | 0: no AL003/005/007/013 line in any session (K) | Swallowed errors, untyped errors, fixed log levels | clippy `let_underscore_must_use` for part of AL013 (I) | None needed | **Delete** (drop the preset). It never fired, and it shortens the slowest test but one (I) |
| A4 | `require-doc-comments` (warning) | Part of 4.60 s | Never fails, because `fail_on = "error"` (K). Prints 140–171 warnings each run (K) | Undocumented public items | G14 for enum variants, G6 for files | None | **Delete.** A rule that cannot fail only adds noise |

### Structure and style (`structure.rs`, `style.rs`, `location.rs`, `nesting.rs`, `enums.rs`, `free_fn.rs`, `inherent_impl.rs`, `test_hygiene.rs`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| G1 | Long comment runs (5+ lines) | < 0.5 s | 65 ep / 31 days, 2026-08-16 to 2026-11-29. The top catcher (K) | Comment bloat against `CODING_STANDARDS.md`. Cheap when one slips | None. Marked `warn` but fails (issue 24, K) | None | **Keep.** Cheap and often hit. Its cost is the late surfacing (decision 1) |
| G2 | Separator comments (`// ===`) | < 0.5 s | 2 ep / 1 day, 2026-08-30 (K) | Visual noise. Cheap | Same comment scan as G1 (K) | Merge into G1 | **Replace** (merge into G1) |
| G3 | Free fn location | < 0.5 s | 39 ep / 20 days, 2026-08-13 to 2026-11-28 (K) | Behaviour placed beside its type, not in loose functions. Medium cost | Complements G4 | None | **Keep.** It is the main flattening blocker. Remove the 2 dead `PATH_EXEMPT_PATHS` entries (issue 26) |
| G4 | Inherent impl locality | 1.70 s, 478 parses (K) | 2 ep / 2 days: `AppState` impl in `fragment_renderers.rs` (2026-08-15), `Backend` impl in `storage/settings.rs` (2026-09-24) (K) | An impl hidden away from its type. Medium cost | None | Parse once in one sweep | **Make quicker** |
| G5 | Import ordering (`src/` and `tests/`) | < 0.5 s each | 31 ep / 15 days (src 17 ep, tests 14 ep), 2026-08-13 to 2026-11-02 (K) | Import group order. A style point, nothing breaks (I) | rustfmt `group_imports` is nightly-only (K) | An auto-sorter in the fmt step | **Replace** (auto-fix, or delete). A style point should not stop a gate |
| G6 | Doc standards (`src/` and `tests/`) | < 0.5 s | 3 ep / 3 days, last 2026-10-17 (K) | The `//! [DOC: …]` anchor and summary line that the index generators read | Partly A4 | None | **Keep.** Absorb G7 |
| G7 | Test module header | < 0.5 s | 26 ep / 12 days, 2026-08-26 to 2026-10-18 (K) | A one-line `//!` summary for `tests/AGENTS.md` | G6 checks the same header. Its DOC-anchor branch cannot be reached (K) | Merge into G6 | **Replace** (merge into G6) |
| G8 | `mod.rs` purity | < 0.5 s (only `mod.rs` files) | 4 ep / 2 days, 2026-08-13 and 2026-10-01 (K) | Code hidden in `mod.rs`. Cheap | None | None | **Keep.** Cheap |
| G9 | No `std::thread` | < 0.5 s | 0 (K) | A blocked tokio runtime: a hang. Costly | None | clippy `disallowed-methods` in `clippy.toml`, with an `#[allow]` in `mock.rs` (I) | **Replace** (clippy) |
| G10 | File length ≤ 2,000 (`src/` and `tests/`) | < 0.5 s | 10 ep / 5 days, last 2026-11-13. Example: `narrator_tests.rs` at 2,159 lines (K) | Files too big for an agent to read. Medium cost | clippy `too_many_lines` is per function only (K) | None | **Keep** |
| G11 | Empty Rust files (`src/` and `tests/`) | < 0.5 s | 0 (K) | A file left empty after a move. Cheap | The structure index shows it | None | **Delete** |
| G12 | Single-letter variables | 1.56 s (K) | 0 (K) | Unclear names in long functions. Cheap | clippy `many_single_char_names` and `min_ident_chars` (I) | A clippy lint, if the owner wants the rule | **Delete.** No catches for 1.56 s per run |
| G13 | Template raw strings `r#"` | < 0.5 s | 4 ep / 3 days, 2026-09-07 to 2026-10-07 (K) | An `r#"` string that `"#` ends too early | The compiler rejects that case. The guardrail runs after the build, so its hits were strings that compiled (I) | The compiler | **Delete** |
| G14 | Enum variant docs (`src/` and `tests/`) | 1.46 s + 1.53 s (K) | src 19 ep / 12 days, last 2026-11-04. tests 6 ep / 3 days (K) | Undocumented variants. Cheap | rustc `missing_docs` covers public items only (I). A4 is a warning | Run in the one sweep. Drop the `tests/` half | **Make quicker** |
| G15 | Nesting depth (`src/`) | 1.47 s (K) | 8 ep / 4 days, 2026-09-10 to 2026-10-18 (K) | Deeply nested functions. Medium cost | clippy `excessive_nesting` (I: it counts depth in a different way, so set the threshold with a probe) | clippy and `excessive-nesting-threshold` | **Replace** (clippy) |
| G16 | Test file location (naming and pairing) | < 0.5 s | 7 ep / 5 days, last 2026-11-13. Orphan test files after moves (K) | A `_tests.rs` file that stops compiling and runs no tests. Medium cost | `check_test_structure.py` already fails an unregistered `*_tests.rs` (I) | Merge into `check_test_structure.py` | **Replace** |
| G17 | No ignored tests (`src/` and `tests/`) | 1.44 s for `src/` (K) | 0 real. 1 probe episode (K) | Tests switched off and forgotten | clippy `ignore_without_reason` partly (I) | A text scan in `check_test_structure.py` | **Replace** |
| G18 | Sleep has a reason (`src/` and `tests/`) | 1.38 s for `tests/` (K) | 8 ep / 5 days, 2026-10-25 to 2026-10-29, at intro only (K) | Unexplained sleeps that make tests flaky. Medium cost | None | Run in the one sweep | **Make quicker** |
| G19 | Browser interactions use the htmx settle | < 0.5 s | 2 ep / 1 day, 2026-10-03 (K) | Lost clicks in the 255 s browser tier. Costly | None | None | **Keep** |

### Layers (`layers.rs`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| G20 | WiredApp scope | < 0.5 s | 0 (K) | Use of the composition root outside bootstrap, HTTP and test support | A1 style | An arch-lint scope rule (I) | **Replace** (arch-lint) |
| G21 | Handler return type `(StatusCode, String)` | < 0.5 s | 2 ep / 1 day, 2026-10-25. A false hit on `worlds/handlers/worlds_tests.rs` (K) | Handlers that skip the error rendering | AW2, and `ApplicationError` → response (I) | None needed | **Delete.** Its only hit was false |
| G22 | Form fields urlencoded safe | < 0.5 s | 1 ep, 2026-09-07 (K) | A form struct with a `Vec` field that fails to parse a urlencoded body. Costly (a silent dashboard failure) | None | Find the structs through `Form<T>`, not through the `/handlers/` path (I) | **Keep.** Rescope it, because it blocks flattening |
| G23 | Server layer boundaries (`SwipeState` in HTTP) | < 0.5 s | 0 (K) | HTTP code that reads the whole game state | A1 style | An arch-lint scope on `swipe_state.rs` (I) | **Replace** (arch-lint) |
| G24 | HTTP storage leak | < 0.5 s | 0 (K) | HTTP code that uses `Storage` directly | A1 `server → storage` (I: check with a probe that arch-lint also sees full paths) | Already A1 | **Delete** |

### Design-rule walkers (`walkers.rs`, `walker_rows.rs`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| W1 | Rule 1: no `static` or `Atomic*` in the storage adapter | < 0.5 s | 1 real: `AtomicU64` in `storage/changes.rs`, 2026-10-25 (K) | A second, hidden Game id. Costly | None | None | **Keep** |
| W6 | Rule 6: no `Narrator` / `*Agent*` names in `gate.rs` | < 0.5 s | 1 ep, 2026-10-18, at intro (K) | A model call made under the guard. Costly | A1 could ban the imports (I) | An arch-lint scope for `gate.rs` → `narrative`, `agent-edge` (I) | **Replace** (arch-lint) |
| W2 | Rule 2: `ActiveGame::get` / `lock` only in `catalogue.rs` | < 0.5 s (inside the call-site test) | 1 ep, 2026-10-17, at intro: calls in `bootstrap/run.rs`, `wiring.rs` and `test_support/context.rs` (K) | A second reader of the active-Game pointer. Costly | `lock` is already `pub(super)`. `get` is `pub` but has only `games/` callers (K) | `pub(super) fn get` (I) | **Replace** (visibility) |
| W3 | Rule 3: `TxToken::new` only in `gate.rs` and `test_support/` | < 0.5 s (inside the call-site test) | 0 (K) | Game writes outside the writer. Costly | `pub(crate)` limits it to the crate only (K) | None that is simple | **Keep** |
| W13 | Rule 13: narrator, Agent hooks and memory writer called only from `job.rs` | 10.86 s for the whole call-site test (K) | 1 ep, 2026-10-18, at intro: `Narrator::narrate` in `narrator_tests.rs`, which became an allowed caller. The 2026-11-28 hit was a probe (K) | A second route to a model call beside the Job. Costly | None | Parse once for all callees (10.9 s → ~1.6 s, I) | **Make quicker** |
| W7 | Rule 7: no record types as fields or parameters in `job.rs` | < 0.5 s | 5 ep / 3 days: fields `Game`, `WorldBundle`, `SwipeState`, `Tail` (2026-10-18, 2026-11-11), parameter `WorldBundle` at `job.rs:343` (2026-11-22) (K) | Stale records passed between steps. Costly | None | None | **Keep.** Real catches after intro |
| W18 | Rule 18: `hold` called once in `gate.rs` | < 0.5 s | 0 (K) | A check and its writes split across two locks. Costly | None | None | **Keep** |

### Test placement (`unit_test_allowlist.rs`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| G25 | Unit-test allowlist (seam contracts, `domain/model/`, legacy list) | < 0.5 s | 5 ep / 4 days, 2026-10-17 to 2026-11-14 (K) | Unit tests outside the one rule of `tests/STRATEGY.md`. Medium cost | Its CASE parser repeats the one in `validate_seam_cases.py` (K) | Share one parser | **Keep** until the legacy list is empty. It blocks flattening |

### Screen rules (`screen.rs`)

All fifteen screen rules protect the screen loop: one script writes the parts, and the server renders every control state. A slip here shows only in the browser, so it is costly to find (I). Most rules fired only in the week they were added (K).

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| S1 | Parts in the shell | < 0.5 s | 0 (K) | A part element without the screen attributes | Browser convergence check, late and slow (I) | None | **Keep** |
| S2 | Part table matches the shell | < 0.5 s | 0 (K) | The stub tests' part table drifts from `index.html` | None | None | **Keep** |
| S3 | Shell parts match the server | < 0.5 s | 1 ep, 2026-10-26 (K) | A shell part that the server does not render | None | None | **Keep** |
| S4 | Stub answers the parts of the server | < 0.5 s | 1 ep, 2026-10-26 (K) | A stub server that drifts from the engine | None | None | **Keep** |
| S5 | Scripts write no part | 4.47 s, 0 parses (K) | 1 ep, 2026-10-27 (K) | A second writer of a part | None | Compile the regexes once and index the declarations once (4.5 s → ~0.2 s, I) | **Make quicker** |
| S6 | Scripts listen to no part swaps | < 0.5 s | 1 ep, 2026-10-26 (K) | Script logic tied to a part swap | None | None | **Keep** |
| S7 | Scripts write no `disabled` | < 0.5 s | 3 ep / 1 day, 2026-10-26 (K) | Control state set by a client script | None | None | **Keep** |
| S8 | Scripts fetch only the screen reads | < 0.5 s | 2 ep / 1 day, 2026-10-28 (K) | A second read path | None | None | **Keep** |
| S9 | No source aborts a request or times one out | < 0.5 s | 0 (K) | Status 0 read as "no answer" | None | None | **Keep** |
| S10 | Handler headers (no part retarget, no refresh) | < 0.5 s | 0 (K) | A handler that steers the page | None | None | **Keep** |
| S11 | Templates target no part | < 0.5 s | 0 (K) | A template that swaps a part | None | None | **Keep** |
| S12 | No `hx-swap-oob` | < 0.5 s | 0 (K) | Out-of-band writes to parts | None | None | **Keep** |
| S13 | Draft controls only in dialog forms | < 0.5 s | 2 ep / 1 day, 2026-10-26 (K) | A draft lost when a part loads | None | None | **Keep** |
| S14 | Dialog fragments carry the title | < 0.5 s | 0 (K) | A dialog without its accessible title | None | None | **Keep** |
| S15 | Draft-control exceptions are used | < 0.5 s | 0 (K) | Dead allowlist rows | None | None | **Keep** |

### Answer words (`answer_words.rs`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| AW1 | Every `post` route has words | < 0.5 s | 4 ep / 2 days, 2026-10-28 to 2026-10-29 (K) | A failed answer without its first line. Medium cost | AW3 | One route table that builds both the router and the words (I, larger change) | **Keep** |
| AW2 | `post` handlers can answer an error | < 0.5 s | 1 ep, 2026-10-29 (K) | A `post` handler that cannot report a failure | G21 | None | **Keep** |
| AW3 | Words rows are router routes | < 0.5 s | 2 ep / 1 day, 2026-10-28 (K) | Dead rows in the words table | AW1 | Same as AW1 | **Keep** |
| AW4 | Request paths have words | < 0.5 s | 2 ep / 1 day, 2026-10-28, under the earlier name `action_paths_have_words` (K) | A template request whose failure has no words | None | None | **Keep** |

### Meta rules (`registry_tests.rs`, `mod.rs`)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| M1 | Registry meta-tests (6 tests: rule reachable, detection test, walker table registered, row case, rule number once) | < 0.5 s | 7 ep / 4 days, 2026-10-04 to 2026-10-21 (K) | A guardrail without a detection test. Medium cost | None | None | **Keep.** A rule deletion must also delete its detection case |
| M2 | Dead scope (a path-limited rule whose scope matches no file fails) | < 0.5 s | 1 ep, 2026-10-18 (K) | A rule that switches off after a move. Costly | None. G22 does not use it, because it filters by `/handlers/` (K) | None | **Keep** |

### Python guardrails (`build.py` steps)

| # | Rule | Cost | Catches | Protects | Overlap | Cheaper replacement | Recommendation |
|---|---|---|---|---|---|---|---|
| P1 | Test structure (`check_test_structure.py`) | 0.10 s (K) | 0 step failures in the sessions or logs (K) | Inline test modules in `src/`, and unregistered `*_tests.rs` | G16 (I) | None | **Keep.** Absorb G16 and G17 |
| P2 | Spec coverage (`validate_feature_spec.py`) | 0.35 s (K) | 5 sessions / 4 days: 2026-09-12, 10-03, 10-09, 10-26 (K) | A spec scenario without a test, or a test without a scenario. Medium cost | None | None | **Keep** |
| P3 | Seam cases (`validate_seam_cases.py`) | 0.17 s (K) | 0 (K) | Seam contract tests without one `CASE` tag | G25 parses the same tag (K) | Share one parser | **Keep** |
| P4 | Python docstrings (`check_python_docstrings.py`) | 0.04 s (K) | 0 (K) | A script without the docstring that `generate_structure_index.py` reads | None | None | **Keep** |

Costs of P1–P4 come from `logs/build_20261128_123935_432290.log` (K). The clippy `deny` list in `src/lib.rs` is layer 1 of `guardrails.md`. It is out of scope here: it adds no test time, and it is the target of several replacements above.

## Three example rows and their evidence

**G1, long comment runs (65 episodes / 31 days).** Build-log lines (K):

```
logs/build_20261128_213407_1304602.log:1616: application/prompting/assembler.rs:248 [WARN] Long comment run: 5+ consecutive comment lines starting here. …
logs/build_20261128_213407_1304602.log:1617: domain/model/history_cut.rs:105 [WARN] Long comment run: …
logs/build_20261128_213407_1304602.log:1620: 2 violation(s) found for long comment run. See output above.
logs/build_20261129_135951_2232066.log:1632: domain/model/trigger.rs:39 [WARN] Long comment run: …
```

Older episodes are in the sessions, for example `application/llm_recorder.rs` (2026-10-03), `application/games/active.rs` (2026-11-09) and `application/prompting/assembler.rs` (2026-11-22).

**W1, rule 1: no `Atomic*` in the storage adapter (1 real catch).** Session `2026-10-25T19-48-24-229Z_aa5e350c-0a7d-4e61-8bff-b20cd49bee23.jsonl` (K):

```
adapters/driven/storage/changes.rs banned name violation of design rule 1: import `AtomicU64`, in `adapters/driven/storage/` …
adapters/driven/storage/changes.rs banned name violation of design rule 1: type `AtomicU64`, …
```

`changes.rs` has no atomics today, so the fix landed (K).

**A2, arch-lint `no-unwrap-expect` (17 episodes, all friction).** Session `2026-08-30T19-48-25-093Z_01a05437-4b85-758d-b53d-f6a68225f5f5.jsonl` (K):

```
=== arch-lint: 3 violation(s) ===
no-unwrap-expect [AL001] at src/test_support/fixtures.rs:679:10
  error: .expect() is forbidden in production code
Total: 3 error(s), 171 warning(s), 0 info(s) in 218 file(s)
```

`src/test_support/` allows `clippy::expect_used` on purpose. So each AL001 episode made the agent add an `// arch-lint: allow(no-unwrap-expect)` comment (31 today, K), and no bug was caught.
