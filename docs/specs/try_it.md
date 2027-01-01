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

#### Scenario 2: A step shows what follows and why the rest waits

```gherkin
Given the screen "Try it" of a World
When the client plays one Narration
Then the screen shows what came, and what already happened
And nothing is stored and no model is called
```

#### Scenario 3: A run stops at a step that the World no longer allows, and at its limit

```gherkin
Given a run with a step into a Room that the World no longer has
When the screen plays it
Then the run stops before that step and says why
Given a run of more Narrations than one run takes
Then the screen asks for a new start
And a row of Narrations without anything from the World is pointed out
```

#### Scenario 4: A start at an Objective says what it cannot know

```gherkin
Given the screen "Try it" with a start at an Objective
Then the screen says that it cannot know whom the player has met or what earlier Events loaded
```
