# Build: Settings, providers and LLM messages (S4)

Type: build
Status: resolved
Blocked by: 04, 06

## Question

Does the Go version do what slice S4 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S4. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **Checkpoint:** after this slice, run the measurement of section 4.4 against the 75 % stop number of section 4.2.

## Done when

The done-when of block S4 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Merged into Go `main` at `a252fda` on 2026-12-20.

- **Shared-file sync:** `sync_shared.py --check` confirmed 0 shared files changed since `0ca44729`.
- **Implementation highlights:**
  - Ported Settings Service (`internal/application/settings/service.go`), Connection Test Service (`test_service.go`), LLM Messages query/filter/detail & 1,000-row retention (`internal/application/calls/messages.go`), D2 `LLMMessage(ctx, id)` across `sqlite/ledger` and `memstore` (`docs/storage-spec.md` S30), and `.env` discovery/parsing (`internal/bootstrap/dotenv.go`, proved on Linux + unit tests for Windows drive/UNC/exe-dir path rules).
  - Achieved full HTTP wire parity in `internal/adapters/llm/` for OpenRouter (`provider.order`, `provider.allow_fallbacks`, `reasoning_effort`, UUIDv5 `session_id`, `HTTP-Referer`, `X-Title`), OpenCode Go (`x-opencode-session`), and Ollama (default 8,192 context window, no `Authorization`), with pooled `*http.Client` + 20 s `DialContext` connect timeout, 16 MiB `gzip`/`deflate` response cap, `SetEscapeHTML(false)`, and byte-for-byte replay of Rust `narration.request.json` and `quantifier.request.json` fixtures.
  - Moved active model workarounds (`single_user_message`, `CleanAnswer` `</br>` & leading-space trim) into `internal/adapters/llm/workarounds.go`, dropped stale Gemma thinking markers (matching Rust `9ad8dbc8`), and added the workaround-evidence rule to Go `CODING_STANDARDS.md`.
  - Wired all 12 Settings & LLM Messages HTTP routes (`ScopeGlobal` with 405/415 enforcement), `settings` and `llm-messages` screen parts/templates, and 100-run `rapid` Settings mutation sequence tests (`TestSettingsMutationSequencesRapid`).
- **Scenarios covered and skipped (281 server + 30 browser = 311 / 843 tagged; +74 over S6):**
  - `docs/specs/settings.md`: **48 / 48** covered (0 skipped).
  - `docs/specs/llm_messages.md`: **13 / 13** covered (0 skipped; partial notes in `docs/fit-notes.md` §3 for later-slice delete/reset/event/memory/rewrite/lorebook rows).
  - `docs/specs/failure_display.md`: **28 / 29** covered (+1: Scenario 4; Scenarios 2, 8, 21, 23, 28 upgraded to assert live Settings role rows; only Scenario 29 Triggers remains).
  - `docs/specs/screen.md`: **25 / 29** covered (+4: Scenarios 16, 18, 25, 29; only 13, 19, 22, 26 remain).
  - `docs/specs/changes.md`: **7 / 8** covered (+1: Scenario 5; only Scenario 6 Autoplay remains).
  - `docs/specs/browser_settings.md`: **5 / 5** covered (`tests/browser/settings.spec.ts`).
  - `docs/specs/browser_llm_messages.md`: **2 / 2** covered (`tests/browser/llm_messages.spec.ts`). Both browser specs passed 21/21 under `--repeat-each=3`.
- **Go lines and binaries vs guess:** Real production + guardrails `21,801` (+2,385 vs `19,416` after S6; vs +710 guess, covering full `application/settings`, `calls/messages`, `views/{settings,llm_messages}`, `server/{settings,llm_messages}`, `adapters/llm`, `bootstrap/dotenv`, and `domain/settings`). `internal/testkit/*`: `14,212` (+69). Tests: `20,377` (+4,072). Test binaries: **48** (+2); SQLite-linked test binaries: **3** (down from 4 after moving `dotenv` tests into `bootstrap`). `sqlite/catalog` unchanged at 1,967/2,000 prod lines.
- **Full gate (`./scripts/gate.sh`):** **120 s** (drift 1 s, public_check 3 s, gofmt/vet 0 s, golangci-lint 2 s, `go test -race` ~40 s, SQLite rapid 2 s, trace validation ~37 s, 30/30 Playwright browser tests 35 s).
- **Group (i) tickets read and dispositions:**
  - `pending 101` (Ollama window): Kept Rust's current 8,192 default context window and OpenAI-compatible endpoint pending the owner's A/B/C/D decision; note added on the Rust ticket.
  - `retro 232` (workaround cites recorded answer): Closed for Go via `CODING_STANDARDS.md` rule + recorded-answer citations in `internal/adapters/llm/workarounds.go` + removal of stale Gemma markers; note added on the Rust ticket.
  - `fable-audit 06` (Group A item 2): Pooled HTTP client + 20 s connect timeout implemented in Go; kept single-attempt Narrator calls matching Rust and `docs/specs/failure_display.md` (recorded in Go `docs/fit-notes.md` §5 and noted on the Rust ticket).
  - `fable-audit 02` (Group A item 2 — text-check 400): Closed for Go `POST /settings/text-check` (refuses empty/invalid `check_mode` with HTTP 400).
- **New `docs/fit-notes.md` rows:** Documented single-attempt Narrator parity alongside the shared pooled HTTP client (§5) and partial `llm_messages` 6/7/9/12/13 (§3).
- **Checkpoint 2:** Run immediately after `a252fda`.
