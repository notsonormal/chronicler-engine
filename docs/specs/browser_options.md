# Feature Spec: Browser Options

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Clicking Edit fills the input without submitting

```gherkin
Given the dock shows a generated option
When the player clicks the option's Edit button
Then the command input is filled with the raw option text, with its Markdown marks, and focused
And no new story-log entry is created
```

#### Scenario 2: Clicking Use saves the option as an Input, and a narration follows

```gherkin
Given the dock shows a generated option
When the player clicks the option's Use button
Then the browser POSTs /action/check
And the story log gains an input entry that shows the same text as the button
And a narration follows it
```

#### Scenario 3: An option click during a generation does not submit

```gherkin
Given the dock shows a generated option set
And a generation is in flight (the status display is generating)
When the client clicks an option's Use button
Then no command is submitted (no POST /action/check)
```

#### Scenario 4: Clicking Use sends the raw option text and not the text of the button

```gherkin
Given the dock shows an option whose text holds "*Mrs. R.*", so its button shows "Mrs. R." without asterisks
When the player clicks the option's Use button
Then the browser POSTs /action/check with the command "...*Mrs. R.*...", the raw option text
```

#### Scenario 5: Clicking Options in the More actions menu prefixes /options into the input and submitting populates the dock

```gherkin
Given the dashboard is idle with scene history and an empty Action input
When the player opens the More actions menu and clicks Options
Then #command-input holds "/options " and has focus
And #options-dock stays empty until the player submits
When the player presses Enter
Then the browser posts /action/check with "/options "
And #options-dock populates with new Options
When a normal Action clears #options-dock and the player enters "open the chest"
And the player opens the More actions menu and clicks Options
Then #command-input holds "/options open the chest" and has focus
And #options-dock stays empty until the player submits
When the player presses Enter
Then the browser posts /action/check with "/options open the chest"
And #options-dock populates with new Options
```

#### Scenario 6: A dock that opens or grows keeps a log at its bottom

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom or to within a few pixels of it
And #options-dock is empty
When a load shows Options in #options-dock
Then #story-log is scrolled to its bottom
When a load shows more Options in #options-dock
Then #story-log is scrolled to its bottom
```
