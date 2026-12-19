# Grilling: decide the Go-native design and test strategy

Type: grilling
Status: open
Blocked by: —

## Question

If Chronicler moves to Go, what does the Go version keep from today's design, and what does it do differently? The test for each choice is the Ideal Final Result: the best design with unlimited time (owner, 2026-12-19).

## Context

- **The owner's aim (2026-12-19):** do not rebuild the bad parts of today's design. Use the port to fix the friction points that the Rust repo built up, and to take up ideas that were held back because the repo had its own home-grown version.
- **The coordinator's proposal (2026-12-19, not decided):** redesign the inside freely during the port, including the package layout, the busy state, storage, the guardrails and the whole test strategy. Keep what the player sees fixed during the port: the prompts, the screens, the dashboard protocol and the game rules. The specs and the byte-for-byte prompt check are how we know the port is correct. Each change the player would see is its own decision, before or after the port of its area.
- **Decisions for the owner:**
  1. The proposal above, or another split.
  2. For each group of friction points that a port would carry over ([ticket 05](05-research-the-friction-points-of-todays-design.md)): redesign, keep, or defer.
  3. For each mechanism of the Rust era, keep, replace with a standard Go tool, or drop: `build.py`, the build and browser slots, the `syn` guardrails, arch-lint, the custom HTTP test helpers, `docs/specs/` with spec coverage, the TLA+ model of `verify-gate`, playwright-rs, `cargo-mutants`, and `proptest`. Include the Go answers to [AgNesse and Tear](../../agnesse-and-tear/map.md): Tear has no Go support, so the candidates are `testing/synctest`, `rapid` and `porcupine`. Use [ticket 06](06-task-measure-go-linters-and-mutation-testing-on-the-slice.md) for the cost of the linters and gremlins.
  4. Whether to run a clean-room design again, as in [turn-state-model](../../../_closed/turn-state-model/map.md) tickets 15 to 25: a spec without code, blind designs from several models, and a judge. If yes, decide its scope: the whole application, or only the areas where the friction points gather.
- The answer feeds [the decision whether to port](04-grilling-decide-whether-to-port-to-go.md) and the port plan.
