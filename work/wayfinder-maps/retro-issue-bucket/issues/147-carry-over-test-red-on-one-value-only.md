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

## Recurrence (2026-12-06, Game management tickets 07 and 08, coordinator `01a24b6a`)

The rule was in both build briefs, and the tests still had values that could not fail. So a rule in the brief does not hold. The cause is in the test data, and a mutation for each group of values does not find it.

- **known** The ticket 07 brief asked for a mutation proof "for at least the presets and `options_always_on`". The builder (`01a24bef-f8fb`) ran 7 mutations. The document review (`01a24c5f-a11e`, findings 4 and 5) then found two Thens of 17.7 that could not fail: the Perspective, and the Quantifier and Impersonate presets. The Spec reviewer (`01a24c69-a027`, finding (c)1) found the Perspective of 20.62.
- **known** The ticket 08 brief (coordinator entry 366) said: "the test values must differ from the World default, the Mode's preset set and the stored value, and you prove it with a temporary mutation per value group". The builder (`01a24c9a-6267`) ran 9 group mutations, and a test caught each. The document review (`01a24cd6-8e4b`, findings 8–15 and 17) still found 9 scenarios with a Then that could not fail: 20.37, 20.39, 20.69, 20.61, 27.12, 27.13, 27.14, 27.15 and 23.2. The Spec reviewer (`01a24cef-72bc`) found that the Mode of 20.39 was still equal to the active Game's Mode after the fix.
- **known** A group mutation fails at its first assert, which is the cause of this ticket again, one level up. Example: mutation D, "a Mode change keeps the presets", failed at 27.15 on the System preset. The Quantifier and Impersonate asserts after it could not fail.
- **known** Two facts of the data cause most cases, and each test meets them again:
  - Both Narrator Modes share the Quantifier and Impersonate defaults: `src/domain/model/utils/settings_defaults.rs:63` and the migration at `src/adapters/driven/storage/utils/plumbing.rs:527`. The test fixtures take these defaults.
  - `NarrativePerspective` has two values (`src/domain/model/settings.rs:223`), and each is the default of one Mode (`settings.rs:63-68`). So no single Perspective differs from both the World default and the Mode default when those two differ. A test needs two steps, as 27.12 got after the fix. The same fact made the coordinator's rule "move the Perspective only when it was the old Mode's default" impossible to test. The builder and the document review both said so, and the rule became "set the new Mode's default".
- **known** The ticket 08 document fixer (`01a24cdf-9aaf`) gave the stub server's Interactive Fiction Mode its own Quantifier and Impersonate presets (`quantifier_if_default`, `impersonate_if_default` in `tests/test_utils/stub_server.rs`). It also gave the stub Worlds different default Perspectives. That fixes the browser stub only. The HTTP fixtures still take the shared defaults.
- **inferred** The ticket 08 builder did its mutation step at 19:11, after its fourth compaction (see [131](131-five-part-issue-to-one-implementer.md)). It found its own earlier work with `recall`.
- **known** The rule worked once. The builder's mutation C showed that 27.14 typed a Tense equal to the new World's default, and the builder fixed it.

### Further options from this recurrence

- **E. Data that differs by construction.** One test fixture for the Game settings, used by the HTTP tests and the stub server. Each Narrator Mode has its own System, Quantifier and Impersonate presets. The World's Mode, Perspective, Tense and options setting differ from the struct defaults. Then a builder gets values that can fail without a check. The Perspective still needs two steps.
- **F. One mutation for each asserted value, not for each group.** A brief and the reviewer ask that each value a Then names has its own mutation that fails on that value's assert. This depends on the tool of [23](23-unconditional-mutation-check.md).

## Recurrence (2026-12-06, Game management ticket 06, coordinator `01a24b6a`)

The same gap appeared in an order test, not a carried-over value. The cause was the keys of the test data, and one fixture helper makes the gap by construction.

- **known** The build brief (coordinator, 22:15) named one wrong path: "seed Worlds and Personas so that insertion/read order differs from name order, and make the active Game's World NOT the first by name". The builder (`01a24d6d-63b8`) saw 20.71–20.73 and 25.23 fail first, and ran two hand mutations (no sort; no active-first). Each made a test fail.
- **known** The document review (`01a24d76-b128`, findings 1 and 2) listed four wrong sources: read order, key order, a case-sensitive order and the first-seeded World. It worked out each Then for each source. Two sources passed every test: in all four tests the keys sorted like the lowercased names (`mid, zulu, alpha`; `test, mist, apple`), and the active Game's World of 20.71 was also the first World seeded.
- **known** For Personas the key order cannot differ from the name order. `TestPersona::named` (`src/test_support/fixtures.rs:61-63`) makes the key from the name: `name.to_lowercase().replace(' ', "-")`. The doc fixer (`01a24d79-c278`) used explicit keys (`a_zulu`, `z_alpha`), and the code fixer (`01a24d7f-0ced`) moved them into `world_with_key` and `persona_with_key` (`tests/http/support/http_fixtures.rs:156,166`). `TestPersona::named` is unchanged.
- **known** This time one review round found the whole gap, and the Spec reviewer (`01a24d7d-eac1`) confirmed it with a table of the four wrong sources against each test. The method that worked was "list each wrong source, then work out each Then for each one", done by the reviewer, not the builder.
- **inferred** A rule in the brief names the wrong paths that the brief writer thought of. Here it named one of four. The builder proved that rule and nothing more.

### Further options from this recurrence

- **G. Fixture helpers that do not derive one field from another.** A helper such as `TestPersona::named` takes the key as its own argument, or makes a key whose order differs from the name order. This is option E for keys.
- **H. The builder lists the wrong sources.** Before its red run, a builder writes the list of plausible wrong implementations for each Then (as the document review did), and each one gets a mutation. The brief stops listing them.

## Data point (2026-12-07, Game management ticket 09, coordinator `01a24b6a`)

Option H was in the build brief, and option F was asked for. The builder did neither, because compaction cut that part of the brief (see [150](150-compaction-keeps-only-the-start-of-a-brief.md)). The method then worked when the reviewer and the fixer did it.

- **known** The coordinator asked the document review (`01a24db5-2442`) for a table of wrong sources for each new or changed scenario, with "would the test fail?" for each. The table found, in one round, three values that a wrong implementation would pass: the header after a Reset (the name is kept, so a header that never reloads passes), a Games-tab Reset that skips the confirmation, and Tab out of the menu with focus lost to `<body>`. It also found a rule with no test: a refused request keeps the current tab.
- **known** The doc-review fixer (`01a24dbb-6053`) ran 16 mutations, one for each asserted value, with a hand harness (`tmp/mutate.py`, `tmp/t09-mutations.tsv`). Each made a test fail. One mutation was wrong on its first try (focus did not reach `<body>`), and the fixer made it again.
- **known** After that, neither code reviewer (`01a24dd0-0ebb`, `01a24dd0-0ed4`) found a Then that could not fail. The Spec reviewer found one case with no test (an empty Switch list). This is the first ticket on this map where the code review found no such Then.
- **inferred** The reviewer has the least context pressure, so the wrong-source table holds there. This points toward the document review owning option H, and the fixer owning option F, instead of the builder.
