# Feature Spec: Story lines

Endpoints:
- `GET /screen?parts=worlds&world_address=world/<key>/lines` and `...=world/<key>/lines/objective/<objective>`
- `GET /fragment/worlds/:world_key/objectives/new`
- `POST /worlds/:world_key/objectives`
- `POST /worlds/:world_key/objectives/:objective_key`
- `POST /worlds/:world_key/objectives/:objective_key/delete`
- `POST /worlds/:world_key/undo`
- `POST /worlds/:world_key/redo`

## Scenarios

#### Scenario 1: Story lines draw what waits for what and say where a Game starts

```gherkin
Given a World whose Objective "Dinner" needs "The park" and "The plaza", which both need "The mall"
When the client requests GET /screen?parts=worlds with the World's address of Story lines
Then the picture holds one box for each Objective and one line for each need, and each line goes down
And each box shows its Direction, because no more than two stand side by side
And the side names the starting Objectives of each starting scenario
And an Objective without a Direction or an End condition says what it needs
And there is nothing to undo
```

#### Scenario 2: The drawer shows where an Objective stands, and an unknown Objective shows none

```gherkin
Given a World with an Objective that needs one, is needed by another, and has an Event and a Nudge
When the client requests GET /screen?parts=worlds with that Objective selected
Then the drawer shows its name, its Direction, what it needs, what needs it, and its Event and Nudge with when each comes
And it links to the pages of the Objective and of the Event
And it does not offer to wait for an Objective that already waits for this one
When the client requests GET /screen?parts=worlds with an unknown Objective selected
Then the side names the starting Objectives
```

#### Scenario 3: A new Objective goes after, beside or in front of the others

```gherkin
Given a World where "Dinner" needs "The mall"
When the client opens the New Objective dialog for "The mall"
Then the dialog says that "Dinner" then waits for the new Objective, and no place is chosen yet
When the client POST a new Objective "The arcade" after "The mall"
Then the response selects the new Objective and says that "Dinner" now waits for it
And "The arcade" needs "The mall", and "Dinner" needs "The arcade"
When the client POST a new Objective "The rooftop" beside "The arcade"
Then "The rooftop" needs "The mall", and "Dinner" does not need "The rooftop"
When the client POST a new Objective "The storm" that is open from the start
Then "The storm" needs nothing
When the client POST a new Objective without a name or without a place in the story
Then each response is a 400 and the World does not change
When the client POST a new Objective after one that no longer exists
Then the response is a 404 and the World does not change
```

#### Scenario 4: A field saves alone, and a refused value says why

```gherkin
Given a World with an Objective that ends with an Event
When the client POST only its direction
Then only its direction changes
When the client POST what has happened by its end
Then its Event no longer ends it, because an Objective has one ending
When the client POST that Event as its ending again
Then the Event ends it, and the text of the old ending stays for the author
When the client POST one more need, and then the removal of its first need
Then it needs only the new one, its other fields stay, and each response says what it now waits for
When the client POST an empty name, a need that already waits for it, or an unknown place
Then each response is a 400 whose first line starts with "The Objective" and its name and "was not saved:"
And the World does not change
```

#### Scenario 5: Deleting an Objective closes the gap and takes its Events and Nudges along

```gherkin
Given a World where "Dinner" needs "The park", which needs "The mall" and has an Event
And a Scenario that starts with "The park"
When the client POST the delete of "The park"
Then the response names the deleted Event and says that "Dinner" now waits for "The mall"
And the response says what that Scenario now starts with
And the World holds neither "The park" nor its Event
When one of the Events of "The mall" ends "Dinner" and the client POST the delete of "The mall"
Then the response is a 400 that names both Objectives, and the World does not change
```

#### Scenario 6: Undo takes back the last edit of the World

```gherkin
Given a World with one edited and one deleted Objective
When the client POST /worlds/{key}/undo twice
Then each response names the Objective that is back or changed
And the World is as it was before the two edits
When the client POST /worlds/{key}/undo again
Then the response is a 400 that says "The last change was not undone: There is nothing to undo."
```

#### Scenario 7: A running Game plays the edited story

```gherkin
Given a Game whose current Objective "arrive" is followed by "leave"
When the client changes the direction of "arrive" and adds an Objective after it
And the client POST /action and the Game is no longer busy
Then the Narration call holds the new direction
And the debug state shows the new Objective waiting
```

#### Scenario 8: Undo takes back an edit that was made before a restart

```gherkin
Given a World with one edited Objective
When the server restarts and the client POST /worlds/{key}/undo
Then the response names the Objective
And the World is as it was before the edit
```

#### Scenario 9: Undo takes back an edit of a Character and of a World Persona

```gherkin
Given a World with a Character and a World Persona
When the client changes the name of each of them
And the client POST /worlds/{key}/undo twice
Then each response says that a change is undone
And both cards are as they were
```

#### Scenario 10: Undo brings back a deleted Character that came with Chronicler

```gherkin
Given a World that came with Chronicler, with a Character
When the client deletes the Character and POST /worlds/{key}/undo
Then the response says that a change is undone
And the Character is as it was
```

#### Scenario 11: Undo is refused for a Persona that a Game uses

```gherkin
Given a World where the client created a World Persona, and a Game that uses it
When the client POST /worlds/{key}/undo
Then the response is a 400 that says which Game uses the Persona
And the World is as it was before the request
```

#### Scenario 12: Redo makes the undone edit again

```gherkin
Given a World with one edited Objective, whose edit was taken back
When the client POST /worlds/{key}/redo
Then the response names the Objective
And the World is as it was after the edit
When the client POST /worlds/{key}/redo again
Then the response is a 400 that says "The last change was not made again: There is nothing to redo."
```
