# Effort: build and test speed

Goal: the build, lint and test steps of `python build.py` stay quick, and parallel agents do not get in each other's way.

## Where the work lives

Closed issues, each with its outcome:

- [Issue 31](../../issues/closed/31-chore-python-tests-take-the-machine-wide-build-slot.md): the Python tests took the machine-wide build slot.
- [Issue 32](../../issues/closed/32-chore-the-slowest-integration-tests-read-the-story-again-for-each-message.md): the two slowest integration tests read the whole story again for each Message.
- [Issue 35](../../issues/closed/35-bug-build-py-stalls-on-a-large-untracked-folder.md): `build.py` stalled on a large untracked folder before it wrote its log.
- [Issue 36](../../issues/closed/36-chore-merge-the-integration-test-roots-into-one-binary.md): the integration test roots stay separate binaries. On 2026-11-29 a merge measured 2.2 s faster on the full test build and 0.8 s slower on the narrow loop ([measurements](../../issues/assets/issue-36-measurements/report.md)). Look again if the machine gets fewer CPUs or the test roots grow a lot.
- [Issue 44](../../issues/closed/44-task-guardrail-value-audit.md), [45](../../issues/closed/45-task-apply-the-guardrail-value-audit.md), [46](../../issues/closed/46-task-no-file-header-in-unit-test-files.md) and [47](../../issues/closed/47-task-arch-lint-searches-only-src.md): the guardrail value audit and its build. On 2026-11-29 the guardrails step fell from 25–35 s to about 11 s and moved into `clippy`.
- [Issue 48](../../issues/closed/48-task-build-output-and-worktrees-outside-the-checkout.md): on 2026-11-29 worktrees moved to `/workspace/worktrees/`, named target dirs gave way to a `--db` flag, and the build output left the checkout.

Open issues:

- [Issue 37](../../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md): run only the tests that a change can reach.
- [Issue 43](../../issues/pending/43-chore-named-target-folders-in-the-main-checkout-are-never-pruned.md): named target folders in the main checkout are never pruned.

Closed issues:

- [Issue 68](../../issues/closed/68-browser-test-runs-take-their-own-slot.md): browser test runs take their own machine-wide slot, with 1 run by default, room for N, and the 1800 s wait limit (owner, 2026-12-08). Closed on 2026-12-08 (branch `browser-slot`). `scripts/machine_slot.py` replaced `scripts/build_slot.py` and holds both named slots, `build` and `browser`, and `scripts/machine_slot_line.py` replaced `scripts/build_slot_line.py`. `build.py` lists the tests of a run to decide whether it executes the browser binary. `python scripts/machine_slot.py --status` reports both slots. On 2026-12-08 the proof runs measured one browser run alone at 150 s, and two runs at once (capacity 2) at 290 s each, so a second concurrent run gave no gain on 3 CPUs.
- [Issue 53](../../issues/closed/53-measure-build-memory-before-reshaping-the-build-slot.md): measured on 2026-12-06: test runs need little memory and could leave the build slot; a second slot or mold would not make builds faster on 3 CPUs. The owner then chose issues [54](../../issues/closed/54-test-runs-leave-the-build-slot.md) (test runs leave the slot), [55](../../issues/closed/55-the-build-slot-serves-its-waiters-in-order.md) (the slot serves waiters in order) and [56](../../issues/closed/56-run-fewer-tests-per-mutant.md) (fewer tests per mutant). The out-of-memory kills came from pi instances left open, a cause solved the same day (owner).
- [Issue 55](../../issues/closed/55-the-build-slot-serves-its-waiters-in-order.md): on 2026-12-06 the build slot began to serve its waiters in the order in which they asked (`25bc9928`). Each waiter holds a ticket with a flock in the slot's line (`scripts/build_slot_line.py`, now `scripts/machine_slot_line.py`), so a mutation run that asks again after each mutant goes behind a build that already waits.

On 2026-12-07 a host load investigation found that browser test runs were never measured when issue 54 moved test runs out of the slot. The container sat at its 8 GiB cap, and the owner proposed a separate browser slot, which became issue 68: [Host load investigation, 2026-12-07](../host-load-2026-12-07.md).

On 2026-12-13 at `chronicler-engine@1ba2812b`, the [integration and browser test review](../test-suite-review-2026-12-13.md) measured full-gate runs at 373–376 s (up from 268–283 s on 2026-12-06): `browser` took 200–228 s (49 Chromium launches: 18 Tier-3 at 5.7 s avg + 31 Tier-2 runners at 2.66 s launch overhead + 236 checks at 1.75 s avg), `integration` took 21–30 s uncontended (78 s alongside concurrent Chromium; 191 s cold compile), and `py-tests` took 31.5–69.0 s. It also found that `build.py` compiled all 9 test binaries on single-tier `integration` / `browser` runs and released the `build` slot between `clippy` and `guardrails`. On 2026-12-13 the owner charted the build-included map [Lean and fast integration and browser tests](../../wayfinder-maps/test-suite-lean/map.md) to act on these findings (absorbing issues 20 and 49; leaving issue 37 separate).

Related: [retro-issue-bucket ticket 129](../../wayfinder-maps/retro-issue-bucket/issues/129-build-slot-has-no-order.md), the build slot had no order (resolved by issue 55).
