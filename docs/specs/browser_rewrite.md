# Feature Spec: Browser Rewrite

Endpoint: browser DOM.

The HTTP side of the panel is in [rewrite.md](rewrite.md).

The Rewrite panel is `#rewrite-panel`. Its `rewrite-panel` part renders the chat of the Message whose Rewrite control opened it.

The panel never closes by itself: only `.rewrite-close` closes it. Requests sit on one side and Drafts on the other. Any refusal from the panel's controls shows its first line in `.rewrite-refusal`, with the chat still on screen.

## Scenarios

### Open and close

#### Scenario 1: The Rewrite control opens the panel in the place of the visual sidebar

```gherkin
Given the Game tab shows .visual-sidebar with the Room picture and the Character portraits
When the client clicks the .rewrite-btn of the last Message
Then #rewrite-panel shows inside .main-container, beside #story-log
And .visual-sidebar is hidden
And .rewrite-current shows the text of the active Swipe of that Message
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
And every .rewrite-use and Draft arrow control in the panel is disabled
And the panel scrolls the request and .rewrite-pending into view
When the Draft arrives
Then the panel scrolls the request and the start of the Draft into view, and a long Draft puts them at the top
And #rewrite-request is empty and enabled again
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

#### Scenario 10: Use this makes the Draft the active Swipe, and the panel stays open and marks it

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

### The story changes under the panel

#### Scenario 11: A Retry, a Swipe switch or an edit keeps the panel, and the next Draft starts from the new text

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request and its Draft
When the client changes the Narration with its Retry control, its swipe arrows or its Edit control
Then #rewrite-panel is still open, with the same request and Draft
And .rewrite-current shows the new text of the active Swipe
When the client sends the request "Darker"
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

#### Scenario 13: After a delete of the Message, the panel says the Message is gone and stays open

```gherkin
Given #rewrite-panel is open on the last Narration, and its chat holds a request
When the client deletes the Narration with its Delete control
Then #rewrite-panel is still open
And it shows only .rewrite-gone, "This Message is no longer in the story."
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
