# Feature Spec: Try it

Endpoints:
- `GET /screen?parts=worlds&world_address=world/:key/try[/:kind/:part]`
- `POST /worlds/:key/try`

## Scenarios

#### Scenario 1: Try it follows the rules of a Game

```gherkin
Given a Game in The PK Girl from each of its starting scenarios
When Try it gets the same answers of the AI and the same typed messages as the Game
Then the Events, the Nudges, the Objectives and the loaded entries are the same after every Narration
```

#### Scenario 2: A Narration shows what follows and why the rest waits

```gherkin
Given the screen "Try it" of a World
When the client plays one Narration
Then the screen shows what came, and what already happened
And nothing is stored and no model is called
```

#### Scenario 3: Try it stops at an answer that the World no longer allows, and at its limit

```gherkin
Given answers with one into a Room that the World no longer has
When the screen plays it
Then it stops before that answer and says why
Given more Narrations than Try it takes
Then the screen asks for a new start
And a row of Narrations without anything from the World is pointed out
```

#### Scenario 4: A start at an Objective says what it cannot know

```gherkin
Given the screen "Try it" with a start at an Objective
Then the screen says that it cannot know whom the player has met or what earlier Events loaded
```

#### Scenario 5: Try it starts where a Game starts, and can always start again

```gherkin
Given a World without a starting scenario, with a Room "start"
When the client opens "Try it"
Then the story starts in that Room
Given a play whose starting scenario was deleted
When the client sends a Narration
Then the reason is shown with "Start again"
When the client presses "Start again"
Then the story starts anew from the default start
```

#### Scenario 6: Try it marks the start that it took

```gherkin
Given a World whose default starting scenario is not the first one of the list
When the client opens "Try it"
Then the Start list shows the default starting scenario as selected
```
