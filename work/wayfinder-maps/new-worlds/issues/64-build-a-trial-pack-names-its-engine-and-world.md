# Build: a trial pack names the engine and the World that made it

Type: build
Status: open
Blocked by: [go-port ticket 54](../../go-port/issues/54-build-move-the-trial-tools-to-the-go-version.md)

## Question

Can a reader see which engine and which World text made a trial pack, and what differs between two packs?

## Context

- **Why.** [the audit](../../../wiki/reports/test-and-trial-audit-2026-12-23.md) found no engine commit in any of the 125 Game packs of the evidence folder. `setup.json` names the World by its id only. Most new-worlds changes are changes to a World's text, so an old pack cannot be compared with a new one. Replays do record a commit (`checkout_commit` in `scripts/eval/replay.py`).
- **What exists [K, `ff701162` and Go `ad4735d`].**
  - `setup_snapshot` in `scripts/trial.py` writes `setup.json`. It holds the full preset texts, the Connections and the starting cards.
  - `trial.py compare` puts numbers and stories side by side, and does not list what differs in the setup.
  - `go build` stamps the commit into the program, and whether there were changes (`vcs.revision`, `vcs.modified`). Nothing in the Go engine reads it yet.
- **Why after go-port 54.** Both change `trial.py`, and the engine commit comes from Go.

## Plan

1. The running Go server tells which build it is, from the stamp. `trial.py` stores that. The build of the export program is not enough, because it can be another file. A Rust pack says that its build is not known.
2. The pack stores the World text that the Game plays: map, Scenarios, lore, Triggers and Objectives. It comes from the engine and not from the files, because a seeded database can hold an older World ([ticket 49](49-grilling-refresh-a-seeded-world-from-its-files.md)). The PK Girl is about 130 KB, so a copy is cheap.
3. `compare` starts with a list of what differs: build, World text, presets, Connections, scenario and limits. It says "not recorded" for an old pack.
4. `blind_playtest.py` and `rebuild` write the same fields. `rebuild` says which fields it cannot know.

## Not in scope

- A second try after an HTTP 429, a 503 or an empty answer. [Issue 106](../../../issues/pending/106-feature-retry-a-call-that-gets-http-429.md) puts the retry in the engine, where the player gains too.
- A start from a late point of a story: [ticket 48](48-grilling-synthetic-chapter-touch-points-and-state-setup.md).
- Old packs.

## Failure modes

- **The stamp is missing** (a build outside git, or `go run`): the pack says so, and the trial goes on with a warning.
- **The commit had uncommitted changes:** the pack says so, so nobody trusts the commit alone.

## Done when

1. **Outside check:** two packs are made with a mock model from two builds, with one changed line in a World. A reader who has only the two packs names both commits and the changed line.
2. The Python tests pass, the Go gate passes, and `docs/diataxis/reference/trials.md` is right about what a pack holds.
3. The owner has approved both merges.
