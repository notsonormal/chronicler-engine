# Work stream: new worlds

Goal: a written way to choose and build Worlds that are fun to play in Chronicler, with at least one new World built that way and played as the check.

## Where the work lives

- Map: [Find and build Worlds worth playing](../../wayfinder-maps/new-worlds/map.md) (tickets in [its issues folder](../../wayfinder-maps/new-worlds/issues/)).
- Asset packs: [Notes for writing a World](../../wayfinder-maps/new-worlds/assets/notes-for-writing-a-world.md) (how each authored field reaches the prompt at `chronicler-engine@7b24ee88`, and a post-play troubleshooting list), [The PK Girl dossier](../../wayfinder-maps/new-worlds/assets/pk-girl-dossier.md) (facts from the decoded game, ticket 06), [a long list of source stories](../../wayfinder-maps/new-worlds/assets/research-a-long-list-of-source-stories.md) (14 unranked candidates, ticket 04), [scenarios and objectives in the family](../../wayfinder-maps/new-worlds/assets/research-scenarios-and-objectives-in-the-family.md) and [its recovered findings](../../wayfinder-maps/new-worlds/assets/research-scenarios-and-objectives-recovered.md) (ticket 03), and [what makes a World work](../../wayfinder-maps/new-worlds/assets/research-what-makes-a-world-work.md) (guides and a draft checklist, ticket 01).
- Evidence: `~/.local/share/chronicler-evidence/new-worlds/` (decoded PK Girl text in `pk-girl-decoded.txt`, `pk-girl-extracts/`, the Goodreads export `goodreads_library_export.csv` kept out of the repo as personal data, and the researcher a2 session recovery in `a2-session/`).
- Source game clone: `/workspace/pk-girl` (private repo, clones over SSH).
- Related maps: [Characters and Personas in the dashboard](../../wayfinder-maps/character-and-persona-editor/map.md) (tickets 03 Trigger ids, 10 card block, 13 World Personas, 09 keyed-mode probe), [optional game rules](../../wayfinder-maps/game-rules/map.md) (relationship meters, endings), and the closed [long-term-memory-and-state ticket 12](../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md) (the 2026-12-05 prompt-entry design).

## Key context

- **2026-12-16 — first new World picked:** the owner chose The PK Girl from ticket 04's candidates, at `chronicler-engine@7b24ee88`.
- **2026-12-16 — no checklist of rules:** ticket 02 rejected a checklist for a good story; candidates are described in facts for the owner to pick by taste, and known causes are used after play.
- **2026-12-16 — lorebook design resolved:** ticket 08 settled the lorebook design at `chronicler-engine@5a7ee773`; its build is ticket 10, after character-and-persona-editor tickets 03 and 10.
- **2026-12-17 — lorebook build plan agreed:** the owner settled the choices ticket 08 left to the build in Section 6 of [the lorebook build plan](../../wayfinder-maps/new-worlds/assets/lorebook-build-plan.md) (at `chronicler-engine@43559264`). One of them reverses the 2026-12-05 own-card view: Impersonate and Options now read the same loaded cards and lore as the Narrator. The build runs as three slices on the `new-worlds/integration` branch. The owner also wants a World that can be shared as one file (map Not yet specified).
- **2026-12-17 — lorebook built and merged:** [ticket 10](../../wayfinder-maps/new-worlds/issues/10-build-the-lorebook.md) resolved at `chronicler-engine@55c841b2`; next on the map is writing and playing The PK Girl World ([ticket 11](../../wayfinder-maps/new-worlds/issues/11-build-write-the-pk-girl-world.md)).
- **2026-12-16 — the shape of The PK Girl World decided:** [ticket 07](../../wayfinder-maps/new-worlds/issues/07-grilling-the-shape-of-the-pk-girl-world.md) resolved at `chronicler-engine@e7cb2281`; [Write The PK Girl World](../../wayfinder-maps/new-worlds/issues/11-build-write-the-pk-girl-world.md) waits for [Build the lorebook](../../wayfinder-maps/new-worlds/issues/10-build-the-lorebook.md), whose two prerequisite builds were already merged that day.
