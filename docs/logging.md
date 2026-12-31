# Logging

Chronicler Engine writes structured text logs to `stderr` using Go `log/slog`.

## Setting the log level

Use `-log-level` or `CHRONICLER_LOG_LEVEL` to choose the minimum level: `debug`, `info`, `warn`, or `error`. Values are trimmed and matched without case sensitivity.

If unset (or empty in `CHRONICLER_LOG_LEVEL`), the level defaults to `info`. The `-log-level` flag overrides `CHRONICLER_LOG_LEVEL`. An invalid value prints the bad value and valid choices to `stderr` and exits with status `2`.

```sh
CHRONICLER_LOG_LEVEL=debug chronicler
chronicler -log-level warn
```

## Privacy and hygiene

Log messages are stable lowercase phrases. Dynamic values go in key-value attributes.

Logs never include API keys, raw HTTP headers or bodies, prompt text, player Action text, or story text. Provider failures log the safe player-facing `error_line` and canonical `failure` kind instead of raw error bodies. A failed read or save logs its raw text as `error`. A write that contradicts the World logs its `failure` kind only.

To inspect full prompts, raw model answers, or engine state, use the LLM Messages panel or `GET /debug/state` (accepting optional `?game=<id>` or `X-Chronicler-Game`). Prompts and raw answers are omitted from LLM Messages when Stop storing prompts or `store_prompts=false` is active.

## Key events

| Level | Message | Key attributes |
| --- | --- | --- |
| `ERROR` | `provider call failed` | `role`, `kind`, `provider`, `model`, `game`, `job` (when non-zero), `failure`, `status` (HTTP when non-zero), `duration_ms`, `error_line` |
| `WARN` | `provider key missing` | `role`, `kind`, `provider`, `connection`, `env_var`, `game`, `job` (when non-zero), `error_line` |
| `WARN` | `model call failed, trying again` | `role`, `try`, `failure` (from `calls`), `error_line` |
| `INFO` | `calling story memory writer` | `model`, `from`, `to` |
| `WARN` | `dropping refused card changes after retry while keeping scene entries` | `error_line` |
| `WARN` | `the call could not be recorded` | `role`, `error`, `game` and `job` (from a Job) |
| `WARN` | `the old LLM messages could not be deleted` | `error` |
| `WARN` | `the World could not be read for the answer` | `world`, `error` |
| `ERROR` | `job failed` | `game`, `job`, `step`, `failure`, `error_line`, `error` (a failed read or save) |
| `WARN` | `the failure line could not be saved` | `game`, `job`, `error` |
| `ERROR` | `the Game could not be read` | `game` (when known), `error` |
| `ERROR` | `job panicked` | `game`, `job`, `step`, `panic`, `stack` |
| `WARN` | `job step failed` | `role`, `game`, `job`, `step`, `failure`, `error_line`, `error` (a failed read or save) |
| `INFO` | `job stopped` | `game`, `count`, `reason` |
| `DEBUG` | `job started` | `game`, `job`, `kind` |
| `DEBUG` | `job finished` | `game`, `job`, `kind` |
| `DEBUG` | `late job answer dropped` | `game`, `job`, `step` |
| `ERROR` | `http panic` | `method`, `route`, `panic` |
| `ERROR` | `http internal error` | `method`, `route`, `status`, `game` (when present), `error` (when present) |
| `DEBUG` | `http request refused` | `method`, `route`, `status`, `reason` (when present) |
| `INFO` | `migrated database` | `from_version`, `to_version` |
| `DEBUG` | `opened database` | `path`, `schema_version` |
| `WARN` | `skipping a Game whose World is missing` | `game`, `game_name`, `world_key` |
| `WARN` | `skipping a Game whose Persona is missing` | `game`, `game_name`, `persona_key` |
| `WARN` | `could not read settings for the text check warm-up; continuing` | `err` |
| `WARN` | `text check warm-up failed; continuing without warm helper` | `err` |
| `WARN` | `harper-ls check failed; restarting helper` | `restarts`, `err` |
| `ERROR` | `harper-ls check failed` | `restarts`, `err` |
| `INFO` | `loaded .env` | `path` |
| `WARN` | `could not load .env` | `path`, `error` |
| `INFO` | `serving` | `addr`, `game` (SQLite mode) or `storage_mode` (browser mode) |
| `ERROR` | `the engine stopped` | `error` |
| `WARN` | `visitor capacity reached` | `active_visitors` |
| `INFO` | `evicted idle visitors` | `count`, `active_visitors` |
| `ERROR` | `failed to start visitor engine` | `error` |

Normal `200` and `404` HTTP responses are not logged. Text-check store read errors are also logged at `ERROR`.
