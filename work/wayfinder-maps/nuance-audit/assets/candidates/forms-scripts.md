# Forms report: scripts, build and lints

Scope: the copy at `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`. Every path and line below belongs to that copy, written without the prefix. Group: "scripts, build and lints".
Count basis: every count gives the `rg` command that produced it. Unless a job says otherwise, the count covers every `scripts/*.py`, `build.py`, `src/` and `tests/` file, with no test exclusion, because the jobs here are about tooling, not about production code. Where a job excludes `*_tests.rs` or `src/test_support/`, the job says so.
Neutral evidence only. No form is judged, and no fix is proposed.

## Rule search that applies to every job

Commands run: `rg -n -i "exit code|exit status|sys.exit|argparse|repo root|ENGINE_ROOT" CODING_STANDARDS.md AGENTS.md tests/STRATEGY.md tests/AGENTS.md docs/agents/*.md`; `rg -n -i "script" CODING_STANDARDS.md`; `rg -n -i "guardrail|arch-lint|lint|convention test" AGENTS.md tests/STRATEGY.md`; `rg -n -i "suppress|#\[allow|noqa|type: ignore" CODING_STANDARDS.md AGENTS.md docs/diataxis/reference/coding_standards/*.md tests/STRATEGY.md`; read `docs/diataxis/reference/coding_standards/guardrails.md` (whole file).

- `CODING_STANDARDS.md` (35 lines) is about Rust implementation, comments and reviews. It says nothing about Python scripts, exit codes, repo-root resolution or suppressions. Its only "script" hit is the word "descriptions" on line 20.
- `AGENTS.md` describes `scripts/*` in the generated Structure block and the `build.py` command table. It states no convention for writing a new one.
- `tests/STRATEGY.md` names `tests/infrastructure/` and `tests/infrastructure/guardrails/` as the home of the two Rust guardrail binaries. It does not say when a rule belongs there rather than in clippy, arch-lint or Python.
- `docs/diataxis/reference/coding_standards/guardrails.md` is the closest thing to a rule for the lint layer. Its Overview names "three complementary layers" (clippy at compile time, `arch-lint` at test time, `syn` walkers at test time) but gives no decision rule. Line 131 states one real rule: the coverage exclusion uses `--ignore-filename-regex` "in preference to `#[coverage(off)]` attributes", and `rg -c "coverage\(" src` returns 0, so that rule is followed.
- No file states a rule for: where a script gets the repo root, a script's exit codes, a script's error text, whether a new script gets a test, whether a script writes or only compares, or how a lint is switched off at one place.

## Job 1. A new check script under `scripts/`: where it gets the repo root

Status: known
Met by: an agent that adds `scripts/validate_<thing>.py`, or that copies an existing validator as its template.

- Form A: a module-level constant, computed once at import.
  - Place: `scripts/validate_seam_cases.py:55` `ENGINE_ROOT = Path(__file__).parent.parent`
  - Count: 8 uses in 8 files (search: `rg -n "^[A-Za-z_]+(: *Path)? = Path\(__file__\)" scripts/*.py`). Files: `validate_seam_cases`, `validate_work_records`, `validate_feature_spec`, `vale_lint`, `healthcheck`, `generate_guardrails_doc`, `generate_docs_index`, `move_issue`.
- Form B: a local variable inside `main()`, computed at call time.
  - Place: `scripts/validate_docs.py:1253` `    engine_root = Path(__file__).parent.parent`
  - Count: 8 uses in 8 files (search: `rg -n "^\s+[a-z_]+ = Path\(__file__\)" scripts/*.py`). Files: `validate_data`, `validate_docs`, `verify_coverage`, `refine_character_json`, `generate_structure_index`, `extract_http_routes`, `check_python_docstrings`, `generate_tests_structure_index`.
- Form C: ask git.
  - Place: `scripts/install_git_hooks.py:19` `        ["git", "rev-parse", "--show-toplevel"],`
  - Count: 3 uses in 3 files (search: `rg -n '"rev-parse", "--show-toplevel"' scripts/*.py`). Also `scripts/precommit_regenerate.py:200` and `scripts/prepare_review_bundle.py:61`.
- Form D: no root at all; a path relative to the working directory.
  - Place: `scripts/check_test_structure.py:83` `    src = Path("src")`
  - Count: 1 use in 1 file (search: `rg -n 'Path\("src"\)|Path\("tests"\)' scripts/*.py`). Both `src` and `tests` are read this way in the same file (`:83`, `:92`).

Two smaller variations cut across the forms: `.resolve()` on 9 of the 17 `Path(__file__)` sites (`rg -n "Path\(__file__\)\.resolve" scripts/*.py | wc -l`), and `parents[1]` instead of `parent.parent` on 1 (`scripts/verify_coverage.py:427`).

Rule found: none. The closest is `scripts/git-hooks/pre-commit:15` `ENGINE_ROOT="$(git rev-parse --show-toplevel)" || exit 1`, but that is a shell hook resolving its own root (its comment explains why: git runs a worktree's hooks from the shared `.git/hooks`), not a rule for the scripts.
Wrong choice: silent. `build.py` runs every step as `python scripts/<name>.py` from the repo root (`build.py:260`, `:284`), so form D passes in the gate and fails only when a person runs the script from another directory. Form C and form B both pass.
Note: 11 of the 31 scripts derive no path from `__file__` at all, because they need none (`work_records.py`, `build_report.py`, `coverage_summary.py`, `parse_coverage.py` and others). Command: `for f in scripts/*.py; do rg -q 'Path\(__file__\)' "$f" || echo -n "$(basename $f) "; done` lists 14, of which 3 are the form-C git scripts; 8 + 8 + 3 + 1 = 20, and 31 - 20 = 11.

## Job 2. A validator reports a failure: which text prefix

Status: known
Met by: an agent that writes the first line of a failed check, or copies one.

- Form A: `Error: ` (capital E, with a space).
  - Place: `scripts/extract_http_routes.py:317` `                f"Error: --check: output file does not exist: {output_path}",`
  - Count: 16 uses in 8 files (search: `rg -oF '"Error: ' scripts/*.py | wc -l`; file count `rg -lF '"Error: ' scripts/*.py | wc -l`).
- Form B: `error: ` (lower case).
  - Place: `scripts/generate_guardrails_doc.py:388` `            print(f"error: {DOC_REL} is stale; run \`python scripts/generate_guardrails_doc.py\`", file=sys.stderr)`
  - Count: 15 uses in 3 files (search: `rg -oF '"error: ' scripts/*.py | wc -l`).
- Form C: `ERROR: ` (upper case).
  - Place: `scripts/check_test_structure.py:85` `        print("ERROR: src/ directory not found.")`
  - Count: 4 uses in 2 files (search: `rg -oF '"ERROR: ' scripts/*.py | wc -l`).

Rule found: none. `rg -n -i "prefix|message style" CODING_STANDARDS.md` gives nothing about scripts. `build.py` does not parse a script's first line, so no step depends on the prefix.
Wrong choice: silent. `build.py` only reads the process exit code and the last output lines of a failed step (`build.py:999` `result.tail = build_report.tail(run.text)`), so any prefix passes.

## Job 3. A validator reports a failure: which stream

Status: known
Met by: an agent that decides between `print(...)` and `print(..., file=sys.stderr)`.

- Form A: standard error.
  - Place: `scripts/validate_docs.py:1258` `        print(f"Error: docs/diataxis/ not found: {diataxis_root}", file=sys.stderr)`
  - Count: 12 files use it (search: `rg --files-with-matches "file=sys\.stderr" scripts/*.py | wc -l`).
- Form B: standard output, the same stream as the pass message.
  - Place: `scripts/check_test_structure.py:97` `        print("TEST STRUCTURE VIOLATIONS:")`
  - Count: 19 files never write to standard error (search: `rg --files-without-match "file=sys\.stderr" scripts/*.py | wc -l`). Of those, 5 are pure library modules with no output (`work_records.py`, `build_report.py`, `coverage_summary.py`, `target_seed.py`, `build_history.py`), so the real comparison is 12 against 14.

Visible reason (inferred, not stated): a script that a person reads as a report prints to standard output (`check_test_structure`, `generate_structure_index`), and a script whose failure `build.py` shows prints to standard error. The two uses are mixed inside some files: `scripts/healthcheck.py` uses standard error for both `[OK]` and `[FAIL]` lines.

Rule found: none. `build.py` merges the two streams for a plain step, and keeps only `stdout` when the step reads structured output (`build.py:940` `stderr=subprocess.PIPE if structured else subprocess.STDOUT`), so a validator that fails on standard error loses its text only in the structured case.
Wrong choice: silent.

## Job 4. A validator reports a failure: which exit code

Status: known
Met by: an agent that returns a status from `main()`.

- Form A: `1` for a failed check, and also for a setup failure in one script.
  - Place: `scripts/check_test_structure.py:86` `        return 1` (this is the `src/` missing case, not a violation)
  - Count: 19 files return or exit `1` (search: `rg -l "return 1$|sys\.exit\(1\)" scripts/*.py | wc -l`).
- Form B: `2` for "the check could not run" (a missing tree, a bad `--path`, a missing tool), separate from `1` for a violation.
  - Place: `scripts/validate_docs.py:1258` `        return 2`
  - Count: 7 files use `2` (search: `rg -l "return 2$|sys\.exit\(2\)" scripts/*.py | wc -l`): `validate_seam_cases`, `prepare_review_bundle`, `validate_docs`, `validate_feature_spec`, `extract_http_routes`, `vale_lint`, `build_slot`.
  - The split is consistent inside form B and stated in no doc: 6 of the 7 use `2` only for "cannot run" and `1` only for "found a violation" (e.g. `scripts/extract_http_routes.py:324` reports a stale file, `:325` returns 1, `:317` returns 1 for a missing output file, which is the one deviation inside a form-B script).
  - The deviation against the convention: `scripts/check_test_structure.py:86` returns `1` where form B would return `2`, and `scripts/generate_docs_index.py:126` returns `1` for an internal `FileNotFoundError`.
- Form C: `sys.exit(2)` from deep inside a helper, so the status never passes through `main()`'s return.
  - Place: `scripts/validate_feature_spec.py:92` `        sys.exit(2)`
  - Count: 3 uses in 1 file (search: `rg -n "sys\.exit\(2\)" scripts/*.py | wc -l`). All three are in `validate_feature_spec.py`, inside `parse_spec_scenarios` (`:92`), `scan_test_file` (`:123`) and another reader (`:252`), which makes those helpers impossible to unit-test for their failure path.

Rule found: none. No doc mentions an exit code. `build.py` only tests `rc != 0` (`build.py:836` `        return self.rc != 0 and not self.report_only`), so 1 and 2 are the same to the gate.
Wrong choice: silent. The gate fails on 1 and on 2 alike. Only a person or a CI rule that distinguishes "red" from "broken" sees the difference, and no such rule exists here.
Note: form B matches what `argparse` does. A usage error exits 2, and the Python tests assert it: `scripts/tests/test_build_slot.py:219` `self.assertEqual(build_slot.main([]), 2)`. Nothing states that the scripts follow the same split.

## Job 5. A validator reports a failure: whether `scripts/tests/test_<name>.py` exists

Status: known
Met by: an agent that adds a script and copies the folder layout.

- Form A: a unit test under `scripts/tests/`.
  - Place: `scripts/tests/test_validate_docs.py:1` (the file `test_validate_docs.py` and 18 others)
  - Count: 19 of 31 scripts (search: `for f in scripts/*.py; do b=$(basename "$f" .py); [ -f "scripts/tests/test_$b.py" ] && echo x; done | wc -l`). There are 23 test files for 19 scripts, because some scripts have more than one. The step that runs them: `build.py:329` `"python -m unittest discover scripts/tests -v"`.
- Form B: no test.
  - Place: `scripts/check_test_structure.py` (no `scripts/tests/test_check_test_structure.py` exists)
  - Count: 12 of 31 scripts (search: `for f in scripts/*.py; do b=$(basename "$f" .py); [ -f "scripts/tests/test_$b.py" ] || echo -n "$b "; done`). The 12: `check_python_docstrings`, `check_test_structure`, `coverage_summary`, `extract_images`, `extract_sillytavern_png`, `generate_docs_index`, `generate_tests_structure_index`, `install_git_hooks`, `parse_coverage`, `refine_character_json`, `vale_lint`, `work_records`.
  - Forms A and B cut across the guardrail class itself: `check_test_structure.py` and `check_python_docstrings.py` are two of the four guardrail scripts named in `build.py`'s own help strings (`build.py:302`, `:323`) and both are untested, while `validate_seam_cases.py` and `validate_feature_spec.py` are tested.

Rule found: none. `rg -n -i "scripts/tests|python test|unittest" AGENTS.md CODING_STANDARDS.md ENVIRONMENT.md build.py` finds only the step that runs them (`build.py:328-330`) and one `AGENTS.md:381` sentence that the gate runs Python tests. No file requires a script to have one.
Wrong choice: silent. The `py-tests` step discovers what exists, so a new script with no test still passes the gate.

## Job 6. A new step in `build.py`: how the work is registered

Status: known
Met by: an agent that adds a check to the gate, or a new `python build.py <step>` command.

- Form A: a `StepSpec` entry in `REGISTRY`, whose `cmd` is a subprocess string.
  - Place: `build.py:260` `            "python scripts/install_git_hooks.py",`
  - Count: 24 `StepSpec` entries, of which 15 run `python scripts/*.py`, 4 run cargo (`fmt`, `check`, `clippy`, `run`), 4 run `cargo nextest`, and 1 runs `python -m unittest` (searches: `rg -c "^        StepSpec\(" build.py` → 24; `rg -c '"python scripts/' build.py` → 15).
  - `REGISTRY` is described as the one source: `build.py:225` `"""The registry is the one source of step commands, so the gate and the step subcommands cannot drift apart."""`
- Form B: import the module and call it in-process, with no step and no subcommand.
  - Place: `build.py:901` `    heavy = build_slot.is_heavy(cmd)`
  - Count: 5 modules and 29 call sites (search: `rg -n "build_history\.|build_report\.|build_slot\.|target_seed\.|verify_coverage\." build.py | wc -l`). The imports are at `build.py:108-112`, after `sys.path.insert(0, ...)` at `:107`.
- Form C: a Python function passed as `Step(action=...)`, added to the gate plan by hand rather than through `REGISTRY`.
  - Place: `build.py:1160` `            action=lambda ctx: _copy_deployment_assets(ctx.args),`
  - Count: 2 uses in 1 file (search: `rg -n "action=" build.py`, filtering out the `argparse` `action=` arguments at `:457`-`:581`, leaves `:1160` and `:1169` `action=_generate_coverage_report`).

Visible reason for form B and C (inferred, not stated): form B modules are called while the process runs (the build slot holds a lock, the journal is appended after a step, the coverage warning is printed into the summary), so a subprocess would lose the state. Form C needs a `Ctx` argument, which `StepSpec` cannot carry.

Rule found: partial. `build.py:225` says the registry is the one source, and `build.py:1080` `_GATE_CHECKS` is the list that decides the gate's order, so a check that must run in the gate has to appear in both `REGISTRY` and `_GATE_CHECKS`. `AGENTS.md:381` also states that the gate runs each named check. Nothing states when a step may instead be an in-process call or a `Step(action=...)`.
Wrong choice: a step that an agent adds only to `_GATE_CHECKS` or only to `REGISTRY` still builds, and the drift is silent. A step that an agent adds only as an in-process call cannot be run alone, and `python build.py --help` will not list it: silent.

## Job 7. A new step in `build.py`: how it passes extra arguments

Status: known
Met by: an agent that gives a step a flag.

- Form A: a boolean field on `StepSpec` and a branch in `_step_command`.
  - Place: `build.py:231` `    pattern_arg: bool = False`
  - Count: 1 field and 1 branch (search: `rg -n "_step_extra_args|pattern_arg|_step_command" build.py`). The branch is `build.py:697` `    if spec.pattern_arg:`.
- Form B: a branch keyed on the step's name inside `_step_extra_args`.
  - Place: `build.py:1265` `def _step_extra_args(spec: StepSpec, args) -> list[str] | None:` with `build.py:1266` `    if spec.name == "duplicates":`
  - Count: 1 name branch (search: `rg -n "_step_extra_args" build.py` → 2 hits: the definition and the call at `:1238`).

Rule found: none. `StepSpec`'s docstring (`build.py:225`) argues only for the registry as a single place for the command string.
Wrong choice: silent. Both forms reach the same command line, and nothing tests that a new spec's extra flag was wired.

## Job 8. A new generated doc or generated block: how the block is marked and who refreshes it

Status: known
Met by: an agent that adds a generated doc, or that regenerates one after a rename.

Forms of the block: **one form**, an HTML comment sentinel pair (`<!-- <KEY> START -->` … `<!-- <KEY> END -->`), 6 blocks in 4 files (search: `rg -n "START -->" AGENTS.md tests/AGENTS.md docs/AGENTS.md docs/diataxis/reference/coding_standards/guardrails.md`). The four keys are `AUTO-STRUCTURE` (`AGENTS.md:7`), `AUTO-STRUCTURE-TESTS` (`tests/AGENTS.md:47`), `AUTO-INDEX` (`docs/AGENTS.md:45`) and `AUTO-GUARDRAILS: clippy|arch-lint|syn` (`guardrails.md:14`, `:32`, `:64`).

Three jobs inside this one do have more than one form.

### Job 8a. A generated doc: a marked block inside a hand-written file, or the whole file

- Form A: a marked block inside a file that also holds hand-written prose.
  - Place: `AGENTS.md:7` `<!-- AUTO-STRUCTURE START -->`
  - Count: 4 files and 6 blocks (search above). The reason is stated in `scripts/precommit_regenerate.py:3` `The four files carry hand-written prose beside their generator-owned blocks. The`
- Form B: the whole file is generated, so it carries no marker.
  - Place: `docs/diataxis/reference/frontend/http_routes.md:8` `Generated from \`src/adapters/driving/http/builders/router.rs\` — re-run \`python scripts/extract_http_routes.py\` after any \`router.rs\` change.` (the file has no `AUTO-` marker: the `rg -n "AUTO-"` command above returns nothing under `docs/diataxis/reference/frontend/`)
  - Count: 1 file (`scripts/extract_http_routes.py:338` `    output_path.write_text(rendered, encoding="utf-8")` writes the whole document, front matter included).

### Job 8b. Who regenerates the block: the gate, the pre-commit hook, or both

- Form A: the gate only.
  - Place: `build.py:1096` `_GATE_DOC_REWRITERS = {` with `build.py:1097` `    "http-routes-check": "http-routes",`
  - Count: 1 file. `http_routes.md` is not in `scripts/precommit_regenerate.py`'s list (search: `rg -n "http_routes|http-routes" scripts/precommit_regenerate.py` returns nothing).
- Form B: the hook and the gate.
  - Place: `scripts/precommit_regenerate.py:27` `        "docs/diataxis/reference/coding_standards/guardrails.md",`
  - Count: 1 file. The gate reaches it through `build.py:1098` `    "guardrails-doc-check": "guardrails-doc",`.
- Form C: the hook only; no gate step at all.
  - Place: `scripts/precommit_regenerate.py:22` `GENERATED_FILES: tuple[tuple[str, tuple[str, ...]], ...] = (`
  - Count: 3 files: `AGENTS.md`, `tests/AGENTS.md`, `docs/AGENTS.md`. Search: `rg -n "generate_structure_index|generate_tests_structure_index|generate_docs_index" build.py` returns nothing, so no gate step regenerates them and no gate step checks them.

Rule found: partial and stated. `AGENTS.md:357` says "The pre-commit hook regenerates and stages all generated indexes … never hand-edit the generated blocks", which covers the three form-C files. `build.py:1080` `_GATE_CHECKS` and `build.py:1095`'s comment ("A run with fmt rewrites these docs: fmt rewrites tracked files too, and a stale doc must not stop the run that would refresh it") cover the two gate files. Nothing states which of the three homes a *new* generated doc should take, and nothing checks the three form-C files after the hook is absent (`build.py:1150` `_spec_step("install-hooks", args, report_only=True)` makes the hook installation itself a warning).
Wrong choice: silent for form C. An agent that regenerates `AGENTS.md` by hand and commits with `--no-verify`, or works where the hook is not installed, leaves a stale block that no gate step reads.

### Job 8c. `--check` mode: compare, rewrite-then-report, or absent

- Form A: compare in memory and write nothing.
  - Place: `scripts/generate_guardrails_doc.py:387` `        if current != new_content:`
  - Count: 2 scripts (search: `rg -n '"--check"' scripts/*.py` → 3 files; `extract_http_routes.py` and `generate_guardrails_doc.py` are form A).
- Form B: rewrite the file, then report from the write's return value. The help text says the opposite.
  - Place: `scripts/generate_docs_index.py:112` `    README_PATH.write_text(new_content, encoding="utf-8")`, reached from `--check` through `scripts/generate_docs_index.py:119` `        if regenerate():`
  - Count: 1 script. Its own help text at `scripts/generate_docs_index.py:134` `        help="Exit with non-zero status if index is stale (do not write)",` states form A.
- Form C: no `--check` flag at all; the script always writes.
  - Place: `scripts/generate_structure_index.py:169` `        agents_md.write_text(new_content, encoding="utf-8")`
  - Count: 2 scripts (`generate_structure_index.py`, `generate_tests_structure_index.py`; the `rg -n '"--check"'` command above does not list them).

Rule found: partial. `build.py:510-518` gives `--no-fmt` the job "check the two generated docs (guardrails.md, http_routes.md) instead of regenerating them", which names exactly the two form-A scripts and excludes the three form-B/C files. That is the only sentence that chooses.
Wrong choice: a step run with `--no-fmt` gets a check for 2 docs and silence for 5, and `python scripts/generate_docs_index.py --check` rewrites `docs/AGENTS.md` although its help text promises it will not. Both are silent: no test covers this. `rg -n "def test" scripts/tests/test_generate_structure_index.py scripts/tests/test_generate_guardrails_doc.py scripts/tests/test_extract_http_routes.py` shows only parsing tests, and there is no `test_generate_docs_index.py` and no `test_generate_tests_structure_index.py`.

## Job 9. A new generated block: what happens when its marker is missing

Status: known
Met by: an agent that renames a heading or a file that holds a marker.

- Form A: stop with an error.
  - Place: `scripts/generate_docs_index.py:98` `            f"Could not find AUTO-INDEX markers in {README_PATH}. "` (raised as `ValueError` and turned into `return 1` at `:125`)
  - Count: 2 scripts (search: `rg -n "AUTO-|sentinel" scripts/generate_docs_index.py scripts/generate_guardrails_doc.py`). `scripts/generate_guardrails_doc.py:356` calls `sys.exit(1)` when a sentinel pair is absent.
- Form B: append the block at the end.
  - Place: `scripts/generate_tests_structure_index.py:117` `            new_content = content + sep + "\n" + new_body + "\n"`
  - Count: 1 script.
- Form C: fall back to a legacy shape and rewrite whatever it matched.
  - Place: `scripts/generate_structure_index.py:161` `        structure_match = re.search(r"## Structure\n\`\`\`.*?\`\`\`", content, re.DOTALL)`
  - Count: 1 script, with two fallbacks (`:161` a fenced block, `:164` a bare `## Structure\n`) that replace the matched text with the new marker block at `:168`.

Rule found: none. `CODING_STANDARDS.md` and the guardrails doc say nothing about a missing marker, and no test pins it (`rg -n "def test" scripts/tests/test_generate_structure_index.py` lists only bullet-rendering tests).
Wrong choice: silent. Forms B and C write the file, so a renamed heading goes unnoticed until a person reads the diff.

## Job 10. A new guardrail rule: clippy, arch-lint, syn walker, or Python script

Status: known
Met by: an agent that adds a rule to stop a repeated mistake.

- Form A: a clippy lint denied at the crate root.
  - Place: `src/lib.rs:6` `    clippy::unwrap_used,`
  - Count: 9 lints (search: `sed -n '4,27p' src/lib.rs | rg -c "clippy::"`). `clippy.toml` adds 4 thresholds.
- Form B: a declarative rule in `arch-lint.toml`.
  - Place: `arch-lint.toml:90` `[[deny-scope-dep]]`
  - Count: 15 dependency rules plus 4 built-in rule overrides (search: `rg -c "\[\[deny-scope-dep\]\]" arch-lint.toml` → 15; `rg -n "^\[\[" arch-lint.toml | wc -l` → 27 tables, of which 12 are `[[scopes]]`).
- Form C: a `syn` walker under `tests/infrastructure/guardrails/`, registered as a `#[test]` in `mod.rs`.
  - Place: `tests/infrastructure/guardrails/structure.rs:38` `pub fn check_doc_standards(path: &str, content: &str) -> Vec<Violation> {`
  - Count: 50 `pub fn check_*` and 56 `#[test]` (searches: `rg -c "^pub fn check_" tests/infrastructure/guardrails/*.rs | awk -F: '{s+=$2} END {print s}'` → 50; `rg -c "^#\[test\]" tests/infrastructure/guardrails/mod.rs` → 56). Four of these are the table-driven walkers, whose rows live in `tests/infrastructure/guardrails/walker_rows.rs`.
- Form D: a Python script run as a gate step.
  - Place: `build.py:302` `            "python scripts/check_test_structure.py",`
  - Count: 10 Python rule steps in `_GATE_CHECKS` (search: `rg -n '"python scripts/(check_test_structure|validate_feature_spec|validate_seam_cases|check_python_docstrings|validate_docs|validate_work_records|vale_lint)\.py' build.py` → 7, plus `http-routes-check`, `guardrails-doc-check` and `validate-data` at `:344`, `:356`, `:284`; `py-tests` at `:329` is a runner, not a rule, and `clippy` at `:296` is Rust).

Rule found: none that chooses between the four. The searches in the "Rule search" section found no decision rule. Three partial statements exist:
- `docs/diataxis/reference/coding_standards/guardrails.md:8` describes the layers by mechanism and time only: "Clippy lints work at compile time. Declarative `arch-lint` rules work at test time. Custom `syn`-based convention walkers also work at test time." That separates A from B/C but not B from C from D.
- `docs/diataxis/reference/coding_standards/guardrails.md:62` gives one requirement specific to form C: "A row with no reason or no `rule:` field fails the generator", and `scripts/generate_guardrails_doc.py:193` fails a `check_*` with no `///` doc comment (`f"error: \`{fn_name}\` in {rel}:{i} lacks a \`///\` doc comment"`). So form C has a shape rule that A, B and D do not.
- `.agents/skills/retro/SKILL.md:19` (a skill, not a doc the brief lists) says a mechanical violation "gets a deterministic check, full stop: a custom rule in the repo's own linter, a new pre-commit hook, or a new CI job, whichever the repo's language and existing guardrail make cheapest." That rules out prose but still does not choose among the four.
Wrong choice: silent, in the sense that every form fails the build when the rule is broken. The difference shows only in maintenance: a form-A lint cannot see a pattern across files, a form-B rule can only see imports between scopes, and a form-C or form-D rule needs its own discovery code and its own test.
Note: two rules of the same shape already live in different forms. "No `sleep` in a test without a reason" is a form C walker (`tests/infrastructure/guardrails/test_hygiene.rs:37`), while "no inline test module" is a form D script (`scripts/check_test_structure.py:8` `def check_inline_test_blocks(src: Path) -> list[str]:`). Nothing records why.

## Job 11. Switching a lint or guardrail rule off at one place

Status: known
Met by: an agent that has a correct violation, or that copies a nearby exception.

- Form A: an item-level `#[allow(...)]`.
  - Place: `src/application/prompting/sanitize.rs:7` `#[allow(clippy::expect_used)]`
  - Count: 26 uses in 11 files under `src/` and `tests/` (searches: `rg -c "^ *#\[allow\(" src tests | awk -F: '{s+=$2} END {print s+0}'` → 26; `rg -l "^ *#\[allow\(" src tests | wc -l` → 11).
- Form B: a file-level `#![allow(...)]` at the top of the file.
  - Place: `src/test_support/context.rs:2` `#![allow(clippy::expect_used)]`
  - Count: 13 uses in 12 files (searches: `rg -c "^#!\[allow\(" src tests | awk -F: '{s+=$2} END {print s+0}'` → 13; `rg -l "^#!\[allow\(" src tests | wc -l` → 12).
  - Visible reason, stated only in comments: 9 of the 12 files are `src/test_support/*` or `tests/*` (`rg -l "^#!\[allow\(" src tests | rg -c "test_support|^tests/"` → 9), which are compiled under the `testing` feature and so fall outside the crate's `#![cfg_attr(test, allow(...))]` at `src/lib.rs:25-35`. `src/main.rs:3` and `src/utils/cli.rs:4` allow the print lints because the binary and the CLI print by design (`src/main.rs:1` `// Binary entry point is allowed to use stdout/stderr for CLI output`). `build.py`'s account of the crate-level allow is in `docs/diataxis/reference/coding_standards/guardrails.md:12`.
- Form C: an `arch-lint` source comment with a reason.
  - Place: `src/test_support/fixtures.rs:493` `        // arch-lint: allow(no-unwrap-expect) reason="test fixture panics when the seed write fails"`
  - Count: 31 uses in 4 files (searches: `rg -n "// arch-lint: allow" src tests | wc -l` → 31; `rg -ln "// arch-lint: allow" src tests` → 4). Every one carries `reason=` (`rg -n "// arch-lint: allow" src tests | rg -v "reason="` returns nothing).
- Form D: an allowlist constant inside a guardrail test.
  - Place: `tests/infrastructure/guardrails/unit_test_allowlist.rs:7` `pub const LEGACY_UNIT_TEST_FILES: &[&str] = &[`
  - Count: 5 constants (search: `rg -n "_EXCEPTIONS|ALLOW|_LIST|LEGACY" tests/infrastructure/guardrails/*.rs | rg -v "_tests.rs" | rg "const "`): `LEGACY_UNIT_TEST_FILES`, `DRAFT_CONTROL_EXCEPTIONS`, `ALLOWED_FREE_FN_FOLDERS`, `WIREDAPP_SCOPE_ALLOWLIST_PREFIXES`, `HTML_ANSWER_ALLOWED`.
- Form E: `# noqa` on a Python line.
  - Place: `build.py:108` `import build_history  # noqa: E402`
  - Count: 36 uses, all `noqa: E402`, in 25 files (searches: `rg -n "noqa" scripts build.py | wc -l` → 36; `rg -o "noqa: [A-Za-z0-9]+" scripts/*.py build.py | sed 's/.*noqa: //' | sort | uniq -c` → `6 E402`, and those 6 are the 5 in `build.py` and the 1 in `build_slot.py`; `rg -l "noqa" scripts build.py | wc -l` → 25). The other 30 are in `scripts/tests/`, so a `noqa` outside a test file is only ever this one import-ordering code.
- Form F: `# type: ignore[...]` on a Python line.
  - Place: `scripts/build_slot.py:88` `        pid = int(pid)  # type: ignore[arg-type]`
  - Count: 2 uses in 2 files (search: `rg -n "type: ignore" scripts build.py | wc -l`); the other is `scripts/tests/test_validate_docs.py:46`.
- Form G: a crate-level `#![cfg_attr(test, allow(...))]`, the widest switch.
  - Place: `src/lib.rs:25` `#![cfg_attr(`
  - Count: 1 (search: `rg -c "cfg_attr.*allow" src -U` → 1), allowing 6 lints for every test in the crate (`src/lib.rs:28-33`).

Rule found: none for A, B, E, F and G. No doc mentions `#[allow]`, `noqa` or `type: ignore` (the search in the "Rule search" section). Two partial rules exist:
- Form D has a rule: an entry that names no file fails. `tests/infrastructure/guardrails/unit_test_allowlist.rs:193` `"this legacy unit-test entry names no file: drop the entry, so the \\``, `:204` the same for seam contracts, and `tests/infrastructure/guardrails/mod.rs` runs `guardrails_draft_control_exceptions_are_used` and `guardrails_unit_test_allowlist`.
- Form C has no rule at all, although 31 uses exist and `arch-lint.toml` defines `allow_in_tests = true` at `:29` as a different mechanism for the same rule.
- The repo runs no Python linter, so form E and form F suppress nothing: `rg -n "ruff|flake8|pylint" build.py scripts/*.py AGENTS.md ENVIRONMENT.md` finds no configuration and no step, and the root listing (`ls -a`) holds none of `pyproject.toml`, `setup.cfg`, `ruff.toml`, `.flake8`. `# type: ignore` is likewise inert: `rg -n "mypy|pyright" build.py scripts/*.py` returns no match, and no `pyproject.toml`, `setup.cfg`, `ruff.toml`, `.flake8` or `mypy.ini` exists at the root (`ls pyproject.toml setup.cfg ruff.toml .flake8 mypy.ini` reports each as missing).
Wrong choice: silent in every form. A new `#[allow]` passes the gate whether it is item-level or file-level, and a new `# noqa` or `# type: ignore` line passes because no tool reads it.
Note: one switch-off form is chosen by a rule and is therefore absent: the coverage exclusion. `docs/diataxis/reference/coding_standards/guardrails.md:131` names `--ignore-filename-regex` in preference to `#[coverage(off)]`, and `rg -c "coverage\(" src` returns 0, so the rule is followed.

## Job 12. A Python script's `__main__` guard and its exit status

Status: known
Met by: an agent that copies the last four lines of an existing script.

- Form A: `sys.exit(main())`.
  - Place: `scripts/check_python_docstrings.py:101` `    sys.exit(main())`
  - Count: 14 uses in 14 files (search: `rg -nF "sys.exit(main())" scripts/*.py | wc -l`).
- Form B: a bare `main()`, with `def main():` declared to return nothing.
  - Place: `scripts/parse_coverage.py:170` `    main()`
  - Count: 5 uses in 5 files (search: `for f in scripts/*.py; do n=$(rg -n 'if __name__ == "__main__":' "$f" | head -1 | cut -d: -f1); sed -n "$((n+1))p" "$f"; done | sed 's/^ *//' | sort | uniq -c` → `5 main()`). The 5 pair with `def main():` (no return type): `extract_images`, `extract_sillytavern_png`, `parse_coverage`, `refine_character_json`, `trial`.
- Form C: `raise SystemExit(main())`, also with `-> int`.
  - Place: `scripts/build_slot.py:217` `    raise SystemExit(main())`
  - Count: 3 uses in 3 files (same command, `3 raise SystemExit(main())`): `build_slot`, `healthcheck`, `generate_tests_structure_index`.
- Form D: the builtin `exit(main())` rather than `sys.exit`.
  - Place: `scripts/generate_structure_index.py:180` `    exit(main())`
  - Count: 1 use in 1 file (same command).
- Form E: the guard calls another function directly, with no `main` and in 2 spellings.
  - Place: `scripts/check_test_structure.py:111` `    sys.exit(check())`
  - Count: 3 uses in 3 files (same command: `1 sys.exit(check())`, `1 sys.exit(install_hooks())` at `scripts/install_git_hooks.py:83`, and `1 validate_all()` at `scripts/validate_data.py:186`).
- Form F: no guard at all, because the file is a library module.
  - Place: `scripts/build_report.py` (no `if __name__ == "__main__":`)
  - Count: 5 files (search: `for f in scripts/*.py; do rg -q '__main__' "$f" || echo "$f"; done`): `build_history`, `build_report`, `coverage_summary`, `target_seed`, `work_records`.

So form A, C and D are three spellings of the same `-> int` idiom, and they differ only in spelling: 14 against 3 against 1.

Rule found: none. No doc mentions `__main__`, and the `scripts/tests/` suite calls `main([...])` directly (e.g. `scripts/tests/test_move_issue.py:66`), so it never exercises the guard.
Wrong choice: silent. Each of A, B, C, D and E passes today because form B's five functions return nothing; an agent that writes `def main() -> int:` and copies form B's bare `main()` loses the exit code and still passes the gate.

## Job 13. A `build.py` step's failure policy

Status: known
Met by: an agent that adds a step that may fail without stopping the run.

- Form A: the default, `check=True`: the run stops at the first failure.
  - Place: `build.py:852` `    check: bool = True`
  - Count: the default for every step that does not set it. `_spec_step` turns it off only for a `report_only` step (`build.py:1074` `        check=not report_only,`), and 6 raw `Step(...)` constructions exist (`rg -n "^\s+Step\(" build.py`), of which 2 pass `check=False`.
- Form B: `check=False`: the run goes on, and the exit code still fails.
  - Place: `build.py:1136` `            check=False,`
  - Count: 2 uses in 1 file (search: `rg -n "check=False" build.py` → `:1136` for the test tiers, `:1170` for the coverage report; `:840` is the docstring).
- Form C: `report_only=True`: a failure is a warning, and the exit code does not fail.
  - Place: `build.py:1150` `        _spec_step("install-hooks", args, report_only=True),`
  - Count: 4 uses in 1 file (search: `rg -n "report_only=True" build.py`): `install-hooks` (`:1150`), `remove-worktrees` (`:1151`), `duplicates` (`:1157`), the coverage report (`:1171`).
  - The three are coupled in one helper: `build.py:1074` `        check=not report_only,`.

Rule found: partial and stated. `build.py:839-848` explains each (`check=False` "lets the run go on after a failure, which still fails the exit code. `report_only` makes a failure a warning"), and the help text at `build.py:337-338` says `duplicates` is "report-only". That explains the existing choices but gives no rule for a new step.
Wrong choice: silent. An agent that marks a new advisory check `check=False` instead of `report_only=True` gets a step that fails the build, and an agent that does the reverse gets a check that nobody must satisfy.

## One form

- A new script's arguments: `argparse.ArgumentParser` only. 17 files (`rg -n "argparse.ArgumentParser" scripts/*.py | wc -l`), and no script reads `sys.argv` directly (`rg -c "sys\.argv" scripts/*.py` gives no match).
- A new generated block's marker: the HTML comment sentinel pair only, 6 blocks in 4 files.
- A new `build.py` step's name and label: the `StepSpec` fields in `REGISTRY` only (`build.py:224`), because the subparsers are built from it (`build.py:547` `    for spec in REGISTRY.values():`).
- The command that a step runs: a shell string only; no script is invoked any other way in `REGISTRY` (`rg -c '"python scripts/' build.py` = 15, all strings).

## Not checked

- How a script finds the files to check (a hardcoded path, a `rglob`, a git listing): met it in passing, did not count.
- Whether a generated block's content is checked for its own internal consistency (e.g. the guardrails doc's row count against the `check_*` functions): saw `scripts/generate_guardrails_doc.py:193` and `scripts/tests/test_generate_guardrails_doc.py:176` `def test_row_count_matches_function_count`, did not survey the other generators.
- `scripts/trial.py`, `scripts/healthcheck.py` and `scripts/remove_worktrees.py` are large and were read only for the jobs above.
