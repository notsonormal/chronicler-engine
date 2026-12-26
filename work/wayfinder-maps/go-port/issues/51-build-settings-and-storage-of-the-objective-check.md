# Build: the settings and the storage of the Objective check

Type: build
Status: resolved
Blocked by: 50

## Question

Can the player choose a Connection and a prompt preset for the Objective check in Go, as in Rust `bb8e6d56`?

## Context

- **Rows of the [report](../assets/rust-catch-up.md):** B4 without the call, the second part of B5, and rule R16. Scenarios: `settings` 49 (new), `games` 55 (new), `browser_games` 7 to 10 and `prompt_presets` 17 (changed). Read the shared rules in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) first.
- **Sync:** `bb8e6d56`. **Size:** about 500 lines of production Go (inferred).
- **Why it comes before the call.** The call needs the new Role and preset kind in the storage. After this ticket the settings exist and nothing reads them, and [ticket 52](52-build-run-the-objective-check-in-the-job.md) adds the call. The sync also changes `objectives` 1, 2 and 8 to words that need the call: leave their tests, ticket 52 rewrites them. `objectives` 9, 10 and 11 get an entry in `internal/guardrails/skips.go` that names the missing call, and ticket 52 removes it.

## Plan

1. Sync, record the prompts, and record the Rust page of the `worlds` DOM parity test again. The preset count in `datafiles_test.go` goes from 8 to 9.
2. Read the new fields of `data/settings.json` in `modePresetsDTO` (`internal/adapters/datafiles/datafiles.go`). Go drops them in silence today.
3. The preset kind, the fifth preset of a Game and of a Mode default, the Connection slot and the Role. An empty slot falls back to the **Quantifier** slot. The other optional slots fall back to the Narrator slot. A settings form that leaves the field out keeps the stored value (`games` 55).
4. Copy the new text of `optionsFallbackSystemPrompt` (B5).
5. **Convert the database (migration 10).** SQLite cannot change a `CHECK`, so rebuild `presets` (its `kind`) and `llm_messages` (its `role` and `kind`), with their indexes. The SQL of a migration may hold only changes of the schema (S1 of `docs/storage-spec.md`), so the copy of the rows goes in the conversion function. Keep the ids: the newest record of a Role is found by its id. Give each Game and each Mode default the preset `objective_check_default`. Add the Agent `objective_check`, switched on, to the stored list of Agents: Go takes an Agent that is not in the list as switched off. Rust's migration 57 is the model: `ensure_objective_check_agent_config`.

## Main risk

The rebuild of two tables that hold data. Compare every row before and after.

**Corrected on 2026-12-24:** rule R16 of the report was wrong. Deleting a Connection that only the Objective check uses is allowed and empties the slot, as in Rust.

## Between two syncs

At `bb8e6d56` The PK Girl has neither the old nor the new keys of day 2. So Game 1 of the old database has no current Objective in this slice and in ticket 52. That is right for now. [Ticket 53](53-build-event-narrations-move-the-player-and-the-last-sync.md) brings the new keys.

## Done when

The done-when of a slice in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) holds, except the three skipped scenarios. The old database of [ticket 47](47-build-open-a-database-of-an-older-version.md) keeps its custom preset and its LLM messages, and shows the new Role in the settings.

## Answer

Yes. Done on 2026-12-24, merged into the Go branch `rust-catch-up` as `5a77ea5`. The full gate passed with 219 browser tests.

- **Proof:** the running Go program sends all 59 recorded requests byte for byte as Rust `bb8e6d56` does.
- **Old databases:** migration 10 (`convert_objective_check.go`) makes the tables of the presets and the LLM messages again and moves every row with its id. The reviewer killed the program 16 times during the conversion and limited the file size twice: each time the rows were the same, or the old version was intact. With 20,000 LLM messages of 60 KB (1.2 GB) it takes 20 s and needs about 1.2 GB of free disk space, once.
- **Differs from Rust:** a preset of the wrong kind is refused with 400 (Rust accepts it). An Agent list that cannot be read stays and is logged (Rust does not start).
- **For the player until ticket 52:** the settings page describes the Objective check, but no call is made yet.
