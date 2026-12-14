# Wiki index

The one wiki of this repo. An effort page under `efforts/` ties together the maps and issues of an effort that spans several of them. The maps and issues hold the details. A separate page exists only for a decision whose reason no other record holds.

## Efforts

- [Long-term memory](efforts/long-term-memory.md): the maps, issues and branch of the memory work, and its turning points, up to the close of its map on 2026-12-06.
- [Test quality](efforts/test-quality.md): the maps of the test and quality tool work, open and closed, and its turning points.
- [Build and test speed](efforts/build-and-test-speed.md): the issues that keep `python build.py` quick, with the outcome of each.
- [Future states](efforts/future-states.md): the standing map of ideas about where Chronicler Engine could go, issue 79 that made its sources, and its turning points from 2026-12-12.
- [State charts and state machines](efforts/state-charts.md): the four maps of the gate's TLA+ model, the `verify-gate` skill and the other implicit state machines, and where each stood on 2026-12-05 (with the 2026-12-12 `turn-flow` handoff).
- [Agent workflow review](efforts/agent-workflow.md): the 2026-12-13 and 2026-12-14 review of how agents plan and build here, against Infinitary and Pocock's software factory, the skill changes it made, and the questions it left open.
- [Turn flow and failure feedback](efforts/turn-flow.md): the build-included `turn-flow` map charted on 2026-12-12, the ten one-off issues consolidated into it, and its boundaries with sibling maps.

## Overviews

- [Audits](audits.md): every audit from 2026-08-12 to 2026-12-05, the problems that several audits found, and the decisions and build work that waited on 2026-12-06.

- [Oversight check, 2026-12-12](oversight-check-2026-12-12.md): the comment rules did not shrink; comment-fixer disagreement depends on the test used; review findings and code metrics flat; 86–97 % of Nov–Dec commits covered by reviews; architecture drift review found the small-branch week slightly better (debt is from the earlier long-branch era); fable ticket 01 build started.

- [Harness calibration, 2026-12](harness-calibration-2026-12.md): what the post "Unhobbling agent harnesses" added to the agent-text audit, the two studies it started (issues 72 and 73), the move to Prompt evals on 2026-12-10, and the 2026-12-13 Opus quota audit plus `judge-hydrogen` blind calibration.

- [Integration and browser test review, 2026-12-13](test-suite-review-2026-12-13.md): full inventory, runtime breakdown (`browser` at 200–228 s across 49 Chromium spawns, `integration` at 21–30 s uncontended), bloat findings across `tests/browser/` and `tests/http/`, and diagnosis of the `validate_feature_spec.py` 1:1 pinning ratchet at `1ba2812b`.

## Incidents

- [Host load investigation, 2026-12-07](host-load-2026-12-07.md): load 43 on 4 threads. The build slot worked. The container sat at its 8 GiB cap, browser test runs were never measured, a headless Chrome had leaked, and `pi-session-search` 1.6.1 leaked one index worker per in-process subagent.

## Subsystems

- [Mutation testing](mutation-testing.md): the decisions, the `build.py mutants` tool, every run with its numbers, the frictions and the open items, consolidated on 2026-12-06.

## Decisions

- [The compaction method: pi-blackhole kept after a three-way trial](compaction-method-pi-blackhole.md): on 2026-12-03 an offline trial on 10 real compactions scored blackhole 71 %, pi's default 53 % and pi-vcc 28 %. The study files were deleted, so this page is the only record.
