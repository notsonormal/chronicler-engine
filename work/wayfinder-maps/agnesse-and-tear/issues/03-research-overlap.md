# Research: where AgNesse and Tear overlap, with each other and with this repo

Type: research (AFK)
Status: resolved
Blocked by: 01, 02

## Question

Do AgNesse and Tear cover any of the same ground? Together, which layer of Chronicler's tests would each serve, and does any candidate use of one make a use of the other unnecessary?

## Context

- [Research: what AgNesse is](01-research-agnesse.md) and its pack `../assets/research-agnesse.md`.
- [Research: what Tear is](02-research-tear.md) and its pack `../assets/research-tear.md`.
- `tests/STRATEGY.md` for the test layers.

## Output

A short section in `assets/research-overlap.md`: one table of the candidate uses from 01 and 02 against the test layers and existing work, the overlaps, and a recommended order for the owner's decisions. Gist under `## Answer`.

## Answer

Pack: [assets/research-overlap.md](../assets/research-overlap.md). Read at Chronicler `8d8edccd`, `agnesse@091a89c`, `tear@0ec1fd4`. Nine candidate uses, four pack questions from 01 and five from 02.

- **The two model layers are not the same idea (known).** They share the input shape, generated action sequences over a small state, and shrinking; they differ in the oracle. AgNesse's `sequence` writes a **reference model** in the table. Its `threads` row adds a prefix, one branch per lane, and a **serial-order search** over the returns (bound 4096 states). Tear's Layer 1 has **no reference model** ("never a shadow model"), starts a round of actions together, and **refuses the serial-order search on purpose** (`mbt/concurrency.mdx:89`, "weaker"). Tear's Layer 2 has no sequences at all. AgNesse's table runs inside a JVM wiki; Tear's model test is a host binary over its own protocol.
- **`proptest-state-machine` 0.9.0 covers the sequential half of both and neither concurrent half (known).** It is a `Sequential` strategy over a `ReferenceStateMachine`, and its own text says a concurrent strategy is only planned. So it is the direct substitute for AgNesse's `sequence` without `threads`, and not for the `threads` row, Tear's rounds, its replay tokens or its process-level determinism.
- **No candidate adds a test tier (inferred).** Unit is covered by `proptest` in 7 files, tier 1 by `tests/http/races.rs` (11 tests with `ModelHold` and `Barrier`), tiers 2 and 3 by Playwright, and the design by `VerifyGate.tla`. Each candidate has to earn its place by finding a bug the existing representative misses.
- **One use does make another unnecessary.** A3 and T1 are one property-layer decision (`proptest` is already there; pack 01 calls its own version empty). A4, T2 and T3 are one decision about a code-level sequence test on the gate's hold seam, whatever the tool. A1, A2 and T3 share one missing prerequisite, an HTTP fake LLM, so they close together. A5 (a guide the suite proves) and T4 (a browser host) stand alone.
- **The nine owner questions fold into six decisions.** AgNesse Q1, Q2 and Q3 are one build-cost question (a JVM, a Slim server, an HTTP fake LLM). AgNesse Q4 is not a question but two decisions of different cost, so it splits into the guide and the `threads` shape. Tear Q3 and Q4 are one question about the gate's sequence test. Tear Q1 (a dependency outside crates.io), Q2 (a second test runner) and Q5 (replacing `proptest`) stay separate.
- **Recommended order.** The gate's sequence test first, because a "no" closes three candidate uses and 5 of the 9 questions; then the executable-spec family; then the guide, which is independent; then the build policy (a dependency outside crates.io, then `tear-pbt`, then a second test runner), which matters only if an earlier answer is "yes".
