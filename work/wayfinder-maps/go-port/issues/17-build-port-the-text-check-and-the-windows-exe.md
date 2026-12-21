# Build: the text check with harper-ls, and the Windows .exe (S14)

Type: build
Status: resolved
Blocked by: 06

## Answer

Done on 2026-12-21 (**known**). Merged into `/workspace/chronicler-engine-go` `main` at **`a54426d`** (`Merge S14: Supervised harper-ls 3.4.0 text check and Linux/Windows release packaging`).

- **Scenarios covered (+6 -> 649 / 843 tagged: 469 server + 180 browser):**
  - `docs/specs/actions.md` Scenarios **36, 37, 38, 39, 40, 43** (`internal/scenarios/actions_textcheck_test.go`, plus tightened #41/#42 in `actions_test.go`), all passing against the real pinned `harper-ls` 3.4.0 binary (`actions.md` is now 100% covered with 0 skips).
- **Supervised `harper-ls` 3.4.0 & `ActionCheck`:**
  - `internal/application/ports/textcheck.go`, `internal/application/textcheck/service.go`, `internal/adapters/textcheck/harper/{checker.go,lsp.go,helpers.go,rules.json}`, `internal/adapters/http/render/templates/text_check_preview.html`, and `POST /action/check` in `internal/adapters/http/server/action.go`.
  - Binary lookup order: explicit override (no fallback) -> `<exeDir>/harper-ls[.exe]` -> `PATH`; non-fatal startup warm-up in `bootstrap.Run`; isolated temp dirs (`HOME`/`XDG_*`/`USERPROFILE`/`APPDATA`/`LOCALAPPDATA`); one document URI per mode; UTF-16 span conversion; overlapping-span protection; crash detection with single automatic restart; `rapid` sequence test (100 runs); helper failure returns 500 `httpkit.Fragment` with `X-Revision` and `Ledger.WriteRejected(500)`.
- **Windows `.exe` & `scripts/release.sh`:**
  - Added `scripts/release.sh` with pinned SHA-256 checksums for `harper-ls` `v3.4.0` Linux (`d80ca6f9...`) and Windows (`07b1eed5...`), verifying hashes on `.part` files before caching or unpacking, cross-compiling `GOOS=windows GOARCH=amd64 CGO_ENABLED=0` `chronicler.exe`, and bundling `data/` beside each binary.
  - Added `internal/adapters/storage/sqlite/lock_windows.go` (`LockFileEx` / `UnlockFileEx` via `kernel32.dll`), fixing `GOOS=windows GOARCH=amd64 go build ./...` and `go vet ./...` (0 errors, 0 `golangci-lint` issues).
  - Verified PE32+ x86-64 headers for both `chronicler.exe` and `harper-ls.exe` (`objdump -f` + PE header check) and proved packaged Linux bundle finds `<exeDir>/harper-ls` with `PATH="/usr/bin:/bin"`, serves `GET /`, and renders `.text-check-preview` with `walk to the castle`.
- **Fit notes & group (i) tickets:**
  - Updated `docs/fit-notes.md` (removed obsolete `actions 41, 42` notes; added `harper-ls` 3.4.0 backtick wording note). No group (i) tickets.
- **Size, test binaries & gate:**
  - Real Go production lines (excl. `internal/testkit/`): **30,091** (`+1,266` for S14 incl. LSP supervisor, 989-rule config, Windows lock, and `ActionCheck`, vs `90 + supervisor` guess).
  - Test binaries: **38** total, **4** SQLite-linked.
  - Full `./scripts/gate.sh`: **489 s** (180/180 Playwright passed, 0 lint issues, TLC 0 errors, `public_check: no finding`).

## Question

Does the Go version do what slice S14 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S14. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** `harper-ls` 3.4.0 as a helper process, and the release script for Linux and Windows (section 6.4).
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S14 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
