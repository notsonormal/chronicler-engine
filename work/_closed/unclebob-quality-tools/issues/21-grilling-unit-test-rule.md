# Grilling: where may a unit test live, now that mutation testing shows what the scenarios leave unchecked?

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

Should "The one rule" of `tests/STRATEGY.md` change, and to what? On 2026-11-29 the rule allows a unit test in only three kinds of file: the test file of a box, a test of a pure function in `domain/model/`, and a file on the legacy list. Everything else gets its coverage from scenarios.

## Context

**How the rule came about** (from the closed work records):

| Date | Step | Record |
|---|---|---|
| 2026-10-13 | The question: should unit tests and integration tests overlap ("unit tests should cover everything, even if the e2e tests cover it"), or not? Where do unit tests fit at all? | [turn-state-model ticket 26](../../../_closed/turn-state-model/issues/26-decide-test-placement.md), Context |
| 2026-10-14 | A unit test lives only inside a box's test file, for a clause that no route can reach. Scope: the modules of the redesign only. | ticket 26, R1 and R2 |
| 2026-10-16 | The rule applies to the whole repository, with a legacy list for older tests. The prompt assembly is one box with `sections`, `sanitize`, `token_budget` and the context fitting. | [platform-choice ticket 08](../../../_closed/platform-choice/issues/08-decide-test-rule-outside-designed-scope.md), R1 and R3 |
| 2026-10-17 | Outside reviewers called the rule non-standard and asked for plain unit tests on pure functions. The ruling allowed them for pure functions in `domain/model/`. | [platform-choice ticket 15](../../../_closed/platform-choice/issues/15-review-design-against-standard-practice.md), F2, Q2 = C; [GLM review](../../../_closed/platform-choice/assets/review-15/review-15-rev-glm.md) line 56 |
| 2026-10-17 | The rule and its guardrail landed. | commit `977ba3f7` |
| 2026-11-14 | `narrator_tests.rs` reached the 2,000-line limit; the assembler became its own box. | [retro bucket](../../../wayfinder-maps/retro-issue-bucket/map.md), entry 118 |

**What changed since then:**

- **The mutation run** ([ticket 11](./11-research-full-mutation-run.md), asset 11): line coverage 95.2 %, yet 92 survivors are missing tests. The scenarios run those lines and do not check their result. This is evidence against the rule's reason that "the scenarios that pass through a module already observe its behaviour".
- **Ticket 14** wrote the prompt-fitting tests. The tests of `token_budget.rs` and the prompt cleaner had to go through `PromptAssembler::assemble`, so `assembler_tests.rs` reached 1,999 non-blank lines against the 2,000 limit. Such a test reaches several modules through one entry point.
- **Counts at 2026-11-29 (HEAD `805bf8ca`):** 92 `src/**/*_tests.rs` files: 74 on the legacy list (15 of them under `domain/model/`, 802 tests), 11 more under `domain/model/`, and 7 box files (193 tests, each with a `CASE` tag).

**Possible crossed wires (inferred, no record found):** the reviewers asked for unit tests on pure functions, and all their examples lived in `domain/model/`; the ruling named the folder, not the property. The rule widened from the redesign to the whole repository two days after it was written.

## Decisions wanted

The rounds below hold them.

## Basis (2026-11-29)

The first round took today's rule as its starting point and was withdrawn. The grilling starts again from the standard views of unit testing. Sources are cited from memory, not re-read for this ticket.

| Question | Classical school (Beck; Fowler "sociable"; Khorikov 2020) | London school (Freeman and Pryce, *GOOS*) | Shared by both |
|---|---|---|---|
| What is a unit? | A unit of behaviour. A test may run several real modules. | One class or module. Every collaborator is a mock. | — |
| What is replaced in a test? | Only what is shared, slow or outside the process (here: the LLM). | Every collaborator. | — |
| Where does a test call the code? | — | — | At the public interface of the unit, never at private helpers or call order (Khorikov; *Software Engineering at Google* ch. 12). |
| How many tests at each level? | — | — | The pyramid (Cohn; Vocke and Fowler 2018): push a test down to the lowest level that can see the break, and do not repeat a check at two levels. The trophy (Dodds 2018) puts most weight on integration tests. |
| How is a test set judged? | — | — | Line coverage says what ran. Mutation testing says what is checked (DeMillo, Lipton and Sayward 1978). |

Rust convention (The Rust Book, ch. 11): unit tests beside the code they test, which may reach private items; integration tests in `tests/`, through the public API.

Today's rule against this basis: the scenarios-first part matches the trophy. The box test files are classical tests. The ban on tests at the interface of a small pure module outside `domain/model/` has no counterpart in either school. Testing the token arithmetic through `PromptAssembler::assemble` breaks the shared rule "test a unit at its own interface".

## Out of scope

The redundant-test research ([ticket 20](./20-research-redundant-tests.md)). The move of existing tests, which a task ticket does after this grilling.

## Holds up

The landing of [ticket 14](./14-task-missing-tests-prompt-fitting.md) (where its tests live) and the placement of the tests of tickets 15 to 18.

## Round 1 (2026-11-29)

- **Q2 = A.** A unit test may live beside any module with logic of its own, in any folder, and calls that module at its public interface. The listed set of modules goes.
- **Q3 = A.** Overlap is judged by evidence: a unit test stays when it catches a mutant no other test catches. [Ticket 20](./20-research-redundant-tests.md) finds the tests that catch nothing new.
- **Q1 = A** (asked twice, after the question whether unit tests use mocks and integration tests do not). A unit test replaces only the ports: the LLM (`ScriptedModel`) and the text checker. Every module inside the program is real, and each test checks only its own module's decisions. The repo already works this way: on 2026-11-29 (HEAD `805bf8ca`), `src/` has 6 production traits. Two are ports (`LlmProvider`, `TextChecker`), and every test double in `src/` and `src/test_support/` implements one of those two. No internal module sits behind a trait for testing.

## Round 2 (2026-11-29)

- **Q5 = A.** The legacy list goes. Its 802 tests become normal unit tests, and ticket 20's run finds the ones that catch nothing new.
- **Q4 open, with its history.** The `CASE` cases began on 2026-10-14 ([turn-state-model ticket 26](../../../_closed/turn-state-model/issues/26-decide-test-placement.md), R4 and Q11) as a list of the clauses of a box that no route reaches, written in the module doc of its test file. `scripts/validate_seam_cases.py` failed on a listed case with no test, as `spec-coverage` does for a spec scenario. On 2026-10-17, commit `3552a994` moved each case onto the tag of its one test, because the list restated the test names. Since then a case exists only when its test exists, so the check that a listed case has a test cannot fail. What is left is a unique id and a description line on each test of a box file. A clause with no test now shows as a surviving mutant.
- **Q6 replaced by the owner's direction:** no rule about which kinds of module get unit tests. The mutation run decides: a surviving mutant gets a test. `tests/STRATEGY.md` is cut to the rules that are obvious.

## Round 3 (2026-11-29)

- **Q4 = B.** The `CASE` tags go from every test file, together with `scripts/validate_seam_cases.py`, its `seam-cases` build step and the list of box files. A test's name says what it checks. The `SCENARIO` tags stay.
- **Q7 = A.** All of `tests/STRATEGY.md` is cut to the obvious rules: the tier table, three unit-test rules, one tier-1 sentence, the spec scenarios, the three UI placement questions, and the `SCENARIO` tags. The "Overlap" section goes. The how-to parts of the browser tiers move to a browser-test doc.

## Answer

Confirmed 2026-11-29. The one rule of `tests/STRATEGY.md` goes, and three plain rules replace it:

1. A behaviour that a player can see gets a scenario test, with its `SCENARIO` tag.
2. Any module may have unit tests, in the `_tests.rs` file beside it, in any folder. They call the module's public interface. They replace only the ports (the LLM through `ScriptedModel`, and the text checker); every module inside the program is real.
3. The mutation run (`python build.py mutants start`) shows where a test is missing. Each surviving mutant gets a test at the lowest level that catches it, or an `[[accepted]]` entry with its reason. No rule names the kinds of module that get unit tests.

These go: the legacy list and its guardrail, the `CASE` tags with `scripts/validate_seam_cases.py`, the `seam-cases` step and the list of box files, and the "Overlap" section. `tests/STRATEGY.md` keeps only the obvious rules; the how-to parts of the browser tiers move to `docs/diataxis/reference/coding_standards/integration_test_standards.md`.

Coordinator decisions: the 2,000-line file limit stays. One task ticket does the work, [ticket 22](./22-task-cut-test-strategy.md), and it lands before [ticket 14](./14-task-missing-tests-prompt-fitting.md), whose new tests then go into the new test files. Ticket 14's fix to `scripts/validate_seam_cases.py` is dropped with the script.

Graduated: [ticket 22](./22-task-cut-test-strategy.md).
