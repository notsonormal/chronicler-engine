# Brief: classify the claims of agent-facing text

Repo: `/workspace/worktrees/chronicler-engine/agent-text-audit` (a Rust project, a linked git worktree). Work ONLY in this folder. Do not edit any tracked file. Do not run `build.py` or cargo. Read-only investigation; your only write is your output file.

## Goal

For each file assigned to you, split its text into claims (one rule, fact or instruction each; a claim can be a sentence, a bullet, a table row or a short section) and give each claim exactly one class:

- `RESTATES` — the claim only restates what code, types, config, a generated file or a script already make visible to a reader of the source (for example a list of modules, a description of what a function does, a list of routes that a router file holds). Evidence: the file:line it restates.
- `ENFORCED` — an existing automated check already fails the build when the claim is violated. Evidence: the check (file:line, or build.py step name + the rule). You must open the check and confirm it really catches the violation; a check that only warns does not count.
- `ENFORCEABLE` — no check exists yet, but a lint, compiler check, typed API, script check or test could catch a violation mechanically. Evidence: the concrete check you propose, where it would live (see "Existing checks" — prefer adding a row/walker to an existing mechanism), and a cost estimate: S (under 50 lines), M, L.
- `JUDGMENT` — an irreducible judgment call that no check can catch (design taste, when to ask the owner, how to word things, workflow choices). Evidence: one sentence why it is not mechanical. Also flag `concise: yes|no` — no if the same judgment could be said in under half the words.
- `PROCESS-FACT` — a fact about the environment or workflow that the agent cannot discover cheaply from code (e.g. which command to run, how long a build takes, where a DB lives, a path convention). Evidence: whether it is discoverable (e.g. `build.py --help` prints it) — if discoverable by one obvious command, say so.
- `STALE` — the claim is false for the current code (cite the contradicting file:line).

## Existing checks (open them to confirm ENFORCED)

- Clippy: crate-level `#![deny(...)]` in `src/lib.rs`; thresholds and `disallowed-methods` in `clippy.toml`. `build.py clippy` runs fmt check, clippy `-D warnings` with `--all-targets`, then the test file rules, then the architecture and guardrails binaries.
- arch-lint layer rules: `arch-lint.toml`, run by `tests/infrastructure/architecture.rs`.
- syn-based guardrail walkers: `tests/infrastructure/guardrails/*.rs` (registered in `mod.rs`; table rows in `walker_rows.rs`). Generated summary: `docs/diataxis/reference/coding_standards/guardrails.md`.
- `scripts/check_test_structure.py` (test file rules), `scripts/validate_feature_spec.py` (spec scenario ↔ test coverage), `scripts/validate_docs.py` (markdown + DOC anchors), `scripts/validate_work_records.py`, `scripts/validate_data.py`, `scripts/check_python_docstrings.py`, `scripts/healthcheck.py` (duplicates gate), `scripts/vale_lint.py` + `.vale.ini` (prose rules; which ones fail?), `scripts/extract_http_routes.py`, `scripts/generate_*_index.py`, `scripts/precommit_regenerate.py`, git hooks in `scripts/git-hooks/`.
- `build.py` steps: `python build.py --help` lists them; read `build.py` for what the full gate runs.

## Output

Write JSON Lines to the output file named in your assignment. One object per claim:

```json
{"file": "CODING_STANDARDS.md", "lines": "5-6", "claim": "<=25 words paraphrase", "class": "ENFORCEABLE", "evidence": "...", "cost": "S", "concise": null}
```

`cost` only for ENFORCEABLE, `concise` only for JUDGMENT, else null. For a generated block (e.g. an `AUTO-...` block), emit one object for the whole block with its line range and the script that generates it.

After the JSONL, write a summary file next to it (same name, `.summary.md`) with: per file, bytes and the count of claims per class; the 10 most valuable ENFORCEABLE conversions (value = how often an agent would violate it × cost of the violation, judged by you), each with the exact check design; and every STALE claim. Keep the summary under 120 lines.

Proof of work: your final answer must give the output paths, the claim counts per class, and for 5 random ENFORCED claims the exact check file:line you opened. Do not summarize the files; the JSONL is the deliverable.
