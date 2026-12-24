# How do people evaluate coding agents on their own repo in late 2026?

Type: research
Status: resolved
Blocked by: —

## Question

How do teams and single developers compare models for coding work on their own repository, and what makes such a comparison trustworthy?

## Answer

Report: [research-methods.md](../assets/research-methods.md), 2026-12-24, by a `researcher` sub-agent. The coordinator read it and did not open its sources, so check a source before a decision rests on it alone.

- **Tasks:** past tickets, run again from the commit before the work, are the common method. Hand-written tasks cost far too much for one person.
- **Checks:** hidden tests come first. They miss faults, and they can also refuse a right solution when they are tied to one way of building it. So a reviewer model adds what tests cannot see.
- **The reviewer model:** test it on faults that are already known, hide which model did the work, and do not let one vendor's model be the only judge of its own family.
- **Leaks:** in a study by Cursor, 63 % of the successes of one top model came from finding the known fix.
- **Repeats:** published evals use 3 to 5 runs for each task. That separates groups of models, and not models that are close.
- **Effort settings:** some routes ignore the effort setting or change it without a word. Check that it reaches the model.

The report did not find our own trial of 2026-12-04. The map's Notes link it.
