# Wiki index

The one wiki of this repo. Each page is listed here with a link and a one-line summary, grouped by category.

## Efforts

- [Long-term memory map run](long-term-memory-map-run.md): the dated log of the chief-of-staff session that works through the map Long-term memory and state.

- [Uncle Bob quality tools map run](unclebob-quality-tools-map-run.md): the dated log of the sessions that work through the map Uncle Bob quality tools in build.py.

## Decisions

- [The pi-note sources of `mrn-context`](pi-note-sources.md): the model and build-log notes stay; the Anthropic usage note left on 2026-11-22, because `rate-limit-wait` holds the 5h wall and the 7d wall never fired.

- [The delegate queue counts five per provider](delegate-queue-per-provider.md): on 2026-11-28 the limit became five running delegates per provider, counted over the job folders of every pi process.

- [Build output, worktrees and databases outside the checkout](build-output-outside-the-checkout.md): on 2026-11-29 worktrees moved to `/workspace/worktrees/`, named target dirs gave way to a `--db` flag, and the build output left the checkout.

- [The compaction method: pi-blackhole kept after a three-way trial](compaction-method-pi-blackhole.md): on 2026-12-03 an offline trial on 10 real compactions scored blackhole 71%, pi's default 53% and pi-vcc 28%, so blackhole stayed.

- [The integration test roots stay separate binaries](integration-test-roots-stay-separate.md): on 2026-11-29 a merge measured 2.2 s faster on the full test build and 0.8 s slower on the narrow loop, so it did not happen.

## Practices

- [The Node tests beside the pi extensions run in the gate](pi-extension-tests-in-the-gate.md): `python build.py pi-tests` runs `node --test` over `.pi/extensions/*/*.test.ts`, in the gate since 2026-11-22.

## Recurring problems

- [Tools in work records after the move](work-record-tools-after-the-move.md): a script or a command in a map asset names a path from before the move to `work/`.

- [The cost of the guardrails step](guardrail-step-cost.md): why the guardrails step took 25–35 s (repeated `syn` parsing), and how issues 44 and 45 brought it to about 13 s and into `clippy`.
