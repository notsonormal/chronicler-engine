# Ablation result, 2026-12-04

Written after unblinding. The rule and the conditions are in `PREREGISTRATION.md`, unchanged.
The full table is `/workspace/evalruns/scored/scorecard.md` and `scorecard.json`. The judge
answers are in `/workspace/evalruns/judging/answers/`.

## Scores

| Condition | Median of 6 | T1 median | T2 median | Total cost | Median wall time |
|---|---|---|---|---|---|
| A: full text | 9.75 | 10.0 | 9.0 | $0.72 | 742 s |
| B: domain docs only | 9.75 | 10.0 | 9.5 | $0.63 | 434 s |
| C: minimal root file | 10.0 | 10.0 | 10.0 | $0.68 | 597 s |

- Process set (A against B): difference 0.0, needed +2.0. Fails rule 1.
- Domain set (B against C): difference -0.25, needed +2.0. Fails rule 2.
- No set lost 2 points or more on one task, so no text is flagged as harmful.

## What the test could and could not see

- The automated half was at its ceiling. All 18 runs passed the gate and every hidden probe. Only
  the judge half separated the runs.
- With B at 9.75, A could reach at most 10.0. A gain of 2 points was not possible. This was the
  ceiling risk named in the pre-registration. The result says the text did not help on two small,
  fully specified back-end bug fixes. It says nothing about larger or open-ended work.
- No A run opened a process doc or loaded a skill. The text reached the agents only through the
  root `AGENTS.md`, `.pi/APPEND_SYSTEM.md` and the skill descriptions in the prompt. One B run opened
  `CONTEXT.md`. So the test measured the injected text, not the docs it points to.
- The judges scored diffs only. Rules about how an agent talks to the owner, delegates to
  sub-agents, or stops to ask before a large change had no effect on any score. The headless runs
  had no sub-agent tool, and the prompt said that nobody could answer questions.

## Judge checks

- The leak audit of the six judge transcripts is clean: no read outside `/workspace/evalruns/judging/`,
  no git, cargo or `build.py` call. Each judge ran on its own role's model.
- `judge-qwen` got item 2 wrong on three T2 packets. It said that the test checks that the LLM fake gets
  no call in a run whose diff has no such check, and the reverse for two runs whose diff has it.
  The diffs settle it: `model.calls().is_empty()` appears in 4 of the 9 diffs. Correcting those three
  items does not change any condition median.
- Sensitivity: with any one judge left out, or with the mean or the minimum of the three judges
  instead of the median, A against B stays between 0.0 and +0.25, and B against C between -0.25 and 0.0.

## Failure modes seen in two or more runs (rule 6)

| Failure mode | Runs | Conversion |
|---|---|---|
| T2: the fix fails only when no answer room is left, so a prompt a little over the limit still goes out with a shorter answer | 2, both in A | New unit test. It fails on the base tree, on one such fix and on the reference fix. It passes with a full fix from a B run, beside the 6 other token-budget tests. It lands with the fix of issue 06 |
| T2: the test checks the prompt builder, not that the LLM fake gets no call | 5 | The hidden probe `test_an_overflowing_input_fails_before_the_model_call` checks it. It lands with the fix of issue 06 |
| T1: the id is made unique only at the call site, while the Room constructor still makes clock ids | 2 | Design fit, a judgment call. No mechanical check |

The hidden probe suites missed the first failure mode: both partial fixes passed all four T2 probes,
because the overflowing Input of the probe leaves no answer room at all. The reference fix
(`probes/reference_fix.patch`) has the same gap: it fails only when no answer room is left. The
probes and the reference fix were written with the same narrow reading of the issue. Seven of the
nine T2 runs and all three judges read it as "over the input limit".

The probe suites and the new unit test are in `work/issues/assets/agent-text-audit-2026-12-04/`, and
the "Done when" sections of issues 05 and 06 name them. The scripts that ran the trial are in
[harness/](harness/README.md). The inventory of files and claims that came before the trial is in
[inventory/](inventory/README.md).

## What was applied, and the owner's decisions

Rules 1 and 2 failed, so as written the pre-registration deletes the process text and the domain
docs. The test could not see some of that text, and skills, scripts and docs still read most of
the files. So the owner decided each part. These decisions depart from the written rule.

- **Root `AGENTS.md`.** The root file stays as rewritten by the audit (3.5 KB, down from 29.5 KB).
  The lines the test could not score stay: communication, sub-agents, and "stop early and
  recommend the refactor". `.pi/APPEND_SYSTEM.md` stays. The pointers to `CODING_STANDARDS.md` and
  `ENVIRONMENT.md` were cut on 2026-12-04 and put back on 2026-12-05 by the owner. On 2026-12-05
  the owner also restored the build step list: 11 of the 12 B and C runs read
  `python build.py --help` when the root file had no list.
- **Process and domain docs (2026-12-04).** All of them stay, `PRODUCT.md` and
  `docs/external_applications/` too.
- **Skills (amendment of 2026-12-04 01:31, and the owner on 2026-12-04 and 2026-12-05).** A skill
  the owner loaded by hand, or that a kept skill runs, is user-only instead of deleted. `lavish` is
  deleted. `impeccable` is user-only. On 2026-12-05 the owner made 8 skills model-invocable
  again: `chronicler-ui-investigator`, `code-review`, `codebase-design`, `domain-modeling`,
  `grilling`, `research`, `verify-gate` and `writing-for-agents`. With `vision`, 9 of the 44 skills
  are model-invocable.
- **Rule 3.** No file is deleted: every tracked agent doc was opened in past sessions.
- **The generated structure index.** Tested in its own trial: [structure-index/](structure-index/RESULTS.md).
