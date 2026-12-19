# Prototype: run the Harper text check from Go

Type: prototype
Status: claimed
Blocked by: —

## Question

Which way of running Harper gives the Go version the same text check as the Rust version, before a Send: the `harper-ls` binary as a helper process of the Go server, or `harper.js` in the browser?

## Context

- **Why it matters (owner, 2026-12-19).** The owner has dyslexia and relies on the pop-up that the text check shows before a Send. Browser underlines are not enough (friction summary, entry 04-F36). The Go version cannot become the owner's daily build without the text check. So this spike runs before [the decision whether to port](04-grilling-decide-whether-to-port-to-go.md). The pop-up the player sees stays the same ([ticket 07](07-grilling-decide-the-go-native-design-and-test-strategy.md), decision 7).
- **The Rust version (known, this repo).** `harper-core` 0.25.0 (`Cargo.toml`), wrapped in `src/adapters/driven/text_check/harper_text_checker.rs` and `src/adapters/driven/utils/harper.rs` (200 lines together). `POST /action/check` runs it. The specs that pin it: `actions.md` (for example scenario 36, slash commands skip the check), `screen.md`, `settings.md` (the text check modes), and the browser specs `browser_dashboard.md`, `browser_screen.md`, `browser_settings.md` and `browser_autoplay.md`.
- **What Harper ships (known, [the v3.4.0 release](https://github.com/Automattic/harper/releases/tag/v3.4.0), 2026-12-08).** `harper-ls` and `harper-cli` for x86_64 Linux, Windows and macOS, about 16 MB each, and `harper.js` for the browser. The Rust version uses a much older `harper-core` (0.25.0), so the suggestions may differ.
- **The Go slice** (`/workspace/chronicler-engine-go`) passes every Action through `/action/check` with no check, because `data/settings.json` sets the text check to Disabled.

## Done when

- Both ways run the same inputs: at least the spec scenarios of the text check, plus 20 Actions with typical dyslexic errors. The coordinator writes these Actions down before running either way.
- For each way, the result records: the suggestions against those of `harper-core` 0.25.0 in the Rust server for the same inputs; the time per check; the memory; the start time; what ships beside the Go binary on Linux and Windows; and what changes in the dashboard JS or in the `/action/check` protocol.
- A recommendation, labelled as one, for the owner to accept in ticket 04.
- The spike stays in git-ignored folders of the Go repo or in `tmp/`. It changes no tracked file of either repo.
