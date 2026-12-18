# A report-only gate step that starts the packaged binary

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 5 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id W-60 (after the sqlite-utils 4.2.1 import crash, Willison added a test run without dev dependencies).

## The idea

One gate step, report-only at first, copies the packaged artefact into a clean folder, starts it, and checks that the server answers. Today packaging never starts the binary ([research: the process ideas](04-willison-process-ideas.md)).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). `build.py` builds no packaged artefact, so there is nothing to start. Reopen it when a build ships.
