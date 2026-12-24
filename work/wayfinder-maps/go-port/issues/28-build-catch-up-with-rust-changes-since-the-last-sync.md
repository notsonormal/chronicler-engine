# Build: catch up with the Rust changes since the last sync

Type: build
Status: open
Blocked by: 21, 22, 23, 24, 25, 26, 27, 29, 30, 35, 40, 43, 44

## Question

Does the Go version do everything that Rust `main` did at `8c4dbd92`?

## Context

- **Read [the report](../assets/rust-catch-up.md) first.** It lists each behaviour (B1 to B9) with its Rust functions, its Go functions and its scenarios, the rules that no scenario states (R1 to R18), and the slices. This ticket holds the order, the decisions and the proof. The ticket wins when the two disagree.
- **The range [K].** Go's `shared.lock` names Rust `0ca44729`. The end is Rust `8c4dbd92`. Outside `work/`, Rust `main` had not moved past it on 2026-12-24.
- **The parity source.** The specs and data are the contract. Where a spec leaves a case open, read what the Rust code does at the commit of the slice.
- **Go loses the rules when the Quantifier fails (known, reproduced on 2026-12-24).** When the Quantifier fails or is switched off, `Engine.stepQuantify` and `txAdapter.SaveQuantifierResult` skip the game rules. No Trigger fires, and the Narration does not count for the Objective. Rust applies the rules with a fallback reading: the same Characters present, no movement. It did so at `0ca44729` too, so this is a fault of the port. The TLA+ model allows both, so no trace check could find it.
- **How the prompt recordings were made (known).** A Python script started the Rust program with a fake model server, sent the requests, and copied `max_tokens` and `messages` from `llm_messages.raw_request_json`. Five scripts were recovered from old sessions. They cover 25 of the 34 recordings: `~/.local/share/chronicler-evidence/go-port/prompt-recordings/`. The other 9 are `options`, `options_guided`, `if_narration`, `authors_note`, `lore_placement`, `memory_writer`, `budget_cut`, `event_narration` and `retrigger`. Their inputs are in the `state_*.json` files beside the recordings.

## Decisions

1. **The end is frozen at `8c4dbd92`** (coordinator, 2026-12-24). A later Rust change gets its own step before the switch.
2. **An older Go database is refused, and nothing converts it** (from the owner's answer of 2026-12-23: assume for now that old saved Games are not needed). The program says that the file comes from an older version and that the player must move it away to start a new one. So no table is rebuilt and no old row is seeded. The schema is written once, in its present form. Keep the code that runs a migration, because the first schema change after the switch needs it.
3. **No Rust code or spec changes for this ticket** (coordinator, 2026-12-24). An earlier version of this ticket wanted a scroll fix and two scenarios in Rust first. Each would need a Rust test, a Rust gate and an approval, and the switch then discards that work. They moved to ticket [19](19-build-close-parity-and-switch.md), for the moment when Go owns those files.
4. **One branch, `rust-catch-up`, and one merge at the end.** Each step ends with a green gate and a push. Between steps 4 and 6 an Objective with `done_when` never ends, so Go `main` must not hold that state.

## Plan

The steps run one after the other, because they change the same files. A slice syncs the shared files to its own Rust commit first: `python3 scripts/sync_shared.py --commit <commit>`.

| Step | What | Sync | Agent |
|---|---|---|---|
| 1 | Apply the game rules after a failed or switched-off Quantifier (R1, the part that exists today) | none | `implementer` |
| 2 | A recording script, and one schema with the refusal of an older database | none | `implementer` |
| 3 | Slice 1: story frame and Writing style | `84049670` | `implementer` |
| 4 | Slice 2: Objectives with `needs` and `material` | `2481a08c` | `strong-implementer` |
| 5 | Slice 3: Trigger nudges | `2a33aaa0` | `implementer` |
| 6 | Slice 4a: the Objective check in the Job, the model call and the TLA+ model. Slice 4b: its Connection slot, preset and screens | `bb8e6d56` | `strong-implementer` |
| 7 | Slice 5: movement by an event Narration, Region of an added Room, dashboard, memory writer | `654b2b7a`, then `8c4dbd92` | `strong-implementer` |
| 8 | An independent review of the whole branch, then `/simple-after-plan` | none | `strong-reviewer` |

**Step 1.** Write the failing test first: a Trigger that needs only a Region, with a Quantifier that fails, and again with the Quantifier switched off. Rust's counterpart is `failure_of_quantifier_or_objective_check_does_not_lose_the_other_answer` in `src/application/pipeline/job_tests.rs`. Add a reachability check to `models/d1` in the style of `NR_OpeningRetryFires`: a Trigger fires after a failed Quantifier. The Quantifier Role stays Degraded.

**Step 2.** The script records all 34 requests from one Rust commit, in a throwaway Rust worktree, with no real model call. **Before any sync, run it at `0ca44729`. It must give today's 34 files byte for byte.** That proves the script before a slice trusts it. A recording that differs is a finding: explain it before you go on. The script lives in this repo under `scripts/`, because only this repo can build Rust, and ticket [31](31-build-retire-migration-only-checks.md) retires it with the other migration checks.

**Each slice brief must say:**

- which report rows it builds (B and R numbers), and that each R rule gets a Go test even though no scenario asks for it;
- **which changed scenarios it covers, and that it must rewrite their tests.** The old tests stay green after a sync, because the guardrail compares tags and not text. `retrigger` 2 and 10, `rewrite` 16 and `swipe_new` 11 now say the opposite of what the Go tests check;
- that it reads the changed Rust unit tests of its behaviour and copies their cases. The research did not read all of them;
- that it records the prompts again at its own commit. Slice 3 adds a nudge request, and slice 4 an Objective check request;
- that a loaded shared file proves nothing: Go drops unknown fields in silence, so assert the parsed values.

**Extra work inside the slices:** slice 2 raises `export.SchemaVersion` to 2 and changes `scripts/game_export.py::normalize_swipe_state` on this repo's branch `go-port/18-trial-export`. Slice 4 adds the kind `objective_check` to `mock.KindOf`. Slices 4 and 5 record the Rust page of the `worlds` DOM parity test again.

## What already exists

- `modelAdapter.Quantifier` asks `done_when` for one Objective today. Slice 4 moves that question out, so slice 2 must not extend it.
- `Settings.SlotConnection` handles an empty slot. The Objective check slot falls back to the Quantifier slot, and the other optional slots do not.
- `settings.EffortOff`, `prompt.renderPerKeptBlocks`, `story.NewOpening` and `export.Build` are the places to extend. Do not write a second path beside them. A write goes through `jobs.Engine`, and a rule goes in `domain`, never in a store.

## Failure modes

| Case | What must happen |
|---|---|
| The Objective check fails, is cut off or answers with unusable text | One retry, then nothing is done. The Job goes on, and the Role is Degraded (R2) |
| The Quantifier fails and the Objective check succeeds, or the other way round | Neither answer is lost (R1) |
| Stop while both calls run | Both end, and nothing is written |
| The two calls finish in either order | The same saved state. No test depends on the order of their stored records |
| `{{story_frame}}` in a World without one | No trace in the prompt (R14) |
| A database of an older version | Refused before the file changes, with the reason in words |

## Not in scope

- Rust code, Rust specs, and Rust changes after `8c4dbd92`.
- The inherited defects of ticket [33](33-task-rule-the-inherited-defect-questions.md) and the Character match of ticket [34](34-build-fix-quantifier-character-match.md).
- A check for an Objective that `needs` an unknown key or itself. Rust has none in the engine. It is noted on [invariant-audit 02](../../invariant-audit/issues/02-grilling-runtime-world-validation.md).

## Done when

1. `shared.lock` names `8c4dbd92`. All 858 scenarios have a test, with 0 skipped.
2. The prompts match recordings from Rust `8c4dbd92` byte for byte, with a nudge request and an Objective check request among them.
3. Each rule R1 to R18 has a named Go test. The Answer lists them.
4. `scripts/tla_verify.sh` passes with the new Role, and the diagrams match the models.
5. The full gate passes and the independent review has no open finding. The owner has approved the merge, and it is pushed. The Answer records the Go lines added and the gate time.
