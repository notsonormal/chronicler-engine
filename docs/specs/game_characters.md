# Feature Spec: Characters and Persona in one Game

Endpoints:
- `GET /fragment/game/characters/:id/view`
- `GET /fragment/game/persona`
- `GET /fragment/game/characters/:id`
- `POST /game/characters/save`
- `POST /game/characters/reset`
- `POST /game/characters/card-change`

All six routes are Game-bound and follow `X-Chronicler-Game` (or `?game=`).

Per-Game Character and Persona editing (`GET /fragment/game/persona`, `GET /fragment/game/characters/:id`) opens from the Context tab's `Edit` buttons (`Characters & Persona` and `Not in prompt`) and lets the player edit the Persona and any World Character for one Game without changing the World. The editable fields are Description, Personality, Scenario, Example dialogue, Secrets, and Relationships. Name, Key, portraits, Triggers, and Inventory stay in the World's editor. Clicking a present Character's portrait in the Game sidebar opens the read-only preview (`GET /fragment/game/characters/:id/view`), which shows the larger image and non-spoiler overlaid fields without Secrets, Relationships, Scenario, or edit controls.

The route words (`docs/specs/screen.md`) are "the card changes were not saved" on `POST /game/characters/save`, "the field was not reset to the World's text" on `POST /game/characters/reset`, and "the story card change was not updated" on `POST /game/characters/card-change`.

## Scenarios

#### Scenario 1: Opening the read-only Character preview shows the larger image and non-spoiler overlaid fields without Secrets, Relationships, or edit controls

```gherkin
Given a Game whose World has a Character with ProfileImage, HeadshotImage, {{user}} placeholders, Description, Personality, Inventory, Scenario, Secrets, Example dialogue, and Relationships
And a second Character with only HeadshotImage and empty Description, Personality, and Inventory
And the first Character has an applied story Card change and a Player change
When the client GET /fragment/game/characters/:id/view for the first Character
Then the response is 200
And the preview shows ProfileImage (falling back to HeadshotImage on the second Character), overlaid Description, overlaid Personality, and Inventory with {{user}} expanded
And the response never contains Secrets, Relationships, Scenario, Example dialogue, change badges, or edit, Undo, or Reset controls
When the client GET /fragment/game/characters/:id/view for the second Character
Then the response shows "No public details yet."
```

#### Scenario 2: Opening a Character or Persona card omits Name, Key, and Inventory and shows waiting story changes

```gherkin
Given a Game with a Character present, a second Character absent, and a Persona
And a waiting story Card change whose source Message is still in kept history
When the client GET /fragment/game/persona and GET /fragment/game/characters/:id for the absent Character
Then both responses are 200
And each form renders Description, Personality, Scenario, Example dialogue, Secrets, and Relationships
And neither form renders Name, Key, or Inventory inputs
And the field with the waiting story Card change shows its updated text, "Changed by the story", its prior text, an "Undo" button, and "Use the World's text"
```

#### Scenario 3: Saving changes stores only fields whose text changed, skips no-op saves, and isolates other Games

```gherkin
Given two Games G1 and G2 sharing the same World
When the client POST /game/characters/save for G1 with only one field changed and all other fields matching their starting text
Then the response is 200 with an empty body
And only that one field stores a Player change on G1
And the next Narration call on G1 carries the new text while G2 keeps the World's text
When the client POST /game/characters/save for G1 with no field changed from its starting text
Then the response is 200 with an empty body, no new Player change is written, and GET /changes keeps the same revision
```

#### Scenario 4: Saving a blank relationship removes the line for that Game and adding a relationship stores it

```gherkin
Given a Game whose Character has a relationship line with the Persona and no relationship with a second Character
When the client POST /game/characters/save clearing the Persona relationship to blank and adding a relationship toward the second Character
Then the response is 200
And the next Narration prompt omits the Persona relationship line and includes the new relationship toward the second Character
```

#### Scenario 5: Resetting a field with "Use the World's text" follows the World and covers earlier story changes

```gherkin
Given a Game where a Character field has a Player change and a later applied story Card change
When the client POST /game/characters/reset for that field
Then the response is 200 with an empty body
And the card form shows the World's text for that field without "Changed by you" or "Changed by the story"
When the World's author later edits that field on the World
Then the Game's card and next Narration prompt immediately show the updated World text
```

#### Scenario 6: Undoing and redoing a story Card change moves step by step and persists across Rewrites

```gherkin
Given a Game where a field has a Player change followed by an applied story Card change
When the client POST /game/characters/card-change with undone="true"
Then the response is 200 with an empty body
And the card form shows the Player's text, "Changed by you", and a "Redo" button for the undone story change
When the player Rewrites and uses a Draft on the last Message
Then the undone mark stays and the undone story change does not return in prompts
When the client POST /game/characters/card-change with undone="false"
Then the response is 200 and the story Card change is active again with "Changed by the story" and an "Undo" button
```

#### Scenario 7: A concurrent World or story change refuses the save with 409 and shows the current text beside the draft

```gherkin
Given a Game whose card dialog was opened with the starting text of a field
When the World's author or a story Card change alters that field before the player submits POST /game/characters/save with a draft text
Then the response is 409 with X-Chronicler-Card-Conflict set to "1" and X-Revision
And the response body re-renders the form holding the player's typed draft text in the textarea and showing the new current text beside it
And submitting the form again with the updated starting text saves the draft cleanly
```

#### Scenario 8: A World edit after a player edit shows the World-changed notice, and a skipped story change shows its notice

```gherkin
Given a Game with a Player change on one field
When the World's author edits that field so the World text differs from what the player started from
Then GET /fragment/game/characters/:id shows a notice that the World's text changed since the player edited it, along with "Use the World's text"
And given a story Card change whose replaced passage no longer exists in the card
Then GET /fragment/game/characters/:id shows a notice that the story Card change was skipped
```

#### Scenario 9: Busy Games refuse saves, resets, and undo updates with 409 and the route's busy words

```gherkin
Given a Game whose Job is held inside its narrator call
When the client sends POST /game/characters/save, POST /game/characters/reset, and POST /game/characters/card-change
Then each response is 409 with first line "The Game is busy, so <the words of the route>." and second line "Still thinking..."
And no Player change or undone mark is written
```

#### Scenario 10: Character-in-Game routes follow X-Chronicler-Game and reject gone Games and deleted Characters

```gherkin
Given two saved Games G1 and G2 and a deleted Game G3
When the client GETs /fragment/game/characters/:id/view or /fragment/game/characters/:id or POSTs /game/characters/save with X-Chronicler-Game set to G2
Then G2 is read or updated while G1 stays untouched
When the client sends any Character-in-Game GET or POST route with X-Chronicler-Game set to G3
Then the response is 409 starting with "The Game is gone, so "
When a Character is deleted from the World and the client GETs /fragment/game/characters/:id or /fragment/game/characters/:id/view for that Character
Then the response is 404
```
