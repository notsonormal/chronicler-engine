# Bound the writer-call loop in the gate model

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 4 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-22 (VibeStack page: put the writer-call bound into the model whatever the liveness decision).

## The defect

The gate model allows a cut Job to loop through story memory writer calls without end: `TheMemoryWriterAnswers(j, TRUE)` leads to `memnext`, and `TheNextMemoryCallStarts` leads back to `memory`. TLC reported that cycle in ticket 06's liveness trials (known). The code cannot loop: `src/domain/model/history_cut.rs:82` walks the writer calls over a finite range and stops at its end (known, per the pack). So the model has a gap that the code does not.

## Done when

- The model bounds the writer calls of one cut, as the code does, and the bound cites the code.
- The existing configs still pass.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Research: the model and property checks](06-vibestack-model-checks.md): the liveness trials, deferred until this lands.
- [Run the gate model with the TLC coverage report](30-tlc-coverage-report.md).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). The loop matters only to a liveness rule such as "a Job always ends", and the model has none. No bug of a Job that never ends was found.
