# The failure banner cannot be dismissed, and the Settings role rows repeat its story wording

Type: bug
Source: the owner, 2026-12-06, while playing on the Game tab.

## What the player sees

After a failed generation, the failure banner shows above the tab bar, for example:

> Narrator failed — no narration was written; Quantifier failed — keeping the Room and the Characters present (engine-wide role health)

The banner has a Details control, but no way to close it. It stays on every tab until the role's next LLM call succeeds. If the player does not play again, or changes the Connection and waits, the banner stays there "forever" (owner's word).

## Why it happens (known, as of `055aeb3c`)

This is the designed behaviour, not a render fault:

- `failure_banner_html` in `src/adapters/driving/http/builders/headers.rs` draws the banner whenever a role's newest LLM call has an error (`RoleHealth.last_error`). It is empty only when every role is healthy.
- `docs/specs/failure_display.md` Scenario 38.1 says the banner clears only when a later attempt of that role succeeds.
- `docs/diataxis/reference/frontend/dashboard.md` ("Role health") says role health is engine-wide, and Degraded raises the failure banner. No rule there lets the player dismiss it.
- The banner element is `#failure-banner` in `assets/index.html`. Its script is `assets/dashboard-errors.js`.

## Why it matters

- PRODUCT.md principle 1, "The story comes first": a banner that nothing can remove takes space above the story for the rest of the session.
- The banner reports an old event as a current state. The player has already seen the failure in the status display. Once the player has read the banner, it gives no new information.
- Some failed roles get no call that would clear them. For example, the Quantifier runs only after a Narration. While the Narrator fails, the Quantifier stays Degraded too.

## The same problem on the Settings role rows

Reported by the owner on 2026-12-06, after the first part of this issue.

The Connections role rows on the Settings tab show the same sticky state. A failed role reads, for example:

> Degraded
> Quantifier failed — keeping the Room and the Characters present

Two things are wrong there:

- **Sticky, like the banner.** The row stays Degraded until that role's next call succeeds. Nothing on the page clears it, and nothing on the page sends a test call.
- **Wrong words for the page.** The second line tells what the failure did to the story of a Game ("keeping the Room and the Characters present"). The Settings page is about Connections, and role health is engine-wide. A tuner on that page needs to know what failed and when: which Connection, which model, the time of the call, and the raw error. The story effect belongs in the Game tab.

Known, as of `055aeb3c`: `role_health_cell` in `src/adapters/driving/http/builders/headers.rs` uses `role_failure_sentence`, the same sentence the banner uses (`"{role} failed — {role_failure_effect}"`). So the banner and the Settings rows share one story-scoped sentence. Spec: `docs/specs/failure_display.md` Scenario 38.6.

## Questions for triage

- Should the player be able to dismiss the banner? If yes, how long does it stay away: until a new failure (a newer failed call than the one dismissed), or until the page loads again? A dismiss tied to the id of the newest failed call would survive screen loads and come back for a new failure only.
- Should the Unreachable banner (`#failure-banner-unreachable`) behave the same way? It reports a live state, so probably not.
- What should a Settings role row say for a failed role? A suggestion: "Last call failed" with the time of the call and the model, and the raw error behind Details, with no story effect.
- Should a Settings role row have a way to clear its Degraded state? Options: a "Test connection" action that sends one small call and records it, or a clear on any save of that role's Connection. A test call costs money and should be explicit.
- After a banner dismiss, the Settings rows and the Connections marker would still show the failure. Is that the right record?

## Done when (draft)

- The failure banner has a close control with an accessible name.
- A dismissed banner stays hidden through screen loads, and shows again when a role gets a newer failure.
- The Settings role rows and the Connections marker are unchanged by a dismiss.
- A Settings role row describes a failed call in Connection words (time, model, raw error behind Details), not in story words. The story-effect sentence is used only on the Game tab and the banner.
- A Settings role row offers the clear or test action that triage picks.
- `docs/specs/failure_display.md` and the "Role health" section of `docs/diataxis/reference/frontend/dashboard.md` state the dismiss rule, and a browser scenario covers it.

## Comments

- 2026-12-12, closed: consolidated into [the turn-flow map](../../wayfinder-maps/turn-flow/map.md), ticket [Decide the boundary between Role health and failure feedback](../../wayfinder-maps/turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md). The question and the "Done when" above carry over there.
