# models/d1

`spec.md` holds the rules R1 to R43 of the Job, the busy state and the failure line. `JobBusy.tla` and its `.cfg` files are the model of the Job and the busy state. `Trace.tla` (with
`Trace.cfg`) checks an NDJSON log of Observer steps against it: each line is `{"step": <action>, "fields": {...}}`,
and the first line is the harness step `Start`. The steps and their fields are listed in
`internal/application/jobspec/observer.go`.

- `logs/*.ndjson`: runs that the model allows. `scripts/gate.py --merge` checks them.
- `refused/*.ndjson`: runs that the model refuses. Check one with `scripts/tlc_check.py d1 <log>`; it must exit 1.
