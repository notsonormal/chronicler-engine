# Feature Spec: Browser Story lines

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: A person adds an Objective from the picture, fills it in on its page, and undoes a delete

```gherkin
Given Story lines of The PK Girl with "The run" selected
When the client presses the plus sign below "The run" and creates "Hide in the lab" after it
Then the dialog closes, the drawer shows "Hide in the lab", and the note says that "The rescue" now waits for it
And the picture says that it needs its Direction and its End condition
When the client opens its page and types its Direction and what has happened
Then the editor shows "Saved"
When the client deletes it and answers yes
Then the page says that "The rescue" now waits for "The run"
When the client presses Undo
Then "Hide in the lab" is back with its Direction
```

#### Scenario 2: A screen load keeps a name that is not saved yet, and Undo drops it

```gherkin
Given Story lines of The PK Girl with "The run" selected
When the client types a new name and the screen loads
Then the typed name stays
When the client leaves the field, types again, and presses Undo until nothing is left to undo
Then the field shows the name that it had at first
```

#### Scenario 3: A refused name stays in its field with the reason

```gherkin
Given Story lines of The PK Girl with "The run" selected
When the client clears the name and presses Enter
Then the field stays empty and shows why the name was not saved
When the client types a new name and presses Enter
Then the reason is gone and the picture shows the new name
```

#### Scenario 4: The drawer opens and closes from the keyboard

```gherkin
Given Story lines of The PK Girl with nothing selected
Then the side names the starting Objectives
When the client presses Enter on the box of an Objective
Then the drawer shows it with the cursor in its name
When the client presses Enter on Close
Then the side names the starting Objectives again and no box is selected
```

#### Scenario 5: A save that does not reach the engine keeps the text

```gherkin
Given Story lines of The PK Girl with "The run" selected, and the engine does not answer
When the client types a new name and leaves the field
Then the name stays, the editor does not show "Saved", and the failure banner says that the engine is unreachable
```

#### Scenario 6: An edit of an Objective that another tab deleted says that it is gone

```gherkin
Given Story lines of The PK Girl with "The run" selected, and another tab deletes "The run"
When the client types a new name and leaves the field
Then the notice says that the Objective no longer exists
And the picture has no "The run" and no drawer is open
```

#### Scenario 7: The selected Objective and the cursor stay through a load

```gherkin
Given Story lines of The PK Girl with "The run" selected and the cursor inside its name
When the screen loads
Then the cursor is where it was
When the client adds a need from the keyboard and removes one
Then the drawer lists what "The run" now needs
When the client loads the page again
Then "The run" is still selected
```

#### Scenario 8: The list of the Edit screen lets the person choose which Objective a new one follows

```gherkin
Given the World editor of The PK Girl with no Objective shown
When the client presses + Objective, types a name, and chooses "The run" as the Objective that it follows
Then the dialog offers "After “The run”" and keeps the typed name
When the client chooses that and creates the Objective
Then its page shows that it needs "The run"
```
