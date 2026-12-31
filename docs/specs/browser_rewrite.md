# Feature Spec: Browser Rewrite

Endpoint: browser DOM.

## Scenarios

### Open and close

#### Scenario 1: The Rewrite control opens the panel in the place of the visual sidebar

```gherkin
Given the Game tab shows the visual sidebar with the Room box and the Character portraits
When the client clicks the Rewrite control of the last Message
Then the Rewrite panel shows beside the story log
And the visual sidebar is hidden
And the panel shows the current text of the active Swipe of that Message
And the title reads "Rewrite"
And the request box has focus
```

#### Scenario 2: The close control brings the visual sidebar back

```gherkin
Given the Rewrite panel is open, and its chat holds a request and its Draft
When the client clicks Close
Then the panel is hidden
And the visual sidebar shows the Room box and the Character portraits again
When the client clicks the Rewrite control of the last Message again
Then the panel shows the same request and Draft
```

### Writing a Draft

#### Scenario 3: The panel locks its controls while writing and keeps the new request and Draft in view

```gherkin
Given the Rewrite panel is open and its scroll box overflows
When the client sends a request from the request box
Then the request box stays read-only and disabled with its text and the Send control of the panel stays disabled while the request is in flight
When the Draft request is queued on the server
Then the request box is cleared, read-only, and disabled
And every Use this, Draft arrow, Clear chat and remove control in the panel is disabled
And the panel scrolls the request and the pending Draft into view
When the Draft arrives
Then the panel scrolls the request and the start of the Draft into view, and a long Draft puts them at the top
And the request box is empty and enabled again
And Clear chat and the remove controls are enabled again
When the client clicks the right arrow of the newest Draft, and another Draft is written
Then the panel scrolls the pending Draft into view, and then the new Draft into view
When the client clicks the left arrow of the Draft
Then the panel keeps its scroll position
When a screen load arrives for another part
Then the panel keeps its scroll position
When the client clicks Try again on a failed request
Then the panel scrolls the pending Draft and then the new Draft into view
```

#### Scenario 4: A blank request cannot be sent

```gherkin
Given the Rewrite panel is open, and the request box holds only spaces
Then the Send control of the panel shows as disabled
When the client presses Enter in the request box
Then the client sends no request
```

#### Scenario 5: Only the last Draft has the Draft arrows, and the right arrow of the newest Draft writes another

```gherkin
Given the Rewrite panel shows two requests, each with one Draft
Then only the Draft of the second request carries the Draft arrows, with the counter "1 / 1"
When the client clicks the right arrow of the Draft arrows
And the new Draft arrives
Then the counter reads "2 / 2", and the panel shows the new Draft
When the client clicks the left arrow of the Draft arrows
Then the counter reads "1 / 2", and the panel shows the first Draft of that request
```

#### Scenario 6: A Stop during a Draft Job ends it, and the panel says that no Draft was written

```gherkin
Given the Rewrite panel shows the request "Shorter" with the pending Draft under it
When the client clicks Stop in the place of Send in the action area
Then the status display reads "Ready"
And the failure note under the request says "No Draft was written."
And the request box is enabled
```

#### Scenario 7: A failed Draft Job shows its failure line, and Try again writes a Draft for the same request

```gherkin
Given the Rewrite panel is open, and the model fails the next Draft call
When the client sends the request "Shorter"
Then the status display shows the failure line of the Draft Job
And the failure note under the request "Shorter" says "No Draft was written."
When the model answers again, and the client clicks Try again
Then the panel shows a Draft under the request "Shorter"
And the panel holds no failure note
```

#### Scenario 8: Each control of the panel shows its refusal in the panel, and the chat stays

```gherkin
Given the Rewrite panel is open on the last Narration, and its last request has two Drafts
And the request box holds "Shorter"
And another tab sent an Action, so the Narration is no longer the last one
When the client uses the control of a row of the Examples table
Then the refusal line of the panel shows the line of the row
And the panel still shows the same chat
And the request box still holds "Shorter"
And the story log shows no new Swipe on the Narration

Examples:
| Control | Line |
| presses Enter in the request box | The last Message changed, so the Draft was not started. |
| clicks the right arrow of the newest Draft | The last Message changed, so the Draft was not started. |
| clicks the left arrow of the Draft arrows | The last Message changed, so the Draft was not shown. |
| clicks a Use this | The last Message changed, so the Draft was not used. |
| clicks Clear chat | The last Message changed, so the request was not removed. |
| clicks a remove control | The last Message changed, so the request was not removed. |
```

#### Scenario 9: Each Draft shows plain text by default, and Show changes highlights what changed

```gherkin
Given the Rewrite panel shows a first Draft and a second Draft after a follow-up request
Then both Drafts show plain text, with no marks of cut or added words
When the client clicks Show changes on the first Draft
Then the first Draft highlights cut and added words against the current text
And the second Draft still shows plain text
When the client clicks Show changes on the second Draft
Then the second Draft highlights cut and added words against the first Draft
When the client clicks Show changes on the first Draft again
Then the first Draft shows plain text again
```

### Using a Draft

#### Scenario 10: Use this makes the Draft the active Swipe, and the panel stays open on the new Swipe

```gherkin
Given the Rewrite panel is open on the last Narration, which has 1 Swipe
And the panel shows a Draft
When the client clicks Use this on that Draft
Then the last entry shows the text of the Draft, with the swipe counter "2 / 2"
And the status display says "Quantifying…" until the Quantifier answers, and then "Ready"
And the panel is still open
And the current text of the panel is the text of the Draft
And the title reads "Rewrite · Swipe 2 of 2"
And the chat of the active Swipe holds no request and no Draft
And Clear chat is hidden
When the client switches the Narration to its first Swipe
Then the title reads "Rewrite · Swipe 1 of 2"
And that Draft is marked as used, and it has no Use this
```

### The story changes under the panel

#### Scenario 11: After a Retry, a Swipe switch or an edit, the panel stays open and shows the chat of the active Swipe

```gherkin
Given the Rewrite panel is open on the last Narration, which has 2 Swipes
And the active second Swipe holds the request "Shorter" and its Draft
When the client clicks the Retry control of the Narration and the new Swipe becomes active
Then the panel is still open, with an empty chat and the new text as its current text
When the client sends the request "Darker"
Then the panel shows a Draft under the request "Darker"
And the panel shows no refusal line
When the client switches the Narration to its second Swipe
Then the panel shows the request "Shorter" and its Draft
When the client switches to its first Swipe
Then the panel shows no request, and its current text is the text of the first Swipe
When the client edits the text of the first Swipe and saves
Then the panel holds the chat of that Swipe, with no request, and its current text is the saved text
When the client sends the request "Darker" on that Swipe
Then the panel shows a Draft under the request "Darker"
And the panel shows no refusal line
```

#### Scenario 12: An Action leaves the panel open on the old Message, and its next request is refused

```gherkin
Given the Rewrite panel is open on the last Narration, and its chat holds a request and its Draft
When the client sends an Action from the command input
And the Narration of that Action arrives in the story log
Then the panel is still open, with the same request and Draft, the request box and Use this
When the client sends the request "Shorter" from the panel
Then the refusal line shows "The last Message changed, so the Draft was not started."
And the panel still shows the same chat
```

#### Scenario 13: After a delete of the Message, the panel moves to the last Message of the story

```gherkin
Given the Rewrite panel is open on the last Narration, and its chat holds the request "Shorter"
And the request box holds "Keep this"
When the client deletes the Narration with its Delete control
Then the panel is still open
And it shows the chat of the new last Message, with the text of that Message as its current text
And the panel holds no request
And the request box still holds "Keep this"
And the visual sidebar is still hidden
When the client presses Enter in the request box
Then the panel shows a Draft under the request "Keep this"
When the client clicks Close
Then the panel is hidden, and the visual sidebar shows again
```

#### Scenario 14: A reload closes the panel, and the Rewrite control shows the stored chat

```gherkin
Given the Rewrite panel is open on the last Narration, and its chat holds a request and its Draft
When the client reloads the page
Then the panel is hidden, and the visual sidebar shows
When the client clicks the Rewrite control of the last Message
Then the panel shows the same request and Draft
```

#### Scenario 15: Opening the panel keeps the end of the Message being rewritten in view

```gherkin
Given a story log whose content overflows its container, with a last Narration that is taller than the log
And the story log is scrolled to its bottom
When the client clicks the Rewrite control of the last Message
Then the Rewrite panel narrows the story log
And the story log is scrolled to its bottom
And the end of the last Message is in view
```

#### Scenario 16: The header names the active Swipe and Clear chat shows only when the chat holds a request

```gherkin
Given the Rewrite panel is open on the last Narration, which has 1 Swipe and no request
Then the title reads "Rewrite"
And Clear chat is hidden
When the client sends the request "Shorter" and the Draft arrives
Then the title still reads "Rewrite"
And Clear chat shows to the left of Close
When the client uses that Draft and the second Swipe becomes active
Then the title reads "Rewrite · Swipe 2 of 2"
And Clear chat is hidden
When the client switches the Narration to its first Swipe
Then the title reads "Rewrite · Swipe 1 of 2"
And Clear chat shows
And at 1280, 768 and 375 px the title, Clear chat and Close stay on one row, inside the panel
And the title starts at the left edge of the current text
And Clear chat, Close and a remove control are each at least 28 px high and wide
```

#### Scenario 17: Clear chat and the remove control act at once on the active Swipe's chat

```gherkin
Given the Rewrite panel is open on the last Narration with three requests "First", "Second" and "Third", each with a Draft
Then each request carries a remove control with the accessible name "Remove this request and everything after it"
When the client clicks the remove control of "Second"
Then the panel shows only "First" and its Draft
And the request box has focus
And the story log shows no new Swipe
When the client clicks Clear chat
Then the panel shows no request and no Draft
And Clear chat is hidden
And the request box has focus
And the title still names the same Swipe
And the story log shows no new Swipe
```

#### Scenario 18: Every Draft has a label and shows its full text

```gherkin
Given the Rewrite panel shows two requests, the first with a long Draft and the second with its Draft
Then both Drafts show the label "Draft"
And both Drafts show their full text
And each request stands at the right side of the chat, and its Draft at the left side
```

#### Scenario 19: After Use this and after a swipe switch, the panel shows the top of the new Swipe

```gherkin
Given the Rewrite panel is open on a long last Narration with a long chat, and its scroll box is scrolled down
When the client clicks Use this on a Draft
Then the current text of the new empty Swipe is at the top of the scroll box
When the client switches the Narration back to its first Swipe
Then the current text of the first Swipe is at the top of the scroll box
```

#### Scenario 20: After a Reset, the panel moves to the opening Narration of the new Game

```gherkin
Given the Rewrite panel is open on the last Narration of a Game, and its chat holds a request
When the client resets the Game
Then the panel is still open, and shows the opening Narration of the new Game
And the panel holds no request
```

#### Scenario 21: After a Game switch, the panel shows the last Message of the active Game

```gherkin
Given the Rewrite panel is open on the last Narration of Game A, and its chat holds the request "Shorter"
And a second saved Game B
And the request box holds unsent text
When the client switches to Game B
Then the panel is still open, and shows the last Message of Game B
And the panel holds no request
And the request box is empty
When the client switches to Game A
Then the panel shows the last Message of Game A
And the panel shows the request "Shorter"
```

#### Scenario 22: With no active Game, the panel closes

```gherkin
Given the Rewrite panel is open on a Message of the active Game
When a screen load answers with no active Game
Then the panel is hidden
And the visual sidebar shows again
```

#### Scenario 23: A slow old load does not overwrite or hide the panel's new load

```gherkin
Given the Rewrite panel is open on an older Narration, and the new last Message shows its Rewrite control
And a screen load for the older Narration is in flight
When the client opens the panel on the new last Message, and the old load answers
Then the panel does not show the chat of the older Narration
When the new load answers
Then the panel shows the chat of the new last Message
```

#### Scenario 24: Close stays available while the panel loads and after a failed screen load

```gherkin
Given the Rewrite panel is closed, and the next screen load is held
When the client clicks the Rewrite control of the last Message
Then the panel is visible and Close is visible
When the client clicks Close while the load is held
Then the panel is hidden
When the load answers and the next screen load answers 500
And the client clicks the Rewrite control of the last Message
Then the panel is visible and Close is visible
When the client clicks Close
Then the panel is hidden
```

#### Scenario 25: Clear chat on an old page removes nothing from the chat of another Swipe

```gherkin
Given the Rewrite panel shows the chat of the second Swipe, and the first Swipe has its own chat
And another tab switched the Message to its first Swipe
When the client clicks Clear chat before the next screen load
Then the refusal line shows "The request was not removed: Request not found."
And the panel shows the chat of the first Swipe, with its request
```

#### Scenario 26: An old load that started with the panel closed does not hide the panel's new load

```gherkin
Given the Rewrite panel is closed, and a screen load is in flight
When the client opens the panel on the last Message, and the old load answers
Then the page asks for the panel on that Message
When the new load answers
Then the panel shows the chat of that Message
```
