# Map: remove the nuance that the audit found

Labels: wayfinder:map
Status: open

## Destination

Each of the 14 high-priority sites of [the nuance audit](assets/report-2.md) has an intended reading from the owner, and its disposition is in place. A disposition is one of these: the other forms are deleted, one form is enforced by a type or a guardrail, or one rule sentence states it. `python build.py` passes. Fresh agents that get the tasks of the sites again take the intended form, or a check fails when they do not ([Run the closing repeat probe](issues/08-task-closing-repeat-probe.md)).

## Notes

- **Charted 2026-11-22** (owner, one grilling round). Tickets 01 to 08. New tickets number from 09.
- **Origin.** A breadth-first nuance audit of the whole repository at git HEAD `dad238e1`. Seven searches over code, tests, scripts, data, rule docs and skills. [The report](assets/report-2.md) and [the 44 sites in full](assets/sites-2.md). The raw search results are in [candidates/](assets/candidates/prose.md). The earlier comment pilot is in [pilot/](assets/pilot/report.md).
- **What "nuance" means here.** An agent has two or more defensible ways to do a recurring job, and nothing that the build checks chooses between them. Each way is valid by what the agent can see, so a wrong choice is "valid but not what the owner meant". A site is one such recurring choice, not one line of code.
- **Names.** A site has an id `Nxx` (N01 to N44). In text for the owner, give its name with its id, for example "a new `.expect()`: how to switch off the panic rule (N04)". Use the terms of `CONTEXT.md`.
- **How sure the sites are (known).** A script checked all 193 evidence lines against the snapshot ([verify_sites2.py](assets/scripts/verify_sites2.py)). A second agent with none of the readings confirmed 14 of the 17 sites first ranked high: [brief](assets/second-reader-brief.md), [answers](assets/second-reader-answers.md). The 30 medium and low sites have no second reader. What an agent will do at a site is inferred until a repeat probe runs.
- **The snapshot.** Evidence lines cite paths in a copy of the tree at `dad238e1`. Line numbers drift; re-check a cited line against the current tree before a change. The copy was deleted on 2026-12-05. `git show dad238e1:<path>` gives the same text.
- **Scope (owner, charting, Q1).** Decisions and the changes. This map carries execution: after a grilling ticket decides its sites, the change for each site becomes a task ticket on this map.
- **Outside check (owner, charting, Q2).** Repeat probes. Fresh agents get the tasks of the sites and only the repository. A site is closed when every agent takes the intended form, or a check fails when it does not.
- **Grouping (owner, charting, Q5).** One grilling ticket per area. The agent rules go first, because "update the older code when the new pattern is better" (N14) decides how every later change is made.
- **The ten pilot questions (owner, charting, Q4).** They move from the Inbox thread "Nuance audit" into the area tickets. Pilot Q1 is in the tests ticket (N04). Q2 and Q9 are in the storage ticket (N02, N06). Q3, Q4, Q6, Q7 and Q8 are in the HTTP ticket (N01, N03, N09, N11, N01). Q5 (N10) and Q10 (N25) are medium sites, in the fog.
- **Other maps (owner, charting, Q3).** Some sites touch open maps: [Comment audit](../comment-audit/map.md) (N17, and the compatibility paths of N02), [uncomplect audit](../uncomplect-audit/map.md) (N13) and [invariant audit](../invariant-audit/map.md) (N12, N16). This map lists every item the audit raised. Who owns what is decided later (see Not yet specified).
- **Skills.** `/grilling`, `/domain-modeling`, `/codebase-design`. `/verify-gate` after a change to the gate files.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- **Closed on 2026-12-23 (owner), from the retro of 2026-12-22.** Already fixed or settled: [01](issues/01-grilling-agent-rules.md), [03](issues/03-grilling-http.md), [05](issues/05-grilling-model-calls-and-lists.md); only in the Rust version, which the Go port replaces: [04](issues/04-grilling-tests.md), [08](issues/08-task-closing-repeat-probe.md), [06](issues/06-task-baseline-repeat-probe.md), [07](issues/07-task-probe-the-medium-sites.md). With 06, 07 and 08 closed, the probes do not run, so the medium sites do not graduate. Only 02 is open. Each ticket's Answer has the reason.

## Not yet specified

- **The changes of each area.** Each area grilling ticket ends with intended readings and dispositions. The change for each site then becomes one task ticket, blocked by its grilling ticket, and it blocks [Run the closing repeat probe](issues/08-task-closing-repeat-probe.md).
- **The 24 medium sites.** N10, N16 and N17 to N38 in [the sites](assets/sites-2.md). A site graduates into a ticket when [Probe the medium sites](issues/07-task-probe-the-medium-sites.md) shows that agents split on it. Pilot Q5 (N10) and Q10 (N25) wait here.
- **The 6 low sites.** N39 to N44. Probably batched into one grilling ticket, if the probe of the medium sites shows that the method pays.
- **Who owns the sites that other maps touch.** N02, N12, N13, N16 and N17 overlap the Comment audit, uncomplect audit and invariant audit maps. Decide per site when its area ticket is reached: this map, the other map, or a split.
- **The rule for new sites.** How the repository stops new nuance after this map: a review question, a skill step, or a guardrail on "two forms of one job". Depends on what the area tickets choose as dispositions.

## Out of scope

- **`.pi/skills/impeccable/`.** A third-party skill that the repository does not own.
- **A full conflict audit of `docs/specs/` and `docs/diataxis/`.** The audit read a doc only when a search needed it. That audit is separate work, partly covered by `chronicler-docs-hygiene`.
