# Feature Spec: Browser Rewrite

Endpoint: browser DOM.

The words Rewrite and Draft are defined in the Notes of [the map](../../map.md). This spec waits in the map until ticket 03 moves it to `docs/specs/browser_rewrite.md`. The HTTP side of the panel is in [rewrite.md](rewrite.md).

The Rewrite panel is `#rewrite-panel`. It loads from the `rewrite-panel` part of the screen, for the Message whose Rewrite control opened it. It loads again when the `rewrite`, `story` or `busy` change number of the Game moves.

## Decisions of the owner

The owner decided these points on 2026-12-12. [rewrite.md](rewrite.md) holds the points that the engine answers over HTTP.

- **The panel never closes by itself.** Only `.rewrite-close` closes it. It stays on the Message whose Rewrite control opened it.
- **A Message that is no longer the last one.** The panel keeps its chat and its controls. A control of the panel sends its route, and the engine refuses it with 409. The panel shows the first line of that refusal in `.rewrite-refusal`, and the chat stays on screen.
- **A Message that is gone.** After a delete of the Message, a reset or a Game switch, the panel shows only `.rewrite-gone`, "This Message is no longer in the story."
- **While a Draft is written, and after a failed or stopped Draft Job.** See the "Decisions of the owner" section of [rewrite.md](rewrite.md).
- **After a page reload.** The panel is closed. The Rewrite control opens it again with the stored chat.
- **The look of the panel and the share of the width.** The panel uses look A ("Chat"), at half the width beside the story log. Requests sit on one side and Drafts on the other. Drafts show plain text by default. Each Draft has a "Show changes" toggle (`.rewrite-diff-toggle`). Turning it on marks cut and added words against the Draft it revised, or against `.rewrite-current` for the first request. Decided in ticket 04, `issues/04-prototype-the-look-of-the-rewrite-panel.md`.

## Scenarios

### Open and close

#### Scenario 48.1: The Rewrite control shows on the last Message only

```gherkin
Given a story log with an Input and the Narration that answers it
Then the last .log-entry carries .rewrite-btn
And no other .log-entry carries .rewrite-btn
When the last Message is an Input
Then that Input's .log-entry carries .rewrite-btn
```

#### Scenario 48.2: The Rewrite control opens the panel in the place of the picture sidebar

```gherkin
Given the Game tab shows .visual-sidebar with the Room picture and the Character portraits
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel shows inside .main-container, beside #story-log
And .visual-sidebar is hidden
And .rewrite-current shows the text of the active Swipe of that Message
And #rewrite-request has focus
```

#### Scenario 48.3: The story log and the panel split the width in half while the panel is open

```gherkin
Given a desktop window
When the client opens #rewrite-panel
Then #story-log and #rewrite-panel sit side by side inside .main-container
And each takes about half of the width of .main-container
And together they fill the width of .main-container
```

#### Scenario 48.4: The close control brings the picture sidebar back

```gherkin
Given #rewrite-panel is open, and its chat holds a request and its Draft
When the client clicks .rewrite-close
Then #rewrite-panel is hidden
And .visual-sidebar shows the Room picture and the Character portraits again
When the client clicks the .rewrite-btn of the last Message again
Then #rewrite-panel shows the same request and Draft
```

### Writing a Draft

#### Scenario 48.10: A request shows at once, with a pending line, until its Draft arrives

```gherkin
Given #rewrite-panel is open on the last Narration
And the model holds the Draft call
When the client types "Make it longer" in #rewrite-request and presses Enter
Then the panel shows the request "Make it longer"
And .rewrite-pending under it says "Writing a Draft…"
And #status-display says "Writing a Draft…"
And #rewrite-request and every Use control of the panel show as disabled
And the Stop control of #autoplay-controls is enabled
When the Draft answer arrives
Then the panel shows the Draft under the request, and no .rewrite-pending
And #rewrite-request is empty and enabled
And #status-display reads "Ready"
```

#### Scenario 48.11: A blank request cannot be sent

```gherkin
Given #rewrite-panel is open, and #rewrite-request holds only spaces
Then #rewrite-send shows as disabled
When the client presses Enter in #rewrite-request
Then the client sends no request
```

#### Scenario 48.12: Only the last Draft has the Draft arrows, and the right arrow of the newest Draft writes another

```gherkin
Given #rewrite-panel shows two requests, each with one Draft
Then only the Draft of the second request carries .rewrite-arrows, with the counter "1 / 1"
When the client clicks the right arrow of .rewrite-arrows
And the new Draft arrives
Then the counter reads "2 / 2", and the panel shows the new Draft
When the client clicks the left arrow of .rewrite-arrows
Then the counter reads "1 / 2", and the panel shows the first Draft of that request
```

#### Scenario 48.13: A Stop during a Draft Job ends it, and the panel says that no Draft was written

```gherkin
Given #rewrite-panel shows the request "Shorter" with .rewrite-pending under it
When the client clicks the Stop control of #autoplay-controls
Then #status-display reads "Ready"
And .rewrite-failed under the request says "No Draft was written."
And #rewrite-request is enabled
```

#### Scenario 48.14: A failed Draft Job shows its failure line, and Try again writes a Draft for the same request

```gherkin
Given #rewrite-panel is open, and the model fails the next Draft call
When the client sends the request "Shorter"
Then #status-display shows the failure line of the Draft Job
And .rewrite-failed under the request "Shorter" says "No Draft was written."
When the model answers again, and the client clicks .rewrite-try-again
Then the panel shows a Draft under the request "Shorter"
And the panel holds no .rewrite-failed
```

#### Scenario 48.15: Each control of the panel shows its refusal in the panel, and the chat stays

```gherkin
Given #rewrite-panel is open on the last Narration, and its last request has two Drafts
And #rewrite-request holds "Shorter"
And another tab sent an Action, so the Narration is no longer the last one
When the client uses the control of a row of the Examples table
Then .rewrite-refusal in #rewrite-panel shows the line of the row
And #rewrite-panel still shows the same chat
And #rewrite-request still holds "Shorter"
And the story log shows no new Swipe on the Narration

Examples:
| Control | Line |
| presses Enter in #rewrite-request | The last Message changed, so the Draft was not started. |
| clicks the right arrow of the newest Draft | The last Message changed, so the Draft was not started. |
| clicks the left arrow of .rewrite-arrows | The last Message changed, so the Draft was not shown. |
| clicks a .rewrite-use | The last Message changed, so the Draft was not used. |
```

#### Scenario 48.16: Each Draft shows plain text by default, and Show changes highlights what changed

```gherkin
Given #rewrite-panel shows a first Draft and a second Draft after a follow-up request
Then both Drafts show plain text, with no del or ins change marks
When the client clicks .rewrite-diff-toggle on the first Draft
Then the first Draft highlights cut and added words against the text of .rewrite-current
And the second Draft still shows plain text
When the client clicks .rewrite-diff-toggle on the second Draft
Then the second Draft highlights cut and added words against the first Draft
When the client clicks .rewrite-diff-toggle on the first Draft again
Then the first Draft shows plain text again
```

### Using a Draft

#### Scenario 48.20: Use this makes the Draft the active Swipe, and the panel stays open and marks it

```gherkin
Given #rewrite-panel is open on the last Narration, which has 1 Swipe
And the panel shows a Draft
When the client clicks the .rewrite-use of that Draft
Then the last .log-entry shows the text of the Draft, with the swipe counter "2 / 2"
And #status-display says "Quantifying…" until the Quantifier answers, and then "Ready"
And #rewrite-panel is still open
And that Draft carries .rewrite-used, and it has no .rewrite-use
And .rewrite-current shows the text of the Draft
```

#### Scenario 48.21: After a Trigger that follows a use, the panel keeps its chat and refuses a new request

```gherkin
Given #rewrite-panel is open on the last Narration
And the Quantifier finds a Character whose Trigger fires in the text of the Draft
When the client uses that Draft
And the event Narration arrives in the story log
Then #rewrite-panel stays open and shows the same chat
And the .rewrite-btn is on the event Narration
When the client sends the request "Shorter" from #rewrite-panel
Then .rewrite-refusal shows "The last Message changed, so the Draft was not started."
And #rewrite-panel still shows the same chat
When the client clicks the .rewrite-btn of the event Narration
Then #rewrite-panel shows the chat of the event Narration, which holds no request
```

### The story changes under the panel

#### Scenario 48.30: A Retry, a Swipe switch or an edit keeps the panel, and the next Draft starts from the new text

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request and its Draft
When the client changes the Narration with its Retry control, its swipe arrows or its Edit control
Then #rewrite-panel is still open, with the same request and Draft
And .rewrite-current shows the text of the new active Swipe
When the client sends the request "Darker"
Then the panel shows a Draft under the request "Darker"
And the panel holds no .rewrite-refusal
```

#### Scenario 48.31: An Action leaves the panel open on the old Message, and its next request is refused

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request and its Draft
When the client sends an Action from #command-form
And the Narration of that Action arrives in the story log
Then #rewrite-panel is still open, with the same request and Draft, #rewrite-request and .rewrite-use
When the client sends the request "Shorter" from #rewrite-panel
Then .rewrite-refusal shows "The last Message changed, so the Draft was not started."
And #rewrite-panel still shows the same chat
```

#### Scenario 48.32: After a delete of the Message, a reset or a Game switch, the panel says the Message is gone and stays open

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request
When the client does one of the Examples table
Then #rewrite-panel is still open
And it shows only .rewrite-gone, "This Message is no longer in the story."
And .visual-sidebar is still hidden
When the client clicks .rewrite-close
Then #rewrite-panel is hidden, and .visual-sidebar shows again

Examples:
| Change |
| deletes the Narration with its Delete control |
| resets the Game with the Reset control |
| switches to another Game in the Games tab |
```

#### Scenario 48.33: A delete of another Game leaves the panel open

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request
When the client deletes another saved Game in the Games tab
Then #rewrite-panel is still open, with the same request
```

#### Scenario 48.34: A reload closes the panel, and the Rewrite control shows the stored chat

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request and its Draft
When the client reloads the page
Then #rewrite-panel is hidden, and .visual-sidebar shows
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel shows the same request and Draft
```
