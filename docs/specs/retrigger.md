# Feature Spec: Retrigger (POST /retrigger)

Endpoints:
- `POST /retrigger`, with the form field `message`: the id of the Message that the page rendered the control on

## Scenarios

### Retrigger

#### Scenario 1: Retrigger creates a new event narration message and does not roll back state

```gherkin
Given a Game whose current state holds an event record
And the last Message is a non-event Narration (the main narration)
And the story log holds N Messages
And a narrator backend that returns a non-empty continuation for the trigger prompt
When the client sends POST /retrigger
Then the response is 200 with an empty body
And the Game is no longer busy
And the story log holds N+1 Messages (the original history is preserved; the new event narration is appended, not a replacement)
And the new Message is an event Narration (it carries an event header)
And no earlier Message changed or gained a Swipe
And the generation status is Idle
```

#### Scenario 2: Retrigger applies the movement its event Narration reports

```gherkin
Given a Game whose current state holds an event record
And the last Message is a non-event Narration
And the player stands in "room2"
And a Quantifier backend that names "room_1" as the destination for the new event Narration
When the client sends POST /retrigger
And the Game is no longer busy
Then the player stands in "room_1"
```

#### Scenario 3: Retrigger sends the rendered direction to the model

```gherkin
Given a Game whose current state holds an event record
And the last Message is a non-event Narration
And the Trigger's direction names the player with the placeholder {{user}}
When the client sends POST /retrigger
And the Game is no longer busy
Then the event narration call carries the Trigger's direction with the Persona's name in place of {{user}}
And the call carries no unreplaced {{user}}
```

#### Scenario 4: Retrigger on an Impersonate Input creates a new event narration message

```gherkin
Given a Game whose last Message is an Impersonate Input
And the state of that Input's Swipe holds an event record
And a narrator backend that returns a non-empty continuation for the trigger prompt
When the client sends POST /retrigger
And the Game is no longer busy
Then the story log gained one Message, an event Narration
And the generation status is Idle
```

#### Scenario 5: Retrigger runs from the stored event record after the Trigger is removed

```gherkin
Given a Game whose last Message has an event record in its Swipe state
And that Trigger has since been removed from the World
And a narrator backend that returns a non-empty continuation for the trigger prompt
When the client sends POST /retrigger
And the Game is no longer busy
Then the story log gained one Message, an event Narration using the stored header and direction
And the generation status is Idle
```

### Retrigger error cases

#### Scenario 6: Retrigger with no event record returns 400

```gherkin
Given a Game whose current state holds no event record
When the client sends POST /retrigger
Then the response is 400 Bad Request
And no generation is started
```

#### Scenario 7: Retrigger when the last message is a typed Input returns 400

```gherkin
Given a Game whose last Message is a typed Input
And the state of that Input's Swipe holds an event record
When the client sends POST /retrigger
Then the response is 400 Bad Request
And no generation is started
And the story-log fragment offers no `.retrigger-btn` control
```

#### Scenario 8: Retrigger when the last message is an event continuation returns 400

```gherkin
Given a Game whose last Message is an event Narration that a Trigger appended
When the client sends POST /retrigger
Then the response is 400 Bad Request
And the story-log fragment offers no `.retrigger-btn` control
```

#### Scenario 9: Retrigger trigger narration failure sets Failed

```gherkin
Given a Game whose current state holds an event record
And the last Message is a non-event Narration
And a narrator backend that fails for the trigger continuation prompt
When the client sends POST /retrigger
And the Game is no longer busy
Then the generation status is an error whose text is "The event narration failed."
And the story log gained no new event Narration entry (the failed continuation is not persisted)
And the story log still ends in the non-event Narration the failure was reported on
And the story-log fragment still offers the `.retrigger-btn` control on that Narration
When the narrator answers again and the client sends POST /retrigger for that Narration
And the Game is no longer busy
Then the story log gained one event Narration
And the generation status is Idle
```

#### Scenario 10: After a Retrigger's event Narration, the Quantifier moves the player, then the Options Step runs if the toggle is on

```gherkin
Given a Game whose current state holds an event record
And the last Message is a non-event Narration, and the dock shows set A
And the player stands in "room_1"
And a Quantifier backend that moves the player to "room2" after the new event Narration
And "Generate options after each narration" is on, with an options agent whose response yields set B
When the client sends POST /retrigger
And the Game is no longer busy
Then the model received a Quantifier call that read the new event Narration
And the player stands in "room2"
And the dock renders set B

Given the same Game with "Generate options after each narration" off
When the client sends POST /retrigger
And the Game is no longer busy
Then the model received no Options call
And the dock renders no options strip
```

#### Scenario 11: A Retrigger that cannot read the story answers 500 and shows the failure line

```gherkin
Given a Game whose current state holds an event record, and whose story the engine cannot read
When the client sends POST /retrigger for that Narration
Then the response is 500
And the second line of the body is "The data for this request is missing: the start state."
And the status display shows the same failure line
And the Game is idle
And the story log gained no Message
```
