# Research: the model and property checks from the VibeStack comparison

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

The vault page `comparisons/chronicler-engine-vs-vibestack.md` names more checks that Chronicler could take from VibeStack. For each one: does the gap exist at HEAD, what would the check look like in TLA+ or Rust, what would it cost, and does an earlier decision stand against it?

1. **A liveness rule (Take, idea 2).** "A Job always ends" is listed as left out of the `verify-gate` model. TLC checks liveness with a `~>` property and `WF_` fairness. The page says to mark LLM calls weakly fair at most.
2. **Witness goals (Take, idea 3).** Fail a check when a good path can no longer be reached, or a guard never allows its action. `verify-gate` already has fixed scenario paths in `diagrams/scenarios.mjs`. TLC `-coverage` would flag actions that are never enabled.
3. **A driver protocol as the seam for trace tests (Take, idea 4).** A small Rust binary over `BusyRegistry` and the holdable fake that answers VibeStack-style `{event}` lines with `{state}` lines, so generated paths run against the real gate.
4. **Property tests for pure domain functions (the page's "Penner's laws in Rust").** `proptest` is a dev-dependency. The page did not check how widely it is used.

## Context

- **Start from the vault.** The page, `entities/vibestack.md`, `concepts/formal-verification-with-agents.md` (if present), and `raw/research-sessions/2026-11-28-vibestack/` (`SPEC.md` and `skills/prove-SKILL.md`). Record the vault commit. The second reading in [the VibeStack pack](../assets/research-vibestack.md) may help with a VibeStack fact.
- **Check every claim against HEAD.** The page read `4baba0a` and gives the model as 691 lines and 34 actions, 7 configs, 24 mutants and about 35 s. Re-measure from `.agents/skills/verify-gate/`.
- **Item 1.** Find the spec sentence the rule would check (`actions.md` I.1 per the page). Say which steps would need fairness and why. The page did not check that TLC liveness stays inside the skill's memory note (about 2 GiB) and the host limits in `ENVIRONMENT.md`. Report what is known about TLC liveness cost. Do not run TLC unless it fits a short run; if you run it, use a copy of a config under `tmp/` and record the time and memory.
- **Item 2.** Say what `scenarios.mjs` already proves, and what `-coverage` would add. A witness goal shows a good path still exists. A mutant shows a rule can fail. Say which gaps neither covers today.
- **Item 3.** [Decide the role of the statechart skill](../../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md) rejected a test generator (F) and trace validation with TLC in the build (G). [Research: tying a TLA+ model to code](../../../_closed/statechart-models/issues/02-research-tying-a-tla-model-to-code.md) ranked generated tests last, with a trigger to move up when the model grows past about 20 transitions or one page. The page says that trigger is met. Check the trigger's exact words and the model's size at HEAD, and report whether it is met. Only the owner reopens ticket 04.
- **Item 4.** Count `proptest` use at HEAD with `rg`. List the pure domain functions where a property is natural (parsers, the history cut, budget counting, the game rules), with one example property each. Check `tests/STRATEGY.md` for where a new test may go.
- **Do not decide.** Give a recommendation for each item, labelled as one.

## Output

`assets/research-vibestack-model-checks.md`: for each item, the claim check against HEAD, the shape of the check, the cost, any earlier decision it touches, and a recommendation. Then a short list of questions for the owner.

## Answer

Read at Chronicler `aa715e6f` and the vault at `4c2376b`. The fetch showed that `origin/main` did not move.
The working tree holds only sibling-ticket edits, and no file this ticket cites differs from HEAD.
The model grew since the page: 691 to 742 lines, 34 to 36 actions, 24 to 25 mutants, 53 hashed functions.

- **Liveness, idea 2. Claim check: still there.** `SKILL.md` still lists "a Job always ends" as left out, and no `PROPERTY` states it.
- **Liveness, result.** TLC on copies under `tmp/cr06/` took 5.0 s and 246 MiB, so the cost fits the 2 GiB note.
- **Liveness, result.** The rule does not hold. A cut Job can loop in writer calls forever, and the code bounds that loop.
- **Liveness, result.** A Job cut during a model call ends only when the call answers, so the rule assumes the LLM answers.
- **Liveness, result.** `WF_` must name each step. On a disjunction, TLC reports a cycle that no Job's step takes.
- **Liveness, recommendation: defer.** The rule is one line, but its repairs are model work in a hashed file, so it needs its own ticket.
- **Witness goals, idea 3. Claim check: still there.** The 10 fixed paths remain, and they already fail when the model drops one.
- **Witness goals, result.** Each scenario also checks every INVARIANT along its path, which the page does not claim.
- **Witness goals, result.** `-coverage 1` works on a config copy: 2.0 s, 123 MiB, and a never-taken action shows `0:0`.
- **Witness goals, recommendation: adopt the coverage report, defer reachability goals.** The report catches a guard that never allows its action, and a reachability goal is liveness again.
- **Driver protocol, idea 4. Claim check: still there.** Ticket 04 still rejects it, and ticket 02's trigger is met by the letter at 36 actions.
- **Driver protocol, result.** `BusyRegistry::hold` is private, so the seam is `GameWriter` and `Job::start`.
- **Driver protocol, result.** No read seam carries the holder, the failure line or the Options failure, so a `{state}` line needs a new projection that can drift.
- **Driver protocol, recommendation: reject.** `check.py` writes the path to a break, and the skill already asks an agent to replay it as a tier-1 test.
- **Property tests, the page's Penner note. Claim check: still there.** `proptest` is used in one file, one block and 7 tests, against 26 unit-test files in `domain/model/`.
- **Property tests, recommendation: adopt for `HistoryCut` and defer the rest.** Its doc comments already state two properties, and `Budget::parse` has no allowed home today.

The four open questions for the owner are at the end of the pack.
[the pack](../assets/research-vibestack-model-checks.md)
