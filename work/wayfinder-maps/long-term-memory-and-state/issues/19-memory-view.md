# Decide the memory view of the dashboard

Type: prototype (HITL)
Status: resolved
Blocked by: 17, 20

## Question

How does a person read, edit and keep a memory entry in the dashboard? The answer is a rough prototype that the owner reacts to, made with `/impeccable` and `/prototype`, and the decisions a build ticket needs.

## Context

- **The rule** (map Notes, "The memory in principle"). The oldest memory entry leaves the prompt when the list passes its space, and it stays stored. A person can keep or edit an entry in the memory view.
- **What exists** ([Build the scene entries](17-build-scene-entries.md), Answer). The entries are rows of the table `memory_entries`, each tied to the Swipe whose Job wrote it. An entry never changes. The prompt drops the oldest entries first. No dashboard part shows them yet. Their write raises the story change kind.
- **The size** (same Answer). At Cycle 100 of the check trial, the list held 36 entries (about 8,000 tokens). The prompt showed 34 of them.
- **Questions to settle.** These are suspected, and the prototype sharpens them:
  - where the view lives in the dashboard;
  - what an edit is when an entry "never changes", for example a new version tied to the person's edit;
  - what "keep" does to the space of the list;
  - how an entry shows that it left the prompt;
  - what an edit does on a Retry or a swipe switch.
- Read `docs/diataxis/reference/frontend/dashboard.md` and `docs/diataxis/explanation/dashboard_design.md` first (map Notes, "UI").

## Answer

Decided on 2026-12-05 by the owner, after reading the [prototype](../assets/memory-view-prototype/index.html) and [its notes](../assets/memory-view-prototype/NOTES.md). The owner made the four choices marked (owner). The coordinator proposed the points marked (crew default), showed them to the owner, and the owner left them as proposed.

- **Where (owner).** A Memory tab beside the Game tab (variant A), for the active Game. It takes two parts of variant C: the line that names the entry a keep pushes out, and the list of versions of an entry. Each entry has "Read its Messages", which opens the Messages it covers, read only.
- **An edit (owner).** An edit is a new version beside the writer's version, and the writer's entry never changes. The prompt shows the newest version, and "Use the writer's text" goes back to it. The range of Messages is fixed and shows as text, because the writer's next call starts at the first Message that no entry covers (`HistoryCut::writer_calls`).
- **Keep (owner).** A kept entry counts in the list's space and stays in story order, so the oldest entries that are not kept leave sooner. In the trial, keeping `#1329–#1336` (214 tokens) pushes out `#1340–#1344` (238 tokens), and the prompt still shows 34 of 36. Before the person confirms a keep, the view names the entry that leaves.
- **Retry and swipe switch (owner).** The edit and the keep belong to the entry, so to the Swipe that holds it. A Retry of that Message shows the new Swipe's own entries. A switch back shows the edit again.
- **Crew defaults.**
  - An entry that left the prompt stays in place, dimmed and labelled "Left the prompt", above one divider. The tab heads the list with a count such as "34 of 36 entries in the prompt".
  - The Opening shows first, read only, marked "Always in the prompt".
  - The next writer call reads the version that the prompt shows, so a corrected story time carries on.
  - A failed writer call shows a row "Not written yet: Messages #A–#B" until the next cut writes them.
  - No action drops an entry from the prompt early. No mark shows on an entry whose Messages a person edited later; that stays with the open item "An edit of an older Message" of the map.
  - A keep and an edit are refused while the Game is busy, like every other change. A keep that would fill the space with kept entries alone is refused.
  - A Game that is not the active one shows its memory read only.
- **The scroll-back stays separate (owner).** The owner asked whether one message history, as in a visual novel's backlog, should hold both the Messages and the memory entries. The owner kept the Memory tab. A later scroll-back ([the seed](../../../issues/pending/19-story-scroll-back.md)) could show each entry as a header above the Messages it covers, because an entry covers a fixed range.
- **The build** is [Build the memory view](../../../issues/pending/61-feature-build-memory-view.md).
