# models/screen

`spec.md` holds rules S1 to S9 of the screen sync protocol. `ScreenSync.tla` and `ScreenSync.cfg` model-check revision monotonicity, the `GET /screen` stamp-before-data read order, atomic live state snapshots per `GET /screen`, gone-Game `X-Chronicler-Game` refusals, and dialog-save / busy transitions.

`Trace.tla` (with `Trace.cfg`) checks an NDJSON log of observer steps against `ScreenSync.tla`: each line is `{"step": <action>, "fields": {...}}`, and the first line of each run is `Start`. The step names and fields are listed in `internal/application/observe/screen.go` and `internal/application/observe/observe.go`.

- `logs/*.ndjson`: valid runs that the model accepts. `scripts/gate.py --merge` checks them.
- `refused/*.ndjson`: invalid runs that the model must refuse. Check one with `scripts/tlc_check.py screen <log>`; it must exit 1.
