# Measure what each after-build review finds

Source: the owner, 2026-12-10, after reading the Anthropic post "Unhobbling agent harnesses" (https://claude.dev/blog/unhobbling-agent-harnesses/). The reviews "always find issues", so the question is not whether they find something. The question is whether each one adds quality that the other steps do not.

## Why

- Three skills run checks after a build: `simple-after-plan`, `chronicler-after-plan-workflow` and `chronicler-after-plan-workflow-plus-review`. The last one runs four review subagents, the comment fixer, the full gate and a mutation run.
- The post recommends one check of finished work against clear criteria. The after-build skills do check finished work, so they fit that advice. What nobody has measured is the overlap: how many accepted findings only one step found.
- The agent-text audit (`work/issues/assets/agent-text-audit-2026-12-04/RESULTS.md`) could not see this. Its headless runs had no sub-agent tool and loaded no skill.

## Steps

1. A read-only study of the runs of the three skills from 2026-10-09 to 2026-12-09 writes `../assets/72-review-yield/REPORT.md`: per step, the accepted findings, the findings no other step found, their weight, and the cost.
2. The owner decides what, if anything, changes in the three skills.

## Comments

- 2026-12-10: step 1 done: [REPORT.md](../assets/72-review-yield/REPORT.md). 67 runs in the period, 19 read in full. `/code-review` (mostly its Spec reviewer) and the document review found almost all the findings that no other step found. Thermo-nuclear review, antipattern checker, the plan check and the mutation run found no unique serious defect. The comment fixer damaged something needed in 5 of 18 runs. Weights are the reviewer's judgement; the plus-review numbers rest on 6 runs. The lead's spot check of run R03 (`MEASURE_CLAMPED_TEXT`) matched the transcript.
- 2026-12-10, owner: remove the `/antipattern-checker` step from `chronicler-after-plan-workflow-plus-review`. The skill stays, as a lens that `/code-review` and `thermo-nuclear-code-quality-review` load. Keep the comment fixer as it is. Keep the mutation run in the plus-review skill, which runs rarely and after large branches. Keep `chronicler-after-plan-workflow`.
