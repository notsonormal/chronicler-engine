# Part A — Linters on chronicler-engine-go

- Repo: `/workspace/chronicler-engine-go` at `b9862355bed1fbf79e7da8d2d8210cdccecebc59` (git diff clean after timings).
- Go: `go version go1.27.5 linux/amd64`.
- Tools:
  - `golangci-lint` has version **2.16.0** built with go1.27.5.
  - `nilaway`: **v0.0.0-20261218163438-a228d2ed7b40** (`go version -m ~/go/bin/nilaway`).
  - `gremlins`: **github.com/go-gremlins/gremlins v0.9.2** (`go version -m ~/go/bin/gremlins`; `--version` prints `dev linux/amd64`).

## Config (`tmp/lint/.golangci.yml`)

Required core set plus four extra checks. Extras and why: `gocritic` (bug-prone constructs such as appendAssign/offBy1), `rowserrcheck` + `sqlclosecheck` (database/sql Rows.Err and Close, the Result-like error/resource discipline), `noctx` (HTTP/SQL cancellation), `durationcheck` (spelled-out unit suffix in duration expression), `misspell` (cheap prose check). Tests are linted (`run.tests: true`, no test exclusion).

```yaml
version: "2"

run:
  tests: true

linters:
  default: none
  enable:
    # Requested core set: close the Rust gaps in Go.
    - govet
    - staticcheck
    - errcheck
    - errorlint
    - exhaustive
    - gochecksumtype
    - unused
    - ineffassign
    - nilerr
    - forcetypeassert
    - bodyclose
    - contextcheck
    - unparam
    - revive
    # Additional checks with a clear payoff:
    - gocritic          # bug-prone constructs (append misuse, suspicious reassignment)
    - rowserrcheck      # database/sql Rows.Err is checked (Result-like error handling)
    - sqlclosecheck     # database/sql Rows/Stmt are closed (resource leaks)
    - noctx             # HTTP requests carry context.Context (cancellation)
    - durationcheck     # catches multiplied time.Duration bugs
    - misspell          # cheap, low-noise prose/spelling check
  settings:
    exhaustive:
      default-signifies-exhaustive: false
    revive:
      # Default rules only; no extra rule list.
      enable-all-rules: false
    staticcheck:
      checks:
        - all
```

## Timing methodology

- Every run under `nice -n 10`; no other Go/Rust workload was started by this task. Before each timed batch `python /workspace/chronicler-engine/scripts/machine_slot.py --status` reported both slots free and `pgrep -c rustc` was 0 (log: `tmp/lint/slot-checks.log`). Recorded 1-min load average at each batch start was 1.6–5.1 (4 cores; other sessions were active, so timings are conservative).
- Cold: fresh temp `GOCACHE` and `GOLANGCI_LINT_CACHE` per run, deleted afterwards. Warm: persistent `tmp/lint/cache/{gocache,golangci}` populated by one warmup run before the 3 timed runs.
- Edit: appended one line `var sink string; func init(){ sink = "<unique>" }` to `internal/adapters/http/server/server.go` or `internal/domain/ident/ident.go`, ran the command, restored original bytes in `finally`; unique token each run; `git diff --exit-code` was 0 after every batch. (The added `var sink` adds one `unused` finding to golangci-lint during those runs; it does not change timing.)
- Wall time is monotonic time around the process; peak RSS is the maximum of a 20 ms `/proc` process-tree RSS sample (`/usr/bin/time` is not installed) — values are MiB, max over the 3 runs. Raw data: `tmp/lint/timings.tsv`, per-run logs in `tmp/lint/logs/`.

## Timing table (3 runs each)

| Tool | Case | Wall runs (s) | Mean (s) | Median (s) | Peak RSS (MiB) | exit |
|---|---|---:|---:|---:|---:|---:|
| golangci | cold full ./... (fresh caches each run) | 84.37 / 77.51 / 75.95 | 79.28 | 77.51 | 1361 | 1 |
| golangci | warm full ./... (no change) | 1.46 / 1.47 / 1.46 | 1.46 | 1.46 | 137 | 1 |
| golangci | edit leaf server, full ./... | 5.29 / 4.54 / 4.64 | 4.82 | 4.64 | 262 | 1 |
| golangci | edit leaf server, edited pkg only | 2.93 / 3.02 / 2.95 | 2.97 | 2.95 | 179 | 1 |
| golangci | edit shared ident, full ./... | 8.46 / 6.81 / 7.27 | 7.51 | 7.27 | 340 | 1 |
| golangci | edit shared ident, edited pkg only | 0.97 / 0.93 / 0.96 | 0.95 | 0.96 | 137 | 1 |
| nilaway | cold full ./... (fresh GOCACHE each run) | 14.50 / 13.33 / 13.72 | 13.85 | 13.72 | 2777 | 3 |
| nilaway | warm full ./... (no change) | 11.38 / 12.40 / 11.26 | 11.68 | 11.38 | 2836 | 3 |
| nilaway | edit leaf server, full ./... | 11.70 / 11.38 / 11.35 | 11.47 | 11.38 | 2906 | 3 |
| nilaway | edit leaf server, edited pkg only | 4.07 / 4.04 / 4.31 | 4.14 | 4.07 | 1303 | 0 |
| nilaway | edit shared ident, full ./... | 10.84 / 10.77 / 10.98 | 10.86 | 10.84 | 2673 | 3 |
| nilaway | edit shared ident, edited pkg only | 0.90 / 1.02 / 0.85 | 0.92 | 0.90 | 181 | 0 |

Load averages at batch start (from `tmp/lint/slot-checks.log`): golangci cold 1.63, warm 5.13, edit server full 2.55, server pkg 3.00, ident full 2.76, ident pkg 2.17; nilaway cold 2.14, warm 2.45, edit server full 2.75, server pkg 2.95, ident full 3.16, ident pkg 2.97.

Memory notes: cold golangci-lint peaks at ~1.3 GiB (all packages compile); warm full run is ~136 MiB. nilaway full analysis peaks at ~2.5–2.9 GiB (and is ~11–12 s even warm); nilaway on one package is ~4.1 s and ~1.2–1.3 GiB. golangci-lint on one edited package is ~1.0–3.0 s and ~137–179 MiB.

## Findings summary

| Linter | Findings | true problem | harmless | false positive |
|---|---:|---:|---:|---:|
| govet | 0 | 0 | 0 | 0 |
| staticcheck | 3 | 0 | 2 | 1 |
| errcheck | 15 | 0 | 15 | 0 |
| errorlint | 1 | 1 | 0 | 0 |
| exhaustive | 8 | 1 | 7 | 0 |
| gochecksumtype | 0 | 0 | 0 | 0 |
| unused | 1 | 0 | 1 | 0 |
| ineffassign | 0 | 0 | 0 | 0 |
| nilerr | 1 | 0 | 0 | 1 |
| forcetypeassert | 3 | 0 | 3 | 0 |
| bodyclose | 0 | 0 | 0 | 0 |
| contextcheck | 2 | 0 | 2 | 0 |
| unparam | 1 | 0 | 1 | 0 |
| revive | 50 | 0 | 50 | 0 |
| gocritic | 4 | 0 | 4 | 0 |
| rowserrcheck | 0 | 0 | 0 | 0 |
| sqlclosecheck | 0 | 0 | 0 | 0 |
| noctx | 10 | 0 | 10 | 0 |
| durationcheck | 0 | 0 | 0 | 0 |
| misspell | 0 | 0 | 0 | 0 |

Linters that ran with zero findings: govet, gochecksumtype, ineffassign, bodyclose, rowserrcheck, sqlclosecheck, durationcheck, misspell. Total golangci-lint findings: **99** (2 true problems, 95 harmless, 2 false positive). Total nilaway findings: **23**, all false positive.

## Findings of golangci-lint (every finding, grouped by linter)

`true problem` = real defect or Rust-gap risk worth fixing; `harmless` = true but benign/style/cleanup; `false positive` = checker misread the code.

### contextcheck (2)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/application/job/job.go:168` | Function `run$1->end->end$1` should pass the context parameter | harmless | context is deliberately detached (Background or fresh 5 s timeout) so cancellation does not skip failure persistence/shutdown |
| `internal/bootstrap/bootstrap.go:187` | Non-inherited new context, use function like `context.WithXXX` instead | harmless | context is deliberately detached (Background or fresh 5 s timeout) so cancellation does not skip failure persistence/shutdown |

### errcheck (15)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/llm/llm.go:88` | Error return value of `response.Body.Close` is not checked | harmless | response body is fully read first; Close error carries no action |
| `internal/adapters/storage/catalogue/catalogue.go:243` | Error return value of `rows.Close` is not checked | harmless | deferred Rows.Close after SELECT; rows.Err() is checked, Close error not actionable |
| `internal/adapters/storage/catalogue/catalogue_test.go:21` | Error return value of `db.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/adapters/storage/sqlitedb/sqlitedb.go:51` | Error return value of `write.Close` is not checked | harmless | secondary close on an error path; original error is returned, close error not actionable |
| `internal/adapters/storage/sqlitedb/sqlitedb.go:55` | Error return value of `write.Close` is not checked | harmless | secondary close on an error path; original error is returned, close error not actionable |
| `internal/adapters/storage/sqlitedb/sqlitedb.go:60` | Error return value of `write.Close` is not checked | harmless | secondary close on an error path; original error is returned, close error not actionable |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:19` | Error return value of `db.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:93` | Error return value of `db.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/adapters/storage/stories/stories.go:201` | Error return value of `rows.Close` is not checked | harmless | deferred Rows.Close after SELECT; rows.Err() is checked, Close error not actionable |
| `internal/adapters/storage/stories/stories.go:228` | Error return value of `rows.Close` is not checked | harmless | deferred Rows.Close after SELECT; rows.Err() is checked, Close error not actionable |
| `internal/bootstrap/bootstrap.go:171` | Error return value of `app.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/bootstrap/bootstrap_test.go:50` | Error return value of `second.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/bootstrap/bootstrap_test.go:61` | Error return value of `app.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/bootstrap/bootstrap_test.go:71` | Error return value of `app.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |
| `internal/bootstrap/bootstrap_test.go:138` | Error return value of `again.Close` is not checked | harmless | cleanup/shutdown Close error ignored; no caller action in this server or test |

### errorlint (1)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/application/busy/busy_test.go:27` | comparing with != will fail on wrapped errors. Use errors.Is to check for a specific error | true problem | sentinel compared with != fails when the error is wrapped; use errors.Is (Go counterpart of matching Result/error variants) |

### exhaustive (8)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/http/render/render.go:115` | missing cases in expression switch: views.Idle | harmless | switch lacks Idle but the return after the switch handles it; Rust exhaustive match would force the case |
| `internal/application/calls/failure.go:34` | missing cases in expression switch: ports.ErrTooLong | true problem | new enum value ports.ErrTooLong silently falls through to failure.Other (generic internal error); Rust exhaustive match would require a case |
| `internal/application/job/load.go:63` | missing cases in expression switch: story.TypeSystem | harmless | TypeSystem falls through to RoleSystem, which is correct; a future MessageType would silently map to system |
| `internal/application/views/views.go:129` | missing cases in expression switch: story.TypeNarration | harmless | TypeNarration falls through to "narration", which is correct; a future MessageType would silently map to narration |
| `internal/domain/failure/failure.go:41` | missing cases in expression switch: Other | harmless | Other and future Kinds fall through to the generic internal-error line; silent catch-all unlike Rust |
| `internal/guardrails/imports.go:130` | missing cases in expression switch: layerOther | harmless | layerOther is already returned earlier in the function; unreachable case (linter lacks flow analysis) |
| `internal/guardrails/imports.go:163` | missing cases in expression switch: layerOther, layerCmd, layerAssets | harmless | adapterProblem fallback returns the generic adapter rule for remaining layers; hidden catch-all |
| `internal/scenarios/dashboard/status_test.go:136` | missing cases in expression switch: ports.RoleAssistant | harmless | test switch intentionally collects only system/user messages and ignores assistant; test-only |

### forcetypeassert (3)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/http/markdown/markdown.go:149` | type assertion must be checked | harmless | renderer is registered for that exact goldmark node kind, so the node type is invariant |
| `internal/adapters/http/server/server.go:102` | type assertion must be checked | harmless | sync.Map stores only string values at the LoadOrStore site |
| `internal/adapters/llm/llm_test.go:64` | type assertion must be checked | harmless | test fixture JSON shape guarantees the asserted type |

### gocritic (4)

| Location | Message | Class | Reason |
|---|---|---|---|
| `cmd/chronicler/main.go:40` | exitAfterDefer: os.Exit will exit, and `defer stop()` will not run | harmless | only the deferred signal stop() is skipped at process exit; no resource leak |
| `internal/application/views/new_game.go:217` | appendAssign: append result not assigned to the same slice | harmless | intentional merge of local mine + others into WorldGroup; mine is not reused as a slice |
| `internal/scenarios/story_log/story_log_test.go:261` | offBy1: Index() can return -1; maybe you wanted to do Index()+1 | harmless | test-only slicing; missing markup would panic and still fail the test |
| `internal/scenarios/story_log/story_log_test.go:262` | offBy1: Index() can return -1; maybe you wanted to do Index()+1 | harmless | test-only slicing; missing markup would panic and still fail the test |

### nilerr (1)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/datafiles/datafiles.go:178` | error is not nil (line 177) but it returns nil | false positive | missing folder is intentionally empty per doc comment; the return is guarded by the Stat check |

### noctx (10)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:27` | (*database/sql.DB).QueryRow must not be called. use (*database/sql.DB).QueryRowContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:34` | (*database/sql.DB).QueryRow must not be called. use (*database/sql.DB).QueryRowContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:51` | (*database/sql.Tx).Exec must not be called. use (*database/sql.Tx).ExecContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:58` | (*database/sql.Tx).Exec must not be called. use (*database/sql.Tx).ExecContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:64` | (*database/sql.DB).QueryRow must not be called. use (*database/sql.DB).QueryRowContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/adapters/storage/sqlitedb/sqlitedb_test.go:98` | (*database/sql.Tx).Exec must not be called. use (*database/sql.Tx).ExecContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/bootstrap/bootstrap.go:172` | net.Listen must not be called. use (*net.ListenConfig).Listen | harmless | startup listen has no request context; shutdown cancellation is handled by Run |
| `internal/bootstrap/bootstrap_test.go:34` | net/http/httptest.NewRequest must not be called. use net/http/httptest.NewRequestWithContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/bootstrap/bootstrap_test.go:122` | net/http/httptest.NewRequest must not be called. use net/http/httptest.NewRequestWithContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |
| `internal/bootstrap/bootstrap_test.go:140` | net/http/httptest.NewRequest must not be called. use net/http/httptest.NewRequestWithContext | harmless | test-only query/request call without context; no cancellation needed in unit tests |

### revive (50)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/storage/stories/savetext.go:63` | exported: exported method Store.SaveState should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.SaveState should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/savetext.go:79` | exported: exported method Store.SetFailure should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.SetFailure should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/savetext.go:90` | exported: exported method Store.RecordCall should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.RecordCall should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/savetext.go:104` | exported: exported method Store.NewestPerRole should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.NewestPerRole should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/stories.go:101` | exported: exported method Store.CreateGame should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.CreateGame should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/stories.go:153` | exported: exported method Store.Game should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.Game should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/stories.go:187` | exported: exported method Store.NewestGameOfWorld should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.NewestGameOfWorld should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/stories.go:196` | exported: exported method Store.GameNames should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.GameNames should have comment or be unexported); style/doc only, no runtime effect |
| `internal/adapters/storage/stories/stories.go:213` | exported: exported method Store.Window should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Store.Window should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/calls/calls.go:36` | exported: exported function New should have comment or be unexported | harmless | missing doc comment on exported symbol (exported function New should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/calls/calls.go:156` | context-as-argument: context.Context should be the first parameter of a function | harmless | helper takes a context after err; argument-order style only |
| `internal/application/job/job.go:43` | exported: exported function New should have comment or be unexported | harmless | missing doc comment on exported symbol (exported function New should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/prompt/layers.go:51` | redefines-builtin-id: redefinition of the built-in function close | harmless | local parameter shadows a Go builtin; no builtin call is affected in scope |
| `internal/application/prompt/sanitize.go:14` | exported: exported function RemoveImages should have comment or be unexported | harmless | missing doc comment on exported symbol (exported function RemoveImages should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/quantifier/quantifier.go:26` | exported: exported function New should have comment or be unexported | harmless | missing doc comment on exported symbol (exported function New should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/revision/revision.go:31` | exported: exported method Ledger.Server should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Ledger.Server should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/revision/revision.go:32` | exported: exported method Ledger.Revision should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Ledger.Revision should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:34` | exported: exported function NewReader should have comment or be unexported | harmless | missing doc comment on exported symbol (exported function NewReader should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:65` | exported: exported type PendingInput should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type PendingInput should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:79` | exported: exported method Reader.StoryLog should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Reader.StoryLog should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:148` | exported: exported method Reader.Sidebar should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Reader.Sidebar should have comment or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:187` | exported: exported const Idle should have comment (or a comment on this block) or be unexported | harmless | missing doc comment on exported symbol (exported const Idle should have comment (or a comment on this block) or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:228` | exported: exported const SendIdle should have comment (or a comment on this block) or be unexported | harmless | missing doc comment on exported symbol (exported const SendIdle should have comment (or a comment on this block) or be unexported); style/doc only, no runtime effect |
| `internal/application/views/views.go:232` | exported: exported method Reader.SendMode should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Reader.SendMode should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/connection.go:64` | exported: exported method Connection.ResolveMaxContextTokens should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Connection.ResolveMaxContextTokens should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/connection.go:71` | exported: exported method Connection.ResolveMaxHistoryTokens should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Connection.ResolveMaxHistoryTokens should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/connection.go:78` | exported: exported method Connection.ResolveMaxOutputTokens should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Connection.ResolveMaxOutputTokens should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/connection.go:85` | exported: exported method Connection.ResolveCallTimeoutSecs should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Connection.ResolveCallTimeoutSecs should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:12` | exported: exported const ProviderOpenRouter should have comment (or a comment on this block) or be unexported | harmless | missing doc comment on exported symbol (exported const ProviderOpenRouter should have comment (or a comment on this block) or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:18` | exported: exported type Connection should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Connection should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:33` | exported: exported type TextCheck should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type TextCheck should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:38` | exported: exported type Agent should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Agent should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:44` | exported: exported type ModePresets should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type ModePresets should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:52` | exported: exported type Settings should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Settings should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/settings/settings.go:61` | exported: exported method Settings.Connection should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Settings.Connection should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:7` | exported: exported type Room should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Room should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:18` | exported: exported type Region should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Region should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:34` | exported: exported method Map.Room should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Map.Room should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:69` | exported: exported type Relationship should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Relationship should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:96` | exported: exported type Character should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type Character should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:108` | exported: exported method Persona.BelongsToWorld should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Persona.BelongsToWorld should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:110` | exported: exported method Persona.IsFree should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Persona.IsFree should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:112` | exported: exported method Persona.FitsWorld should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method Persona.FitsWorld should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:114` | exported: exported type World should have comment or be unexported | harmless | missing doc comment on exported symbol (exported type World should have comment or be unexported); style/doc only, no runtime effect |
| `internal/domain/world/world.go:158` | exported: exported method World.Character should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method World.Character should have comment or be unexported); style/doc only, no runtime effect |
| `internal/guardrails/repo.go:40` | exported: exported method GoFile.IsTest should have comment or be unexported | harmless | missing doc comment on exported symbol (exported method GoFile.IsTest should have comment or be unexported); style/doc only, no runtime effect |
| `internal/testkit/storecontract/savetext.go:22` | redefines-builtin-id: redefinition of the built-in function make | harmless | local parameter shadows a Go builtin; no builtin call is affected in scope |
| `internal/testkit/storecontract/storecontract.go:21` | exported: exported var Now should have comment or be unexported | harmless | missing doc comment on exported symbol (exported var Now should have comment or be unexported); style/doc only, no runtime effect |
| `internal/testkit/storecontract/storecontract.go:108` | redefines-builtin-id: redefinition of the built-in function make | harmless | local parameter shadows a Go builtin; no builtin call is affected in scope |
| `internal/testkit/storecontract/storecontract.go:243` | redefines-builtin-id: redefinition of the built-in function make | harmless | local parameter shadows a Go builtin; no builtin call is affected in scope |

### staticcheck (3)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/http/render/render_test.go:138` | S1007: should use raw string (`...`) with regexp.MustCompile to avoid having to escape twice | harmless | style: use a raw string for the regexp |
| `internal/application/revision/revision_test.go:27` | SA4000: identical expressions on the left and right side of the '==' operator | false positive | both sides call revision.New() with crypto/rand side effects; test checks two independent ledgers differ |
| `internal/scenarios/visual_sidebar/visual_sidebar_test.go:17` | QF1008: could remove embedded field "Sheet" from selector | harmless | style: selector could omit embedded field name |

### unparam (1)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/adapters/http/httpkit/httpkit_test.go:24` | do - path always receives "/" | harmless | test helper path currently always "/"; simplification only |

### unused (1)

| Location | Message | Class | Reason |
|---|---|---|---|
| `internal/scenarios/story_log/story_log_test.go:31` | func allRequestText is unused | harmless | dead test helper; safe to delete, no runtime effect |

## Findings of nilaway (every diagnostic)

Command: `nilaway -include-pkgs=github.com/notsonormal/chronicler-engine-go ./...`; 23 diagnostics (several are duplicate call paths at the same target). All 23 are false positives on this codebase.

| Target | First flow source | Class | Reason |
|---|---|---|---|
| `internal/guardrails/budget.go:52` | guardrails/budget.go:52:6: deep read from local variable `counts` lacking guarding; accessed field `prod` via the assignment(s): | false positive | map entry is created/checked non-nil before use; nilaway loses the map pointer fact |
| `internal/guardrails/budget.go:55` | guardrails/budget.go:55:6: deep read from local variable `counts` lacking guarding; accessed field `test` via the assignment(s): | false positive | map entry is created/checked non-nil before use; nilaway loses the map pointer fact |
| `internal/guardrails/budget.go:84` | guardrails/budget.go:84:46: deep read from local variable `counts` lacking guarding; accessed field `prod` | false positive | map entry is created/checked non-nil before use; nilaway loses the map pointer fact |
| `internal/guardrails/budget.go:84` | guardrails/budget.go:84:64: deep read from local variable `counts` lacking guarding; accessed field `test` | false positive | map entry is created/checked non-nil before use; nilaway loses the map pointer fact |
| `internal/application/busy/busy.go:233` | busy/busy_test.go:51:2: result 0 of `Accept()` lacking guarding; used as receiver to call `SetPending()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:233` | busy/busy_test.go:50:2: result 0 of `Accept()` lacking guarding; used as receiver to call `SetPending()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:233` | busy/busy_test.go:49:2: result 0 of `Accept()` lacking guarding; used as receiver to call `SetStep()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:233` | busy/busy_test.go:48:2: result 0 of `Accept()` lacking guarding; used as receiver to call `SetStep()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:233` | busy/busy_test.go:70:2: result 0 of `Accept()` lacking guarding; used as receiver to call `SetStep()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:261` | busy/busy_test.go:77:2: result 0 of `Accept()` lacking guarding; used as receiver to call `Release()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:261` | busy/busy_test.go:69:2: result 0 of `Accept()` lacking guarding; used as receiver to call `Release()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:261` | busy/busy_test.go:66:2: result 0 of `Accept()` lacking guarding; used as receiver to call `Release()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:261` | busy/busy_test.go:131:9: result 0 of `Accept()` lacking guarding; used as receiver to call `End()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:261` | busy/busy_test.go:173:2: result 0 of `Accept()` lacking guarding; used as receiver to call `Release()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/busy/busy.go:283` | busy/busy_test.go:213:5: result 0 of `Accept()` lacking guarding; used as receiver to call `Live()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/application/calls/calls_test.go:74` | calls/keys.go:37:10: literal `nil` returned as error result 0 of `CheckKey()` | false positive | CheckKey returns nil only in the key-present branch; test Fatalf guards the path and nilaway does not model Goexit |
| `internal/application/calls/failure.go:22` | calls/keys.go:37:10: literal `nil` returned as error result 0 of `CheckKey()` | false positive | FailureOf contract requires a non-nil error; the only path in the log is the Fatalf-guarded test |
| `internal/application/busy/busy.go:233` | views/views_test.go:134:2: result 0 of `Accept()` lacking guarding; used as receiver to call `SetStep()` via the assignment(s): | false positive | Accept returns a non-nil *Hold whenever err is nil; nilaway does not model the error-conditional return contract |
| `internal/scenarios/actions/actions_test.go:246` | actions/helpers_test.go:40:9: unassigned variable `out` returned from `logEntries()` in position 0 | false positive | nil slice/empty index is valid or guarded by preceding test assertions; nilaway conflates nil slice with out-of-range indexing |
| `internal/scenarios/actions/actions_test.go:259` | harness/extra_actions.go:76:9: unassigned variable `out` returned from `RequestTexts()` in position 0 | false positive | nil slice/empty index is valid or guarded by preceding test assertions; nilaway conflates nil slice with out-of-range indexing |
| `internal/scenarios/dashboard/pending_test.go:48` | dashboard/pending_test.go:23:9: unassigned variable `out` returned from `classes()` in position 0 | false positive | nil slice/empty index is valid or guarded by preceding test assertions; nilaway conflates nil slice with out-of-range indexing |
| `internal/scenarios/failure_display/health_test.go:33` | harness/extra_failure_display.go:112:9: unassigned variable `out` returned from `CallsOf()` in position 0 | false positive | nil slice/empty index is valid or guarded by preceding test assertions; nilaway conflates nil slice with out-of-range indexing |
| `internal/scenarios/games/new_game_form_test.go:154` | games/helpers_test.go:61:9: unassigned variable `out` returned from `parseOptions()` in position 0 | false positive | nil slice/empty index is valid or guarded by preceding test assertions; nilaway conflates nil slice with out-of-range indexing |

## How the tools map to the Rust guarantees

- **Exhaustive enum match** → `exhaustive` + `gochecksumtype`: `exhaustive` found **8** switches with an implicit fallback. Every one corresponds to a Rust `match` that would fail to compile when a variant is added; current Go fallbacks are mostly intentional, but one has a plausible wrong mapping (`ports.ErrTooLong` → `Other`) and all future additions are silent. `gochecksumtype` found nothing because the codebase has no sealed sum-type interfaces; if enums stay `int`/`string` constants, `exhaustive` is the useful guard.
- **Option / nil** → `nilaway`: **0 true findings, 23 false positives**, at 11–12 s / 2.5–2.9 GiB for a full run (or 4 s / 1.3 GiB per package). Go still has no `Option`; nilaway closes almost none of that gap here because Go APIs encode validity in `(value, error)` / map / slice conventions that the checker does not model, and it treats test-only contracts as potential panics.
- **Forced Result/error handling** → `errcheck` + `errorlint` + `nilerr` + `rowserrcheck`/`sqlclosecheck`: `errcheck` found 15 unchecked `Close` errors (all benign cleanup), `errorlint` found the one real latent issue (sentinel `!=` in `busy_test.go`), `nilerr` was a false positive; SQL row/error discipline is clean (0 rowserr/close findings). `errorlint` is the most valuable of this group; `errcheck` is noisy on `Close` but cheap to silence with explicit `_ =` where intended.
- **Checked type assertions / no silent panics** → `forcetypeassert`: 3 findings, all invariants of a registered goldmark renderer or a `sync.Map` storing only strings; harmless today but still a Go runtime-panic gap Rust enums would not have.
- **Dead code/unused** → `unused`/`ineffassign`: 1 dead test helper, 0 ineffassign findings.

## Top true problems (static analysis)

1. `internal/application/busy/busy_test.go:27` (`errorlint`): compares `err != busy.ErrBusy`; a wrapped sentinel would silently fail the test. Use `errors.Is`.
2. `internal/application/calls/failure.go:34` (`exhaustive`): `ports.ErrTooLong` has no case in `kindOf` and silently becomes `failure.Other` (generic internal error). Add an explicit case (or document the wildcard) so new enum values fail compilation under Rust-like exhaustiveness in CI.

Everything else golangci-lint reported is harmless style/doc noise (revive exported doc comments are 45 of 99), a false positive (`nilerr`, staticcheck SA4000), or test-only cleanup (`unused`, `unparam`, `noctx`). No nilaway finding was a true problem.

## Recommendation

**Per-edit loop (target ~1–5 s):** run golangci-lint on the edited package only, with the committed config: `golangci-lint run --config <config> ./internal/<edited-package>`. Measured 0.95 s for `ident`, 2.97 s for the leaf `server` package, ~137–179 MiB; it stays inside the budget. Do **not** run nilaway in the edit loop. A full warm `./...` run with no source change is fast (1.46 s), but a real edit pushes full `./...` to 4.8 s for a leaf package and 7.5 s for a shared package like `ident` — over budget for the shared case, borderline for leaf. Add a formatter/`go vet` if desired; they are not the cost.

**Full gate (pre-commit/CI):** run `golangci-lint run --config <config> ./...` (1.5 s warm no-change; ~4.8 s after a leaf edit, ~7.5 s after a shared edit). nilaway can be advisory in the full gate only if needed (11–12 s, 2.5–2.9 GiB) — but with 23/23 false positives I would **drop nilaway** from this repo until its contract issues are handled (e.g. excluding tests and annotating non-nil-returning constructors); it does not close the Option/nil gap at acceptable cost.

**Linters to drop / narrow:** drop `noctx` (10 findings, all tests or startup pragmas/Listen; low value); configure `revive` with only `context-as-argument` and `redefines-builtin-id` (drops 44/50 exported-doc findings, leaving 6 harmless style findings); keep `errcheck` but fix/test-helper exclusions or explicit `_ =` rather than dropping it; keep `errorlint`, `exhaustive`, `gochecksumtype`, `forcetypeassert`, `nilerr`, `unused`, `ineffassign`, `govet`, `staticcheck`, `bodyclose`, `contextcheck`, `unparam`; keep `gocritic`, `rowserrcheck`, `sqlclosecheck`, `durationcheck`, `misspell` (zero/low noise, cheap).

**Config I would commit** (`tmp/lint/.golangci.recommended.yml`; verified with `golangci-lint config verify`, 45 findings instead of 99):

```yaml
version: "2"

run:
  tests: true

linters:
  default: none
  enable:
    - govet
    - staticcheck
    - errcheck
    - errorlint
    - exhaustive
    - gochecksumtype
    - unused
    - ineffassign
    - nilerr
    - forcetypeassert
    - bodyclose
    - contextcheck
    - unparam
    - revive
    - gocritic
    - rowserrcheck
    - sqlclosecheck
    - durationcheck
    - misspell
  settings:
    exhaustive:
      default-signifies-exhaustive: false
    revive:
      rules:
        - name: context-as-argument
        - name: redefines-builtin-id
```

This keeps every requested core linter except the two narrowed/dropped above, and drops nilaway from the tool loop (it is a separate binary, not part of golangci-lint).

## Exact commands used

```bash
export PATH=$HOME/.local/go/bin:$HOME/go/bin:$PATH
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
go install go.uber.org/nilaway/cmd/nilaway@latest
go install github.com/go-gremlins/gremlins/cmd/gremlins@latest
golangci-lint run --config tmp/lint/.golangci.yml ./... > tmp/lint/golangci-baseline.txt 2>&1
nilaway -include-pkgs=github.com/notsonormal/chronicler-engine-go ./... > tmp/lint/nilaway-baseline.txt 2>&1
# timings (per batch): check slot status + pgrep rustc, then 3 runs:
nice -n 10 python3 tmp/lint/timing.py <golangci|nilaway> <cold|warm|edit> <full|server|ident> [--edit-pkg server|ident] --run-id N --out tmp/lint/logs/<name>.log
git diff --exit-code
```
