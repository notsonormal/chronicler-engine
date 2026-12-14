# Rung 3: Interactive or visual HTML page

## Pick a shape

Use Rung 3 when prose and text diagrams still force the reader to imagine how something behaves or looks:

1. **Parameter explorer.** Show how a threshold, budget, cap, or parameter shifts an outcome, curve, or trade-off. Moving a slider lets the reader test cases the author did not list.
2. **Focused visual artifact.** Show a UI layout mock, side-by-side design variants, a before and after screen, an annotated state diagram, or a dense visual comparison that text and Mermaid cannot lay out cleanly.

## Structure the page

- **Parameter explorer.** Pick the 1 to 3 parameters that matter most, with sensible ranges and a default state that already shows an interesting case. Order the page top to bottom: a one-line takeaway, interactive controls with live output, the Rung 1 explanation, 2 to 3 "try this" prompts, and the assumptions to check.
- **Focused visual artifact.** Match the product's colors, typography, spacing, and components. Use realistic labels and data, make the difference between options or states obvious, and support both desktop and mobile widths.

## Technical requirements

- Build one self-contained HTML file with inline CSS and JS, no build step, directly openable in a browser.
- Prefer plain JS with `<canvas>`, `<svg>`, or plain HTML and CSS. Load a CDN library only when genuinely needed, keeping the explanation readable without it.
- Recompute and redraw live while dragging sliders, and show each control's current value and unit.
- Assign one color to each quantity or state across the whole page.
- Add a button to copy the chosen option or parameters when it helps the reader send a choice back into chat.

## Save and deliver

1. Save the file under `tmp/` with a descriptive name, such as `tmp/turn-flow-options.html`.
2. Present it through `plannotator_inbox`, `terminal-browser`, or a local preview server per `AGENTS.md`.
3. In chat, write 2 to 3 short sentences saying what the page shows, what to look at or try first, and any sample data or assumptions to verify.
