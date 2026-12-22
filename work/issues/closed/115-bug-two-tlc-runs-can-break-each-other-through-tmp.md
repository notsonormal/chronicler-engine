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

## Resolution

2026-12-22: fixed on Go `main` (`c997178`) and `speed/integration` (`bcd7be9`). Each TLC run now unpacks its modules into its own run folder, in `scripts/tlc_check.sh` and in `scripts/tla_verify.sh`.

- **Known:** with ten checks at the same time, the old script failed 1 time in 60. With a folder per run, 0 of 60 failed. With the final script, 0 of 36 failed at six at a time.
- **Known:** the clash made two more gate runs fail (`TestBatchRefusesABrokenLog`, `TestScreenSyncRapid/TLC`). One gate runs several TLC checks at the same time, so it needed no second gate.
