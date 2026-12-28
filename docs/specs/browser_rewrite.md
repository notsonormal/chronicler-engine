# Feature Spec: Browser Rewrite

Endpoint: browser DOM.

The HTTP side of the panel is in [rewrite.md](rewrite.md).

The Rewrite panel is `#rewrite-panel`. Its `rewrite-panel` part renders the panel header and the chat of the Message whose Rewrite control opened it. The server renders the title and Clear chat in the header; Clear chat shows when the active Swipe's chat holds a request. The title reads "Rewrite · Swipe X of Y", or "Rewrite" when the Message has one Swipe. The shell holds `.rewrite-close`, so Close stays available while the part loads or after a failed load, and Clear chat sits directly to its left.

The panel closes only with `.rewrite-close`, or when no Game is active. When its Message is no longer in the story of the active Game, it moves to the last Message of that story. Requests sit on one side and Drafts on the other. Any refusal from the panel's controls shows its first line in `.rewrite-refusal`, with the chat still on screen.

## Scenarios

### Open and close

#### Scenario 1: The Rewrite control opens the panel in the place of the visual sidebar

```gherkin
Given the Game tab shows .visual-sidebar with the Room picture and the Character portraits
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel shows inside .main-container, beside #story-log
And .visual-sidebar is hidden
And .rewrite-current shows the text of the active Swipe of that Message
And the title reads "Rewrite"
And #rewrite-request has focus
```

#### Scenario 2: The close control brings the visual sidebar back

```gherkin
Given #rewrite-panel is open, and its chat holds a request and its Draft
When the client clicks .rewrite-close
Then #rewrite-panel is hidden
And .visual-sidebar shows the Room picture and the Character portraits again
When the client clicks the .rewrite-btn of the last Message again
Then #rewrite-panel shows the same request and Draft
```

### Writing a Draft

#### Scenario 3: The panel locks its controls while writing and keeps the new request and Draft in view

```gherkin
Given #rewrite-panel is open and its scroll box overflows
When the client sends a request from #rewrite-request
Then #rewrite-request stays read-only and aria-disabled with its text and #rewrite-send stays aria-disabled while the request is in flight
When the Draft request is queued on the server
Then #rewrite-request is cleared, read-only, and aria-disabled
And every .rewrite-use, Draft arrow, Clear chat and .rewrite-remove control in the panel is disabled
And the panel scrolls the request and .rewrite-pending into view
When the Draft arrives
Then the panel scrolls the request and the start of the Draft into view, and a long Draft puts them at the top
And #rewrite-request is empty and enabled again
And Clear chat and the .rewrite-remove controls are enabled again
When the client clicks .rewrite-draft-new, and another Draft is written
Then the panel scrolls .rewrite-pending into view, and then the new Draft into view
When the client clicks .rewrite-draft-prev
Then the panel keeps its scroll position
When a screen load arrives for another part
Then the panel keeps its scroll position
When the client clicks .rewrite-try-again on a failed request
Then the panel scrolls .rewrite-pending and then the new Draft into view
```

#### Scenario 4: A blank request cannot be sent

```gherkin
Given #rewrite-panel is open, and #rewrite-request holds only spaces
Then #rewrite-send shows as disabled
When the client presses Enter in #rewrite-request
Then the client sends no request
```

#### Scenario 5: Only the last Draft has the Draft arrows, and the right arrow of the newest Draft writes another

```gherkin
Given #rewrite-panel shows two requests, each with one Draft
Then only the Draft of the second request carries .rewrite-arrows, with the counter "1 / 1"
When the client clicks the right arrow of .rewrite-arrows
And the new Draft arrives
Then the counter reads "2 / 2", and the panel shows the new Draft
When the client clicks the left arrow of .rewrite-arrows
Then the counter reads "1 / 2", and the panel shows the first Draft of that request
```

#### Scenario 6: A Stop during a Draft Job ends it, and the panel says that no Draft was written

```gherkin
Given #rewrite-panel shows the request "Shorter" with .rewrite-pending under it
When the client clicks the Stop control of #send-control
Then #status-display reads "Ready"
And .rewrite-failed under the request says "No Draft was written."
And #rewrite-request is enabled
```

#### Scenario 7: A failed Draft Job shows its failure line, and Try again writes a Draft for the same request

```gherkin
Given #rewrite-panel is open, and the model fails the next Draft call
When the client sends the request "Shorter"
Then #status-display shows the failure line of the Draft Job
And .rewrite-failed under the request "Shorter" says "No Draft was written."
When the model answers again, and the client clicks .rewrite-try-again
Then the panel shows a Draft under the request "Shorter"
And the panel holds no .rewrite-failed
```

#### Scenario 8: Each control of the panel shows its refusal in the panel, and the chat stays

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
| clicks Clear chat | The last Message changed, so the chat was not cleared. |
| clicks a .rewrite-remove | The last Message changed, so the request was not removed. |
```

#### Scenario 9: Each Draft shows plain text by default, and Show changes highlights what changed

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

#### Scenario 10: Use this makes the Draft the active Swipe, and the panel stays open on the new Swipe

```gherkin
Given #rewrite-panel is open on the last Narration, which has 1 Swipe
And the panel shows a Draft
When the client clicks the .rewrite-use of that Draft
Then the last .log-entry shows the text of the Draft, with the swipe counter "2 / 2"
And #status-display says "Quantifying…" until the Quantifier answers, and then "Ready"
And #rewrite-panel is still open
And .rewrite-current shows the text of the Draft
And the title reads "Rewrite · Swipe 2 of 2"
And the chat of the active Swipe holds no request and no Draft
And Clear chat is hidden
When the client switches the Narration to its first Swipe
Then the title reads "Rewrite · Swipe 1 of 2"
And that Draft carries .rewrite-used, and it has no .rewrite-use
```

### The story changes under the panel

#### Scenario 11: A Retry, a Swipe switch or an edit keeps the panel on each Swipe's own chat

```gherkin
Given #rewrite-panel is open on the last Narration, which has 2 Swipes
And the active second Swipe holds the request "Shorter" and its Draft
When the client clicks the Retry control of the Narration and the new Swipe becomes active
Then #rewrite-panel is still open, with an empty chat and .rewrite-current the new text
When the client sends the request "Darker"
Then the panel shows a Draft under the request "Darker"
And the panel holds no .rewrite-refusal
When the client switches the Narration to its second Swipe
Then the panel shows the request "Shorter" and its Draft
When the client switches to its first Swipe
Then the panel shows no request, and .rewrite-current shows the text of the first Swipe
When the client edits the text of the first Swipe and saves
Then #rewrite-panel holds the chat of that Swipe, with no request, and .rewrite-current shows the saved text
When the client sends the request "Darker" on that Swipe
Then the panel shows a Draft under the request "Darker"
And the panel holds no .rewrite-refusal
```

#### Scenario 12: An Action leaves the panel open on the old Message, and its next request is refused

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request and its Draft
When the client sends an Action from #command-form
And the Narration of that Action arrives in the story log
Then #rewrite-panel is still open, with the same request and Draft, #rewrite-request and .rewrite-use
When the client sends the request "Shorter" from #rewrite-panel
Then .rewrite-refusal shows "The last Message changed, so the Draft was not started."
And #rewrite-panel still shows the same chat
```

#### Scenario 13: After a delete of the Message, the panel moves to the last Message of the story

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds the request "Shorter"
And #rewrite-request holds "Keep this"
When the client deletes the Narration with its Delete control
Then #rewrite-panel is still open
And it shows the chat of the new last Message, with .rewrite-current its text
And the panel holds no request
And #rewrite-request still holds "Keep this"
And .visual-sidebar is still hidden
When the client clicks .rewrite-close
Then #rewrite-panel is hidden, and .visual-sidebar shows again
```

#### Scenario 14: A reload closes the panel, and the Rewrite control shows the stored chat

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request and its Draft
When the client reloads the page
Then #rewrite-panel is hidden, and .visual-sidebar shows
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel shows the same request and Draft
```

#### Scenario 15: Opening the panel keeps the end of the Message being rewritten in view

```gherkin
Given a story log whose content overflows its container, with a last Narration that is taller than the log
And #story-log is scrolled to its bottom
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel narrows #story-log
And #story-log is scrolled to its bottom
And the end of the last Message is in view
```

#### Scenario 16: The header names the active Swipe and Clear chat shows only when the chat holds a request

```gherkin
Given #rewrite-panel is open on the last Narration, which has 1 Swipe and no request
Then the title reads "Rewrite"
And Clear chat is hidden
When the client sends the request "Shorter" and the Draft arrives
Then the title still reads "Rewrite"
And Clear chat shows beside the close control
When the client uses that Draft and the second Swipe becomes active
Then the title reads "Rewrite · Swipe 2 of 2"
And Clear chat is hidden
When the client switches the Narration to its first Swipe
Then the title reads "Rewrite · Swipe 1 of 2"
And Clear chat shows
And at 375 px the title, Clear chat and close control stay on one row, inside the panel
```

#### Scenario 17: Clear chat and the remove control act at once on the active Swipe's chat

```gherkin
Given #rewrite-panel is open on the last Narration with three requests "First", "Second" and "Third", each with a Draft
Then each request carries a .rewrite-remove with the accessible name "Remove this request and everything after it"
When the client clicks the .rewrite-remove of "Second"
Then the panel shows only "First" and its Draft
And the story log shows no new Swipe
When the client clicks Clear chat
Then the panel shows no request and no Draft
And Clear chat is hidden
And the title still names the same Swipe
And the story log shows no new Swipe
When a request of the chat is refused
Then .rewrite-refusal in #rewrite-panel shows its first line and the chat stays on screen
```

#### Scenario 18: Every Draft has a label, and an older Draft opens and closes with a keyboard button

```gherkin
Given #rewrite-panel shows two requests, the first with a long Draft and the second with its Draft
Then both Drafts show the label "Draft"
And only the first Draft is shortened
And the first Draft carries a .rewrite-draft-more button with the text "Show more"
When the client opens .rewrite-draft-more of the first Draft with the keyboard
Then the first Draft shows its full text
And the button has the text "Show less"
When a screen load arrives for another part
Then the first Draft stays open
When the client clicks .rewrite-diff-toggle of the first Draft
Then .rewrite-changes of the first Draft shows its changes in full
And .rewrite-draft-more is hidden
When the client clicks .rewrite-diff-toggle of the first Draft again
Then .rewrite-draft-more is visible again
When the client activates .rewrite-draft-more again
Then the first Draft is shortened again
And the button has the text "Show more"
When the client sends one more request and its Draft arrives
Then the second Draft, now an older one, shows no .rewrite-draft-more button if it is short enough to show whole
```

#### Scenario 19: After Use this and after a swipe switch, the panel shows the top of the new Swipe

```gherkin
Given #rewrite-panel is open on a long last Narration with a long chat, and its scroll box is scrolled down
When the client clicks the .rewrite-use of a Draft
Then .rewrite-current of the new empty Swipe is at the top of the scroll box
When the client switches the Narration back to its first Swipe
Then .rewrite-current of the first Swipe is at the top of the scroll box
```

#### Scenario 20: After a Reset, the panel moves to the opening Narration of the new Game

```gherkin
Given #rewrite-panel is open on the last Narration of a Game, and its chat holds a request
When the client resets the Game
Then #rewrite-panel is still open, and shows the opening Narration of the new Game
And the panel holds no request
```

#### Scenario 21: After a Game switch, the panel shows the last Message of the active Game

```gherkin
Given #rewrite-panel is open on the last Narration of Game A, and its chat holds the request "Shorter"
And a second saved Game B
When the client switches to Game B
Then #rewrite-panel is still open, and shows the last Message of Game B
And the panel holds no request
When the client switches to Game A
Then #rewrite-panel shows the last Message of Game A
And the panel shows the request "Shorter"
```

#### Scenario 22: With no active Game, the panel closes

```gherkin
Given #rewrite-panel is open on a Message of the active Game
When a screen load answers with no active Game, so the rewrite-panel part is empty
Then #rewrite-panel is hidden
And .visual-sidebar shows again
```

#### Scenario 23: A slow answer for the old Message does not overwrite the panel after it opens another Message

```gherkin
Given #rewrite-panel is open on an older Narration, and the new last Message shows its Rewrite control
And a screen load for the older Narration is in flight
When the client opens the panel on the new last Message, and the old load answers
Then the panel does not show the chat of the older Narration
When the new load answers
Then the panel shows the chat of the new last Message
```

```gherkin
Given #rewrite-panel is closed, and a screen load is in flight
When the client opens the panel on the last Message, and the old load answers
Then the client asks for the panel on that Message
When the new load answers
Then the panel shows the chat of that Message
```

#### Scenario 24: A control whose htmx route changes is replaced and posts only its own action

```gherkin
Given #rewrite-panel is open, and its chat holds a request and its Draft
When the client sends another request and its Draft arrives
And the client clicks the .rewrite-diff-toggle of the first Draft
Then the client sends no POST /rewrite/use
And #notice and .rewrite-refusal are hidden
And the first Draft shows its changes
When the client clicks the .rewrite-use of the second Draft and the new Swipe becomes active
And the client clicks .rewrite-close
Then the client sends no POST /rewrite/clear
And #rewrite-panel is hidden
And #notice and .rewrite-refusal are hidden
```

#### Scenario 25: Close stays available while the panel loads and after a failed screen load

```gherkin
Given #rewrite-panel is closed, and the next GET /screen is held
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel is visible and .rewrite-close is visible
When the client clicks .rewrite-close while the load is held
Then #rewrite-panel is hidden
When the load answers and the next GET /screen answers 500
And the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel is visible and .rewrite-close is visible
When the client clicks .rewrite-close
Then #rewrite-panel is hidden
```

#### Scenario 26: The panel uses the approved look

```gherkin
Given #rewrite-panel is open with a request and its Draft
Then .rewrite-clear is 28 px high with the light orange fill
And .rewrite-draft-label is the green accent
And .rewrite-remove is a target of at least 28 px
When the chat holds a second request, and the client turns on Show changes of the first Draft
Then .rewrite-draft-more of that Draft is hidden
When the client turns Show changes off
Then .rewrite-draft-more is visible again
```
