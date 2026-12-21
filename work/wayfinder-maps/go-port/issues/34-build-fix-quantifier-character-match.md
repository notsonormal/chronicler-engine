# Build: fix the plain-text Character match in the Quantifier

Type: build
Status: open
Blocked by: 21, 33

## Question

Can a plain-text Quantifier answer that names no Character stop marking Characters present just because a Character id is a substring of an ordinary word?

## Context

- **From ticket 29's inherited-defect audit [K]:** [go-inherited-defects.md](../assets/go-inherited-defects.md) row D10 (also `docs/fit-notes.md:33`, `failure_display` Scenario 21). `internal/application/quantifier/parse.go:108-116` lowercases the answer and tests `strings.Contains(lower, strings.ToLower(string(id)))`. "I cannot tell" contains `ann`, so a non-JSON Quantifier answer marks Ann present with medium confidence. The shared spec `docs/specs/failure_display.md:308-325` Scenario 21 already says "plain text naming no known Character", so the code violates the spec; no spec change is needed if the fix matches ids only.
- **Owner ruling #5 (ticket 33):** confirm whether the fix matches whole-word Character ids only (coordinator recommendation) or also display names.
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` at `dfdd654` (or later Go `main`); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** every branch name, commit message, comment, doc and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace` or `/home/` in the Go repo.

## Plan

1. **Wait for the owner ruling in ticket 33 (question 5).** If it says ids only, do not add display names; if it says display names too, read the glossary's word for them and check the spec.
2. **Fix `internal/application/quantifier/parse.go`:** match each known Character id as a whole word (case-insensitive, Unicode-aware boundaries; ids may contain characters that are not letters, so check how Go's `regexp` or a small tokeniser handles them rather than assuming `\b`). Keep "Ann is here." working and keep the existing safe answer behaviour.
3. **Add regression tests** in `internal/application/quantifier/quantifier_test.go` (or beside it): "I cannot tell" is refused with the same parse error as "Nobody." and moves no Character; "Ann is here." still marks Ann present; a Character id that appears inside a longer word is not matched. Check `internal/scenarios` Scenario 21 still passes.
4. **Run the cheap checks** (`go test ./internal/application/quantifier/... ./internal/scenarios/...` via the repo's test commands), then the full gate `./scripts/gate.sh` and `./scripts/public_check.sh` (0 findings).
5. **Merge to Go `main` and push.**

## Not in scope

- Do not change the shared spec (`docs/specs/`), the Llama prompt, or the Quantifier JSON parsing.
- Do not change player-visible failure text.
- Do not edit any Rust-owned shared file.

## Failure modes

- **Matching a display name that is a substring of a word:** if the owner asks for display names, apply the same whole-word rule to them, not `Contains`.
- **Breaking ids that contain punctuation or spaces:** read the `ident` rules before choosing the boundary check; add a test for an id with an underscore or hyphen.
- **Changing other Character inference:** keep the JSON and the existing "safe answer" paths untouched.

## Done when

1. A plain-text Quantifier answer containing a Character id only as part of another word ("I cannot tell" with `ann`) no longer marks that Character present; the existing valid answers still work.
2. New regression tests cover both cases, and the scenarios that use the Quantifier pass.
3. `./scripts/gate.sh` passes green (`843 / 843` scenarios, all TLA+ traces, all rapid suites, 219/219 Playwright) and `./scripts/public_check.sh` reports 0 findings.
4. Changes are merged to Go `main` and pushed, and the Answer records the commit SHA and gate result.
