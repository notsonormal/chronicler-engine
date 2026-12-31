# Feature Spec: Browser Autoplay

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: An Autoplay run starts with the default budget, locks story and Game controls, marks the Games list, and ends on Stop

```gherkin
Given the Games panel has loaded with no run badge and the story log holds an Input and a Narration
When the client opens Autoplay inside the More actions menu
Then the Cycles field holds 10
When the client presses Start, and the first Job waits for the model
Then the status display shows "Autoplay: cycle 1/10 Writing an Impersonate Input…"
And the Edit, Delete and Retry controls of the story log are disabled
When the client opens the Games tab with no reload of the page
Then the item of the active Game carries a run badge
When the client presses the Settings control of the active Game
Then the Save control of the Game settings dialog is disabled
And the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."
When the client cancels, goes back to the Game tab, and presses Stop
Then the status display shows "Ready"
And the command input and the Send button are visible and enabled
And the Edit, Delete and Retry controls of the story log are enabled
When the client opens the Games tab and its Settings control again
Then no item carries a run badge, the Save control is enabled, and the dialog shows no reason line
```

#### Scenario 2: The status display shows the progress of the run and the action area offers only Stop

```gherkin
Given the status display loads the label "Autoplay: cycle 2/10 Generating narration…"
Then the status display shows "Autoplay: cycle 2/10 Generating narration…"
And Stop is visible
And the More actions button, the command input, the Send button and the Autoplay Start button are not visible

When the status display loads the label "Autoplay: cycle 2/10"
Then the status display shows "Autoplay: cycle 2/10"
And Stop is visible

When the status display loads the label "Ready"
Then the status display shows "Ready"
And Stop is not visible
And the More actions button, the command input and the Send button are visible and enabled
And opening Autoplay inside the More actions menu shows the Start button visible and enabled
```

#### Scenario 3: A save that the busy Game refuses keeps the editor open with the client's text and shows the busy message

```gherkin
Given a Job or a run holds the Game, so each story write answers 409 "Still thinking..."

When the client opens the editor of a story-log entry, types a new text and presses Save
Then the notice shows a line that names the busy Game
And the editor is still open and holds the typed text
And the entry and the story log stay in edit while the editor is open
And the entry in edit shows no error of its own
```

#### Scenario 4: A start that the busy Game refuses reports in the notice

```gherkin
Given a Job or a run holds the Game, so POST /autoplay answers 409 "Still thinking..."
When the client opens Autoplay in the More actions menu and presses Start
Then the notice says "The Game is busy, so the Autoplay run did not start."
And its Details disclosure holds the engine's answer
And the command input and the Start button are enabled
And the action area shows no progress line
```

#### Scenario 5: An open Game settings dialog enables its Save when the run ends

```gherkin
Given a run holds the Game, so the Games panel marks it as held by a run
And the client opened the Games tab and the Settings control of the active Game, so the Save control is disabled and the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."
When the client types a Display name
And the run ends, so the revision moves and the page asks
Then the Games panel loads, and no Game is marked as held by a run
And the dialog is open with the same Game settings form, and its Display name field keeps the typed name
And the Save control of the dialog is enabled
And the dialog shows no reason line
```

#### Scenario 6: An open Game settings dialog disables its Save while a Job or a run holds the Game

```gherkin
Given no run holds the Game, so the Games panel marks no Game as held by a run
And the client opened the Games tab and the Settings control of the active Game, so the Save control is enabled and the dialog shows no reason line
When the client types a Display name
And a plain Job starts and waits for the model, so the revision moves and the page asks
Then the Save control of the dialog is disabled
And the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."
And the Games panel marks no Game as held by a run
When the Job is stopped, so the revision moves and the page asks
Then the Save control of the dialog is enabled
And the dialog shows no reason line
When a run starts, so the revision moves and the page asks
Then the Games panel loads and marks the Game as held by a run
And the dialog is open with the same Game settings form, and its Display name field keeps the typed name
And the Save control of the dialog is disabled
And the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."

When a run holds another saved Game, so the Games panel marks that Game as held by a run and not the active one
Then the Games panel loads
And the Save control of the dialog is enabled
And the dialog shows no reason line
```

#### Scenario 7: Autoplay takes clicks while the action area is Checking

```gherkin
Given the dashboard is loaded and idle, and the engine holds the request that checks a command
When the client submits a command
Then the action area is Checking
When the client opens Autoplay in the More actions menu
Then the Start button is enabled and takes clicks
```

#### Scenario 8: Autoplay takes clicks while the action area shows a preview

```gherkin
Given the text check returns a preview for a command
When the client submits the command
Then the action area shows a preview
When the client opens Autoplay in the More actions menu and presses Start
Then the engine starts an Autoplay run
And the action area shows the Autoplay run
And the preview stays in the page
```
