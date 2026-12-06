# A test of many carried-over values was red on one value only, and two reviews each found part of the gap

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The ticket-02 implementer wrote the scenario 7.6 test first and saw it fail. It failed on its first assertion, the Display name. The asserts for the System, Quantifier and Impersonate presets never ran red, and they could not fail: the setup made those values equal to the defaults that a wrong Reset would also give. How must a test that claims "each of these values is kept" prove that each assertion can fail?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a24b6a` (Game management map, ticket 02 "Reset keeps the name and the Game settings"). Implementer `01a24bb3-5d04` (Sonnet), document review `01a24bbc-d3fb`, doc fixer `01a24bc0`, code review `01a24bc4`, code fixer `01a24bc8`.

- **known** Why test-first did not catch it. A Rust test stops at the first failed `assert`. The red run at 14:15 failed on `display_name`, so the eight later asserts were never seen red. The implementer reported "Before the code change it failed on the Display name assertion" and nothing more.
- **known** Why the asserts could not fail. The setup switched the Game to Interactive Fiction and compared each value with `before`, the Game's own values. Its `assert_ne!` guards compared the Mode, the Tense and the Perspective with the World's defaults only. The other way to get the code wrong is "keep the Mode, take the presets from the Mode's defaults". The setup never made the presets differ from that baseline. Interactive Fiction uses the Novel Quantifier and Impersonate defaults, and `system_if_default` is the Interactive Fiction System default.
- **known** The document review (14:26) found the Quantifier and Impersonate gap. The code review (14:35) found the System gap that the first fix left. So it took two review rounds and two fix rounds.
- **known** Both fixers proved the repair by a hand mutation: `cp src/application/games/catalogue.rs tmp/catalogue.rs.bak` (doc fixer, 14:28) and `cp src/domain/model/game.rs tmp/game.rs.bak` (code fixer, 14:38). They edited the code, ran `test-pattern`, then restored the file. This is the harness that [23](23-unconditional-mutation-check.md) describes as rebuilt by each agent.
- **known** `CODING_STANDARDS.md:25` already says "a test must be able to fail when the behaviour breaks". Both reviewers used it. The rule did not tell either reviewer to check each kept value.
- **inferred** `python build.py mutants start` (changed functions) would not have caught it. cargo-mutants does not delete an assignment or a field of a struct literal. Not checked with `--list`.
- **Won't do check.** The "remember to check X" class says a rule does not hold and the review catches each case. Here the review caught it, but only in part per round. The options below are about a check per value, not a reminder.

## Options to decide

- **A.** A Testing line in `CODING_STANDARDS.md` (for the reviewer): a test that claims values are kept or carried over asserts, in its setup, that each value differs from the value of the other code path (here, the defaults of the kept Mode). The reviewer checks each value, not the test as a whole.
- **B.** The red run of a test with several outcome asserts shows each assert fail once: one mutation per Then line, made with a mutation tool. This needs the tool of [23](23-unconditional-mutation-check.md).
- **C.** Both.
- **D.** Nothing: two reviews found it before the commit.
