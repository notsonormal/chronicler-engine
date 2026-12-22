# Two TLC runs at the same time can break each other through /tmp

Source: [ticket 15](../../wayfinder-maps/go-gate-speed/issues/15-task-run-gate-steps-at-the-same-time.md) of the `go-gate-speed` map (2026-12-22).

## The defect

- **Known:** `TestGameLifeModelLogs` in the Go repo failed once with `source file 'Naturals.tla' has apparently been deleted`. TLC unpacks its standard modules into the shared `/tmp`.
- **Inferred:** a second TLC run on the machine removed them.

Evidence: `~/.local/share/chronicler-evidence/go-gate-speed/overlap-steps/rapid-flake/tlc-shared-tmp-gate2.log`.

## Proposed fix

Give each TLC run a temporary folder of its own (`java.io.tmpdir`) in `scripts/tlc_check.sh`, and remove it at the end. Check whether `scripts/tla_verify.sh` starts TLC in another way.

## Done when

- The cause is reproduced with two TLC runs at the same time, and the same two runs pass with the fix.
