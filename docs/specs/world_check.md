# Feature Spec: Check this World

Endpoints:
- `GET /screen?parts=worlds&world_address=world/:key/check`
- `POST /games`, which refuses a World that cannot be played
- `POST /worlds/import`, which refuses a World file with a mistake

## Scenarios

#### Scenario 1: The check lists what to look at, and each line leads to its part

```gherkin
Given a World with a Room that no exit leads to, and an Objective without an ending
When the client opens "Check this World"
Then each is listed with the address of its part
And nothing is said to stop a Game
And every screen of the World has the button with the number of findings
```

#### Scenario 2: A Game does not start in a World that cannot be played

```gherkin
Given a World whose starting scenario starts in a Room that is not on the map
When the client starts a Game in it
Then the Game is refused, and the answer says why
And the check lists the mistake, with the address of the starting scenario
When the client saves another field of that part
Then the World is saved
```

#### Scenario 3: A World file with such a mistake is not imported

```gherkin
Given the World file of a World whose starting scenario starts in a Room that is not on the map
When the client imports it
Then the import is refused, and the answer says why
```
