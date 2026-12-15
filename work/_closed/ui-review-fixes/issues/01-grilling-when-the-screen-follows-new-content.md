# Decide when the Rewrite panel shows a new Draft

Type: grilling
Status: resolved
Blocked by: —

## Question

When a Draft arrives, or the player sends a request, where must the Rewrite panel scroll so that the player sees the new content?

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), finding "The Rewrite panel does not show the Draft when it arrives".

- **Rewrite panel (known).** After the Draft arrives, `.rewrite-part` (`assets/styles.css`, `overflow-y: auto`) stays at scrollTop 0 with 281 px below. The Draft, "Show changes", the counter and "Use this" are below the fold ([the Draft](../assets/review-2026-12-14/08-rewrite-draft.png), [scrolled](../assets/review-2026-12-14/09-rewrite-draft-scrolled.png)).
- **The panel's content (known).** `.rewrite-part` holds `.rewrite-current`, then `.rewrite-chat` with one `.rewrite-turn` per request: `.rewrite-request`, the Draft text, and `.rewrite-draft-controls` ("Show changes", the Draft arrows and counter, "Use this"). The template is in `src/adapters/driving/http/rewrite/templates.rs`, the script in `assets/dashboard-rewrite.js`.
- **Spec (known).** `docs/specs/browser_rewrite.md` scenario 48.10 says the Draft shows under the request, but not whether it is in view.

Done when the owner has picked the rule, and the answer lists the scenarios to add or change in `docs/specs/browser_rewrite.md` and the build ticket.

## Update (2026-12-15)

This ticket first also asked when the story log and the Options dock follow new content, and where focus goes after a delete. In its grilling the owner asked to rethink the story log as a whole. Those parts moved to the map [The story log reaches the whole story](../../../wayfinder-maps/story-log/map.md), ticket [Decide when the story log follows new content, and when it keeps the reading position](../../../wayfinder-maps/story-log/issues/05-grilling-when-the-story-log-follows-new-content.md). That includes the story log getting narrower when the Rewrite panel opens. Only the panel's own scroll stays here.

The agent's proposal from that grilling, on hold: when a Draft arrives, scroll the panel so that the request and the start of the Draft are at the top of its view; when the player sends a request, scroll to it. Scenario 48.10 gains "And the request and the start of the Draft are in view".

## Answer

The owner accepted all three proposals (2026-12-15).

1. **A Draft arrives.** The panel scrolls `.rewrite-part` so that the request and the start of its Draft are at the top of the view. When the request, the Draft and `.rewrite-draft-controls` fit, all of them show, "Use this" included. The same holds for a Draft from the new-Draft arrow and from "Try again". The scroll is unconditional: a Draft only arrives after the player asked for it, so it never pulls the player away from other reading. Rejected: following the end of the panel (a long Draft's start goes above the fold), and scrolling only far enough to show "Use this".
2. **A request is sent.** The panel scrolls at once so that the request and its "Writing a Draft…" line (`.rewrite-pending`) are in view.
3. **Spec and build.** Scenario 48.10 in `docs/specs/browser_rewrite.md` gains "the request is in view" after the send and "the request and the start of the Draft are in view" when the Draft arrives. Build: [Show a new Draft in the Rewrite panel](10-build-show-a-new-draft-in-the-rewrite-panel.md). The story log getting narrower when the panel opens stays with the map [The story log reaches the whole story](../../../wayfinder-maps/story-log/map.md).

