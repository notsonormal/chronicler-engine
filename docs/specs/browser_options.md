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

#### Scenario 3: A Job that holds Send takes the Options away

```gherkin
Given the dock shows a generated option set
When the player sends an Action whose Narration call is held
Then #options-dock holds no option button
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

#### Scenario 6: Options at the end of the story keep it at its bottom when they open or grow

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom or to within a few pixels of it
And #options-dock is empty
When a load shows Options in #options-dock inside #story-log below the newest .log-entry
Then #story-log is scrolled to its bottom, with the Options in view
When a load replaces them with more Options
Then #story-log is scrolled to its bottom, with the Options in view

Given a story log whose content overflows its container
And #story-log is scrolled away from its bottom
When a load shows Options in #options-dock
Then #story-log keeps the scroll position it had
Given an entry is open in edit and #story-log is at its bottom
When a load replaces the Options with more Options
Then #story-log keeps the scroll position it had
```

#### Scenario 7: Stop before the Narration saves brings the Options back and gives the Action back

```gherkin
Given the dock shows a generated option set inside #story-log
When the player picks an Option by keyboard and its Narration call is held
Then #options-dock holds no option button
And focus moves to #options-dock, not <body>
And #story-log is scrolled to its bottom
When the player presses Stop
Then the status display answers Ready
And #options-dock shows the Option buttons again
And #story-log is scrolled to its bottom, with the Options in view
And the Action input holds the raw text of the picked Option
```

#### Scenario 8: A Job that fails before its Narration brings the Options back

```gherkin
Given the dock shows a generated option set
When the player picks an Option and its Narrator call fails before the Narration saves
Then #options-dock holds no option button while the Job runs
When the Job ends
Then the status display shows the failure
And #options-dock shows the Option buttons again
And the Action input holds the raw text of the picked Option
```

#### Scenario 9: The Options failure shows at the end of the story and scrolls to it

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to within a few pixels of its bottom
When a load shows the Options failure in #options-dock inside #story-log below the newest .log-entry
Then #story-log is scrolled to its bottom, with the failure in view
```

#### Scenario 10: Options at the end of the story keep the reading width and do not widen the page

```gherkin
Given a story log whose content overflows its container
When a load shows an Option with a long unbroken word in #options-dock inside #story-log
Then .options-strip has the reading width of a Narration and no background or border of its own
And the page has no horizontal overflow
```

#### Scenario 11: A longer Swipe or a saved longer edit keeps a story at its end at its bottom

```gherkin
Given #story-log overflows and is scrolled to its bottom
And #options-dock shows Options
When the player switches to a longer Swipe with Previous swipe
Then #story-log follows to its end and carries data-pinned-to-bottom

Given #story-log overflows and is scrolled to its bottom
And #options-dock shows Options
And the last Narration is open in edit
When the player saves an edit that makes the last Narration longer
Then #story-log follows to its end and carries data-pinned-to-bottom
```
