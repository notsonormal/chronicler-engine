# g1a: claim classes of the root and agent docs

Source: `g1a.jsonl` (222 claims). HEAD 0aebe1a9. The three generated blocks were checked against their generators and are fresh.

## Claims per file

| File | Bytes | Claims | RESTATES | ENFORCED | ENFORCEABLE | JUDGMENT | PROCESS-FACT | STALE |
|---|---|---|---|---|---|---|---|---|
| AGENTS.md | 29,480 (23,829 generated) | 35 | 5 | 0 | 6 | 11 | 13 | 0 |
| CODING_STANDARDS.md | 2,111 | 16 | 0 | 4 | 4 | 5 | 2 | 1 |
| ENVIRONMENT.md | 10,006 | 30 | 11 | 0 | 0 | 0 | 18 | 1 |
| README.md | 1,480 | 9 | 5 | 0 | 0 | 0 | 2 | 2 |
| VISION.md | 1,234 | 7 | 0 | 0 | 0 | 7 | 0 | 0 |
| PRODUCT.md | 3,799 | 26 | 8 | 0 | 2 | 9 | 7 | 0 |
| .pi/APPEND_SYSTEM.md | 1,343 | 6 | 0 | 0 | 0 | 6 | 0 | 0 |
| docs/agents/domain.md | 1,170 | 7 | 1 | 0 | 1 | 2 | 3 | 0 |
| docs/agents/issue-tracker.md | 5,481 | 25 | 4 | 1 | 12 | 1 | 7 | 0 |
| docs/agents/triage-labels.md | 1,102 | 4 | 0 | 0 | 1 | 0 | 3 | 0 |
| docs/AGENTS.md | 10,800 (2,704 generated) | 42 | 5 | 5 | 7 | 21 | 3 | 1 |
| tests/AGENTS.md | 26,506 (23,479 generated) | 15 | 4 | 1 | 0 | 5 | 5 | 0 |
| **Total** | 94,512 | 222 | 43 | 11 | 33 | 67 | 63 | 5 |

The three generated blocks (`AGENTS.md:6-346`, `tests/AGENTS.md:46-198`, `docs/AGENTS.md:45-99`) are 50,012 bytes, or 53% of these files. Each block counts as one RESTATES claim. The root `AGENTS.md` block is loaded into every agent session.

Eight JUDGMENT claims are marked `concise: no`: `AGENTS.md:352`, `.pi/APPEND_SYSTEM.md:2` and `:4` (the last sentence), `docs/agents/domain.md:14`, `docs/AGENTS.md:39`, `:147` and `:169` (the seam rule), and `tests/AGENTS.md:9-14`.

## The 10 most valuable ENFORCEABLE conversions

Value is my judgment of how often an agent breaks the rule, times what a break costs. Items 1-4 add rules to the existing `.pi/extensions/pi-permission-system/config.json`. It already denies `find / *` and `timeout *`, and it supports `ask`.

1. **No raw cargo commands** (`AGENTS.md:376`). Add bash `deny` rules for `cargo build*`, `cargo test*`, `cargo nextest*`, `cargo clippy*`, `cargo check*` and `cargo run*`. The reason text: "use python build.py. A raw cargo run recompiles the tree (ENVIRONMENT.md:110)". The cargo calls that `build.py` makes are its own subprocesses, so these rules do not block them. Agents run raw cargo out of habit. One raw run recompiled 243 crates in 2m11s, and the next `build.py` run recompiles them again. Cost S.
2. **Ask before a commit** (`AGENTS.md:414`). Add `"git commit*": "ask"`. A commit without approval is a hard rule of the owner, and an agent breaks it easily during a long task. Cost S.
3. **Ask before a destructive git command** (`AGENTS.md:414`). Add `ask` rules for `git reset --hard*`, `git checkout -- *`, `git restore *`, `git clean*`, `git push --force*`, `git push -f*`, `git branch -D*`, `git stash drop*` and `git worktree remove*`. Other agents work in the same checkouts, so one such command can lose their work. Cost S.
4. **Run build.py the right way** (`AGENTS.md:376`, two claims). First, add a deny rule for `python build.py*|*`, with the reason "redirect to tmp/build-<tag>.out". Second, add a small extension `.pi/extensions/build-call-guard/` with a `tool_call` hook. It blocks a bash call that runs `python build.py` (but not `run` or `mutants`) when the timeout is missing or under 1200, or when the command ends in `&` or uses `nohup`. When one of these goes wrong, the run's result is lost and the gate runs again (2-7 min). Cost S.
5. **Check the work-record fields** (`docs/agents/issue-tracker.md:24-25,32-38,52,72-76`). Add these checks to `scripts/validate_work_records.py` as `WORK_RECORD_FIELD` errors:
   - The `Status:` value of `map.md` is `open` or `closed`. The `Status:` value of a ticket is `open`, `claimed` or `resolved`.
   - A one-off issue has no `Status:` line.
   - The `NN` prefix of a one-off issue is unique across the four status folders.
   - An issue file name matches `^\d{2,}-[a-z0-9-]+\.md$`.
   - An open `map.md` has the five sections.
   - The `Type:` value of a ticket starts with research, prototype, grilling or task.
   - Each number in a `Blocked by:` line names a ticket of the same map.
   Today this would find 8 tickets with `Status: closed` (for example `layout-trials/issues/06-example-dialogue.md`), one free-text status (`statechart-models/issues/12-…`), and one map without the "Not yet specified" section (`conceptual-integrity/map.md`). Wrong status values break the frontier scan of `/wayfinder`. Cost S.
6. **Avoided glossary words** (`docs/agents/domain.md:26`, `PRODUCT.md:38`, `CODING_STANDARDS.md:7`). A script reads the 39 `_Avoid_:` lines of `CONTEXT.md` and writes `styles/Chronicler/AvoidedTerms.yml` (`extends: substitution`, `level: error`). `build.py` runs the script before the `vale` step, which then covers `docs/` and the root docs. A second step adds a guardrail Text check over the string literals of `src/adapters/driving/http/**` and over `assets/index.html`, with an allowlist for words like "run". This rule is restated in four files, and drift in product words is what the owner corrects most. Cost M.
7. **No task references in code comments** (`CODING_STANDARDS.md:20`). Add a `check_task_references` Text rule in `tests/infrastructure/guardrails/style.rs` and register it in `guardrails_sweep_src` (`guardrails/mod.rs:203`). It fails on a `//` line that matches `(?i)\b(TODO|FIXME|issue #?\d+|ticket \d+|added for|from review|per review|wayfinder|map \d+)\b`. There are 0 hits today, so the rule costs nothing to add and stops comment rot. Cost S.
8. **Default every bool form field** (`CODING_STANDARDS.md:9`). Extend `check_form_fields_urlencoded_safe` (`guardrails/layers.rs:68`). Each `bool` field of a struct that derives `Deserialize` under `HTTP_ADAPTER_SCOPE` must carry `#[serde(default)]`, or the struct must carry it. A required non-bool field goes in an allowlist row with a reason. Without the default, an unchecked checkbox gets a 422 answer. Cost M.
9. **Check that the generated indexes are fresh** (`AGENTS.md:366`). Add `--check` to `generate_structure_index.py` and `generate_tests_structure_index.py`. `generate_docs_index.py:132` already has it. Add an `indexes-check` StepSpec to `_GATE_CHECKS` (`build.py:1020`). Today a hand edit lives until the next commit overwrites it. A hand-written note inside a block is lost without warning. Cost S.
10. **Diátaxis doc rules in validate_docs.py** (`docs/AGENTS.md:41,141,143-145,159,169`). Each is a new ERROR rule for the docs that the script already checks:
    - `SPEC_SCENARIO_CITATION`: `(?i)\bscenario\s+\d+\.\d+`.
    - `DIAGRAM_KIND`: the first keyword of a mermaid block (after its optional `---` config) must be `flowchart`, `graph`, `sequenceDiagram` or `stateDiagram-v2`. `erDiagram` fails. A plantuml, dot or ditaa fence fails.
    - `DIAGRAM_TOO_LONG`: a mermaid block has more than 40 lines.
    - `DEFENSIVE_HEADING`: a heading in `explanation/` matches `^#{2,}\s+Why\b` or ends in `?`.
    - `RUST_TYPE_IN_PROSE`: a backtick span matches `[A-Z]\w*<.+>` or `\w+\((String|bool|u\d+)\)`, outside code fences.
    Today only `RUST_TYPE_IN_PROSE` finds anything: 2 hits, both `Arc<Storage>` in `integration_test_standards.md`. Cost S for all five together.

Next in value: let `scripts/move_issue.py` accept the five triage role names as aliases of their folders (`triage-labels.md:5-11`, S).

## STALE claims

1. `CODING_STANDARDS.md:15`: "Line 2 … required for `src/test_support/*.rs` too". A test_support file has no anchor, so its summary is on line 1. See `scripts/validate_docs.py:978-997`, `scripts/generate_structure_index.py:14` and `src/test_support/http.rs:1`.
2. `ENVIRONMENT.md:65-66`: the cited evidence file `old-docs/archived-plans/target-seed-absolute-paths-plan.md` is gone. Commit 3e42a26f deleted it. `BROKEN_SOURCE_PATH` checks only `src/`, `tests/`, `scripts/` and `assets/` paths (`validate_docs.py:134-136`), so it did not catch this. Adding `old-docs/` and `work/` to that check would.
3. `README.md:9`: "Connections live in `data/settings.json`". That file only seeds the settings row (`src/bootstrap/load.rs:45`). After the first boot, the Connections live in the DB (`ENVIRONMENT.md:122-124`).
4. `README.md:27`: "Reference docs (one per source module)". The 228 anchored src files point to only 11 distinct reference docs.
5. `docs/AGENTS.md:125`: "`title:` … mirroring the H1". 32 of the 33 diataxis docs have no H1, and `title:` takes its place.

## Other findings

- `AGENTS.md:385-391`, `ENVIRONMENT.md:84-91` and the `build.py` help texts (`build.py:415,424`) give three different sets of gate costs.
- `CODING_STANDARDS.md:14` credits "the structure guardrail" with the test_support anchor ban. It is `validate_docs.py` that does it: the guardrail only skips those files.
- The `doc standards` and `long comment run` guardrails raise `Violation::warn`. They still fail the build, because the sweep fails on any violation (`sweep.rs:65,82`).
- `docs/agents/domain.md:14` (missing CONTEXT.md) is a dead branch of the upstream template, because `CONTEXT.md` exists at the root.
- `tests/AGENTS.md:29` says integration tests mirror `src/` paths. Its own examples rename and flatten paths, so a check cannot enforce the rule as written.
- Duplicated across files: `AGENTS.md:360`, `tests/AGENTS.md:17` ("say I don't know"); `PRODUCT.md:24` and `VISION.md:8-14`; `issue-tracker.md:54-58` and `triage-labels.md:15`.
