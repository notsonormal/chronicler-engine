# Prototype: build the first Go slice in the new repo and measure it

Type: prototype
Status: open
Blocked by: 01, 02

## Question

Does Go fit Chronicler's code, and what does the first slice measure against the pass numbers? The slice is one Narration from end to end (the map's Notes, "The first slice").

## Context

- [Decide the new repo and the first slice](02-grilling-decide-the-new-repo-and-the-first-slice.md) writes the brief: the repo, the scope, the spec scenarios and the measurement steps. Add the brief here when that ticket resolves.
- [The quick outside check](01-task-install-go-and-run-the-quick-outside-check.md) installs Go and records the install commands.

## Done when

- The owner sees one Narration in the story log of the new repo, in a browser.
- The slice's tests pass, against a fake model.
- A results table compares the slice with the pass numbers, with 1 agent and with 3 at once, and records the slice's line count.
- A short fit report covers:
  - what was easy and what was hard in Go;
  - the streaming and the busy state of the Job;
  - what the guardrail check looks like.
