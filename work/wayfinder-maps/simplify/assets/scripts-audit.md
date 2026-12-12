# Scripts audit: `build.py` and the validators

Research for [simplify/05](../issues/05-research-audit-build-and-validator-sediment.md).
Pure source and call-site inspection: no `build.py` run, no Cargo, no mutation of any script or test.

## 1. Executive summary

**Audited: 26 files, 8,575 script lines and 6,034 `scripts/tests/` lines (14,609 lines).**
The other 5,109 script lines and 7,471 test lines under `scripts/` are protected systems, listed in section 2.

**Realistic total savings: about 985 lines (about 840 script lines and about 145 test lines), 6.7% of the audited total.**
That figure counts only cuts that keep every live rule. It counts the route check as a saving in `validate_docs.py` although rank 7 only moves it, so the net repo change for that one is zero.

Three bounds are useful for the owner's decision:

| Cut depth | Script lines | `scripts/tests/` lines | Total |
| --- | --- | --- | --- |
| Dead code only (nothing can fire, no caller) | 378 | 107 | **485** |
| Dead code plus the recommended merges (realistic) | 839 | 147 | **985** |
| Also dropping the three untested link rules and the route check outright | 1,047 | 167 | **1,214** |

The single largest sediment is not a script. It is that two of the four biggest rules in `validate_docs.py` (`BROKEN_MARKDOWN_LINK`, `STANDARD_PLAN_LINK`, `STANDARD_DOC_BODY_REFERENCE`, 239 lines together) have **zero tests** in `scripts/tests/test_validate_docs.py`, while every other rule in that file has three or more.
Sediment accumulates where nothing checks the checker.

**Most important structural findings (known):**

1. `scripts/install_git_hooks.py` (154 lines, 180 test lines) is a worktree-layout module wearing a git-hook installer's name. No hook source exists (`scripts/git-hooks/` is absent), the retired hook is already gone from `.git/hooks/` (only two `.bak-` files remain), and the whole install path is dead. The two functions that live are `main_checkout` and `worktrees_home`, which `scripts/mutation_worktree.py` imports at lines 55, 59 and 159.
2. `scripts/healthcheck.py` spends 55 lines on a plugin registry, an `all` subcommand and result objects for **one** check. Nothing calls `healthcheck.py all`; its only mention is its own docstring.
3. `scripts/validate_docs.py` carries a warning severity that no rule ever emits, so `--strict` can never fail. It also carries an `arc52:` front-matter rule that no doc uses (0 of 32 files carry the key).
4. The route table has one generator (`extract_http_routes.py`) and a second, independent route authority (`validate_docs.py`, 89 lines), including its own `:param` matcher.
5. The same `[DOC: ...]` anchor rules run twice per gate: once in Python (`validate_docs.check_doc_anchors` plus `check_test_support_rules`, 81 lines) and once in Rust (`tests/infrastructure/guardrails/structure.rs`, 258 lines), with two different messages.
6. Two independent Rust lexers blank comments and literals: `verify_coverage.blank_literals` (49 lines) and `check_test_structure.blank_comments_and_literals` (51 lines).
7. `build.py` still declares `--release` and claims the gate runs "packaging" (line 8), but no gate command passes `--release`. In gate mode the flag only seeds and stamps a `release/` profile dir that nothing builds.

## 2. Protected systems, untouched

These systems earn their keep per `ENVIRONMENT.md` and the owner's narrowed decision on ticket 04.
This audit read them only to resolve call sites, and recommends no change.

| Protected file | Lines | `scripts/tests/` lines | Why protected |
| --- | --- | --- | --- |
| `scripts/machine_slot.py` | 471 | 629 | Machine-wide build and browser slot on a 3-CPU container |
| `scripts/machine_slot_line.py` | 223 | 0 | Slot status line |
| `scripts/checkout_lock.py` | 70 | 83 | Per-checkout cargo serialization |
| `scripts/nextest_reuse.py` | 241 | 183 | Build/run split so a test run frees the build slot |
| `scripts/target_seed.py` | 299 | 304 | Warm target seeding for cold `target/` dirs |
| `scripts/target_dir.py` | 78 | 82 | Per-checkout target dir in a shared root |
| `scripts/remove_worktrees.py` | 379 | 458 | Safe worktree removal and target pruning |
| `scripts/mutation.py` | 755 | 606 | Mutation testing, owner-approved |
| `scripts/mutation_config.py` | 208 | 166 | Mutation testing |
| `scripts/mutation_runs.py` | 227 | 237 | Mutation testing |
| `scripts/mutation_worktree.py` | 183 | 45 | Mutation testing |
| `scripts/trial.py` | 1,975 | 1,962 | Eval harness |
| `scripts/eval/` | 4,008 (34 files) | `test_eval_*.py` 2,586 | Eval harness and its cases |
| **Total** | **5,109** | **7,471** | |

`scripts/eval/` and the eval tests are counted inside the 7,471 only for `test_eval_*.py`.
`scripts/tests/test_comment_finder.py` (146 lines) tests a skill script under `.agents/skills/chronicler-comment-fixer/scripts/`, not a `scripts/` file, and stays.

## 3. Complete audited table

Callers are exact call sites in tracked files, excluding `work/` and `old-docs/`.
"Test L" is the matching file under `scripts/tests/`.
Savings are script lines plus test lines that the recommended verdict removes.

| # | Script | L | Test L | Callers | Overlap or sediment found | Verdict | Save L (script/test) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `build.py` | 1,692 | 1,753 | The gate itself; `AGENTS.md`, `ENVIRONMENT.md`, every skill | Dead `--release` and a "packaging" claim with no packaging step; 97-line docstring duplicating `ENVIRONMENT.md`; `_GATE_ONLY_FLAGS` hand-copied from the parser; two plan builders (`_step_plan`, `_plan_gate_steps`) plus `_Tier`; `install-hooks` step is a no-op | Simplify | 101 (91/10) |
| 2 | `scripts/validate_docs.py` | 1,441 | 812 | `build.py:389` (`validate-docs` step); `scripts/work_records.py:21` imports `FENCE_OPEN`, `MARKDOWN_LINK`, `URI_SCHEMES`; docs-hygiene skill | Dead warning severity and `--strict`; dead `arc52:` rule; 239 lines of link rules with no tests; 89-line second route authority; 81-line DOC-anchor duplicate of the Rust guardrails | Simplify | 351 (309/42) |
| 3 | `scripts/healthcheck.py` | 678 | 447 | `build.py:367` (`duplicates` step); `prepare_review_bundle.py:194` prints its command; `guardrails.md` | One-check plugin framework: registry, `all` subcommand, `CheckResult` plumbing; four flags nothing passes (`--out`, `--verbose`, `--jscpd-min-lines`, `--max-snippet`) | Simplify | 94 (84/10) |
| 4 | `scripts/verify_coverage.py` | 442 | 302 | `build.py:135`, `build.py:1574` (`_staleness_lines`); `verify-gate` skill (`check.py`, `coverage.toml`) | `blank_literals` (49 L) duplicates `check_test_structure.blank_comments_and_literals` (51 L) | Simplify | 45 (45/0) |
| 5 | `scripts/validate_feature_spec.py` | 387 | 198 | `build.py:334` (`spec-coverage` step); `tests/STRATEGY.md` | `main` is 109 lines; no duplicated capability | Keep | 0 |
| 6 | `scripts/extract_http_routes.py` | 343 | 362 | `build.py:377` (`http-routes-check`), `build.py:383` (`http-routes`); `validate_docs.py` reads its table | Rightful owner of the route table, but the route *check* lives in `validate_docs.py` | Simplify | 0 (absorbs the 89 L move from #2) |
| 7 | `scripts/validate_work_records.py` | 326 | 291 | `build.py:395` (`validate-work-records` step) | `check_cited_work_paths` (15 L) repeats `validate_docs.check_source_paths` for a different root; low value | Keep | 0 |
| 8 | `scripts/prepare_review_bundle.py` | 309 | 272 | `code-review`, `chronicler-after-plan-workflow-plus-review`, `simple-after-plan` skills | None | Keep | 0 |
| 9 | `scripts/build_report.py` | 302 | 217 | `build.py:123` import; epilogue and summary code | None; every reader is used | Keep | 0 |
| 10 | `scripts/check_test_structure.py` | 294 | 140 | `build.py:328` (`test-structure` step) | Duplicate Rust lexer with #4; two rule owners for DOC anchors with `tests/infrastructure/guardrails/structure.rs` | Keep | 0 (lexer counted in #4) |
| 11 | `scripts/vale_lint.py` | 285 | 0 | `build.py:405` (`vale` step); `.vale.ini`; `vision` skill | `--all` flag is parsed and never read; **no tests at all** | Simplify | 5 (5/0) |
| 12 | `scripts/work_records.py` | 284 | 0 direct | `close_map.py`, `move_issue.py`, `validate_work_records.py`, `evidence.py` | No test file of its own; covered indirectly by three consumers' tests | Keep | 0 |
| 13 | `scripts/evidence.py` | 245 | 190 | `build.py:124`, `build.py:1329` (`_gate_tail`); `issue-tracker.md` | None | Keep | 0 |
| 14 | `scripts/validate_data.py` | 216 | 97 | `build.py:307` (`validate-data` step) | `validate_all` is 127 lines; no duplication | Keep | 0 |
| 15 | `scripts/build_history.py` | 188 | 232 | `build.py:122`, epilogue sizes, `_epilogue_baselines` | None | Keep | 0 |
| 16 | `scripts/parse_coverage.py` | 171 | 30 | `build.py:1284` | Live; supersedes `coverage_summary.py` entirely | Keep | 0 |
| 17 | `scripts/install_git_hooks.py` | 154 | 180 | `build.py:283` (`install-hooks` step); `mutation_worktree.py:28,55,59,159` | Whole hook-installer half is dead: no `scripts/git-hooks/` exists and the retired `pre-commit` is already gone | Simplify (split) | 195 (110/85) |
| 18 | `scripts/extract_sillytavern_png.py` | 117 | 0 | None in repo; `VISION` wants the UI import it seeds | Overlaps #19 (both decode the `chara` PNG chunk and build the same id) | Simplify (merge with #19) | 40 (40/0) |
| 19 | `scripts/extract_images.py` | 115 | 0 | None | Overlaps #18 | Simplify (merge with #18) | 40 (40/0) |
| 20 | `scripts/close_map.py` | 111 | 128 | `docs/agents/issue-tracker.md:74`; named by `validate_work_records.py:199` | None | Keep | 0 |
| 21 | `scripts/check_python_docstrings.py` | 101 | 0 | `build.py:340` (`docstrings` step); comment-fixer skill | Shebang rule and its handling code guard a state no script is in (0 of 39 scripts has a shebang); docstring names a `scripts/issue_tracker/` that does not exist | Simplify | 20 (20/0) |
| 22 | `scripts/live_use.py` | 98 | 73 | `build.py:126`, `tmp_cleanup.py`, `evidence.py`, `remove_worktrees.py`, `mutation_worktree.py` | None | Keep | 0 |
| 23 | `scripts/move_issue.py` | 92 | 149 | `issue-tracker.md:62`, `triage-labels.md:15` | None | Keep | 0 |
| 24 | `scripts/tmp_cleanup.py` | 89 | 161 | `build.py:129`, `build.py:1298` region (`clean_tmp_dirs`) | None | Keep | 0 |
| 25 | `scripts/refine_character_json.py` | 56 | 0 | **None** | One-shot migration already applied: every `data/characters/*/*.json` carries `personality` and `scenario`, and it rewrites tracked data in place with `indent=4` and no backup | Delete | 56 (56/0) |
| 26 | `scripts/coverage_summary.py` | 39 | 0 | **None** | Reads `tmp/coverage/coverage.json`, which nothing writes; `build.py` sends the report to `parse_coverage.py` (#16) | Delete | 39 (39/0) |
| | **Totals** | **8,575** | **6,034** | | | | **986 (839/147)** |

### The four unreferenced root scripts, decided

`coverage_summary.py`, `extract_images.py`, `extract_sillytavern_png.py` and `refine_character_json.py` have no call site in any tracked file outside `work/`.

- **`coverage_summary.py` - Delete.** It is a 39-line script from before `parse_coverage.py` existed. Its input path `tmp/coverage/coverage.json` is written by nothing: `build.py:_generate_coverage_report` writes to `target_dir.coverage_report_path()` and passes that path to `parse_coverage.py --json`, which also prints low-coverage files and a threshold. Two coverage summarizers, one wired in.
- **`refine_character_json.py` - Delete.** It is the one-shot pass that split a card description into `personality`, `scenario` and a shortened `description`. It has run: `data/characters/*/*.json` all carry those keys, and `data/schemas/character.schema.json` requires them. Re-running it now destroys data, because it rewrites every character file with `json.dump(..., indent=4)`.
- **`extract_sillytavern_png.py` and `extract_images.py` - Keep, merged into one tool.** These are not dead one-offs: together they are the only way to turn a SillyTavern V2 PNG card into `data/characters/*.json` plus a portrait, which is the shape `character.schema.json` expects. `2026-12-audit.md` records the owner's confirmed release requirement of a SillyTavern card import in the UI, and rates the CLI as the only existing path. The two scripts overlap: both decode the base64 `chara` chunk, both compute `name.lower().replace(" ", "_")`, and both build the same card body. One `scripts/import_card.py` that takes a card and writes the character JSON, the world card and the portrait removes about 80 lines and one duplicated CLI.
  Two things are missing today and should come with the merge: `Pillow` is imported by both and declared nowhere in the repo, and neither script is mentioned in `docs/`.

## 4. Focused breakdown

### 4.1 `build.py` (1,692 lines)

`build.py` is a good script with a 97-line docstring attached. It has no dead functions: every module-level definition has a caller, checked by AST reference count. The sediment is flags, duplicated plumbing and stale prose.

| Piece | Lines | Finding | Cut |
| --- | --- | --- | --- |
| Module docstring | 1-99 (97 L) | The "Concurrent builds" paragraph (70-99) restates `ENVIRONMENT.md`'s slot, lock, seeding and nextest sections. The "Development loop" ladder (step by step, cheapest step) restates `AGENTS.md`. Both docs are the authority; the docstring is a third copy | About 45 L. Keep the invocation modes, the exit-code contract and the Vale/Node prerequisites |
| `--release` + "packaging" | 8, 508-513, 664, 1494 | No gate command passes `--release`; the gate runs `cargo fmt`, `check`, `clippy`, `nextest` and `llvm-cov`, all debug. In gate mode the flag only makes `_seed_cold_target`/`_stamp_target` operate on a `release/` profile dir that nothing builds, so it can burn a full seed copy for nothing. Line 8 still claims "packaging" | 11 L script + 10 L test (`test_build_cli.py:200-208`, `build_cli_support.py:39`) |
| `_GATE_ONLY_FLAGS` | 464-473 | Ten flag names hand-copied from the parser. The parser already knows them, so the list drifts silently | 10 L by deriving the gate-flag set once and reading it in both `parse_args` and `_reject_gate_flags_with_step` |
| Two plan builders | 1207-1323 | `_test_steps` + `_Tier` (1207-1239), `_plan_gate_steps` (1242-1267) and `_step_plan` (1298-1316) each assemble `Step` lists from `REGISTRY`. Three shapes for one concept | About 25 L, one assembler that takes a plan kind |
| `install-hooks` step | 281-285, 1245 | Runs `install_git_hooks.py` as a report-only gate step. That script's install path is dead (see 4.4), so the gate spawns a Python process per run to install nothing | Net 0 L in `build.py` (rename the step to `worktrees-link`), 110 L in the script |
| `is_target_locked` + `_warn_if_target_locked` | 704-712, 775-782, 843 | Overlaps the checkout lock, which already serializes a checkout's cargo steps and prints its own wait line. **Keep:** a raw `cargo build` outside `build.py` also takes the target lock, and that case is the one the lock cannot see. `ENVIRONMENT.md:128` documents exactly this accident | 0. Recorded so a later reviewer does not cut it twice |
| `--cleanup` + `run_cleanup` | 533-539, 1463-1478 | Works, but no tracked doc mentions it (`ENVIRONMENT.md` never names it), and it deletes another script's directory (`target_dir`'s target dir) plus the port-lock dir | 0 now. Either document it in `ENVIRONMENT.md` or move it to `scripts/target_dir.py`; `build.py` then loses 26 L |
| `--test-timings` + `_print_timing_report` | 545-556, 1128-1151, 1207-1239 | Live and tested (`test_build_cli_summary.py:280`). Keep | 0 |

Verdict: **Simplify, 91 script lines and 10 test lines.** `build.py` stays a real build driver; the slots, seeding, nextest reuse and lock plumbing are the reason it is long, and those stay.

### 4.2 `scripts/validate_docs.py` (1,441 lines)

This file has 21 rules. Three of them cannot fire or are unused, four duplicate another authority, and three of the largest have no tests.

| Piece | Lines | Finding | Cut |
| --- | --- | --- | --- |
| Warning severity | 119, 1306-1307, 1291, 1310, 1317 | **No rule emits `WARNING`.** Every `Violation(...)` in the file passes `ERROR`, so `--strict` (1332) can never fail and `warning_count` is always 0 | 25 L with the count plumbing |
| `--strict` | 103, 1330-1336, 1432-1434 | Dead for the reason above | included |
| `arc52:` front-matter rule | 197, 1023-1041, docstring 78-79 | **No doc uses the key** (0 of 32 diataxis docs; only `diataxis:` and `title:` appear). `VALID_ARC52_SECTIONS` names `§3`/`§5`/`§7`/`§10` of a document nothing in the repo references | 28 L script + 12 L test (`test_validate_docs.py:110-121`) |
| Link rules: `check_markdown_links`, `check_standard_plan_links`, `check_standard_body_references`, `_is_md_path_in_backticks` | 469-499, 502-556, 559-577, 580-713 | **239 lines, zero tests** (`BROKEN_MARKDOWN_LINK`, `STANDARD_PLAN_LINK`, `STANDARD_DOC_BODY_REFERENCE` appear 0 times in `test_validate_docs.py`). All three answer one question: is this link allowed here? The body-reference rule alone carries three sub-forms (link, backtick, `§` after a `.md` token) and a per-line dedup that reads `report.violations` it just wrote | About 120 L by collapsing to one rule with one message per form |
| Route authority | 1136-1146, 1149-1151, 1154-1165, 1168-1176, 1179-1202, 1205-1218, 1221-1236 | 89 lines that parse the table `extract_http_routes.py` writes and re-implement `:param` matching. `build.py` runs the generator as its own step (`http-routes-check`) | 89 L moved: the check belongs beside the routes it parses. `TestRouteCheck` (86 test L) moves with it |
| DOC anchors | 1051-1099, 1102-1133 | The Rust guardrail `tests/infrastructure/guardrails/structure.rs:39-118` already fails a DOC anchor outside `docs/diataxis/reference/`, a `work/` anchor, and an anchor in any test file, and it runs in the same gate. The Python copy adds only the missing-file check and a second vocabulary for the same rule | About 47 L (drop `check_test_support_rules` and the path-form branch), 30 L test. Keep the existence check |
| `--list` | 1337-1344 | Help says "no PASS/FAIL summary", implementation only suppresses the trailing line | 0. Keep; it is documented in the docs-hygiene skill |

Verdict: **Simplify, 309 script lines and 42 test lines.**

### 4.3 `scripts/healthcheck.py` (678 lines)

| Piece | Lines | Finding | Cut |
| --- | --- | --- | --- |
| One-check plugin registry | 47-63, 55, 590-633, 636-674 | `CHECKS`, `register`, `CheckResult`, an `all` subparser and a summary loop exist for **one** check. `main`'s `all` branch (649-663) builds a second parser to copy its own defaults into a `Namespace` | About 55 L. One flat parser with `duplicates` and its flags |
| `all` subcommand | 628-630, 649-663 | Referenced only by the docstring at line 16; no tracked caller, no test | included |
| `--out` | 617-620, 569-573 | No caller, no test. `prepare_review_bundle.py` prints the command without it | 12 L |
| `--verbose` | 551-553, 622-623, 668-669 | No caller, no test | 7 L |
| `--jscpd-min-lines`, `--max-snippet` | 605-609, plus `max_snippet` threading | No caller, no test; defaults are the only values every run uses | 10 L |
| `--report`, `--skip-run` | 599-604 | **Keep.** `test_healthcheck.py:350` drives the checker through them with a fixture report | 0 |
| `--all`, `--ref` | 611-616 | **Keep.** `build.py:367`-driven step and `test_build_cli.py:129,138` pass them | 0 |
| Gate logic (`Clone`, `BranchChanges`, `_judge`, `render_review`) | 156-530 | Live, tested by 447 test lines, and the only implementation of the duplicate-code gate that `guardrails.md` documents. Keep | 0 |

Verdict: **Simplify, 84 script lines and 10 test lines.**

### 4.4 `scripts/install_git_hooks.py` (154 lines) - split and delete the hook half

The module has two jobs.

- **The worktree layout (lines 59-96):** `main_checkout`, `worktrees_home`, `ensure_worktrees_link`, `link_worktrees_in_main_checkout`. Live. `scripts/mutation_worktree.py` imports the first two at lines 55, 59 and 159, and the `worktrees` symlink is how an agent finds linked worktrees.
- **The git-hook installer (lines 29, 32-57, 98-154):** `RETIRED_HOOKS`, `find_repo_root`, `find_hooks_dst`, `remove_retired_hooks`, `install_hooks`. **Dead.** `scripts/git-hooks/` does not exist, so the install loop copies nothing. `RETIRED_HOOKS` removes a `pre-commit` hook that this machine no longer has: `.git/hooks/` contains only `pre-commit.bak-20261005-204732` and `pre-commit.bak-20261005-214730`, which are the backups the removal wrote. The one-time migration has run.

Cut: move the four layout functions into `scripts/worktrees.py` (about 45 lines), point `mutation_worktree.py` and the `build.py` step at it, and delete the rest.
That is 110 script lines and 85 test lines (`RetiredHookTests` 115-143, `InstallHooksTests` 144-156, `find_hooks_dst` coverage, and `OLD_HOOK` at line 18).
Keep `WorktreesHomeTests`, `LinkInMainCheckoutTests`, `EnsureWorktreesLinkTests` and `GitIgnoreTests` (about 95 test lines).

## 5. Ranked follow-up cuts

Ordered by savings over risk. Each is small enough to be its own ticket, and each one leaves the gate green on its own.

| Rank | Cut | Script L | Test L | Risk | Why this rank |
| --- | --- | --- | --- | --- | --- |
| 1 | Delete `scripts/coverage_summary.py` and `scripts/refine_character_json.py` | 95 | 0 | **None** - no caller, no test | Pure deletion of two superseded one-offs. `refine_character_json.py` is also a data hazard |
| 2 | Delete the dead halves of `validate_docs.py`: warning severity and `--strict`, the `arc52:` rule | 53 | 12 | **Low** - no rule can fire | Behaviour cannot change: nothing emits `WARNING`, no doc has `arc52:`. Drop the two arc52 tests with the rule |
| 3 | Collapse `healthcheck.py` to one flat command and drop the four unused flags | 84 | 10 | **Low** - `duplicates`, `--all`, `--ref`, `--report`, `--skip-run` keep working, and the three callers use only those | One check needs no registry. Biggest ratio in the audit |
| 4 | Split `install_git_hooks.py`: new `scripts/worktrees.py`, delete the hook installer | 110 | 85 | **Low-Medium** - move `main_checkout`/`worktrees_home` before deleting, because `mutation_worktree.py` imports both | Removes a whole dead subsystem and 85 test lines. Prove the `worktrees` link still runs with `--no-browser` |
| 5 | Cut `build.py`: `--release`, the hand-copied gate-flag list, the docstring that duplicates `ENVIRONMENT.md` and `AGENTS.md`, and the two plan builders | 91 | 10 | **Low-Medium** - the plan builders are covered by `test_build_cli_gate.py` (264 L) | `--release` and the docstring are free. Do the plan merge last in this ticket |
| 6 | Drop the duplicated DOC-anchor rules from `validate_docs.py` and keep only the missing-file check | 47 | 30 | **Low-Medium** - confirm first that the Rust `structure.rs` rules cover both Python messages | Two authorities for one rule today; the gate already runs the Rust one |
| 7 | Move the route check out of `validate_docs.py` into `extract_http_routes.py` | 89 (moved) | 86 (moved) | **Medium** - one route authority instead of two; `TestRouteCheck` must move too | Net repo line count is flat. The win is that the table and its checker ship in one module, and `validate_docs` stops knowing HTTP |
| 8 | Merge the three untested link rules into one rule | 120 | 0 | **Medium** - 239 lines with no tests are rewritten; write the tests first | Assert one failing test per link form before touching the rules |
| 9 | Extract one shared Rust lexer for `verify_coverage.blank_literals` and `check_test_structure.blank_comments_and_literals` | 45 | 0 | **Medium** - `verify-gate/coverage.toml` stores source hashes, so a different implementation invalidates them | Sequence last among the merges and re-record the skill hashes in the same ticket |
| 10 | Merge `extract_images.py` and `extract_sillytavern_png.py` into `scripts/import_card.py` | 80 | 0 | **Low risk, owner decision** - it is the only card importer, and the vision wants the UI import | Add the missing `Pillow` declaration and a `docs/` page with the merge. This is also the reference implementation for the planned UI import |
| 11 | `check_python_docstrings.py`: drop the shebang rule and the dead `scripts/issue_tracker/` reference | 20 | 0 | **Low** | Small, and it removes a rule aimed at a state no script is in |
| 12 | `vale_lint.py`: delete the `--all` flag that nothing reads | 5 | 0 | **None** | Trivial cleanup; fold it into another ticket |
| | **Sum of ranks** | **839** | **233** | | 89 script lines and 86 test lines of that sum are a **move** (rank 7), so the true deletion is 750 script and 147 test lines, and the recommended total in section 1 counts the move as a saving in `validate_docs.py` |

**Arithmetic of the 985-line estimate:** the per-row savings of section 3 sum to 839 script and 147 test lines.
Rank 7 contributes 89 of those script lines by shrinking `validate_docs.py`, while `extract_http_routes.py` grows by the same amount, so the net repo change for rank 7 is zero.

**Not recommended:**
- Cutting `build.py` down to a thin `cargo`/`nextest` wrapper. The slots, seeding, reuse and lock code is where the length is, and the owner kept those in the ticket 04 decision.
- Deleting `is_target_locked`. It covers raw `cargo` runs, which the checkout lock cannot see.
- Deleting `scripts/extract_sillytavern_png.py`. It is the only card importer, and the UI import is a release requirement.

## 6. Method and limits

- Read in full: `build.py`, `validate_docs.py`, `healthcheck.py`, `install_git_hooks.py`, `coverage_summary.py`, `refine_character_json.py`, `extract_images.py`, `extract_sillytavern_png.py`, `check_python_docstrings.py`, `scripts/tests/test_install_git_hooks.py`, and the function inventory of the other 17 scripts by AST.
- Call sites: `git ls-files` filtered grep, excluding `work/` and `old-docs/`. Line counts from `wc -l` and AST end-line spans.
- "Dead" means one of three proven facts: no caller in any tracked file, no possible emitter (a severity constant no rule passes), or a state the data contradicts (no doc carries `arc52:`, no script carries a shebang, every character already has `personality`).
- **Not verified by execution:** the claim that the `install-hooks` gate step installs nothing rests on `scripts/git-hooks/` being absent and `.git/hooks/pre-commit` being absent. Both were checked on this checkout only. A different checkout that still holds the retired hook gets one useful removal from its next gate run, so delete the installer only after that removal has run everywhere the owner cares about.
- **Guessed:** the per-item line savings of the merges (ranks 7-10). They are estimates from function sizes, not from a prototype.
