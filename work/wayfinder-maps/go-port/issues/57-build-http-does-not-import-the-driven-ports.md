# Build: HTTP does not import the driven ports

Type: build
Status: open
Blocked by: 28

## Question

Can the HTTP adapters do their work without an import of `internal/application/ports`, and does the gate refuse such an import?

## Context

- **Why.** The code visualizer showed arrows from `http/server` and `http/render` to `ports`, the package of the interfaces that the storage, model and text-check adapters implement. A driving adapter has no business there. The owner approved this cleanup on 2026-12-24.
- **What HTTP takes from `ports` today [K, Go `af118f2`].** Seven errors (`ErrNotFound`, `ErrInvalidInput`, `ErrDuplicateName`, `ErrKeyReserved`, `ErrInUse`, `ErrReadOnly`, `ErrPresetModeNotAllowed`) and `TextCheckResult`. Never `Store`, `Model` or `TextChecker`.
- **The seven are not errors of the store.** `catalogue`, `presets` and `settings` make most of them, and HTTP makes "invalid input" itself. Each says why a request of the player is refused.
- **The cost today.** `http/server/settings.go` lists the seven three times: `writeSettingsError`, `settingsErrorReason` and `stripSentinel`. An eighth that misses the first list answers 500 where the player needs a refusal. No such case is known.
- **Why after 28.** About 450 uses change their name, most of them in tests, and the catch-up edits the same files. Nothing here holds up the switch.

## Plan

1. **A small package for the refusals**, `internal/application/refusal`. It holds the seven, each with its text and its log reason in one place, and answers two questions about any error: which refusal is it, if any, and what is its sentence without the leading text. The other errors stay in `ports`: they are the store's own, and HTTP does not use them.
2. **HTTP asks that package.** The three lists go. `writeSettingsError` keeps one case for "not found" as 404, one for any refusal, and one for everything else.
3. **The text-check result becomes a domain type**, in `internal/domain/textcheck`: `TextCheckResult`, `TextIssue` and `IssueKind`. The interface `TextChecker` stays in `ports`. The result cannot go to `internal/application/textcheck`, because that package imports `ports`, whose interface returns the result.
4. **The gate refuses it.** `CheckImports` in `internal/guardrails/imports.go`: a production file under `internal/adapters/http/` does not import `internal/application/ports`. Test files may, because they build fakes.
5. **One system clock.** `bootstrap` and `wiring` each define the same `systemClock`. Keep one.
6. Update `ARCHITECTURE.md` (the package tables and the rules of the gate) and `docs/storage-spec.md`, which says that contract errors come from `ports` or `domain`.

The names are proposals. Choose better ones if `CONTEXT.md` or the code suggests them.

## Not in scope

- **The interface `jobspec.Clock`.** It equals `ports.Clock`, but `jobspec` is a contract that stands alone on purpose. To remove it, `jobspec` would have to import `ports`.
- One type for all refusals. `jobspec.Refusal`, `games.InvalidError` and `jobspec.InvalidError` do related work. Say in the Answer whether joining them looks worth a ticket.
- New packages or folders to group `internal/application`.

## What already exists

- `errtext.Wrap` keeps an error and its sentence apart. Most callers use `fmt.Errorf("%w: ...")`, so the refusal package must handle both, and also `ports.PresetInUseError`, which has no leading text.
- `internal/domain/settings` and `internal/application/settings` share a name already, so two packages `textcheck` follow a known pattern.

## Failure modes

- **A sentence that the player reads changes.** `stripSentinel` cuts one leading text, once. Keep that.
- **A log reason changes.** No test names these reasons today. Write that test first, against the old code.
- **The check of the gate matches nothing.** Prove it with a planted import.

## Done when

1. No production file under `internal/adapters/http/` imports `ports`, and a planted import fails the gate.
2. A test goes over all refusals and checks status, sentence and log reason. It passed on the old code first. A planted eighth refusal is answered as a refusal without a change in HTTP.
3. **Outside check:** no expected text or status in an existing test changed. The diff of the test files holds only new names and imports.
4. The visualizer's map shows no arrow from an HTTP package to `ports`.
5. The full gate and `public_check.sh` pass, and the owner has approved the merge.
