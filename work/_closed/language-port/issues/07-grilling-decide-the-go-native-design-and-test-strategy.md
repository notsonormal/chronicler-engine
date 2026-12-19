# Grilling: decide the Go-native design and test strategy

Type: grilling
Status: resolved
Blocked by: —

## Question

If Chronicler moves to Go, what does the Go version keep from today's design, and what does it do differently? The test for each choice is the Ideal Final Result: the best design with unlimited time (owner, 2026-12-19).

## Context

- **The owner's aim (2026-12-19):** do not rebuild the bad parts of today's design. Use the port to fix the friction points that the Rust repo built up, and to take up ideas that were held back because the repo had its own home-grown version.
- **The coordinator's proposal (2026-12-19, not decided):** redesign the inside freely during the port, including the package layout, the busy state, storage, the guardrails and the whole test strategy. Keep what the player sees fixed during the port: the prompts, the screens, the dashboard protocol and the game rules. The specs and the byte-for-byte prompt check are how we know the port is correct. Each change the player would see is its own decision, before or after the port of its area.
- **Decisions for the owner:**
  1. The proposal above, or another split.
  2. For each group of friction points that a port would carry over ([ticket 05](05-research-the-friction-points-of-todays-design.md)): redesign, keep, or defer.
  3. For each mechanism of the Rust era, keep, replace with a standard Go tool, or drop: `build.py`, the build and browser slots, the `syn` guardrails, arch-lint, the custom HTTP test helpers, `docs/specs/` with spec coverage, the TLA+ model of `verify-gate`, playwright-rs, `cargo-mutants`, and `proptest`. Include the Go answers to [AgNesse and Tear](../../../wayfinder-maps/agnesse-and-tear/map.md): Tear has no Go support, so the candidates are `testing/synctest`, `rapid` and `porcupine`. Use [ticket 06](06-task-measure-go-linters-and-mutation-testing-on-the-slice.md) for the cost of the linters and gremlins.
  4. Whether to run a clean-room design again, as in [turn-state-model](../../../_closed/turn-state-model/map.md) tickets 15 to 25: a spec without code, blind designs from several models, and a judge. If yes, decide its scope: the whole application, or only the areas where the friction points gather.
- The answer feeds [the decision whether to port](04-grilling-decide-whether-to-port-to-go.md) and the port plan.

## Answer

Decided by the owner on 2026-12-19, in two `/lplan` rounds. The friction themes keep the dispositions of [the friction summary](../assets/friction/summary.md), except where a decision below replaces them.

**What changes during the port**

1. **The inside is redesigned freely, and what the player sees stays fixed.** The inside covers the package layout, the busy state, storage, the tests and the guardrails. What the player sees stays fixed during the port: the prompts (byte for byte), the screens, the dashboard JS and its protocol, and the game rules. The first project after the port is server-pushed updates with streaming of the Narration, and two Games in two tabs. The Go code leaves room for them now: the Game id in each route, and a place for draft text in the busy state.
2. **A clean-room design runs for two areas only:** (a) the Job, the busy state and the failure messages, including Autoplay and Draft; (b) the storage shape. It uses the method of [turn-state-model](../../../_closed/turn-state-model/map.md) tickets 15 to 25: a spec without code, blind designs from two or three models, and a blind judge.
3. **The Go version does not open Rust save databases.** Storage is redesigned freely. The shipped Worlds and presets are read-only resources, and the person's edits are stored as copies. A database is built from an empty one by fixed migration steps that never change once shipped. The stored structs are separate from the domain types. A one-time export of chosen saves is built only if the owner asks.

**Tests and models**

4. **The test strategy takes Tear's ideas without Tear.**
   - `rapid` state-machine tests run generated sequences of actions against the application layer, with the in-memory store and the scripted model, and shrink a failure to the shortest sequence.
   - `testing/synctest` runs the checks when every goroutine is blocked, on a virtual clock.
   - `rapid` property tests cover the pure rules, first the gaps that mutation testing found (prompt assembly, the history cut, the token budget, the image paths).
   - Each spec scenario is covered at least once, or skipped with a written reason. The "exactly one test for each scenario" rule ends. The specs and the tags stay.
   - Scenario tests run on the in-memory store in a few test binaries. One shared suite proves that the in-memory store and SQLite behave the same. Prompt tests compare bytes.
   - Browser tests are TypeScript Playwright against the real binary, on Playwright's virtual clock. The scripted mock model is only in the test build.
   - Each check is named after its spec scenario. `gremlins` on the changed packages shows that each check can fail. It runs on request and is never a gate.
   - Go cannot control the order of its goroutines (Tear's R3). The lock for each Game, `-race` and trace validation (10) cover that gap.
5. **Models are written in the words of the specs, with no code inside them.** The states are what a spec scenario can observe, and the actions are what a person or the model does. Each rule names the spec scenario it checks. A model holds no function names, no hashes and no assumptions about the code, so a refactor that keeps behaviour never touches it.
10. **Trace validation ties the code to each model.** The Go busy state reports each step to an observer that exists only in tests, in spec words, under the lock of its Game. Each test that runs the busy state writes the log of its steps: the scenario tests and the generated sequences. TLC checks that each log is a run that the model allows, and a log that the model does not allow fails the check. The check runs in the full gate, and when a change can reach the busy-state packages. It does not run in the edit loop. The precedent is etcd Raft in Go ([etcd-io/raft#113](https://github.com/etcd-io/raft/pull/113), merged 2024-04-18). Tests generated from a model are a later option, using the same observer.
11. **Models cover the areas where steps can happen in parallel, in this order:** the Job and the busy state (including Autoplay, Draft and the Options that arrive after Send is free); the screen sync between the browser and the server; the life of a Game (create, switch, delete, reset). Pure rules get property tests instead.
12. **The clean-room spec of the Job and the busy state is this model plus the spec scenarios.** TLC checks the model first, to find gaps in the specs. Then the blind designs are judged by whether their code passes trace validation, not only by reading them.

**Tools and the repo**

6. **Static checks.** `golangci-lint` with the recommended set of [ticket 06](06-task-measure-go-linters-and-mutation-testing-on-the-slice.md) runs on the edited package in the edit loop and on everything in the full gate. Every kind and state is a closed type that the `exhaustive` linter checks. JSON and storage rows are decoded in one place. The slice's own guardrails stay: imports and layers, the package size budget and test hygiene. `nilaway` is dropped, and the Rust `syn` rules are not rebuilt.
7. **The text check (Harper) stays, behind one port.** A spike before the port decision compares the `harper-ls` binary that Harper ships, run as a helper process, with `harper.js` in the browser: [ticket 08](08-prototype-run-harper-from-go.md). The pop-up before sending stays the same.
8. **The tools of the Rust era:**

   | Rust-era tool | In Go |
   |---|---|
   | `build.py` | Dropped. `go test`, `golangci-lint` and one short script |
   | Build slot, target seeding, sccache | Dropped |
   | Browser slot | Kept, with its script moved into the Go repo |
   | `syn` guardrails, arch-lint | Replaced (6) |
   | Custom HTTP test helpers, stub server | Dropped. `net/http/httptest` against the real handlers |
   | playwright-rs | Replaced by TypeScript Playwright |
   | `cargo-mutants` | Replaced by `gremlins`, on request, never a gate |
   | `proptest` | Replaced by `rapid` (4) |
   | TLA+ model of `verify-gate` | Rewritten in spec words and tied by trace validation (5, 10) |
   | `docs/specs/` and spec coverage | Kept, with the rule of 4 |
   | Python eval harness | Kept unchanged |
   | Tear, AgNesse | Not used. Their ideas come through `rapid`, `synctest` and Playwright (4) |

9. **The Go repo starts small:** a short `AGENTS.md`, `VISION.md`, `CONTEXT.md`, the specs and `docs/design.md`. Work records, audits and skills stay in this repo as the archive, and the issue tracker of the port stays here until the port is done. A rule or a skill is added to the Go repo only after a measured miss.

**Rejected:** a straight port with a cleanup later; changing what the player sees during the port; a clean-room design of the whole application; reading Rust databases; keeping "exactly one test for each scenario"; a model written from the code with function hashes; an agent keeping the model in line with no mechanical tie; `nilaway`; porting the `syn` rules; Tear as a dependency.
