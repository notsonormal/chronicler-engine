# Feature Spec: Reset

Endpoints:
- `POST /reset`
- `GET /screen?parts=games` (the Reset control)

## Scenarios

#### Scenario 7.1: Reset clears the previous game's story-log history

```gherkin
Given a Game whose story log holds an Input and its Narration
When the client POST /reset
Then the active Game's story log holds no Input
And it holds only its opening Narration
```

#### Scenario 7.2: Action after reset produces a fresh input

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

#### Scenario 7.3: A reset while a Job runs leaves the new Game with its opening Narration only

```gherkin
Given a Game whose Job is held at its narrator call
When the client POST /reset
And that Job's model answer arrives after the reset
Then the new Game's story log holds its opening Narration
And the new Game's story log holds no Input and no Narration of the Job the reset ended
```

#### Scenario 7.4: A reset with no active Game answers 400

```gherkin
Given no active Game
When the client POST /reset
Then the response status is "400 BAD_REQUEST"
And the response body mentions "No active game"
```

#### Scenario 7.5: A reset answers nothing and makes the new Game active

```gherkin
Given an active Game
When the client POST /reset
Then the response status is "200 OK"
And the response body is empty
And the response has no "HX-Refresh" header
And the active Game is a new Game
```

#### Scenario 7.6: A reset keeps the Display name and the Game settings

```gherkin
Given a Game with a Display name, a Narrator Mode, a Perspective, a Tense, four active presets, "Generate options after each narration" and an Author's Note that all differ from the values a create from its World would give
When the client POST /reset
Then the active Game is a new Game
And its Display name is the Display name of the Game it replaced
And its Narrator Mode, Perspective, Tense and four active presets are those of the Game it replaced
And its "Generate options after each narration" setting is that of the Game it replaced
And its Author's Note is that of the Game it replaced
```

#### Scenario 7.7: A reset keeps a preset that is not in storage

```gherkin
Given a Game whose System preset no longer exists
When the client POST /reset
Then the response status is "200 OK"
And the active Game is a new Game
And its System preset is the System preset of the Game it replaced
```

#### Scenario 7.8: The Reset confirm says what a reset keeps and what it removes

```gherkin
Given an active Game
When the client GET /screen?parts=games
Then the Reset control asks for a confirmation
And the confirmation says that the story so far is deleted
And the confirmation says that the story starts again from the opening
And the confirmation says that the Display name and the Game settings are kept
```

## Properties

These properties hold across every `POST /reset` and are observable
through HTTP. Drift indicates a regression even if all scenarios pass.

- **I.1** A reset acts only on the active Game. After the Game header check of I.4 in `docs/specs/screen.md`, a switch or a create on another request can make another Game active. Then the reset is refused with `409`. The body has the two lines of I.4 in `docs/specs/screen.md`. The refusal writes nothing, so the Game that the other request made active stays active. When the Game that passed the check of I.4 is not in storage, the reset answers `400` "Game not found" and writes nothing.
