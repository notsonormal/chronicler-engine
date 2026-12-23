# A Go gate that is stopped with SIGTERM leaves its steps running

Source: [ticket 15](../../wayfinder-maps/go-gate-speed/issues/15-task-run-gate-steps-at-the-same-time.md) of the `go-gate-speed` map (2026-12-22).

## The defect

- **Known:** a SIGTERM that is sent only to the process of `scripts/gate.sh` in the Go repo ends the slot holder `scripts/gate_slot.py`. The gate's shell and its `go test` run on, without the gate slot. Another gate can then start beside them.
- **Inferred:** Ctrl-C is not affected, because it reaches the whole process group.

Evidence: `~/.local/share/chronicler-evidence/go-gate-speed/overlap-steps/faults/serial-sigterm.json`.

## Proposed fix

Commit `1df2efe` on the Go branch `speed/overlap-steps` holds a tested fix together with the overlap of the gate steps: `scripts/slot.py` passes the signal on, and `gate.sh` stops its process tree. Take only that part. It stopped the gate in 1.4 s and left no process behind.

## Done when

- After a SIGTERM to the gate's own process, no process of the gate is left and both slots are free. A test or a recorded run shows it.

## Comments

- 2026-12-23: a benchmark command that hit its 20-minute limit left two idle engine processes of the browser tests running for about 4 hours. It may be the same cause; nobody checked.

## Resolution

2026-12-23: fixed on Go `main` (`a54a06c`, branch `gate-stop`) and on `speed/integration` (`5551914`).

- **Known:** a SIGTERM to the gate's own process ends it with exit 143 in 0.4 to 0.7 s and leaves no process behind, during `go test`, the rapid suites and the browser tests. The slot stays held until the gate has ended.
- **Known:** a killed Playwright worker left its engine running. The engine now starts through `setpriv --pdeathsig KILL`, and two worker kills left none.
- **Not known:** what killed the workers behind the engines that were found hours later.
- **Known, not fixed:** a killed `tests/browser/run.py` leaves Playwright running without the browser slot until it ends.
