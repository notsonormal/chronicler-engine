# Feature Spec: Browser Story editor

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: A person adds an Objective from the picture, fills it in, and undoes a delete

```gherkin
Given the story editor is open on The PK Girl with "The run" selected
When the client presses the plus sign below "The run" and creates "Hide in the lab" after it
Then the dialog closes, the form shows "Hide in the lab", and the note says that "The rescue" now waits for it
And the list and the picture say that it needs its text and its ending
When the client types its text and its ending
Then the editor shows "Saved", and nothing is unfinished
When the client deletes it
Then the note says that "The rescue" now waits for "The run"
When the client presses Undo
Then "Hide in the lab" is back with its text
```

#### Scenario 2: A screen load keeps text that is not saved yet, and Undo drops it

```gherkin
Given the story editor is open on The PK Girl with "The run" selected
When the client types a new text and the screen loads
Then the typed text stays
When the client leaves the field, types again, and presses Undo until nothing is left to undo
Then the field shows the text that it had at first
```

#### Scenario 3: A refused name stays in its field with the reason

```gherkin
Given the story editor is open on The PK Girl with "The run" selected
When the client clears the name and presses Enter
Then the field stays empty and shows why the name was not saved
When the client types a new name and presses Enter
Then the reason is gone and the list shows the new name
```

#### Scenario 4: The find box narrows the list and survives a selection

```gherkin
Given the story editor is open on The PK Girl
When the client types "dinner" into the find box
Then the list shows only the Objectives where the name, text, ending, place, material, an Event or a Nudge holds it
When the client selects one of them
Then the find box still narrows the list, and each found Objective shows the text around the word
```

#### Scenario 5: A save that does not reach the engine keeps the text

```gherkin
Given the story editor is open on The PK Girl with "The run" selected, and the engine does not answer
When the client types a new text and leaves the field
Then the text stays, the editor does not show "Saved", and the failure banner says that the engine is unreachable
```

#### Scenario 6: An edit of an Objective that another tab deleted says that it is gone

```gherkin
Given the story editor is open on The PK Girl with "The run" selected, and another tab deletes "The run"
When the client types a new text and leaves the field
Then the notice says that the Objective no longer exists
And the list has no "The run" and the pane shows where each Scenario starts
```

#### Scenario 7: The selected Objective and the cursor stay through a load

```gherkin
Given the story editor is open on The PK Girl with "The run" selected and the cursor inside its text
When the screen loads
Then the cursor is where it was
When the client picks an Objective to wait for, and the screen loads
Then the pick is still there and nothing is saved
When the client presses Add
Then "The run" also waits for that Objective
When the client loads the page again
Then "The run" is still selected
```
