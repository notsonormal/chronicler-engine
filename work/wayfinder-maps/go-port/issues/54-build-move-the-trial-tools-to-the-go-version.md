# Build: the trial and replay tools test the Go version

Type: build
Status: resolved
Blocked by: 28

## Question

After the switch, does a trial or a replay test the prompts and the data of the Go version, and does it say so when it cannot?

## Context

- **Why.** [the audit](../../../wiki/reports/test-and-trial-audit-2026-12-23.md) found that parts of the tools go stale in silence at the switch, and that no ticket owned them.
- **Already built.** `origin/go-port/18-trial-export` (`e44ca7d4`, [ticket 18](18-build-move-the-trial-tools-to-the-export.md)) makes `trial.py`, `blind_playtest.py` and `scripts/eval/` read a Game of either engine. It merged without a conflict into `main` at `ff701162` in a dry run (`git merge-tree`). It was tried on Go with a mock model only.
- **What still reads this repo [K, `ff701162`]:**
  - `scripts/eval/versions.py` (`load_preset`) reads each preset from this repo's `data/`, or from this repo's git history for a `git:` source.
  - `scripts/eval/loop.py` (`SETTINGS`) and `scripts/eval/case_builders.py` (`PERSONAS`) read this repo's `data/`.
  - `scripts/eval/request_staleness.py` lists Rust files. It warns when they changed after a case set was recorded. After the switch they never change, so the warning never comes.
  - The skill `chronicler-ui-investigator` starts the probe server that `trial.py run` needs, and it starts the Rust one. [Ticket 26](26-build-update-go-agent-rules-and-guardrails.md) lists what that skill must change.
- **Still open.** Where the tools live after the switch is not decided (map, Not yet specified). So the tools take the path of the engine's checkout as a setting, and work from either place.

## Plan

1. Merge `main` into the branch, and run its Python tests.
2. Give the tools one setting for the checkout of the engine under test. Every read of `data/` and every `git` call about the engine goes through it. A missing or wrong path stops the run with a clear message, and never falls back to this repo.
3. Keep old runs readable. A `git:` source that names a commit of the Rust repo must still resolve, or refuse with a message that says why.
4. Make the staleness warning true for Go, or delete it. Prefer the smaller of the two that still tells the reader when a case set no longer matches what the engine sends. A case set that was recorded on Rust says so.
5. Write the start of a Go probe server for trials into the skill, next to the Rust one while both exist.

## Not in scope

- The move of the tools to another repo.
- The removal of the Rust half of the tools: [ticket 31](31-build-retire-migration-only-checks.md).
- New fields in the packs: [new-worlds ticket 64](../../new-worlds/issues/64-build-a-trial-pack-names-its-engine-and-world.md).

## Failure modes

- **A silent fallback.** Prove it with a preset text that exists only in the Go checkout: the replay request must hold it.
- **A trial that plays Rust by mistake.** The probe server and the export program must both be Go.

## Done when

1. One short real-model trial (about 5 Cycles) and one small replay run against Go. Their stored requests hold the presets of the Go checkout. The Answer gives their cost.
2. The same commands still work against Rust.
3. The Python tests pass, and `docs/diataxis/reference/trials.md` tells how to choose the engine.
4. The owner has approved the merge into this repo's `main`. This is the merge that item 5 of the owner list in [ticket 19](19-build-close-parity-and-switch.md) names.

## Comments

### 2026-12-26 — Built, waits for the owner's approval to merge

Branch `origin/go-port/54-trial-tools`, on top of the branch of ticket 18. Evidence: `~/.local/share/chronicler-evidence/go-port/54/`.

- **The setting:** `CHRONICLER_ENGINE` names the checkout of the engine (`scripts/engine_checkout.py`). It has no default. A missing or wrong path, and a database or saved export of the other engine, stop the run.
- **Go export version 2:** the branch of ticket 18 read version 1 only and refused each current Game. It now reads Objectives, Narration counts and nudges.
- **Real runs on Go:** a trial of 5 Cycles of The PK Girl (129,077 tokens, $0.012) and two replays ($0.007). A marker text that stood only in the Go checkout was in the stored requests. A replay of the shipped preset on five Narrations of that trial built each request exactly as Go had sent it.
- **Real runs on Rust:** a trial of 2 Cycles ($0.005) and a replay ($0.0015), with the same commands.
- **Two old faults of the replay, in both engines, fixed on the way:** it refused each Narration with an `<Objective>`, a `<Nudge>` or the closing sentence about secrets, so no case set of a current Game could be replayed with a preset. And a new case set did not hold the World's story frame and writing style, so a replay left them out in silence. A replay now warns about old sets that lack them.
- **Not closed:** a reading pack does not name its engine. `docs/diataxis/reference/trials.md` says so, and new-worlds ticket 64 adds the field.
- **Checks:** 1,645 Python tests, `build.py clippy`, one independent review with its ten findings handled.

## Answer

The trial tools test the engine that `CHRONICLER_ENGINE` names, Go or Rust. The owner approved the merge on 2026-12-26, and Rust `main` holds it as `e6135124`, with the branch of ticket 18. The comment above has the evidence.
