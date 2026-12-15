# Show a new Draft in the Rewrite panel

Type: build
Status: resolved
Blocked by: 01

## Question

Can the Rewrite panel scroll to a request when the player sends it, and to the request and the start of its Draft when the Draft arrives?

## Context

The rule is in the answer of [Decide when the Rewrite panel shows a new Draft](01-grilling-when-the-screen-follows-new-content.md). Source finding: the [review report](../assets/review-2026-12-14/report.md), "The Rewrite panel does not show the Draft when it arrives", and [the Draft](../assets/review-2026-12-14/08-rewrite-draft.png).

- **The panel (known, 2026-12-15).** The scroll container is `.rewrite-part` (`assets/styles.css`, `overflow-y: auto`). It holds `.rewrite-current`, then `.rewrite-chat` with one `.rewrite-turn` per request: `.rewrite-request`, `.rewrite-draft-text` (or `.rewrite-changes`), `.rewrite-draft-controls`, and while a Draft is written `.rewrite-pending`. The template is in `src/adapters/driving/http/rewrite/templates.rs`, the script in `assets/dashboard-rewrite.js`. The panel is the `rewrite-panel` screen part, so a Draft arrives through a screen load and a morph (`assets/dashboard-screen.js`).
- **Which events scroll.** A send from `#rewrite-form`, the new-Draft arrow, "Try again", and the arrival of a Draft that was not in the panel before. A screen load that adds no new Draft (another part changed, or the same Draft renders again) must leave the panel's scroll alone, so the player can read an older Draft in peace.
- **Spec.** Add the two lines to scenario 48.10 of `docs/specs/browser_rewrite.md`, with the browser test. Measure "in view" against the `.rewrite-part` box, not the window.

Done when the scenario and its browser test pass, and `python build.py` passes, including `browser`.

## Answer

The Rewrite panel now scrolls `.rewrite-part` on `screen:beforemorph` and `screen:loaded` in [assets/dashboard-rewrite.js](../../../../assets/dashboard-rewrite.js) (loaded as `dashboard-rewrite.js?v=3` in [assets/index.html](../../../../assets/index.html)).

- **Pending request (`#rewrite-form`, `.rewrite-draft-new`, `.rewrite-try-again`).** When `.rewrite-pending` newly enters `.rewrite-part`, the panel scrolls at once so `.rewrite-request` and `.rewrite-pending` are in view.
- **New Draft.** The script tracks the Message and known Draft IDs (including `.rewrite-draft-prev` and `.rewrite-draft-next` targets). When a Draft arrives that was not known before, it scrolls `.rewrite-part` unconditionally so `.rewrite-request` and the start of `.rewrite-draft` sit at the top of the view, showing `.rewrite-draft-controls` and "Use this" when they fit.
- **Unchanged Drafts.** When a morph adds no new Draft and no new `.rewrite-pending`, including stepping through existing Drafts or updates to other screen parts, `.rewrite-part` keeps its scroll position.
- **Spec and tests.** Scenario 48.10 in [docs/specs/browser_rewrite.md](../../../../docs/specs/browser_rewrite.md) adds the two visibility lines, and [tests/browser/rewrite.rs](../../../../tests/browser/rewrite.rs) tests Scenarios 48.10, 48.12, and 48.14 against the `.rewrite-part` box. Verified by the full `python build.py` gate, including `browser`.
