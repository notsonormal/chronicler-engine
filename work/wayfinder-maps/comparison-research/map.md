# Map: What Chronicler takes from the Willison and VibeStack comparisons

Labels: wayfinder:map
Status: open

## Destination

Each idea that the two `mrn-wiki` comparison pages say Chronicler Engine could take has a decision: adopt, reject or defer, with the evidence for it. The two pages are `comparisons/chronicler-engine-vs-willison-workflow.md` (eight ranked ideas) and `comparisons/chronicler-engine-vs-vibestack.md` (four ideas, plus the property-test note). An adopted idea leaves this map as a described change that someone can build. Building it is a later effort.

## Notes

- **Origin (owner, 2026-11-28).** The owner named the two wiki pages and asked for research tickets on them, two for each page, not run at charting. The research behind the pages already exists in the vault: for Willison, how he builds his games and projects, from eight of his repos (`raw/research-sessions/2026-11-27-willison-dev-workflow/report.md`); for VibeStack, a read of the repo at `22d3744` (`raw/research-sessions/2026-11-28-vibestack/`). This map starts from those pages and does not redo them.
- **Redrawn (owner, 2026-11-28).** The first charting read a stale clone of the vault, found no pages, and researched the subjects again. Tickets 01 and 02 came from that mistake. They are under **Out of scope**.
- **Read the vault at its current commit.** `/workspace/mrn-wiki` was fast-forwarded to `4c2376b` on 2026-11-28. Run `git -C /workspace/mrn-wiki fetch` and compare with `origin/main` before you read, and record the vault commit that you read. The vault is read-only for this map.
- **The pages read an older Chronicler.** Both pages read Chronicler at `4baba0a` (2026-11-11). This checkout is newer. So each ticket first checks every claim the idea rests on against `git rev-parse HEAD`, and records the gap as still there, changed, or closed. An idea whose gap has closed is reported as closed. It is not researched further.
- **Earlier decisions in this repo.** Several ideas touch decisions that a map has already made. Read the ticket before you recommend against it: [Decide the role of the statechart skill](../statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md) rejected a test generator and trace validation with TLC in the build, and [Research: tying a TLA+ model to code](../statechart-models/issues/02-research-tying-a-tla-model-to-code.md) ranked generated tests last. A research ticket can show that a decision should be reopened. Only the owner reopens it.
- **Research, not decision.** A ticket gives the evidence for each idea and a recommendation, labelled as a recommendation. The owner decides. The decision tickets graduate from **Not yet specified** when the research is in.
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at the recorded HEAD, a vault path at the recorded vault commit, or a URL with a date. A cost is guessed unless something measured it.
- **Where the packs go.** `work/wayfinder-maps/comparison-research/assets/research-<ticket-slug>.md`, one for each ticket.
- **Skills.** `/research`. For the review ideas, read `.agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md` and `.agents/skills/code-review/SKILL.md`. For the model ideas, read `.agents/skills/verify-gate/SKILL.md`.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

## Not yet specified

- **The decision on each idea.** After each research ticket, the owner decides adopt, reject or defer for each idea it covers. Whether that takes one grilling ticket for each research ticket, or one for the whole map, depends on how many ideas survive the check against HEAD.
- **How an adopted idea leaves the map.** A one-off issue in `work/issues/pending/`, a ticket on an open map that owns the area (for example a verify-gate change), or a new map. This depends on the size of each adopted idea.
- **Ideas that overlap across the two pages.** Both pages touch review and checks: Willison's idea 2 (put back a failing-test step) and VibeStack's witness goals both ask whether a check can fail. The decision tickets may merge such ideas.
- **The wiki pages after the decisions.** Whether the vault pages get a note of what Chronicler adopted is a vault edit, outside this repo. The owner decides whether a later effort does it.

## Out of scope

- [Research: what VibeStack does, against Chronicler Engine](issues/01-vibestack.md) — resolved before the redraw. It is an independent second reading of VibeStack at `2c8af93` (2026-11-28), newer than the vault's `22d3744`. Tickets 05 and 06 may cite it for a VibeStack fact. Out of scope because it researches VibeStack itself, which the vault had already done.
- [Research: Simon Willison's workflow, against Chronicler Engine's build practice](issues/02-willison-workflow.md) — resolved before the redraw. It reads his essays, not how he builds his games and projects, which is what the owner wanted and what the vault page already holds. Kept as history only.
- **Building any adopted idea.** A later effort, per idea.
- **Editing the `mrn-wiki` vault.** Read-only for this map.
- **Adopting VibeStack itself.** Both the vault page and ticket 01 say its proofs, codegen and toolchain are TypeScript-only. The page's "Leave" list (codegen from the model, a Quint port, the stack, its autonomy stance) is out of scope.
