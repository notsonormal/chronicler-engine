# Grilling: decide the new repo and the first slice

Type: grilling
Status: resolved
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

## Answer

Owner, 2026-12-18, in two rounds. The brief is now in [ticket 03](03-prototype-build-the-first-go-slice-and-measure-it.md).

- **What moves.** `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `data/`, and the dashboard JS and CSS in `assets/`. The rest is decided later. Copy across only the skills and scripts that the work needs, and add more as needed. The workflow skills and the work records stay in this repo, or become global skills. Docs that explain how the code works are written new in the Go repo, not moved.
- **The new repo.** Named `chronicler` in round 1. The owner then made the private GitHub repo `notsonormal/chronicler-engine-go`, cloned in `/workspace/chronicler-engine-go/`. It stays private until the decision in [ticket 04](04-grilling-decide-whether-to-port-to-go.md). If the decision is to port, it goes public, and the owner picks the license then.
- **The turn.** The Narration, then the Quantifier, which updates the Game state (the Room and the Characters present). The Job has these two steps, and the Game stays busy until both finish. The prompts use the default presets in `data/prompt_presets/`. Swipes, Retry, memory, Rewrite, Options and Triggers are out.
- **The World.** Death Flag, in Novel mode.
- **The screen.** Today's Game tab, with its JS and CSS unchanged: the story log, the input box and the status line. The Go server sends the same HTML fragments as the Rust server. The other tabs are not there yet.
- **Game start (round 2).** The server makes a Death Flag Game at its first start, as the Rust server does when no Game exists. The Games tab and its New Game form stay out.
- **Scenarios (round 2).** The 81 server scenarios that fall fully in the slice, and 10 browser scenarios that each cover one part of the Game tab. The other 36 browser scenarios and the 67 partial scenarios wait for later slices.
- **No streaming (correction).** The charting said the slice streams the Narration. Chronicler does not stream today, and the unchanged JS cannot show partial text, so the slice does not stream either ([the first slice surface](../assets/first-slice-surface.md), section 3).
- **Coordinator decisions.** The libraries are the standard `net/http` and `html/template`, with `modernc.org/sqlite`: no code generation and no C compiler. The guardrail is an import-layer test. The model connection comes from `data/settings.json`, as today. The story log leaves out the controls of features outside the slice. The measurement reuses the steps and scripts of [ticket 01](01-task-install-go-and-run-the-quick-outside-check.md).
