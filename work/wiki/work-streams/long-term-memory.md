# Work stream: long-term memory

Goal: long play keeps the facts that left the history, the time that passed, and what each Character knows.

## Where the work lives

- Closed maps: [Long-term memory and state](../../_closed/long-term-memory-and-state/map.md) (closed 2026-12-06; `long-term-memory-2` merged to `main`), [Prompt flexibility](../../_closed/prompt-flexibility/map.md), and [Layout trials](../../_closed/layout-trials/map.md).
- Follow-on map and open issues (split out on 2026-12-06): [Characters and Personas in the dashboard](../../wayfinder-maps/character-and-persona-editor/map.md) (took card tickets [09](../../wayfinder-maps/character-and-persona-editor/issues/09-prototype-keyed-mode-probe.md), [10](../../wayfinder-maps/character-and-persona-editor/issues/10-task-build-card-structure.md), [11](../../wayfinder-maps/character-and-persona-editor/issues/11-task-build-card-changes.md)); parked one-off issues [61](../../issues/pending/61-feature-build-memory-view.md) and [62](../../issues/pending/62-question-memory-type-a-person-chooses.md).
- Closed issues: [28](../../issues/closed/28-chore-fix-the-long-term-memory-2-review-findings.md).
- Related reports: [Audits](../reports/audits.md).
- Evidence: `~/.local/share/chronicler-evidence/long-term-memory-and-state/`.

## Key context

- **Memory design boundaries (closed map):** no part of memory is text rewritten from an earlier summary version, and story memory writes happen after the response while the player reads. The 100-Cycle Destination trial was not run before the map closed on 2026-12-06.
- **2026-12-17 — card changes built:** [ticket 11](../../wayfinder-maps/character-and-persona-editor/issues/11-task-build-card-changes.md) of the Characters and Personas map stores the card changes of one Game (migration 53) and lays them over the author's card in each call. Its 100-Cycle check trial ([report](../../wayfinder-maps/character-and-persona-editor/assets/card-changes-trial.md)) recorded 7 relationship changes, 0 refusals and 0 secret leaks. It is on `character-and-persona-editor/integration`, waiting for the owner's merge approval.
