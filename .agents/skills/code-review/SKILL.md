---
name: code-review
description: Review the changes since a fixed point (commit, branch, tag, or merge-base) along two axes — Standards (does the code follow this repo's documented coding standards?) and Spec (does the code match what the originating issue/PRD asked for?). Runs both reviews in parallel sub-agents and reports them side by side. Use when the user wants to review a branch, a PR, work-in-progress changes, or asks to "review since X".
---

Two-axis review of the diff between `HEAD` and a fixed point the user supplies:

- **Standards** — does the code conform to this repo's documented coding standards?
- **Spec** — does the code faithfully implement the originating issue / PRD / spec?

Both axes run as **parallel sub-agents** so they don't pollute each other's context, then this skill aggregates their findings.

A subagent whose brief names one axis is that axis's reviewer. It runs the checks of that axis in `docs/agents/review-checklist.md` and returns its report. The process below is for the agent that runs both axes.

The issue tracker should have been provided to you. If `docs/agents/issue-tracker.md` is missing, ask the user where issues live.

## Process

### 1. Pin the fixed point

Whatever the user said is the fixed point — a commit SHA, branch name, tag, `main`, `HEAD~5`, etc. If they didn't specify one, ask for it.

Before going further, confirm the fixed point resolves (`git rev-parse <fixed-point>`) and the diff is non-empty. A bad ref or empty diff should fail here — not inside two parallel sub-agents.

### 2. Identify the spec source

Look for the originating spec, in this order:

1. Issue references in the commit messages (`#123`, `Closes #45`, GitLab `!67`, etc.) — fetch via the workflow in `docs/agents/issue-tracker.md`.
2. A path the user passed as an argument.
3. A PRD/spec file under `docs/`, `specs/`, or `.scratch/` matching the branch name or feature.
4. If nothing is found, ask the user where the spec is. If they say there isn't one, the **Spec** sub-agent will skip and report "no spec available".

### 3. Identify the standards sources

Anything in the repo that documents how code should be written, such as `CODING_STANDARDS.md` or `CONTRIBUTING.md`.

### 4. Spawn both sub-agents in parallel

Build the bundle both sub-agents read: `python scripts/prepare_review_bundle.py --ref <fixed-point>`. If the work is uncommitted (the fixed point is `HEAD`), use `--uncommitted` instead. Build the bundle after the last edit, and rebuild it if anything changes before the reviewers start. The script prints the run directory; pass that path to each sub-agent, with the file names its generated `README.md` lists. The bundle gives both reviewers the same fixed diff, even if the tree changes while they work.

Delegate both reviews at the same time, each to a `strong-reviewer` subagent.

**Standards sub-agent prompt** — include:

- The bundle directory path and its file names (the bundle's `README.md` lists them).
- The list of standards-source files you found in step 3.
- The brief: "You are the Standards reviewer. Do the Standards checks of `docs/agents/review-checklist.md`, per file or hunk where relevant. Under 400 words."

**Spec sub-agent prompt** — include:

- The bundle directory path and its patch files (the bundle's `README.md` lists them).
- The path or fetched contents of the spec.
- The brief: "You are the Spec reviewer. Do the Spec checks of `docs/agents/review-checklist.md`. Under 400 words."

If the spec is missing, skip the Spec sub-agent and note this in the final report.

### 5. Aggregate

Present the two reports under `## Standards` and `## Spec` headings, verbatim or lightly cleaned. Do **not** merge or rerank findings — the two axes are deliberately separate (see _Why two axes_).

End with a one-line summary: total findings per axis, and the worst issue _within each axis_ (if any). Don't pick a single winner across axes — that's the reranking the separation exists to prevent.

When this review is one step of a larger task, the report is not your final answer: verify the findings, have them fixed, run the checks again, and finish the task.

## Why two axes

A change can pass one axis and fail the other:

- Code that follows every standard but implements the wrong thing → **Standards pass, Spec fail.**
- Code that does exactly what the issue asked but breaks the project's conventions → **Spec pass, Standards fail.**

Reporting them separately stops one axis from masking the other.

## Extra lens

Load in the following skills to verify the review, to ensure that the suggestions are a rank improvement.

- `/antipattern-checker` (`.agents/skills/antipattern-checker/SKILL.md`)
- `/chronicler-docs-hygiene` (`.agents/skills/chronicler-docs-hygiene/SKILL.md`)