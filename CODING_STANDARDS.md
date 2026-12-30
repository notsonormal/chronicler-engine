# Coding Standards

These rules require judgement. `scripts/gate.py` enforces the mechanical rules; see `AGENTS.md` for the gate commands.

## Implementation

Do not keep backward compatibility unless the user asks for it. Stored data is the exception: a database written by an older version of the program must open with every Game intact, so each change to the stored shape converts what is stored in its migration.

Name symbols with domain words that map 1-to-1 to `CONTEXT.md` and `docs/`, without inventing shorthand that replaces a glossary term. Keep Go package names short so callers read cleanly without stuttering (`quantifier.Result`, `story.SwipeState`, `world.Room`).

Extend the explicit compile-checked port or engine interface instead of asserting hidden capabilities (`x.(optionalHelper)`) at runtime.

Write no product rule in a store. When `sqlite` and `memstore` would both need the same rule, put it in `domain` or `application` and call it from both (`ARCHITECTURE.md`, single source of truth). A store checks for itself only that its arguments are well formed, and what needs other stored records in the same transaction, such as a name that is taken.

Prefer `nil` slices in domain, storage, and application code. Allocate non-nil empty slices (`[]T{}`) only at JSON or wire boundaries that explicitly require `[]` instead of `null`, preventing `memstore` and SQLite `DeepEqual` drift.

Parse immutable embedded assets (such as `html/template` trees) once via `sync.Once` rather than re-parsing per app or request instance.

In `application/x-www-form-urlencoded` handlers, treat omitted checkboxes as `false` and omitted optional fields as empty rather than requiring them in the body; validate required fields explicitly.

A new or extended model workaround in `internal/adapters/llm/` must name the recorded answer it handles. A workaround whose model no shipped Connection uses is a candidate for removal.

## Code comments

Explain *why*, and only when the reason is not obvious: a hidden constraint, an invariant, or behaviour that would surprise a reader. When code is unclear, rename symbols instead of narrating what the code does.

## Code reviews

Inspect the diff and source statically; compile, build, or run tests only when the review asks for a run.

## Tests

A tautological test is harmful: every test must be able to fail when the behaviour breaks.

Put a test in the fastest place where the fault can show:

- A rule of `domain` or `application`: a unit test beside the code.
- Behaviour that a client sees: `internal/scenarios`, through `ServeHTTP` on `memstore`.
- Time and concurrency: `testing/synctest`, with fake time and no sleeps.
- Storage: `internal/testkit/storesuite`, which runs on SQLite and on `memstore`.
- The Job engine: `internal/testkit/jobsuite`.
- The text of a prompt: `internal/promptproof`.
- Behaviour that needs a real page: `tests/browser`.
- A rule about the source itself: `internal/guardrails`.

Test `cmd/chronicler` subcommands through in-process entry points (such as `runExport`) rather than spawning `go build` inside `go test`.

Go-only edits that leave modelled rules unchanged need no model check of their own: the merge gate validates the traces. When a change alters modelled behaviour in `jobs`, `revision`, `games`, or their HTTP and observer boundaries, follow `.agents/skills/verify-models/SKILL.md` before committing.

Never explain a test failure away as unrelated or flaky.

## Docs

Write docs in short, plain sentences.

Put each fact in one layer. Client-observed behaviour belongs in `docs/specs/`, invariants and design reasons in `docs/reference/` and `docs/explanation/`, and fields, signatures, and constants in code only.
