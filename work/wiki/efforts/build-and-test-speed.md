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

- [Issue 53](../../issues/closed/53-measure-build-memory-before-reshaping-the-build-slot.md): measured on 2026-12-06: test runs need little memory and could leave the build slot; a second slot or mold would not make builds faster on 3 CPUs. The owner then chose issues [54](../../issues/in-progress/54-test-runs-leave-the-build-slot.md) (test runs leave the slot), [55](../../issues/in-progress/55-the-build-slot-serves-its-waiters-in-order.md) (the slot serves waiters in order) and [56](../../issues/closed/56-run-fewer-tests-per-mutant.md) (fewer tests per mutant). The out-of-memory kills came from pi instances left open, a cause solved the same day (owner).
- [Issue 55](../../issues/in-progress/55-the-build-slot-serves-its-waiters-in-order.md): on 2026-12-06 the build slot began to serve its waiters in the order in which they asked (`25bc9928`). Each waiter holds a ticket with a flock in the slot's line (`scripts/build_slot_line.py`), so a mutation run that asks again after each mutant goes behind a build that already waits.

Related: [retro-issue-bucket ticket 129](../../wayfinder-maps/retro-issue-bucket/issues/129-build-slot-has-no-order.md), the build slot has no order.
