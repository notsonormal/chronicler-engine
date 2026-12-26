# Wiki index

The one wiki of this repo. `work-streams/` consolidates the maps, one-off issues, and research tickets of one work stream. `reports/` holds standalone investigations, audits, and decision records.

## Work streams

- [Long-term memory](work-streams/long-term-memory.md): closed memory maps, follow-on card and memory issues, and core memory write boundaries.
- [Test quality](work-streams/test-quality.md): open and closed test-quality maps, related reports, and the spec-first and mutation-testing rules.
- [Build and test speed](work-streams/build-and-test-speed.md): the open `language-port` map (Port Chronicler to Go), the closed `go-gate-speed` map (Make the Go gate fast), `test-suite-lean`, open speed issues, closed slot/test/guardrail issues, and related reports.
- [Future states](work-streams/future-states.md): the standing `future-states` map, graduated `rewrite` map, and initial exploration issues.
- [State charts and state machines](work-streams/state-charts.md): the four TLA+ and state-machine maps, the `turn-flow` handoff, and the verification split by failure class.
- [Turn flow and failure feedback](work-streams/turn-flow.md): the `turn-flow` map, ten consolidated closed issues, sibling boundaries, and the streaming seam.
- [Prompt evals](work-streams/prompt-evals.md): the closed `prompt-evals` map, the open `prompt-evals-2` loose ends, the on-hold `jev-quantifier` map, closed issues 88 and 89, and open prompt issue 93.
- [Implementer evals](work-streams/implementer-evals.md): the open `implementer-evals` map (compare models for the implementer roles), the trial of 2026-12-04 that it builds on, and the December comparison data.
- [New worlds](work-streams/new-worlds.md): the open new-worlds map, its asset packs and The PK Girl evidence, related maps, and the lorebook design now in build.
- [Dashboard UI](work-streams/dashboard-ui.md): the 2026-12-14 UI review and its fixes map, the `story-log`, `dashboard-design`, `rewrite` and `character-and-persona-editor` maps, and where each finding went.
- [Code visualizer](work-streams/code-visualizer.md): the closed `code-visualizer` map, retired call-stack/benchmark lessons, unified 3-view app (`code-map@84ee3d5`: Package Map, Live Trace, TLA+ State Models), and two `chronicler-engine-go@ad4735d` structural findings.
- [Public demo](work-streams/public-demo.md): the open `public-demo` map (a hosted demo of the Go version, private instances, World and Game files, and Games in tabs).

## Reports

- [Audits](reports/audits.md): every audit from 2026-08-12 to 2026-12-05, recurring problems across audits, and what waited on 2026-12-06.
- [Test and trial audit, 2026-12-23](reports/test-and-trial-audit-2026-12-23.md): how the test runs, the story trials and the tests themselves did over two weeks, from raw logs. Runs are honest, the 171 s Go gate leaves out trace validation, whole-Game trials rest on too few Games, and 3 of 40 Go tests cannot fail.
- [Oversight check, 2026-12-12](reports/oversight-check-2026-12-12.md): review coverage (86–97 % of Nov–Dec commits), comment-fixer yield, flat code-quality metrics, and cross-branch architecture drift.
- [Harness calibration, 2026-12](reports/harness-calibration-2026-12.md): follow-up to "Unhobbling agent harnesses", issues 72 and 73, Prompt evals move (2026-12-10), the 2026-12-13 Opus quota audit plus `judge-hydrogen` calibration, and a 2026-12-15 update (map closed, reader now `judge-sonnet`).
- [Integration and browser test review, 2026-12-13](reports/test-suite-review-2026-12-13.md): full inventory, runtime breakdown (`browser` 200–228 s across 49 Chromium spawns, `integration` 21–30 s uncontended), bloat findings, and `validate_feature_spec.py` ratchet diagnosis at `1ba2812b`.
- [Host load investigation, 2026-12-07](reports/host-load-2026-12-07.md): load 43 on 4 threads — container at 8 GiB cap, unmeasured browser memory, leaked headless Chrome, and `pi-session-search` 1.6.1 worker leak.
- [WSL health check, 2026-12-16](reports/wsl-health-check-2026-12-16.md): `wsl` baseline at `4d642e0b` — zero OOMs or leaked processes and 85–98 s warm gates, but high page-cache/I/O reclaim PSI, 2× slowdown under 3-slot × 8-job compile overlap, Windows RAM at 79 %, and 11.5 GiB of orphaned target dirs.
- [Language choice for local agents, 2026-12](reports/language-choice-for-local-agents-2026-12.md): 2026-12-18 research on Rust against Go and TypeScript for many agents on one machine. It covers who migrated and why, agent benchmarks, build-cost facts, how cloud agents isolate builds, and a replacement for each Rust-only part.
- [Drift checks](reports/drift-checks.md): each `/drift-check` run over a window of `main`, newest first. The first, on 2026-12-17 over 14 days at `2aecb7b1`, found `gate.rs` grown to 1,600 lines and four behaviours that lost their only test. The next run starts at its head.
- [The edit-diff extension and the re-read baseline](reports/edit-diff-extension.md): 2026-12-18 choice to show the model each edit's diff (from Oppi) and to drop the bash head-and-tail change; re-read baseline over 20,527 edits (7.9 % `read` within 3 calls; 16.3 % with bash reads, corrected after review).
- [Mutation testing](reports/mutation-testing.md): decisions, `build.py mutants` runs with numbers, slot/racy-index frictions, and open items as of 2026-12-06.
- [The compaction method: pi-blackhole kept after a three-way trial](reports/compaction-method-pi-blackhole.md): 2026-12-03 offline trial (blackhole 71 %, pi default 53 %, pi-vcc 28 %); 2026-12-15 update: sub-agent briefs cut at 256 words, owner chose to put the task back after compaction (retro 150).
