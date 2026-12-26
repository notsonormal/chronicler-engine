# The long comparison Game can compare two versions of the Go program

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can the long Game that compared Rust with Go also compare Go `main` with a Go branch, so that it still finds faults when the Rust version is gone?

## Context

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`, comparison session `01a2ab6e-27f2`.

- **known** `compare_game.py` (`work/wayfinder-maps/go-port/assets/record-prompts/`) plays 75 steps in two programs at once, with the same prepared model answers. It compares each model request, the stored state and the screen parts.
- **known** It found two faults that eight slice reviews, four reviews of the whole branch and a green gate had missed. After a Retry of the opening, the Quantifier read the last Scenario of the World (fixed in Go `8b7129d`). The portraits in the sidebar changed places between turns. The first fault was older than the catch-up.
- **known** The script takes one Go commit and one Rust commit. The name `"rust"` also selects the table and column names and the way to start the program (`Side`, `stored_records`).
- **known** Two open tickets promise that nothing a player sees changes: [the Game rules run once per turn](../../go-port/issues/58-build-the-game-rules-run-once-per-turn.md) and [HTTP does not import the driven ports](../../go-port/issues/57-build-http-does-not-import-the-driven-ports.md). The first one names this Game as its check.
- **known** [Retire the migration-only checks](../../go-port/issues/31-build-retire-migration-only-checks.md) removes what compares with Rust. It must keep this script.
- **known** The Game does not cover Novel mode, Stop, timeouts, a failed memory writer, edits of a World or a preset, or the page scripts.

## Done when

1. `compare_game.py --base <go commit> --go-commit <go commit>` plays the Game in two builds of the Go program. The Rust side still works until ticket 31 removes it.
2. Go `main` against itself gives no difference. `--prove` still shows that a planted difference turns the run red.
3. Go `8b7129d` against its parent `c8241b2` reports the Quantifier request of the opening Retry.
4. The README of the script says when to run it: before the merge of a change that promises the same behaviour, or that touches the Job, the prompts or the stored state.
