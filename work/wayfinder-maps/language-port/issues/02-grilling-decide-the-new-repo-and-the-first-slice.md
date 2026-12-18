# Grilling: decide the new repo and the first slice

Type: grilling
Status: open
Blocked by: —

## Question

What moves to the new public repo, and what stays private here? What exactly does the first slice build, and how is it measured? The answer is the brief for [Build the first Go slice in the new repo and measure it](03-prototype-build-the-first-go-slice-and-measure-it.md).

## Context

- Read [the map](../map.md) first. The owner already decided the kind of slice: one Narration from end to end (Notes, "The first slice").
- **The proposal from the charting (2026-12-18), still open:**
  - **Moves:** `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `data/`, and the dashboard JS and CSS in `assets/`.
  - **Stays private:** `work/`, the wiki, `old-docs/`, and most skills.
- **Decisions for the owner:**
  1. What moves and what stays.
  2. The new repo: its name, its folder (`/workspace/<name>/`), and whether it is public from the first commit or only after a milestone. Its license.
  3. The slice in detail:
     - which World and which Narrator Mode;
     - how much of prompt assembly comes along (the preset system, or one fixed prompt);
     - whether Options, the Quantifier and Triggers are in or out;
     - whether the story log reuses today's dashboard JS and CSS.
  4. Which spec scenarios in `docs/specs/` the slice must pass.
  5. The measurement steps: the four kinds of edit from the quick check, how often each runs, and what is recorded.
  6. The smallest agent setup that the slice needs: `AGENTS.md`, and one build and test command.
- **Decisions for the coordinator.** The Go libraries are a design choice of the coordinator: the router, templates, the SQLite driver, and the streaming method. Record each in the Answer, in one line with its reason. Ask the owner only if a choice changes something that he sees.
- Facts that a question needs come from sub-agents, not from the owner.
