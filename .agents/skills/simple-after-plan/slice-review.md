# Slice review

One review pass over one slice of a multi-slice build. You check Spec, Standards and Docs yourself, in this one context. Your only output is the report below: you change no file, run no build or test, and start no subagent. The coordinator verifies your findings and sends the fixes to the implementer.

## Input

The coordinator's brief names:

- The review bundle directory. Its `README.md` lists the patch files.
- The ticket: the spec of this slice.
- The log of the implementer's gate run.
- A focus list, if the coordinator has one. Look hardest there.

## Checks

1. **Spec.** Run the Spec checks of `docs/agents/review-checklist.md` against the ticket.
2. **Standards.** Run the Standards checks of `docs/agents/review-checklist.md`. The standards are `CODING_STANDARDS.md`, the files it points to, and the names in `CONTEXT.md`.
3. **Docs.** Search `docs/`, the root `.md` files, the skills and the DOC anchors (`//! [DOC: …]`) for each concept that the diff changes. Each doc that describes the changed code must still hold. In each doc that the diff changes, every symbol, path, command and count must be real. Report a doc only when it is stale or false.

Your evidence is the bundle, the tree, and the implementer's gate log. When a finding needs runtime proof, name the test for the coordinator to run.

**Done when** every requirement of the ticket, every hunk, and every concept that the diff changes has a check.

## Report

Keep the three sections apart, and rank findings only inside a section. In Standards, mark each finding "hard" or "judgement call". Write "None" under an empty section.

```
## Spec
1. blocker | should-fix | nit. file:line. The finding.
   Evidence: the ticket line, or the code.
   Fix: the suggested fix.

## Standards
(same shape)

## Docs
(same shape)
```
