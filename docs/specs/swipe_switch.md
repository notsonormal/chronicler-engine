# Feature Spec: Swipe Switching

Endpoint: `POST /message/:id/swipe/:index`

## Scenarios

### Restoring a swipe

#### Scenario 36.1: Switching to another swipe leaves the game ready

```gherkin
Given a game whose last Message has two Swipes
When the client switches to the other Swipe
Then the response is 200 with an empty body
And the generation status is idle
```

#### Scenario 36.2: Switching to another swipe drops the offered options

```gherkin
Given the dock shows a generated option set
And the last Message has two Swipes
When the client switches to the other Swipe
Then the dock renders no options strip
```

#### Scenario 36.3: A swipe switch while a Job runs is refused

```gherkin
Given a Game whose Message has two Swipes
And a Job of that Game held at its narrator call
When the client POST /message/:id/swipe/:index for the other Swipe of that Message
Then the response is 409 carrying the "Still thinking..." line
And the active Swipe of that Message does not change
```

#### Scenario 36.4: Switching to another swipe gives back the state of that Swipe

```gherkin
Given a Game whose Action moved the player into "room2"
And a Retry of that Action's Narration that stayed in "room_1"
And the Action's Narration has two Swipes
When the client switches to the first Swipe
Then the player stands in "room2"
And the story log shows the room "Room room2" on that Narration
When the client switches to the second Swipe
Then the player stands in "room_1"
And the story log shows no room on that Narration
```

#### Scenario 36.5: A swipe index past the last Swipe answers 400

```gherkin
Given a Game whose last Message has two Swipes
When the client POST /message/:id/swipe/2
Then the response is 400 Bad Request carrying "Swipe index out of bounds"
And the last Message keeps the active Swipe it had
And the last Message keeps its two Swipes
```

#### Scenario 36.6: A swipe switch on a Message that is no longer the last is refused

```gherkin
Given a Game whose story holds an Input followed by a Narration
When the client POST /message/:id/swipe/0 with the id of the Input
Then the response is 409 Conflict
And the first line of the body is "The last Message changed, so the Swipe was not switched."
And the second line of the body is "The page showed a Message that is no longer the last one."
And no Message of the story changes
```

#### Scenario 36.7: A swipe switch clears the failure line and the Options failure

```gherkin
Given a Game whose last Message has two Swipes
And the dock shows the Options failure of a failed Options run
And a Retry of that Message failed, so the Game shows a failure line
When the client switches to the other Swipe
Then the status display answers Ready
And the dock renders no Options failure
```

#### Scenario 36.8: While a Job runs, the busy refusal comes before the other checks of a swipe switch

```gherkin
Given a Game whose last Message has two Swipes
And a Job of that Game held at its narrator call
When the client POST /message/:id/swipe/:index with an index past the last Swipe
And the client POST /message/:id/swipe/0 with the id of a Message that is not the last one
Then each response is 409 carrying the "Still thinking..." line
And no Message of the story changes
```

#### Scenario 36.9: Switching the opening Narration to another Scenario's Swipe changes the opening text, the Room and the Characters present

```gherkin
Given a seeded World with two Scenarios in different Rooms, each with its own Character, that names the first as its default Scenario
When the client POST /games with that World and a Persona
And the client POST /message/{opening_id}/swipe/1
Then the opening Narration shows the opening text of the second Scenario
And the player stands in the Room of the second Scenario
And the Characters present are the Characters of the second Scenario
When the client POST /message/{opening_id}/swipe/0
Then the opening Narration shows the opening text of the first Scenario
And the player stands in the Room of the first Scenario
And the Characters present are the Characters of the first Scenario
```
