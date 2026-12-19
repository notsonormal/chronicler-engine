# Part B — Gremlins mutation testing on chronicler-engine-go

- **Version:** `github.com/go-gremlins/gremlins v0.9.2` (module line from `go version -m ~/go/bin/gremlins`; the binary prints `gremlins version dev linux/amd64`).
- **Command:** `nice -n 10 gremlins unleash ./<package> --workers 2 --output /tmp/gremlins-run/<slug>.json > /tmp/gremlins-run/<slug>.out 2>&1`, then copied to `tmp/gremlins/<slug>.{json,out}`. No config file; default mutators. Outputs and redirects were kept outside the module (writing a file inside the module made gremlins fall back to one worker).
- **Scope:** all 39 packages under `cmd/`, `internal/`, `assets/` except `internal/guardrails` and `internal/testkit`. Gremlins walked the `internal/adapters/llm/mock` subpackage when given `./internal/adapters/llm`; that run was rerun with `--exclude-files 'mock/mock\.go'` and mock has its own standalone run, so totals below do not double-count it. 13 packages contain no production mutants (assets, domain/failure, domain/ident, ordering, promptproof, and the 8 scenario test packages).
- **Runner used:** `tmp/gremlins/run_gremlins.py` (per-package loop, wall time, `git diff --exit-code` after each package). All runs finished with `git diff --exit-code` == 0; no tracked files changed.

## Overall result

- Wall time across the 39 sequential package runs: **266.1 s (4 min 26 s)**; Gremlins-reported test/mutation elapsed sum: 233.7 s. Longest single package: `internal/application/prompt` 32.4 s; most packages are 1–20 s.
- Mutants: **744 total**, 442 killed, 157 lived, 140 not covered, 5 timed out (0 errored, 0 not viable, 0 skipped).
- **Test efficacy: 73.79%** (442/599); **mutant coverage: 80.51%** (599/744).
- LIVED classification: **136 real test gap**, **9 equivalent**, **12 not worth a test**.

## Per-package results

| Package | Total | Killed | Lived | Not covered | Timed out | Efficacy | Coverage | Wall (s) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| assets | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.33 |
| cmd/chronicler | 26 | 15 | 7 | 3 | 1 | 68.18% | 88.00% | 17.77 |
| internal/adapters/datafiles | 26 | 25 | 1 | 0 | 0 | 96.15% | 100.00% | 6.86 |
| internal/adapters/http/httpkit | 15 | 15 | 0 | 0 | 0 | 100.00% | 100.00% | 6.22 |
| internal/adapters/http/markdown | 18 | 17 | 1 | 0 | 0 | 94.44% | 100.00% | 4.93 |
| internal/adapters/http/render | 14 | 10 | 4 | 0 | 0 | 71.43% | 100.00% | 5.16 |
| internal/adapters/http/server | 35 | 15 | 10 | 10 | 0 | 60.00% | 71.43% | 18.23 |
| internal/adapters/llm | 44 | 32 | 11 | 1 | 0 | 74.42% | 97.73% | 13.85 |
| internal/adapters/llm/mock | 16 | 13 | 2 | 1 | 0 | 86.67% | 93.75% | 6.24 |
| internal/adapters/storage/catalogue | 27 | 27 | 0 | 0 | 0 | 100.00% | 100.00% | 11.70 |
| internal/adapters/storage/sqlitedb | 23 | 19 | 2 | 1 | 1 | 90.48% | 95.45% | 15.13 |
| internal/adapters/storage/stories | 38 | 35 | 3 | 0 | 0 | 92.11% | 100.00% | 16.09 |
| internal/application/busy | 29 | 18 | 8 | 1 | 2 | 69.23% | 96.30% | 12.74 |
| internal/application/calls | 35 | 28 | 7 | 0 | 0 | 80.00% | 100.00% | 9.68 |
| internal/application/games | 31 | 14 | 1 | 16 | 0 | 93.33% | 48.39% | 4.02 |
| internal/application/job | 34 | 27 | 6 | 1 | 0 | 81.82% | 97.06% | 28.73 |
| internal/application/ports | 2 | 0 | 0 | 2 | 0 | 0.00% | 0.00% | 0.70 |
| internal/application/prompt | 145 | 48 | 72 | 24 | 1 | 40.00% | 83.33% | 32.40 |
| internal/application/quantifier | 21 | 11 | 7 | 3 | 0 | 61.11% | 85.71% | 5.88 |
| internal/application/revision | 1 | 1 | 0 | 0 | 0 | 100.00% | 100.00% | 0.93 |
| internal/application/views | 56 | 18 | 2 | 36 | 0 | 90.00% | 35.71% | 5.87 |
| internal/bootstrap | 19 | 10 | 3 | 6 | 0 | 76.92% | 68.42% | 9.71 |
| internal/domain/failure | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.68 |
| internal/domain/ident | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 1.06 |
| internal/domain/preset | 13 | 0 | 0 | 13 | 0 | 0.00% | 0.00% | 1.12 |
| internal/domain/rules | 19 | 15 | 4 | 0 | 0 | 78.95% | 100.00% | 6.12 |
| internal/domain/settings | 13 | 2 | 0 | 11 | 0 | 100.00% | 15.38% | 0.98 |
| internal/domain/story | 30 | 18 | 6 | 6 | 0 | 75.00% | 80.00% | 10.89 |
| internal/domain/world | 14 | 9 | 0 | 5 | 0 | 100.00% | 64.29% | 2.95 |
| internal/ordering | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 1.04 |
| internal/promptproof | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.98 |
| internal/scenarios/actions | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.91 |
| internal/scenarios/changes | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.88 |
| internal/scenarios/dashboard | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.87 |
| internal/scenarios/failure_display | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.87 |
| internal/scenarios/games | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.86 |
| internal/scenarios/screen | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.96 |
| internal/scenarios/story_log | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.86 |
| internal/scenarios/visual_sidebar | 0 | 0 | 0 | 0 | 0 | 0.00% | 0.00% | 0.90 |

Notes: efficacy is KILLED/(KILLED+LIVED); coverage is (KILLED+LIVED)/TOTAL. Packages with 0 total have no production mutations. The 5 timed-out mutants are in `cmd/chronicler` (1), `internal/adapters/storage/sqlitedb` (1), `internal/application/busy` (2), and `internal/application/prompt` (1).

## All LIVED mutants (157), classified

`real test gap` = mutant changes observable behaviour that the package tests do not pin; `equivalent mutant` = behaviour identical for reachable inputs; `not worth a test` = edge/log/test-double change where a test is low value. A per-package Gremlins run only runs that package's tests, so a few gaps marked real here are exercised only by cross-package scenario tests (noted where it matters in the analysis below).

### cmd/chronicler (7)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 21 | `loadDotenv:CONDITIONALS_NEGATION#2` | real test gap | dotenv set-error / multiple-key path untested; mutant returns after first successful set and skips the rest |
| 47 | `parseDotenv:INVERT_LOGICAL#1` | real test gap | comment containing '=' (e.g. #a=b) would be parsed as a key; no test covers such a comment |
| 64 | `parseDotenvValue:CONDITIONALS_BOUNDARY#1` | real test gap | empty single-quoted value '' falls through to the quoted literal; untested edge |
| 69 | `parseDotenvValue:CONDITIONALS_BOUNDARY#2` | real test gap | unterminated double-quoted value indexes value[len] and panics; malformed input untested |
| 73 | `parseDotenvValue:ARITHMETIC_BASE#2` | real test gap | trailing backslash escape advances i to len and panic/indexes past the string; untested |
| 73 | `parseDotenvValue:CONDITIONALS_BOUNDARY#3` | real test gap | trailing backslash escape advances i to len and panic/indexes past the string; untested |
| 81 | `parseDotenvValue:CONDITIONALS_BOUNDARY#4` | equivalent mutant | bare value is TrimSpace'd before this check, so a ' #' cut at index 0 is unreachable |

### internal/adapters/datafiles (1)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 184 | `jsonFiles:INVERT_LOGICAL#1` | real test gap | non-JSON files and directories would be listed as JSON; fixtures contain only .json files |

### internal/adapters/http/markdown (1)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 215 | `renderAutoLink:CONDITIONALS_NEGATION#1` | real test gap | web autolinks (<https://...>) are untested; mutant renders them as plain text |

### internal/adapters/http/render (4)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 164 | `Renderer.FailureBanner:CONDITIONALS_NEGATION#1` | real test gap | fallback backend label for empty BackendModel is not asserted |
| 176 | `Renderer.FailureBanner:INVERT_LOGICAL#1` | real test gap | degraded Role must not show 'last call succeeded'; test only checks the healthy Role line |
| 230 | `Renderer.NewGameForm:CONDITIONALS_NEGATION#1` | real test gap | template test only checks for template errors, so an early empty NewGameForm passes; assert non-empty form/JSON |
| 240 | `Renderer.NewGameForm:CONDITIONALS_NEGATION#2` | real test gap | template test only checks for template errors, so an early empty NewGameForm passes; assert non-empty form/JSON |

### internal/adapters/http/server (10)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 17 | `imageFiles:INVERT_LOGICAL#2` | real test gap | image path guard: only a ../ path is tested; backslash, repeated-slash, leading-slash and their combinations are untested |
| 17 | `imageFiles:INVERT_LOGICAL#3` | real test gap | image path guard: only a ../ path is tested; backslash, repeated-slash, leading-slash and their combinations are untested |
| 17 | `imageFiles:INVERT_LOGICAL#4` | real test gap | image path guard: only a ../ path is tested; backslash, repeated-slash, leading-slash and their combinations are untested |
| 18 | `imageFiles:INVERT_LOGICAL#1` | real test gap | image path guard: only a ../ path is tested; backslash, repeated-slash, leading-slash and their combinations are untested |
| 30 | `insideRoot:CONDITIONALS_NEGATION#1` | real test gap | insideRoot root-symlink error branch untested; mutant skips symlink containment for normal roots |
| 34 | `insideRoot:CONDITIONALS_NEGATION#2` | real test gap | EvalSymlinks error/missing branch untested; mutant bypasses the outside-root check |
| 34 | `insideRoot:INVERT_LOGICAL#1` | real test gap | EvalSymlinks error/missing branch untested; mutant bypasses the outside-root check |
| 38 | `insideRoot:INVERT_LOGICAL#2` | real test gap | outside-root rel check weakened; no package unit test for a symlink escaping root (scenario 4 is cross-package) |
| 38 | `insideRoot:INVERT_LOGICAL#3` | real test gap | outside-root rel check weakened; no package unit test for a symlink escaping root (scenario 4 is cross-package) |
| 149 | `server.screen:CONDITIONALS_NEGATION#3` | real test gap | screen with no active Game untested; mutant dereferences a nil *GameID |

### internal/adapters/llm (11)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 55 | `Client.Complete:CONDITIONALS_NEGATION#2` | real test gap | test checks only messages count=2, not that an empty system message is dropped and a non-empty one kept |
| 93 | `Client.Complete:CONDITIONALS_BOUNDARY#2` | real test gap | HTTP 299 success boundary untested; mutant rejects 299 as an error |
| 119 | `head:CONDITIONALS_BOUNDARY#1` | real test gap | exact failureBodyHeadBytes body length boundary not tested |
| 123 | `head:CONDITIONALS_BOUNDARY#2` | not worth a test | invalid UTF-8 ending in a continuation byte at offset 0 is a malformed-input edge |
| 123 | `head:CONDITIONALS_NEGATION#2` | not worth a test | invalid UTF-8 ending in a continuation byte at offset 0 is a malformed-input edge |
| 123 | `head:INVERT_LOGICAL#1` | real test gap | head truncation must backtrack to a UTF-8 rune boundary; test checks only length and ellipsis, not valid UTF-8 or kept prefix |
| 129 | `isBoundary:CONDITIONALS_BOUNDARY#1` | equivalent mutant | isBoundary is called only with end < len(body), so i >= len and i > len are equivalent in reachable calls |
| 129 | `isBoundary:CONDITIONALS_NEGATION#1` | real test gap | head UTF-8 boundary helper untested; test does not assert the truncated detail is valid UTF-8 or about the limit length |
| 129 | `isBoundary:CONDITIONALS_NEGATION#2` | real test gap | head UTF-8 boundary helper untested; test does not assert the truncated detail is valid UTF-8 or about the limit length |
| 129 | `isBoundary:INVERT_LOGICAL#1` | real test gap | head UTF-8 boundary helper untested; test does not assert the truncated detail is valid UTF-8 or about the limit length |
| 153 | `Parse:INVERT_LOGICAL#2` | real test gap | error object without a usable message (non-object or empty message) untested; mutant yields an empty error text |

### internal/adapters/llm/mock (2)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 116 | `Model.Complete:CONDITIONALS_BOUNDARY#1` | not worth a test | zero-Delay mock timing race; test double, both paths return immediately without a cancelled context |
| 157 | `defaultAnswer:INVERT_NEGATIVES#1` | not worth a test | default mock answer with several present Characters untested; test double only |

### internal/adapters/storage/sqlitedb (2)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 69 | `DB.Close:CONDITIONALS_NEGATION#1` | real test gap | file-DB Close should close its separate read handle; tests do not detect a leaked read handle |
| 70 | `DB.Close:CONDITIONALS_NEGATION#2` | real test gap | Close error propagation: mutant overwrites a write-close error with a nil read-close error; needs an injectable closer |

### internal/adapters/storage/stories (3)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 137 | `Store.CreateGame:CONDITIONALS_NEGATION#6` | not worth a test | current openings have exactly one Swipe, so returning early on success equals the normal path; only multi-Swipe openings would show it |
| 249 | `Store.Window:CONDITIONALS_BOUNDARY#1` | equivalent mutant | firstID.Valid is only true when COUNT>0 yields rows, so len>=0 and len>0 coincide under the query invariant |
| 249 | `Store.Window:INVERT_LOGICAL#2` | real test gap | HoldsFirstMessage must be false when the Window limit cuts older Messages; tests only use a full window |

### internal/application/busy (8)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 22 | `Narrating:ARITHMETIC_BASE#1` | equivalent mutant | Step is only compared by equality and its Label switch; shifting all iota values preserves behaviour |
| 248 | `slot.edit:CONDITIONALS_NEGATION#6` | real test gap | changing pending text must bump the revision; test only repeats identical Pending values |
| 248 | `slot.edit:CONDITIONALS_NEGATION#7` | real test gap | changing pending text must bump the revision; test only repeats identical Pending values |
| 248 | `slot.edit:INVERT_LOGICAL#4` | equivalent mutant | compiled AST is (a\|\|b)&&c, equivalent once the earlier nilness term is false; Gremlins displayed diff is mis-parenthesised |
| 310 | `slot.do:CONDITIONALS_NEGATION#2` | real test gap | pending-row clearing on Save success/failure and Do-without-endsPending untested; test checks only the happy Save |
| 310 | `slot.do:CONDITIONALS_NEGATION#3` | real test gap | pending-row clearing on Save success/failure and Do-without-endsPending untested; test checks only the happy Save |
| 310 | `slot.do:INVERT_LOGICAL#1` | real test gap | pending-row clearing on Save success/failure and Do-without-endsPending untested; test checks only the happy Save |
| 310 | `slot.do:INVERT_LOGICAL#2` | real test gap | pending-row clearing on Save success/failure and Do-without-endsPending untested; test checks only the happy Save |

### internal/application/calls (7)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 121 | `CompleteAndRead:CONDITIONALS_BOUNDARY#2` | real test gap | retry loop guard/logging boundary (try==1 vs 2) untested; test checks only call count and final result |
| 121 | `CompleteAndRead:CONDITIONALS_NEGATION#2` | real test gap | retry loop guard/logging boundary (try==1 vs 2) untested; test checks only call count and final result |
| 122 | `CompleteAndRead:INVERT_LOGICAL#1` | real test gap | retry must stop when Stop clears live OR context is cancelled; tests do not cover Stop during retry |
| 125 | `CompleteAndRead:ARITHMETIC_BASE#1` | not worth a test | retry warning log text only (try-1 vs try+1); no behaviour change |
| 149 | `Recorder.record:CONDITIONALS_NEGATION#1` | not worth a test | record-failure warning log only; the call record itself is still written |
| 159 | `asModelError:INVERT_LOGICAL#1` | real test gap | asModelError must pass through ModelError/MissingKeyError; unit tests call FailureOf directly, not asModelError |
| 169 | `firstNonEmpty:CONDITIONALS_NEGATION#1` | real test gap | recorded Backend/Model fallback to reply values is not asserted |

### internal/application/games (1)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 163 | `Service.bootPersona:CONDITIONALS_NEGATION#2` | real test gap | requested Persona exists but belongs to another World must fall back; mutant returns an empty PersonaKey with nil error |

### internal/application/job (6)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 46 | `input.narration:CONDITIONALS_NEGATION#1` | real test gap | Non-empty Action must be appended to the Narrator history; job tests do not assert the saved prompt/history |
| 86 | `Runner.forget:CONDITIONALS_NEGATION#1` | real test gap | forget must remove only the matching Job; stale Job ending after a newer Job is untested |
| 125 | `Runner.load:INVERT_LOGICAL#1` | real test gap | Quantifier agent is on only for enabled quantifier Agents; disabled/other agent types untested |
| 145 | `Runner.quantifierInput:CONDITIONALS_NEGATION#3` | real test gap | Non-empty Action must be appended to the Quantifier recent history; prompt history untested |
| 148 | `Runner.quantifierInput:CONDITIONALS_BOUNDARY#1` | real test gap | agentHistoryWindow truncation boundary untested |
| 161 | `Runner.end:CONDITIONALS_NEGATION#2` | not worth a test | warning log condition only; failure line save and return are unchanged |

### internal/application/prompt (72)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 24 | `sanitizeForPrompt:ARITHMETIC_BASE#1` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 24 | `sanitizeForPrompt:ARITHMETIC_BASE#2` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 24 | `sanitizeForPrompt:CONDITIONALS_BOUNDARY#2` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 24 | `sanitizeForPrompt:CONDITIONALS_NEGATION#2` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 24 | `sanitizeForPrompt:CONDITIONALS_NEGATION#3` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 24 | `sanitizeForPrompt:CONDITIONALS_NEGATION#4` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 24 | `sanitizeForPrompt:INVERT_LOGICAL#2` | real test gap | sanitizeForPrompt has no test for {{...}} filtering; all boolean/arithmetic variants survive |
| 26 | `JSONObjectIn:CONDITIONALS_BOUNDARY#1` | real test gap | JSON starting at index 0 is untested; test JSON starts at index 6 |
| 26 | `JSONObjectIn:CONDITIONALS_BOUNDARY#2` | equivalent mutant | start indexes '{' and end indexes '}', so end==start is impossible; <= equals < |
| 43 | `Budget.inputLimit:ARITHMETIC_BASE#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 45 | `Budget.inputLimit:ARITHMETIC_BASE#3` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 49 | `Budget.historySpace:ARITHMETIC_BASE#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 49 | `Budget.historySpace:ARITHMETIC_BASE#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 49 | `Budget.historySpace:ARITHMETIC_BASE#3` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 49 | `Budget.historySpace:ARITHMETIC_BASE#4` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 56 | `Budget.responseTokens:ARITHMETIC_BASE#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 56 | `Budget.responseTokens:ARITHMETIC_BASE#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 56 | `Budget.responseTokens:CONDITIONALS_BOUNDARY#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 57 | `Budget.responseTokens:ARITHMETIC_BASE#3` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 57 | `Budget.responseTokens:ARITHMETIC_BASE#4` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 59 | `Budget.responseTokens:ARITHMETIC_BASE#5` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 59 | `Budget.responseTokens:ARITHMETIC_BASE#6` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 59 | `Budget.responseTokens:ARITHMETIC_BASE#7` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 60 | `Budget.responseTokens:ARITHMETIC_BASE#10` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 60 | `Budget.responseTokens:ARITHMETIC_BASE#8` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 60 | `Budget.responseTokens:ARITHMETIC_BASE#9` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 69 | `ClampedMaxTokens:REMOVE_SELF_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 72 | `ClampedMaxTokens:CONDITIONALS_BOUNDARY#1` | real test gap | ClampedMaxTokens overflow at used==most boundary untested |
| 75 | `ClampedMaxTokens:ARITHMETIC_BASE#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 76 | `inIDOrder:CONDITIONALS_BOUNDARY#2` | real test gap | inIDOrder sorting untested (input order already sorted); insertion-sort mutants all live |
| 76 | `inIDOrder:CONDITIONALS_BOUNDARY#3` | real test gap | inIDOrder sorting untested (input order already sorted); insertion-sort mutants all live |
| 76 | `inIDOrder:CONDITIONALS_NEGATION#2` | real test gap | inIDOrder sorting untested (input order already sorted); insertion-sort mutants all live |
| 76 | `inIDOrder:CONDITIONALS_NEGATION#3` | real test gap | inIDOrder sorting untested (input order already sorted); insertion-sort mutants all live |
| 76 | `inIDOrder:INCREMENT_DECREMENT#2` | real test gap | inIDOrder sorting untested (input order already sorted); insertion-sort mutants all live |
| 82 | `historyCut:ARITHMETIC_BASE#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 82 | `historyCut:ARITHMETIC_BASE#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 85 | `historyCut:INVERT_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 85 | `historyCut:REMOVE_SELF_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 86 | `historyCut:CONDITIONALS_BOUNDARY#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 86 | `historyCut:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 89 | `historyCut:CONDITIONALS_BOUNDARY#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 89 | `historyCut:CONDITIONALS_BOUNDARY#3` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 89 | `historyCut:CONDITIONALS_NEGATION#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 89 | `historyCut:CONDITIONALS_NEGATION#3` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 89 | `historyCut:INVERT_LOGICAL#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 89 | `characterCard:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 90 | `historyCut:REMOVE_SELF_ASSIGNMENTS#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 92 | `characterCard:CONDITIONALS_NEGATION#2` | real test gap | Character card optional sections (Secrets, Relationships header when empty) are not asserted |
| 95 | `characterCard:CONDITIONALS_BOUNDARY#1` | real test gap | Character card optional sections (Secrets, Relationships header when empty) are not asserted |
| 100 | `dropUntilFits:CONDITIONALS_BOUNDARY#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 100 | `dropUntilFits:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 104 | `characterCard:REMOVE_SELF_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 108 | `characterCard:CONDITIONALS_NEGATION#5` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 121 | `personaLayer:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 124 | `personaLayer:CONDITIONALS_BOUNDARY#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 124 | `personaLayer:CONDITIONALS_NEGATION#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 131 | `personaLayer:CONDITIONALS_NEGATION#3` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 136 | `renderer.render:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 137 | `renderer.render:CONDITIONALS_NEGATION#2` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 138 | `gameStateLayer:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 150 | `charactersPresentLayer:CONDITIONALS_BOUNDARY#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 154 | `renderer.render:REMOVE_SELF_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 166 | `guideLayer:CONDITIONALS_NEGATION#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 177 | `wrapHistory:REMOVE_SELF_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 186 | `tokensAfterSystem:INVERT_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 186 | `tokensAfterSystem:REMOVE_SELF_ASSIGNMENTS#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 196 | `renderer.cut:ARITHMETIC_BASE#5` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 196 | `renderer.cut:ARITHMETIC_BASE#6` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 197 | `renderer.cut:ARITHMETIC_BASE#4` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 197 | `renderer.cut:ARITHMETIC_BASE#7` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 202 | `renderer.cut:ARITHMETIC_BASE#8` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |
| 203 | `renderer.cut:CONDITIONALS_BOUNDARY#1` | real test gap | prompt construction/budget/layer assertion missing; tests check only broad shape or substrings, not exact content/cutoff |

### internal/application/quantifier (7)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 43 | `Input.Prompt:CONDITIONALS_BOUNDARY#1` | real test gap | prompt separator/section formatting for empty or non-empty Preset untested; tests use substrings |
| 43 | `Input.Prompt:CONDITIONALS_NEGATION#1` | real test gap | prompt separator/section formatting for empty or non-empty Preset untested; tests use substrings |
| 69 | `Input.roomContext:CONDITIONALS_NEGATION#1` | real test gap | Room Description inclusion/exclusion in the prompt untested |
| 72 | `Input.roomContext:CONDITIONALS_NEGATION#2` | real test gap | Room Navigation section untested |
| 76 | `Input.roomContext:CONDITIONALS_BOUNDARY#1` | real test gap | PreviousCharactersPresent section presence/absence untested |
| 76 | `Input.roomContext:CONDITIONALS_NEGATION#3` | real test gap | PreviousCharactersPresent section presence/absence untested |
| 83 | `Input.roomContext:CONDITIONALS_BOUNDARY#2` | real test gap | RecentHistory presence when Recent is empty untested |

### internal/application/views (2)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 85 | `Reader.StoryLog:INVERT_LOGICAL#1` | real test gap | busy state with no Pending would dereference nil under mutant; test only busy-with-pending and idle |
| 175 | `Reader.Sidebar:INVERT_LOGICAL#1` | real test gap | Character with no preferred image must be omitted; only characters with images are tested |

### internal/bootstrap (3)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 82 | `App.Close:ARITHMETIC_BASE#1` | real test gap | App.Close timeout arithmetic; tests close an idle App only |
| 132 | `wire:CONDITIONALS_NEGATION#5` | real test gap | nil Log fallback vs provided logger untested; mutant leaves nil or discards the provided logger |
| 136 | `wire:CONDITIONALS_NEGATION#6` | real test gap | injected Env vs os.Getenv fallback untested; nil Env can panic in key lookup |

### internal/domain/rules (4)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 129 | `sortedKeys:CONDITIONALS_BOUNDARY#1` | equivalent mutant | map keys are unique, so < and <= are equivalent for distinct CharacterIDs |
| 129 | `sortedKeys:CONDITIONALS_NEGATION#1` | real test gap | sortedKeys ascending order untested; descending mutant survives |
| 148 | `nameKey:CONDITIONALS_BOUNDARY#1` | not worth a test | single-word destination "the" is a degenerate name edge |
| 194 | `addRoom:INCREMENT_DECREMENT#1` | not worth a test | addRoom collision loop is effectively unreachable through roomNamed; defensive path |

### internal/domain/story (6)

| Line | Mutant (function:type#n) | Class | Reason |
|---:|---|---|---|
| 20 | `GenerateName:CONDITIONALS_BOUNDARY#1` | equivalent mutant | n >= highest assigns the same value as n > highest when equal |
| 20 | `GenerateName:INVERT_LOGICAL#1` | real test gap | max ordinal must not depend on input order; test lists names in ascending order |
| 31 | `DefaultDisplayName:CONDITIONALS_BOUNDARY#1` | equivalent mutant | cut==0 leaves a stem with no further underscore, which returns the stable name anyway |
| 33 | `NewOpening:CONDITIONALS_NEGATION#2` | real test gap | NewOpening ActiveSwipeIndex for more than one Scenario untested; test world has one Scenario |
| 35 | `DefaultDisplayName:CONDITIONALS_BOUNDARY#2` | not worth a test | ordinal 0 is not generated by GenerateName; edge input |
| 40 | `DefaultDisplayName:CONDITIONALS_BOUNDARY#3` | not worth a test | stem starting with underscore is a weird hand-written name edge |

## 10 most important real test gaps

1. **Prompt injection filter untested** — `internal/application/prompt/sanitize.go:24` (`sanitizeForPrompt`, 7 lived mutants): no test covers `{{...}}` player text; every condition/boundary mutation survives. Add direct cases for `{{user}}`, `{{ persona }}`, malformed `{{`, trailing braces, and rune-boundary cases.

2. **Image path traversal / symlink containment untested** — `internal/adapters/http/server/images.go:17–18,30,34,38` (8 lived mutants): only `../` is tested; backslash, repeated slash, leading slash, and especially `insideRoot` symlink escapes (scenario 4 lives in another package) are not independently pinned. This is the clearest security-boundary gap.

3. **Job bookkeeping and retry/state race gaps** — `internal/application/job/job.go:86` (`forget` could delete a newer Job), `load.go:125` (quantifier agent enablement), `load.go:46,145,148` (Action/history window in prompts): all five mutants live because job tests do not assert prompt contents or a second Job replacing the first.

4. **Busy state pending-row semantics untested** — `internal/application/busy/busy.go:248,310` (6 lived): changing pending text does not bump the revision; Save success/failure and `Do` do not pin whether the pending row clears. This is visible UI state/revision correctness.

5. **Prompt token budget arithmetic untested** — `internal/application/prompt/budget.go:43–75,202–203` (many lived): `inputLimit`, `historySpace`, `responseTokens`, `ClampedMaxTokens`, and `cut` allowed-space calculations all survive. Tests only check `0 < maxTokens < context`; assert exact values and overflow boundaries.

6. **Prompt history cut/order/wrapping untested** — `internal/application/prompt/assemble.go:76–100,177` and `layers.go:154`: `historyCut`, `dropUntilFits`, `inIDOrder`, and history close-tag append mutations survive; tests check only that some messages are dropped, not which ones or that the kept prefix/wrapping is correct.

7. **Model-call error classification/retry untested** — `internal/application/calls/calls.go:121–122,159` and `calls.go:169`: `asModelError` drops `ModelError`/`MissingKeyError` pass-through under the mutant, retry Stop/live conditions are not covered, and `firstNonEmpty` fallback for recorded backend/model is unasserted.

8. **Persona fallback returns empty nil key** — `internal/application/games/games.go:163`: when the requested Persona exists but belongs to another World, the mutant returns `("", nil)` instead of falling back; no test covers that branch.

9. **Renderer weak assertions on FailureBanner and NewGameForm** — `internal/adapters/http/render/render.go:164,176,230,240`: the template smoke test accepts an early empty form, and the banner test does not reject “last call succeeded” on a degraded Role with a backend; both mutants live despite template tests running.

10. **LLM request/response boundary gaps** — `internal/adapters/llm/llm.go:55,119,123,129,153`: the empty-system-message test checks only count (so swapping empty/non-empty survives), `head` tests only length/ellipsis (not valid UTF-8 or near-limit prefix), and error-object fallback is unpinned. Also `views.go:85` would dereference nil Pending in busy state and `server.go:149` would dereference nil Game when no Game is active — both untested happy-path assumptions.


## Practicality assessment

- **Time:** ~4.5 minutes for the whole 8k-line module at 2 workers, with per-package times 0.3–32 s. That is fast enough for a periodic/full-gate mutation audit and for targeted `gremlins unleash ./internal/<pkg>` after a feature, but not for the 1–5 s per-edit loop. Gremlins also supports `--diff` and `--mutant`, which would be the right way to use it in an agent loop on one change.
- **Noise / volume:** 157 lived out of 744 mutants; 136 are real gaps by our classification, heavily concentrated in `internal/application/prompt` (72 lived, 40% efficacy) because its tests assert substrings/shape rather than exact prompt bytes. That is useful signal, but reviewing 157 mutants by hand is substantial; fix the top-10 groups first and tighten prompt tests to raise efficacy quickly.
- **Equivalent / low-value mutants:** 9 equivalent (mostly arithmetic/sentinel boundary or iota-shift cases) and 12 not worth a test (mock doubles, log text, degenerate inputs). About 13% of LIVED were not useful work.
- **Tool caveat (Gremlins v0.9.2):** the JSON/console `original`/`mutated` lines come from a raw token swap, while the compiled mutant comes from printing the mutated AST. For nested same-precedence logical operators the two differ: at `internal/application/busy/busy.go:248` `INVERT_LOGICAL#4`, Gremlins reports `a || b && c` but compiles `(a || b) && c` (equivalent in context). I verified manually that the reported source mutant is killed by `TestOnlyAVisibleChangeBumps`, while Gremlins reported LIVED for the actual compiled mutant. Inspect the function/line and context, not only the displayed diff.
- **Cross-package caveat:** per-package runs only execute that package's tests. Several lived mutants in server/render/bootstrap would be touched by scenario tests in other packages (e.g. visual_sidebar scenario 4 symlink test); a full-module or `--cross-package` run would give a more accurate whole-suite score at higher cost.
- **Verdict:** practical and worth keeping as a periodic package-level audit / agent-triggered `--mutant` loop, not as a per-edit check. Its false-positive rate from equivalent/not-worth mutants is moderate, and the displayed-diff issue requires care, but the real gaps it found (prompt filtering, symlink containment, state/revision and error-classification branches) are high value.

## Exact commands used

```bash
export PATH=$HOME/.local/go/bin:$HOME/go/bin:$PATH
go install github.com/go-gremlins/gremlins/cmd/gremlins@latest
# per package, output outside module to keep 2 workers:
nice -n 10 gremlins unleash ./<package> --workers 2 --output /tmp/gremlins-run/<slug>.json > /tmp/gremlins-run/<slug>.out 2>&1
# batch runner used:
nice -n 10 python3 tmp/gremlins/run_gremlins.py <packages...>
# llm rerun excluding recursive mock subpackage:
nice -n 10 gremlins unleash ./internal/adapters/llm --workers 2 --exclude-files 'mock/mock\.go' --output /tmp/gremlins-run/internal_adapters_llm.json > /tmp/gremlins-run/internal_adapters_llm.out 2>&1
git diff --exit-code   # checked after every package
# raw artifacts: tmp/gremlins/*.json, tmp/gremlins/*.out, tmp/gremlins/timings.tsv, tmp/gremlins/package_summary.tsv, tmp/gremlins/lived_classified.tsv
```
