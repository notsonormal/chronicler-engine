# A rule moved to another tool can leave the narrow build loop, and the plan review does not ask

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When a plan moves a check from one tool to another, who asks which build step runs the new tool, so the check does not start failing only in the full gate?

## Context

Source: `/retro` 2026-11-29, the chief-of-staff session that planned and reviewed [issue 45](../../../issues/closed/45-task-apply-the-guardrail-value-audit.md); implementer session `327c0e75-53e0-4b81-b142-455d19d09880`; doc-review session `baefb273-501f-4592-8437-f096bbd8e558`.

- **known** Issue 45 moved the test-file naming rule (G16) and the `#[ignore]` ban (G17) from the guardrails binary into `scripts/check_test_structure.py`. Its outside check proved that each moved rule still fires, in its new tool.
- **known** At that point `python build.py clippy` ran the guardrails but not `check_test_structure.py`, which only the full gate ran (`_step_plan` in `build.py`). So the move brought back, for two rules, the exact fault that ticket 101 had just closed.
- **known** The `/improve-ai-plan` and `/sharpen` review of issue 45 did not find it. The implementer and the code review did not find it either. The document review found it, from the docs.
- **known** Fixed on 2026-11-29: the narrow `clippy` step runs `check_test_structure.py` (0.65 s) before the guardrails.

## Options to decide

- **A.** One line in the plan-review skill: for each check the plan moves or adds, name the build steps that run it, and compare them with the steps that ran it before.
- **B.** A Python test in `scripts/tests/test_build_cli.py`: every check step of the full gate that takes under about 2 s also runs in the narrow `clippy` plan, unless a list names it with a reason.
- **C.** Both.
- **D.** Nothing: the document review caught it, and the fix was cheap.
