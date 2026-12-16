# Feature Spec: Browser Options

Endpoint: browser DOM.

## Scenarios

#### Scenario 26.2: The current set survives a page reload

```gherkin
Given the dock shows a generated option set
When the player reloads the page
Then the dock repopulates with the same option set
```

#### Scenario 26.3: Clicking Edit fills the input without submitting

```gherkin
Given the dock shows a generated option
When the player clicks the option's Edit button
Then the command input is filled with the raw option text, with its Markdown marks, and focused
And no new story-log entry is created
```

#### Scenario 26.4: Clicking Use saves the option as an Input, and a narration follows

```gherkin
Given the dock shows a generated option
When the player clicks the option's Use button
Then the browser POSTs /action/check
And the story log gains an input entry that shows the same text as the button
And a narration follows it
```

#### Scenario 26.5: An option click during a generation does not submit

```gherkin
Given the dock shows a generated option set
And a generation is in flight (the status display is generating)
When the client clicks an option's Use button
Then no command is submitted (no POST /action/check)
```

#### Scenario 26.7: Clicking Use sends the raw option text and not the text of the button

```gherkin
Given the dock shows an option whose text holds "*Mrs. R.*", so its button shows "Mrs. R." without asterisks
When the player clicks the option's Use button
Then the browser POSTs /action/check with the command "...*Mrs. R.*...", the raw option text
```

#### Scenario 26.8: Clicking New Options in the More actions menu requests unguided Options and keeps typed input

```gherkin
Given the dashboard is idle and the Action input holds "open the chest"
When the player opens the More actions menu and clicks New Options
Then the browser posts /action/check with "/options"
And #options-dock populates with new Options
And the Action input still holds "open the chest"
```
