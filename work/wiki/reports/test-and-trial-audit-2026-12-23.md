# Test and trial audit, 2026-12-23

The owner asked whether the tests and the story trials work well, and whether agents gloss over inefficiencies. Three sub-agents read the raw session logs of 2026-12-09 to 2026-12-23 (fault history from 2026-11-24). The lead agent checked the main claims in the code. State of the code: `chronicler-engine@d6f7d0a9` and `chronicler-engine-go@3a65cc7`.

Full reports: `~/.local/share/chronicler-evidence/retro-issue-bucket/test-trial-audit-2026-12-23/` (`runs.md`, `trials.md`, `value.md`). The broad retro of 2026-12-22 covers product faults and tickets.

## Test runs

- On `minipc`, Rust test and gate calls took 41 h (1,652 calls, 501 failed) and Go calls took 22 h (852 calls, 297 failed). About 8 h of the Go time was the gate speed work itself (inferred). Most failures were normal work.
- No skipped gate of weight, no `--no-verify` and no newly ignored test was found. Four kinds of "already broken" claim were checked, and all were true. Loosened assertions were not checked.
- The accepted 171 s for the Go gate leaves out trace validation. The five full passes after the merge took 261 to 415 s, median 295 s. 32 of the last 40 first-parent commits on Go `main` touch files that turn trace validation on, so the slower figure is the usual one on a branch. The port itself makes that share high.
- The Go gate keeps no history of its runs.

## Story trials

- 92 stored Games and 80 replay runs cost about $19 at list price, without the judge sub-agents. 9 Games stopped early, 7 of them on a 429, a 503 or an empty answer. `trial.py` restarts only after `content_filter`.
- Replays are sound: frozen cases, repeats, a base version and checked judges. Whole-Game decisions often rest on one Game for each setup. Two Games with the same setup gave 36 % and 43 % second-person slips.
- No Game pack records the engine commit or a hash of the World files. Replay runs do record a commit.
- Agents wrote 142 throwaway trial scripts. Two groups keep coming back: reading a pack, and playing given Inputs.
- No tool starts a Game from a chosen late point ([new-worlds ticket 48](../../wayfinder-maps/new-worlds/issues/48-grilling-synthetic-chapter-touch-points-and-state-setup.md)).
- At the switch to Go, `scripts/eval/request_staleness.py` still names Rust paths and `scripts/eval/versions.py` still reads this repo's `data/`. No go-port ticket names either one.

## What the tests catch

- 26 of 28 Rust faults that escaped had no test for the case, or needed a real model or a real page (inferred).
- 3 of 40 random Go tests pass when their behaviour is broken, each proven in a copy. 28 `PARTIAL` comments remain in the Go scenario tests, and `spec-coverage` counts those tests as cover.
- A swallowed read error in the Go Prompt Presets view passes the scenario, view and HTTP tests (proven). The linter catches one of its two forms.
- **Correction to `value.md`:** it says that the Go browser tests caught one product fault. The work on their random failures also exposed issues [112](../../issues/pending/112-bug-a-late-answer-gives-back-a-sent-action-and-keeps-the-games-tab-open.md) (two faults) and [113](../../issues/pending/113-bug-a-late-scroll-can-close-an-error-detail-that-the-player-just-opened.md) (cause not proven), beside [103](../../issues/pending/103-bug-scroll-anchoring-unpins-the-story-log-while-images-load.md). All three were open on 2026-12-23. So its low count is no reason to shrink the browser tests.

## What came of it

On 2026-12-24 the owner approved four tickets: go-port [54](../../wayfinder-maps/go-port/issues/54-build-move-the-trial-tools-to-the-go-version.md), [55](../../wayfinder-maps/go-port/issues/55-build-repair-the-go-tests-that-cannot-fail.md) and [56](../../wayfinder-maps/go-port/issues/56-build-the-go-gate-keeps-its-log-and-times.md), and new-worlds [64](../../wayfinder-maps/new-worlds/issues/64-build-a-trial-pack-names-its-engine-and-world.md). New-worlds ticket 48 and [issue 106](../../issues/pending/106-feature-retry-a-call-that-gets-http-429.md) got the evidence that belongs to them.
