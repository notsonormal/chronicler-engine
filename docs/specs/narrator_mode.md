# Feature Spec: Narrator Mode

Endpoints:
- `POST /games`
- `POST /games/:id/settings`
- `POST /action`

## Scenarios

### World-to-game Narrator Mode, Perspective and Tense inheritance

#### Scenario 23.1: Creating a game in an Interactive Fiction world inherits its Narrator Mode, Perspective, Tense and prompt bundle

```gherkin
Given a seeded world in Interactive Fiction mode with perspective "second" and tense "present"
When the client POST /games with that world and a valid persona
And the client POST /action with command="open the door"
And the Game is no longer busy
Then the narrator's recorded system prompt carries the Interactive Fiction system preset (the mode bundle's system preset)
And the prompt's perspective macro is resolved to the inherited "second" and the tense macro to the inherited "present"
And the story log contains one Input entry with text "open the door" and at least one Narration entry
```

### Mode switching

#### Scenario 23.2: A Save that switches a Novel game to Interactive Fiction narrates with the saved System preset and Perspective

```gherkin
Given an active game in Novel mode with perspective "second"
And a completed narration whose recorded system prompt carries the Novel system preset
And a System preset that allows Interactive Fiction and is not the System preset of the Interactive Fiction mode
When the client POST /games/{game_id}/settings with narrator_mode="interactive_fiction", narrative_perspective="third" and that System preset
And the client POST /action with command="look"
And the Game is no longer busy
Then the new narration's recorded system prompt carries that System preset
And it carries neither the Novel system preset nor the System preset of the Interactive Fiction mode
And the user messages of the narration call resolve the perspective macro to "third"
```

### Steering availability

#### Scenario 23.5: Impersonate steering is available in an Interactive Fiction game

```gherkin
Given an active game in Interactive Fiction mode
When the client POST /action with command="/impersonate hello"
And the Game is no longer busy
Then the story log contains exactly one Input entry with the impersonated flag set and the impersonate direction "hello"
And no Input entry carries the raw "/impersonate" command text
```
