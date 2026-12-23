# Decide tests: the panic suppression, the legacy test files and the fake model

Type: grilling (HITL)
Status: resolved
Blocked by: 01

## Question

What does the owner intend at these three test sites?

1. **A new `.expect()`: how to switch off the panic rule (N04).** Five forms: an item attribute, a file attribute, an `arch-lint: allow` line comment, both, or nothing when the file name looks like a test. The cause is that `src/test_support/` sits behind a default feature, so both lint tools treat it as production code (N27, a medium site that one change may close too). Pilot Q1.
2. **A new unit test: the legacy file accepts it (N07).** The legacy list holds 74 file names and no test counts, so a new test in a legacy file passes every check.
3. **The fake model of a test (N08).** `ScriptedModel` is strict and `MockBackend` is lenient. `tests/STRATEGY.md` gives each tier a fake in prose only, and two tier-1 files break it.

## Context

- For each site: read its entry in [the sites](../assets/sites-2.md): the readings, the evidence, the options. Re-check each cited line against the current tree first, because the evidence cites the tree at `dad238e1`.
- The answer for each site is its intended reading and its disposition: delete the other forms, enforce one form with a type or a guardrail, or write one rule sentence. Prefer the first two.
- For each site that touches another map, record whether this map or the other map makes the change (map Notes, "Other maps").
- The answer graduates one task ticket per site (or per group of sites that one change closes). Each task blocks [Run the closing repeat probe](08-task-closing-repeat-probe.md).

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go has none of the three: suppressions need a reason, the hygiene test has no legacy list, and one scripted model serves tests and browser. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
