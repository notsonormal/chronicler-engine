# A doc sentence that fails Vale reaches a commit and blocks every gate after it

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Vale runs only in the full gate and in `build.py vale`. A commit can hold a sentence that fails Vale, and then the full gate of every agent fails on it. Must Vale run before a commit, or earlier in the loop?

## Context

Source: `/retro` 2026-11-08, the coordinator session of statechart-models tickets 08, 10, 11, 12, 13 and 16 (`01a1bd22`), and its subagent sessions (t08 `3d5d0267`, t10 `9340bd47`, t12 `549a889a`).

- **known** Commit `25db6ee5` (an owner edit of `AGENTS.md`) held a sentence of more than 25 words. Every full gate after it failed at the Vale step, which comes before clippy and the tests.
- **known** t08 ran `sleep 240; python build.py vale` and waited 4 minutes for another agent to fix the line. t10 hit the same failure 3 times.
- **known** t12's first full gate failed on Vale because a new scenario heading had more than 25 words. `build.py vale` costs under 1 s, and the full gate costs minutes.
- **known** The pre-commit hook regenerates the indexes (`scripts/precommit_regenerate.py`), but it does not run Vale.
- **known** Again on 2026-11-09: commit `4e3522bb` (an owner edit of `AGENTS.md`, the delegation rule) held a sentence of 39 words. The full gate of statechart-models ticket 14 failed at the Vale step. I split the sentence into a list and ran the gate again (6 more minutes).
- **known** Again twice on 2026-11-28, in issue 28 of `long-term-memory-2`. The phase B implementer (`f891c5b7`) added a long sentence to the rule 13 comment of `walker_rows.rs`. The pre-commit hook copied it into the generated `guardrails.md`, and the next `--no-browser` failed at Vale (fix commit `d0c84fc1`). The coordinator committed `13d4d972` before it read the failed `build.py vale` result (fix commit `e1f672e5`). Option A would catch both: the hook regenerates `guardrails.md` before the commit.

## Options to decide

- **A.** The pre-commit hook runs Vale on the staged `.md` files and refuses the commit on an error.
- **B.** The Development Loop table says: after a docs or spec edit, run `build.py vale` before the full gate.
- **C.** Both.

## Recurrence (2026-11-29, unclebob ticket 19, implementer session `6e338ec5`)

- **known** The two fix rounds after the reviews rewrote prose in `AGENTS.md`, `ENVIRONMENT.md`, `guardrails.md` and three `SKILL.md` files. The check list of each brief was `py-tests`, `clippy` and `validate-docs`, so Vale did not run on those edits. `build.py clippy` runs fmt, clippy and the guardrails, not Vale. The coordinator ran `build.py vale` afterwards, and it passed (under 1 s).
- **known** In the ticket 22 doc fixes on 2026-11-30, Vale rejected a sentence of more than 25 words in `tests/AGENTS.md` that `validate-docs` had passed.
- **inferred** A fourth option: `build.py validate-docs` also runs Vale, so the check list an agent is usually given covers prose.

## Recurrence (2026-12-05, invariant-audit ticket 05, coordinator session `01a24807`)

- **known** Four full or `--no-browser` gates failed at Vale on new spec text, in four sessions: implementer 1 at 21:23 (`screen.md` I.6, over 25 words), implementer 2 at 21:45 (`screen.md` I.7), the code-review fixer at 21:53 (I.7 again, and a `storage.md` paragraph of more than six sentences), and the coordinator at 22:09 (`reset.md` I.1). Each fix was a one-sentence split, then a gate run again.
- **known** The coordinator's brief to "Apply review fixes" (`01a2483d`) changed four docs and asked only for `clippy` and `test-pattern`. Vale did not run on those edits until the coordinator's full gate failed on them.
- **inferred** Option D (`validate-docs` also runs Vale), or Vale in `clippy`, would have caught all four in the session that wrote the sentence.

## Recurrence (2026-12-08, issue 68, coordinator session `01a25333`)

- **known** The coordinator fixed 16 document-review findings in `ENVIRONMENT.md` and other docs, then ran the full gate. It failed at Vale on two of those edits (a semicolon, a sentence of more than 25 words). The strong-implementer's own gate had failed at Vale earlier in the same effort (see ticket 153).

## Comments

- 2026-12-06, recurrence: the issue 54 implementer (session `01a24b51-b662`) first learned in `--no-browser` that its `ENVIRONMENT.md` sentence was over 25 words; the issue 55 implementer hit a Vale semicolon error the same way.
- 2026-12-06, recurrence: the Game management ticket-02 implementer (session `01a24bb3-5d04`) first met Vale at its `--no-browser` run (14:17), after `clippy` and `test-pattern` had passed. It took two more `--no-browser` runs to clear one sentence of more than 25 words in `narrator_mode.md`. The second run was wasted because the Failures block showed a warning instead of the error: see 148 (closed 2026-12-06: the Failures block now shows the Vale errors).
- 2026-12-09, recurrence: the issue 59 coordinator (session `01a24bc7`) applied 21 document-review fixes and ran only `clippy` and `test-pattern`. The full gate then failed at Vale on three sentences of more than 25 words (`agent_system.md:74`, `prompt_system.md:66` and `:132`), each a merge of two review suggestions.
- 2026-12-09, recurrence: the issue 59 implementer (session `01a25c63-606f`) learned of `build.py vale` only from `--help`; Vale then found three sentences of more than 25 words (`CONTEXT.md:23`, `prompt_system.md:133`, `browser_games.md:157`).
- 2026-12-12, recurrence: commit `93ecdf07` on `main` added a 26-word sentence at `AGENTS.md:17`. Issue 78's full gate on the `memory-budget` branch failed at Vale on that line until `f39730ef` split it. Earlier in issue 78 (`01a269fa`), a new sentence in `prompt_system.md:98` also failed Vale in a gate run before it was split.
- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- Ticket 12 ran only `browser`, `clippy` and `test-pattern`. Its review found `validate_feature_spec.py` failing (5 untagged `run_full_stack_batch_*`) and Vale failing (3 sentences over 25 words); fixing them cost a review round, commit `96421b8d` and another full gate. Proposal: run `validate_feature_spec.py` and `vale_lint.py` inside the `clippy` step.
