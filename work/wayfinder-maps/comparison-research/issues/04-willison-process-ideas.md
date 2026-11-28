# Research: the process and safety ideas from the Willison comparison

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

Five ideas on the vault page `comparisons/chronicler-engine-vs-willison-workflow.md` ("What transfers") are about the build process and the safety of agent sessions. For each one: does the gap still exist at this checkout's HEAD, what exactly would change, what would it cost, and what evidence says it helps?

1. **Put back a failing-test step (page item 2).** For each new or changed test: break the behaviour, run the test, see it fail, revert, and keep the failing output in the review bundle. The `tdd` skill was deleted on 2026-11-01 (`087f6a0`).
2. **A baseline build at session start (page item 3).** A line in `AGENTS.md`: run `python build.py --no-browser` and report the result before changing anything.
3. **Enforce commit approval, or reword the rule (page item 5).** `AGENTS.md` says not to commit without approval, but the permission system lost its git rules on 2026-09-29 (`5142f1d`), and only Plan mode blocks `git commit`.
4. **Model attribution on agent commits (page item 6).** A trailer that names the model. The page counts 0 trailers in 667 commits.
5. **A clean-install smoke tier (page item 8, optional).** The nearest thing to the downstream test suites that caught regressions in Willison's `sqlite-utils`.

## Context

- **Start from the vault.** The page and the report `raw/research-sessions/2026-11-27-willison-dev-workflow/report.md`, which gives the evidence from his repos for each practice. Record the vault commit.
- **Check every claim against HEAD.** The page read `4baba0a`. Re-check the `tdd` deletion and its reason (`work/_closed/agent-workflow-friction/assets/synthesis.md`), the state of the permission config (`.pi/extensions/pi-permission-system/config.json`) and of `pi-plan-mode`, and the trailer count with `git log`.
- **Item 1.** Find where a failing-test proof would sit: which skills write tests, and which review bundle would hold the output. Say why the old `tdd` trigger never fired, and whether a proof step without a skill avoids that cause.
- **Item 2.** Use `logs/build_history.txt` to give the real cost of `--no-browser` on a warm and a cold tree. Other agents build at the same time and share a machine-wide build slot (`ENVIRONMENT.md`), so say what a baseline build at every session start would do to that queue.
- **Item 3.** Give both options: a permission rule (what it would block, and what legitimate commits it would stop), or a reworded `AGENTS.md` sentence. The owner rules on commits, so do not edit any config.
- **Item 4.** Say which harness writes the commits and whether it can add a trailer. The repo routes work across model families, so say what the trailer would let the owner measure.
- **Item 5.** Say what "clean install" means for a Rust server with SQLite and `data/`, and what `python build.py` already covers (packaging is a gate step).
- **Do not decide.** Give a recommendation for each item, labelled as one.

## Output

`assets/research-willison-process-ideas.md`: for each item, the claim check against HEAD, the exact change, the cost, the evidence for and against, any earlier repo decision it touches, and a recommendation. Then a short list of questions for the owner.

## Answer
