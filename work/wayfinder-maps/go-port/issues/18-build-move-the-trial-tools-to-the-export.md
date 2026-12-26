# Build: the trial and eval tools read a Game through the export (T)

Type: build
Status: resolved
Blocked by: 03, 11

## Answer

Done on 2026-12-21 (**known**).

- **Go repo (`T.1`):** merged into `/workspace/chronicler-engine-go` `main` at **`50dba79`** (`Merge T.1: Read-only chronicler export CLI over ExportGame`, `+285` real prod lines vs `150` guess; 35 test binaries, 4 SQLite-linked incl. `cmd/chronicler`; full `./scripts/gate.sh` passed in **387 s**, 178/178 Playwright green). Implements `chronicler export --db <path> (--game <id|active> | --list-games) [--data <dir>] [--out <path>]` over D2 `ExportGame` using read-only `sqlite.OpenReadOnly` (`mode=ro`, `query_only(1)`, `immutable=1` when no WAL/SHM/journal sidecar exists so `chmod 0444` closed DBs never create sidecars; zero `.lock`; zero secrets/API keys).
- **Rust repo (`T.2`, held on pushed branch per owner Decision 4A):** pushed to **`origin/go-port/18-trial-export`** at **`e44ca7d4`** (initial `18012fad` + review-fix pass `e44ca7d4` adding `GoExportSource.opening_message_id`, wrapping `detect_db_kind` `sqlite3.connect` in `ExportError`, enforcing `conn_api_key` + `conn_model` presence in `parse_connection_edit_form`, normalizing `RFC3339Nano` timestamps for sorting, and hardening `GoIntegrationTests`). Adds `scripts/game_export.py` and dual-mode Go+Rust support across `scripts/trial.py` (`run`, `resume`, `rebuild`, `compare`), `scripts/blind_playtest.py`, `scripts/eval/case_builders.py`, and `scripts/eval/loop.py` using `chronicler export` and Settings HTTP routes (`GET /fragment/connections/{id}/edit` + `POST /connections/{id}/edit`) with zero SQLite writes to the Go DB.
- **Verification:** `scripts/tests/test_game_export.py` **15 / 15 passed** (incl. live Go server integration & poisoned `sqlite3.connect` proof); full `scripts/tests` suite **1,605 / 1,605 passed**. Shared-mock Rust-vs-Go equivalence verified: `summary.json`, 4/4 `calls/*.md`, `build_from_pack`, `build_from_calls`, and `build_pack_scoring_inputs` match cleanly (`pack.md` differs by 2 history-count lines only because Go commits Input+Narration atomically after the call).
- **Carryover for S15:** Re-verify live `trial.py run` and `trial.py resume` against the Go server once S12 (`15`) lands `POST /autoplay`, and decide when to merge `origin/go-port/18-trial-export` into Rust `main`.
- **Scenarios:** 0 spec scenarios (tooling slice); no `docs/fit-notes.md` rows added; no group (i) tickets.

## Question

Does the Go version do what slice T of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block T. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The tools in this repo (`scripts/trial.py`, `scripts/blind_playtest.py`, `scripts/eval/`) read a Game through `chronicler export` instead of the Rust tables.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- The Python changes are in this repo. Before the switch, the tools must still work against the Rust server too, because the owner plays and trials on Rust until then.

## Done when

The done-when of block T and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
