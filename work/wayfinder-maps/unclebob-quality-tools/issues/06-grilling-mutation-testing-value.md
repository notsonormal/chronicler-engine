# Grilling: does mutation testing have value here, with which engine?

Type: grilling (HITL)
Status: resolved
Blocked by: 03, 11

## Question

Does a mutation run earn its cost in Chronicler Engine, and if it does, with which engine and which mutant kinds?

## Context

Evaluation: [Research: which mutation engine works on this codebase, and what it shows](./03-research-mutation-engines.md), asset [03-mutation-engines.md](../assets/03-mutation-engines.md). Both engines ran on `quantifier/utils/parser.rs` and `generation/gate.rs`, in a linked worktree.

- cargo-mutants 27.1.0: 106 mutants (body replacements, `match` arm deletions, operators). On `gate.rs`, 43 % (37/87) do not compile, because the types have no `Default`. About 11 s per mutant on `parser.rs` and about 24 s on `gate.rs`. All of `gate.rs` took 2,131 s.
- Throwaway driver over `build.py test-pattern` (mutator's operator-only sites): 26 sites, about 9–12.5 s per mutant. It found 24 sites on 911 lines of `gate.rs`.
- 10 surviving mutant instances, all equivalent (the agent's reading, inferred). The one actionable result: the 4 `parser.rs` survivors indicate that `extract_json_from_code_fence` is redundant, because the brace-scan fallback parses every fenced input. The action is to delete the branch, not to add a test.
- No real test gap was found in these two files.

## Decisions wanted

1. Value: is a run that found no test gap in two well-tested files, and found one piece of redundant code, worth its cost? Would other files (lower coverage, ticket 05's CRAP list) give a different answer?
2. Engine: cargo-mutants (richer mutants, needs a slot wrapper, no tree proof, unsafe on `SIGKILL`) or a driver of our own (operator-only, slot-aware, restores itself)?
3. Mutant kinds: operator-only, or body replacements too?
4. Place: on-demand only (for example per file, at review time), or any gate step?

## Out of scope

Shared-tree safety rules: see [Grilling: how does a mutation run keep its result and its tree in step?](./07-grilling-mutation-shared-tree-safety.md). The build of the tool.

## Round 1 (2026-11-28)

- The owner rejected a value judgement from two files: the evaluation must cover all production code. Ticket 03 picked the two best-tested files, so it says nothing about the rest.
- Run [ticket 11](./11-research-full-mutation-run.md) first; the value, gate, naming and changed-code questions wait for its output.
- A tool that applies one break an agent names, to prove a new test can fail, is not mutation testing. It stays with retro bucket ticket 23.

## Round 2 (2026-11-29)

The owner asked whether some of the existing tests are useless, whether coverage leaves out the integration tests, and whether example tests should give way to property or model tests.

- Coverage includes the integration and browser tests (known: 95.2 % line coverage in ticket 01). The survivors are lines that tests run but do not check.
- Finding useless tests needs a kill matrix (every test on every mutant, then the smallest test set that kills the same mutants). Ticket 11's run stops each mutant at its first failing test, so it cannot give one; a matrix run costs about two more days (guessed). Mutants model small local breaks only, and the browser, guardrail and architecture tests are not in the run, so a matrix gives deletion candidates, not deletions.
- Decision: no matrix run yet (option B). The owner decides after seeing ticket 11's sorted survivors.
- Ticket 11's sorting also records, for each real survivor, which kind of test would kill it: example, property or model. That is the evidence for the property and model test question.

## Round 3 (2026-11-29)

After [ticket 11](./11-research-full-mutation-run.md): 166 survivors, 92 missing-test.

- Q1: option C. A review-time run on the functions a branch changed, plus a periodic full run. Built in [ticket 19](./19-task-build-mutation-command.md).
- Q2: option A. Never a gate.
- Q3: option A. Write all 92 missing tests: tickets [14](./14-task-missing-tests-prompt-fitting.md) (prompt fitting first), [15](./15-task-missing-tests-storage.md), [16](./16-task-missing-tests-presets-settings.md), [17](./17-task-missing-tests-http.md), [18](./18-task-missing-tests-agents-llm.md).
- Q4: option B. The redundant-test run comes after the missing tests: [ticket 20](./20-research-redundant-tests.md).
- Coordinator decisions, reported: fix the error-body crash ([ticket 13](./13-task-fix-error-body-slice.md)); leave low-value code out of future runs.

## Answer

Mutation testing has value here. A full run found 92 missing tests and one crash in code that the two-file research never touched. It stays an on-demand tool, never a gate: a review-time run on changed functions, plus a periodic full run. The engine is cargo-mutants, driven from a locked worktree with the build slot held per mutant. The run rules are ticket 07's.
