# Feature Spec: Swipe Switching

Endpoints:
- `POST /message/:id/swipe/:index`

## Scenarios

### Restoring a swipe

#### Scenario 1: Switching to another swipe leaves the game ready

```gherkin
Given a game whose last Message has two Swipes
When the client switches to the other Swipe
Then the response is 200 with an empty body
And the generation status is idle
```

#### Scenario 2: Switching to another swipe drops the offered options

```gherkin
Given the dock shows a generated option set
And the last Message has two Swipes
When the client switches to the other Swipe
Then the dock renders no options strip
```

#### Scenario 3: Switching to another swipe gives back the state of that Swipe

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

#### Scenario 4: A swipe index past the last Swipe answers 400

```gherkin
Given a Game whose last Message has two Swipes
When the client POST /message/:id/swipe/2
Then the response is 400 Bad Request carrying "Swipe index out of bounds"
And the last Message keeps the active Swipe it had
And the last Message keeps its two Swipes
```

#### Scenario 5: A swipe switch clears the failure line and the Options failure

```gherkin
Given a Game whose last Message has two Swipes
And the dock shows the Options failure of a failed Options run
And a Retry of that Message failed, so the Game shows a failure line
When the client switches to the other Swipe
Then the status display answers Ready
And the dock renders no Options failure
```

#### Scenario 6: Switching the opening Narration to another Scenario's Swipe changes the opening text, the Room and the Characters present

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

#### Scenario 7: Switching the opening Narration to another Scenario's Swipe switches its Start premise

```gherkin
Given a seeded World with two Scenarios that each carry a distinct Start premise, and a Persona
When the client POST /games with that World and that Persona
And the client POST /message/{opening_id}/swipe/1
And the client sends POST /action with command="look"
Then the narrator prompt holds the second Scenario's Start premise and not the first
When the client switches back to Swipe 0 on the opening Narration (in a fresh Game on the same World)
Then the narrator prompt holds the first Scenario's Start premise
```
