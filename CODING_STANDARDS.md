# Coding Standards

These rules require judgement. `scripts/gate.py` enforces the mechanical rules; see `AGENTS.md` for the gate commands.

## Implementation

Do not keep backward compatibility unless the user asks for it. Stored data is the exception: a database written by an older version of the program must open with every Game intact, so each change to the stored shape converts what is stored in its migration.

Name symbols with domain words that map 1-to-1 to `CONTEXT.md`, without inventing shorthand that replaces a glossary term. Keep Go package names short so callers read cleanly without stuttering (`quantifier.Result`, `story.SwipeState`, `world.Room`).

Extend the explicit compile-checked port or engine interface instead of asserting hidden capabilities (`x.(optionalHelper)`) at runtime.

Write no product rule in a store. When `sqlite` and `memstore` would both need the same rule, put it in `domain` or `application` and call it from both (`ARCHITECTURE.md`, single source of truth). A store checks for itself only that its arguments are well formed, and what needs other stored records in the same transaction, such as a name that is taken.

Prefer `nil` slices in domain, storage, and application code. Allocate non-nil empty slices (`[]T{}`) only at JSON or wire boundaries that explicitly require `[]` instead of `null`, preventing `memstore` and SQLite `DeepEqual` drift.

Parse immutable embedded assets (such as `html/template` trees) once via `sync.Once` rather than re-parsing per app or request instance.

In `application/x-www-form-urlencoded` handlers, treat omitted checkboxes as `false` and omitted optional fields as empty rather than requiring them in the body; validate required fields explicitly.

A new or extended model workaround in `internal/adapters/llm/` must name the recorded answer it handles. A workaround whose model no shipped Connection uses is a candidate for removal.

## Logging

Log stable event phrases, lowercase except for glossary terms, and put changing values in attributes. For a failed model call, log the failure kind and the player-facing line (`error_line`) in place of the provider's error. Keep API keys, prompts, player Actions, story text, and raw HTTP headers and bodies out of logs, and test that redaction in the package's `logging_test.go`.

## Code comments

Explain *why*, and only when the reason is not obvious: a hidden constraint, an invariant, or behaviour that would surprise a reader. When code is unclear, rename symbols instead of narrating what the code does.

## Code reviews

Inspect the diff and source statically; compile, build, or run tests only when the review asks for a run.

## Tests

A tautological test is harmful: every test must be able to fail when the behaviour breaks.

Put a test in the fastest place where the fault can show:

- A rule of `domain` or `application`: a unit test beside the code.
- Behaviour that a client sees through HTTP (status, headers, fragments, server state): `internal/scenarios`, through `ServeHTTP` on `memstore`.
- Time and concurrency: `testing/synctest`, with fake time and no sleeps.
- Storage: `internal/testkit/storesuite`, which runs on SQLite and on `memstore`.
- The Job engine: `internal/testkit/jobsuite`.
- The text of a prompt: `internal/promptproof`.
- Behaviour in a real page (JS, DOM, focus, scroll, layout): `tests/browser`.
- A rule about the source itself: `internal/guardrails`.

For the tests of `docs/specs/` scenarios:

- When an HTTP answer and a real page can both show the behaviour, write the scenario in an HTTP spec and test it in `internal/scenarios`.
- Keep `SCENARIO:` tags in `internal/scenarios` and `tests/browser`. A scenario that needs a stored SQLite database has its tagged test in `internal/bootstrap`. Write one test per scenario, with subtests for its cases. A test without a tag names its behaviour in its function name.
- In `internal/scenarios`, assert on the HTTP response, an application read, or the calls the mock model recorded; use storage only to seed or wait.
- Add a new scenario only for a new client-observed rule; extend an existing scenario or test for another input to an existing rule.

Test `cmd/chronicler` subcommands through in-process entry points (such as `runExport`) rather than spawning `go build` inside `go test`.

When a change alters modelled behaviour in `jobs`, `revision`, `games`, or their HTTP and observer boundaries, follow `.agents/skills/verify-models/SKILL.md` before committing.

Never explain a test failure away as unrelated or flaky.

## Docs

Follow `DOCUMENTATION_STANDARDS.md` for documentation layers, writing rules, and the spec contract.
