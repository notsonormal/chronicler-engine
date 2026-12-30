# Feature Spec: Characters and Persona in one Game in the browser

Endpoint: browser DOM.

The HTTP side of editing Characters and the Persona in one Game is in [game_characters.md](game_characters.md).

Per-Game Character and Persona editing opens from the Context tab's `Edit` buttons (`Characters & Persona` and `Not in prompt`), not from a Game sidebar Characters list. Clicking a present Character's portrait (`#sidebar-portrait-<id>`) in the Game sidebar opens the read-only preview (`GET /fragment/game/characters/:id/view`) showing the larger image (`ProfileImage` with `HeadshotImage` fallback) and read-only overlaid Description, Personality, and Inventory — never Secrets, Relationships, Scenario, or edit controls.

## Scenarios

#### Scenario 1: Clicking Edit on Context opens the Persona or Character card without Name, Key, or Inventory

```gherkin
Given a running dashboard on a Game
When the player opens the Context tab (Next prompt)
And clicks the Edit button on the Persona row and then clicks the Edit button on a Character row
Then #edit-dialog opens each card showing Description, Personality, Scenario, Example dialogue, Secrets, and the Relationships tab
And neither card renders Name, Key, or Inventory fields
```

#### Scenario 2: Clicking a Character portrait in the sidebar opens the read-only preview with image and non-spoiler fields

```gherkin
Given a running dashboard on a Game with a Character portrait in the visual sidebar
When the player clicks that Character's portrait button
Then #edit-dialog opens #game-character-preview showing the larger image, overlaid Description, Personality, and Inventory
And #game-character-preview omits Secrets, Relationships, Scenario, and Save/edit controls
```

#### Scenario 3: Editing an absent Character from Context persists across reload and reaches the next Narration

```gherkin
Given a running dashboard on a Game whose World has an absent keyed Character
When the player opens Context -> Not in prompt, clicks Edit on the absent Character's row, edits Scenario and Secrets, and saves
Then #edit-dialog closes and reopening the card from Context after a page reload still shows the saved edits and "Changed by you"
And the next Narration call receives the updated text
```

#### Scenario 4: Undoing and redoing a story Card change updates the card in place

```gherkin
Given a running dashboard on a Game with an applied story Card change on a Character field
When the player opens that Character's card from Context Edit
Then the field shows "Changed by the story", the prior text, an "Undo" button, and "Use the World's text"
When the player clicks "Undo"
Then #edit-dialog stays open, the field reverts to its prior text, and a "Redo" button appears
When the player clicks "Redo"
Then #edit-dialog stays open and the story Card change is active again with "Changed by the story"
```

#### Scenario 5: Clicking "Use the World's text" restores the World's text in place

```gherkin
Given a running dashboard on a Game where a Character field has a Player change
When the player opens that Character's card from Context Edit and clicks "Use the World's text"
Then #edit-dialog stays open and the field shows the World's text with no "Changed by you" label
```

#### Scenario 6: A conflict on Save shows the new current text beside the player's typed draft without losing the draft

```gherkin
Given a running dashboard with a Character card open in #edit-dialog from Context Edit
When the World's author updates Scenario before the player types a new Scenario and clicks Save
Then #edit-dialog stays open, shows the new World Scenario beside the player's textarea, and keeps the player's typed draft
When the player clicks Save again after reviewing the conflict
Then #edit-dialog closes and the resolved Scenario is saved
```

#### Scenario 7: Saving while the Game is busy shows the inline error in the form's error slot and keeps the typed draft

```gherkin
Given a running dashboard on a Game whose Job is held inside its narrator call
When the player opens a Character card from Context Edit, types new text into a field, and clicks Save
Then #edit-dialog stays open
And the form's inline error slot shows "The Game is busy, so the card changes were not saved."
And the player's typed text remains in the textarea
```
