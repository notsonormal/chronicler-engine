# Grilling: which concepts go through the first pass

Type: grilling
Status: open

## Question

Which one or two concepts go through the first concept pass (map Notes: the concept pass)?

The first pass has two jobs. It shows what one pass costs and what it gains. It also tests the working rule of the map Notes. So a good first concept has a sentence that is wrong or missing today, a known difference in the code, and a check that a guardrail could do.

Candidates from [the reframe report](../assets/reframe-report.md), sections 9.3 and 6.1:

- **The storage position** (ports and adapters, with a port only where two adapters exist). `docs/diataxis/reference/architecture_system.md` says "port traits only". Nine files of `src/application/` hold `Storage` (known, 2026-12-03). "Persistence boundary" names the allowed set and no file lists it.
- **Single writer.** Five rule texts in four docs state it, and one instance has a name ("the writer rule"). The research found a second writer of the Game record.
- **The server-rendered screen.** `AGENTS.md` and `README.md` say "HTMX dashboard". The dashboard forbids the common htmx habit.
- **What the engine is, in one line.** This candidate comes from the third group of words. [Grilling: what the engine is, in one line](03-grilling-one-line-description.md) decides its sentence.

Decide also: one concept or two, and whether the two come from different groups of the scope.

## Done when

The owner has named the concepts. For each one, the ticket records the reference doc that will hold its sentence, and the row of `../../code-concepts/assets/research-10-docs-vs-code.md` that lists its differences, if one exists. [Task: the first concept pass](07-task-first-concept-pass.md) is split into one ticket for each concept when the owner names two.
