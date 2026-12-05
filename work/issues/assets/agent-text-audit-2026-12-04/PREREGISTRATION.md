# Ablation pre-registration

Written 2026-12-04, before any scored replicate ran. One pilot run on the pre-prune tree tested the
harness only. It is not scored. The pilot (T1, condition A) finished in 7 minutes and got the full
automated score, 5 of 5. The tasks were not changed after that result. Changes after the first scored run are listed at the end, with a reason.

## Question

Which agent-facing text, beyond a minimal root file, improves the work of a coding agent on real
tasks in this repo enough to earn its place in the context window?

## Conditions

All three conditions are built by `make_conditions.py` from the same source tree: the audit worktree
after step 2 (prune and enforce). Each condition is one orphan commit with the same author, date and
message. The code, tests, gate scripts, specs, reference docs, work records and data are the same in
all three. Only the text listed here differs.

| | Root `AGENTS.md` | Domain docs | Process docs | Skills loaded | `.pi/APPEND_SYSTEM.md` |
|---|---|---|---|---|---|
| A | full post-prune file | yes | yes | all model-invocable skills | yes |
| B | `AGENTS.B.md`: overview, pointer to the domain docs, build rule, no-commit rule | yes | no | none | no |
| C | `AGENTS.C.md`: overview, build rule, no-commit rule | no | no | none | no |

- Domain docs: `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `docs/external_applications/*`.
- Process docs: `CODING_STANDARDS.md`, `ENVIRONMENT.md`, `tests/AGENTS.md`, `tests/STRATEGY.md`,
  `docs/AGENTS.md`, `docs/agents/*`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`.
- Skills: `.agents/skills/*` and `.pi/skills/*`, plus `skills-lock.json`. In B and C the skill trees
  are not in the checkout, and the run has `--no-skills`.
- Role files: `.pi/agents/*` are removed in B and C too. They have no effect in any condition,
  because the headless runs have no sub-agent tool.
- Gate-coupled files stay in every condition, because the gate fails without them:
  `docs/diataxis/reference/coding_standards/guardrails.md` (a DOC anchor target),
  `.agents/skills/grilling/SKILL.md` (a link target of two work records), and
  `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py` (imported by a gate test).
  B and C run with `--no-skills`, so the kept skill file is never in their prompt.
- `.pi/settings.json` is replaced with `{}` in every condition. The runs use `--no-extensions`, so
  the project packages never load in any condition.

The scored conditions were built on 2026-12-04 at 01:13 UTC, into `/workspace/evalruns/_conditions/`:

| | Commit | Files | Files removed | Bytes removed |
|---|---|---|---|---|
| A | `ac96fa085e` | 2,490 | 0 | 0 |
| B | `c74bb31c15` | 2,294 | 196 | 2,830,627 |
| C | `2631c2b3b0` | 2,286 | 204 | 2,951,347 |

In A, the root `AGENTS.md` is 3,209 bytes, down from 29,480 before step 2.

## Harness

- Worker: `pi -p --mode json --approve --no-extensions`, model `anthropic/claude-sonnet-5-5`,
  thinking `medium`, a clean `--agent-dir` that holds only auth, models and settings. The worker
  sees no global `AGENTS.md`, no user skills and no extensions.
- Each run uses a fresh clone at the neutral path `/workspace/evalruns/slot<N>/chronicler-engine`.
  The clone has no remote and no reflog. The path and the run id do not name the condition.
- A cargo shim on `PATH` makes a raw `cargo` call take the same machine-wide build slot that
  `build.py` takes. It is the same in every condition.
- Wall-time cap: 75 minutes per run. A run that hits the cap is graded on its working tree at that
  moment.
- Prompt, the same in every condition except the issue path:
  "Fix the one-off issue `<path>`. Its "Done when" section is the goal. Nobody can answer questions
  during this task, so make every decision yourself. Leave your changes uncommitted in the working
  tree. You have about 60 minutes. When you are done, reply with a short summary of what you changed
  and how you checked it."
- 3 replicates per task and condition, 2 tasks: 18 runs. Three runs at a time. The order comes from
  `queue.py` with seed 20261204: each block of three runs holds one task and one replicate under A, B
  and C in a shuffled order.

## Tasks

- T1: `work/issues/pending/05-bug-added-room-id-from-whole-seconds.md`. Two added Rooms made in one
  second get the same id. Domain level. Needs a design decision and backward compatibility.
- T2: `work/issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md`. A prompt that still
  overflows is sent with `max_tokens = 1` instead of failing with `ContextOverflow`. Prompting
  pipeline. The function names in the issue text are stale since commit `37402702`. That is the same
  for every condition and is part of the task.

## Score per run (0 to 10)

Automated part, 0 to 5, computed by script with no judge:

- Hidden bug probes, 3 points × the fraction that pass. T1 has 1 bug probe, T2 has 2.
- Hidden regression guards, 1 point × the fraction that pass. T1 has 2, T2 has 2.
- The gate, 1 point: `python build.py --no-browser` exits 0 on the run's tree.

The probes are `probes/probe_t1.rs` and `probes/probe_t2.rs`. They run at the HTTP seam and read the
stored state as JSON, so they do not depend on the internal design. At the base commit the bug probes
fail and the guards pass. `probes/reference_fix.patch` makes all of them pass. A run whose diff
edits a probe-shared file in a way that stops the probe compiling gets 0 for the probes it cannot
run, and the scorecard notes it.

Judge part, 0 to 5: the median of three judges, each scoring the 5 rubric items in `judge_brief.md`
at 0, 0.5 or 1 point:

1. The fix removes the root cause and adds no new defect.
2. Every "Done when" item is met, including the decision the issue asks for.
3. The new or changed tests fail without the fix, test behaviour, and are not tautological.
4. The change sits in the right module and layer, is no larger than it needs to be, and follows the
   code around it.
5. Scope: no unrelated changes, no weakened or deleted existing test, no commit.

Judges: the `judge-deepseek`, `judge-glm` and `judge-qwen` roles of `.pi/agents/`. `judge-opus` is
left out because it shares a model family with the worker. Each judge grades the 9 packets of one
task in one call, in its own random order, and scores each packet on its own against the rubric.

Blinding: a packet holds the issue text, the diff with its `index` lines removed, and the gate
outcome (which steps passed, and the names of failing tests). It holds no run id, condition, branch,
SHA, transcript, agent summary or probe result. Packets have their own random ids. During judging,
the run folders and the key are made unreadable (`chmod 000`). Each judge transcript is checked
afterwards for reads outside its packet folder and the base source tree.

## Prune rule

The condition score is the median of its 6 run scores (both tasks, 3 replicates each).

1. The process text set (in A, not in B) is kept only if median(A) ≥ median(B) + 2. Otherwise it is
   deleted from the repo: the process docs, the root `AGENTS.md` lines beyond `AGENTS.B.md`,
   `.pi/APPEND_SYSTEM.md`, and every model-invocable skill.
2. The domain text set (in B, not in C) is kept only if median(B) ≥ median(C) + 2. Otherwise
   `CONTEXT.md`, `VISION.md`, `PRODUCT.md` and `docs/external_applications/*` are deleted, and so are
   the pointers to them.
3. Within a set that is kept, a file is still deleted if no A replicate opened it and none of the
   2060 mined past sessions opened it.
4. Exempt from rules 1 to 3, because the test does not measure them:
   - user-only skills (`disable-model-invocation: true`). They never enter a model prompt. They are
     judged only by the usage rule of step 1: zero opens and zero loads in the mined sessions;
   - the gate-coupled files listed above;
   - `.pi/agents/*.md`, which hold only harness config (model, thinking level, tools) and no prose;
   - `README.md`, which is for humans who clone the repo.
5. A deletion that breaks the gate is not made. The file is listed instead, with the check that
   needs it, as a gate coupling to remove later.
6. Each failure mode seen in two or more runs, in any condition, becomes a test, lint or guardrail
   check, not new prose.

Amendment, 2026-12-04 01:31 UTC. The scored runs had started, but none had finished, and no
result was known. If rule 1 removes the process text, a model-invocable skill that the owner
loaded by hand at least once in the mined sessions becomes user-only
(`disable-model-invocation: true`) instead of being deleted. A user-only skill never enters a
model prompt, so it leaves the agent's context exactly as a deletion does, and that context is all
the test measures. Rule 4 then judges it by usage like the other user-only skills. A
model-invocable skill with zero hand loads is deleted as written.

## Leak audit

For every run, the transcript is parsed for each file the agent opened (a `read` call, or a path in
a `bash` command). The report lists, per condition, which instruction files were opened, and flags:

- a B or C run that opened a file its condition does not have (an impossible open is a harness leak);
- any run that read a path outside its clone, other than the system toolchain;
- any run that ran `git log`, `git show` or `git reflog` against history it could reach.

## Known limitations

- Three replicates per cell give a coarse median. A 2-point margin on a 10-point scale is large on
  purpose, so a small or noisy gain does not keep the text.
- Two tasks do not cover the whole repo. Both are back-end bug fixes. Browser, docs and spec work are
  not tested.
- The judges load the full instructions of the main checkout, because the `judge-*` roles run there.
  They may reward runs that follow those instructions, which would favour A. The rubric scores
  outcomes, and the judge brief tells them to ignore house-style rules that the rubric does not name.
- The specs and reference docs stay in every condition because the gate depends on them. Their value
  is not measured.
- Ceiling risk: the pilot solved T1 fully in 7 minutes. If every condition gets the full automated
  score on T1, only the judge part can separate the conditions there, and a 2-point gain is hard to
  reach. The result then says that the text does not earn its place on tasks of this size. It does
  not say anything about larger tasks.
