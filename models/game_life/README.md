# models/game_life

`spec.md` holds rules L1 to L9 of the Game lifecycle. `GameLife.tla` and `GameLife.cfg` model-check create, switch, delete, reset, Stop, Save of Game settings, running Jobs, and dropped late answers.

`Trace.tla` (with `Trace.cfg`) checks an NDJSON log of observer steps against `GameLife.tla`: each line is `{"step": <action>, "fields": {...}}`, and the first line of each run is `Start`. The step names and fields are listed in `internal/application/observe/gamelife.go` and `internal/application/observe/observe.go`.

- `logs/*.ndjson`: valid runs that the model accepts. `scripts/gate.py --merge` checks them.
- `refused/*.ndjson`: invalid runs that the model must refuse. Check one with `scripts/tlc_check.py game_life <log>`; it must exit 1.
