# Feature Spec: Reset

Endpoints:
- `POST /reset`
- `GET /screen?parts=games` (the Reset control)

## Scenarios

#### Scenario 1: Reset clears the previous game's story-log history

```gherkin
Given a Game whose story log holds an Input and its Narration
When the client POST /reset
Then the replacement Game's story log holds no Input
And it holds only its opening Narration
```

#### Scenario 2: Action after reset produces a fresh input

```gherkin
Given a Game whose story log holds only its opening Narration
And a narrator backend that returns a non-empty narration for any prompt
When the client POST /action with command="examine room"
And the Game is no longer busy
And the client POST /reset
And the client POST /action with command="look around"
And the Game is no longer busy
Then the story log holds exactly 1 Input entry
And the Input entry's text is "look around"
```

#### Scenario 3: A reset while a Job runs leaves the new Game with its opening Narration only

```gherkin
Given a Game whose Job is held at its narrator call
When the client POST /reset
And that Job's model answer arrives after the reset
Then the new Game's story log holds its opening Narration
And the new Game's story log holds no Input and no Narration of the Job the reset ended
```

#### Scenario 4: A reset answers nothing and makes the new Game the initial Game

```gherkin
Given a Game
When the client POST /reset
Then the response status is "200 OK"
And the response body is empty
And the response has no "HX-Refresh" header
And the initial Game is a new Game
```

#### Scenario 5: A reset keeps the Display name and the Game settings

```gherkin
Given a Game with a Display name, a Narrator Mode, a Perspective, a Tense, four presets, "Generate options after each narration" and an Author's Note that all differ from the values a create from its World would give
When the client POST /reset
Then the replacement Game is a new Game
And its Display name is the Display name of the Game it replaced
And its Narrator Mode, Perspective, Tense and four presets are those of the Game it replaced
And its "Generate options after each narration" setting is that of the Game it replaced
And its Author's Note is that of the Game it replaced
```

#### Scenario 6: A reset keeps a preset that is not in storage

```gherkin
Given a Game whose System preset no longer exists
When the client POST /reset
Then the response status is "200 OK"
And the replacement Game is a new Game
And its System preset is the System preset of the Game it replaced
```

#### Scenario 7: The Reset confirm says what a reset keeps and what it removes

```gherkin
Given an active Game
When the client GET /screen?parts=games
Then the Reset control asks for a confirmation
And the confirmation says that the story so far is deleted
And the confirmation says that the story starts again from the opening
And the confirmation says that the Display name and the Game settings are kept
```

#### Scenario 8: A reset while a Job holds its Quantifier call or its Options call leaves the new Game as the reset made it

```gherkin
Given a Game whose Job is held at its Quantifier call after it saved its Narration
And a Quantifier backend that would move the player and name a Character present
When the client POST /reset
And the model answer of that Quantifier call arrives after the reset
Then the new Game's player stands in the Room of its Scenario
And the new Game's Characters present are those of its Scenario
And the status display answers Ready

Given a World with the always-on toggle on and an options agent
And a Game whose Job is held at its Options call after its Narration and Quantifier finish
When the client POST /reset
And the model answer of that Options call arrives with set A after the reset
Then the dock of the new Game renders no options strip
And the dock shows no Options failure
```

## Properties

These properties hold across every `POST /reset` and are observable
through HTTP. Drift indicates a regression even if all scenarios pass.

- **I.1** A reset acts on the Game named by `X-Chronicler-Game` or `game` query (or the initial Game when none is named). If a named Game does not exist in storage, the reset is refused with `409` ("The Game is gone, so the Game was not reset." / "The request named a Game that does not exist.") and writes nothing. If no Game is named and storage holds no Game, the reset answers `400` "No active game".

#### Scenario 9: Resetting a Game in one tab leaves another tab's Game untouched and makes the old Game id gone

```gherkin
Given Game 1 and Game 2
When Tab 1 sends POST /reset with X-Chronicler-Game set to Game 1
Then the response is 200 with X-Game set to the new Game 3
And Game 2 stays intact for Tab 2
And a stale request naming Game 1 is refused with 409
```

#### Scenario 10: A reset keeps Player changes

```gherkin
Given a Game with a Player change on a Character field
When the client POST /reset
Then the replacement Game keeps that Player change
And the new Game's card form and next Narration prompt still show the Player's text
```
