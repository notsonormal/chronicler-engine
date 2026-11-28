# Find where each idea group overlaps work this repo already has

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

For each of the 30 groups in [the draft groups](../assets/candidate-groups.md), which existing work records already cover the same ground, and how?

## Context

The owner asked how the groups overlap work in flight, such as the Autoplay trials and the audit maps, so that a pick does not start work that already exists or that an earlier decision settled. The groups hold ids that point into [the full list](../assets/candidate-ideas.md).

Records to search, all under `work/`:

- Every map under `work/wayfinder-maps/`, open or closed: its Destination, Decisions so far, Not yet specified, Out of scope, Won't do, and its tickets. The audit maps are `comment-audit`, `fable-audit`, `invariant-audit`, `nuance-audit`, `uncomplect-audit`, `conceptual-integrity`, `metacognitive-audit` and `unclebob-quality-tools`. The trial work is `layout-trials` and `scripts/trial.py` with its docs. The retro work is `retro-issue-bucket` (with its `audit.md` and Won't do list) and `weekly-retro-2026-11-04`.
- The one-off issues in `work/issues/*/`.
- The closed efforts in `work/_closed/`.
- Skip this map (`comparison-research`).

A match counts only when a record names the same practice or the same problem. A shared word is not enough.

## Output

`../assets/overlap-existing-work.md`: one section per group, in the draft's order. Each section lists every matching record as a link, with its status (open, claimed, resolved, closed, decided, won't do) and one of these relations:

- **Same idea:** the record already plans or does this.
- **Part of it:** the record covers some ideas of the group; name which ids.
- **Decided against:** a decision or Won't do line rejects it; quote the line.
- **Related problem:** the record describes a problem the group would address.

A group with no match says "no match found", with the search terms tried. End with a table: group number, number of matches, and the strongest relation.

## Answer

29 of the 30 groups meet at least one existing work record. Only group 2, how the owner reads a change, has no match.
Five groups meet a decision or a Won't do line that rejects the idea: 3, 19, 20, 23 and 24.
14 groups have at least one record with the Same idea relation; the others meet a part, a rejection or a neighbouring problem.
The audit maps carry most of it; `retro-issue-bucket`, `fable-audit` and `weekly-retro-2026-11-04` appear in the most groups.
The trial work under `layout-trials` and `long-term-memory-and-state` answers group 17 and much of group 4.
The `pi-explain` map answers the walkthrough group, and `comment-audit` answers the comment rules inside group 21.
36 ideas found no match at all, and the file names each one with the search terms tried.
120 matches are listed, and the table gives the count and the strongest relation for each group.
No group is ranked and no idea is recommended; this ticket only reports evidence.
Full report: [the overlap of the 30 groups with the existing work](../assets/overlap-existing-work.md).

## Comments

- 2026-11-28 (coordinator review): Two points to weigh when reading the report. (1) Group 17 says "no match found" for W-31 (AI-against-AI matches) and W-32 (LLMs play the game). The ticket searched work records only, but the product itself has Autoplay, where an LLM plays the Persona. So W-31 and W-32 overlap a shipped feature, not a record. (2) The match of [Won't do 27](../../retro-issue-bucket/map.md) to V-2 is weak: V-2 is "review the first draft two or three times", and Won't do 27 is about an evidence class on review findings. Treat that "Decided against" as unconfirmed.
