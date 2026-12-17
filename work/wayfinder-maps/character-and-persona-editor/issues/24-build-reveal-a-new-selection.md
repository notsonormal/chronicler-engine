# Reveal a new selection in the tree and start its preview at the top

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

When the selection of the Worlds tab changes, open the tree nodes above the selected node and scroll the preview pane to its top, whatever changed the selection.

## Context

Found by the visual check of the integration branch at `0bb2f439` (2026-12-17, `/chronicler-ui-investigator`, shots in the git-ignored `tmp/ui-review-cpe/`). Every gate step and every review had passed.

- **Known.** After a copy, the dashboard selects the copy inside its World or Free Personas node, and the node stays folded, so the person cannot see where the copy went. The preview pane of the copy opens part way down, at the scroll position of the source.
- **Known: the rule has no one place.** The tree keeps its open nodes in `sessionStorage` (`assets/dashboard-panels.js`). Only a pane control with `data-worlds-parent-node` (the Preview buttons of a group page) opens a parent, in its own click handler. The copy selects through the `X-Chronicler-Copy-Selection` header ([22](22-build-the-copy.md)) and nothing opens its parent. Each new way to select would need its own handler.
- **Known: why the test missed it.** The test of [browser_personas.md](../../../../docs/specs/browser_personas.md) Scenario 54.4 checks which node is selected, not that the person can see it.
- **Known.** The preview pane keeps its node across a screen load, so the browser keeps its scroll position, and nothing resets it when the selection changes.
- **Decided ([17](17-build-the-worlds-tab-tree.md), [browser_worlds.md](../../../../docs/specs/browser_worlds.md) Scenario 29.8).** A folded node stays folded across a screen load, a tab change and a reload. So the reveal runs only when the selection changes, never on each load: a person who folds the node of the selection keeps it folded.

## Wiring

- One handler on `screen:loaded` for the `worlds` part compares the selection with the one it saw last. When it changed, it opens and remembers every `details[data-tree-node]` above the selected node, and scrolls `.world-pane` to the top.
- The `data-worlds-parent-node` click handler and its attribute go: the selection change covers them.

## Tests

- 54.4 also checks that the copy's tree item is visible and the pane is at its top.
- 29.8 stays as it is and passes.

## Answer

- `revealWorldsSelection` in `assets/dashboard-panels.js` runs on each load of the Worlds part, after the saved open nodes are restored. When the selection differs from the one the last load showed, it opens and remembers every `details[data-tree-node]` above the selected item, and scrolls `.world-pane` to its top. The first load after a page load only records the selection, so Scenario 29.8 holds.
- The `data-worlds-parent-node` click handler, the attribute on six pane controls, and the `parent_node` and `node_key` view fields that fed it are gone. The HTTP assertion on the attribute (`tests/http/worlds.rs`) went with them.
- Scenario 54.4 now folds Free Personas and scrolls the pane down in a 420 px-high window before the copy, then checks that the copy's tree item is visible and the pane is at its top. It failed on the old script and passes now. `dashboard.md` says what a selection change does.

## Done when

1. A copy into a folded World shows the copy's item in the tree, and its preview starts at the top.
2. `python build.py` passes.
