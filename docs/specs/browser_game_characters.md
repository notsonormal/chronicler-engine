# Feature Spec: Characters and Persona in one Game in the browser

Endpoint: browser DOM.

The HTTP side of editing Characters and the Persona in one Game is in [game_characters.md](game_characters.md).

On the Game tab, the visual sidebar shows a **Characters** button (`#sidebar-characters-btn`) beside the Character portraits, and each Character portrait (`.character-portrait`) opens that Character's card directly inside `#edit-dialog`.

## Scenarios

#### Scenario 1: Clicking the Characters button opens the list with the Persona first and opens a card without Name, Key, or Inventory

```gherkin
Given a running dashboard on a Game
When the player clicks the "Characters" button in the visual sidebar
Then #edit-dialog opens listing the Persona first, followed by every Character of the World
When the player clicks the Persona row and then returns to the list and clicks a Character row
Then each card shows Description, Personality, Scenario, Example dialogue, Secrets, and the Relationships tab
And neither card renders Name, Key, or Inventory fields
```

#### Scenario 2: Clicking a Character portrait in the sidebar opens that Character's card directly

```gherkin
Given a running dashboard on a Game with a Character portrait in the visual sidebar
When the player clicks that Character's portrait button
Then #edit-dialog opens directly on that Character's card
```

#### Scenario 3: Editing an absent Character persists across reload and reaches the next Narration

```gherkin
Given a running dashboard on a Game whose World has a Character not present in the starting Room
When the player opens the "Characters" list, opens the absent Character's card, edits Scenario and Secrets, and saves
Then #edit-dialog closes and reopening the card after a page reload still shows the saved edits and "Changed by you"
And the next Narration call receives the updated text
```

#### Scenario 4: Undoing and redoing a story Card change updates the card in place

```gherkin
Given a running dashboard on a Game with an applied story Card change on a Character field
When the player opens that Character's card
Then the field shows "Changed by the story", the prior text, an "Undo" button, and "Use the World's text"
When the player clicks "Undo"
Then #edit-dialog stays open, the field reverts to its prior text, and a "Redo" button appears
When the player clicks "Redo"
Then #edit-dialog stays open and the story Card change is active again with "Changed by the story"
```

#### Scenario 5: Clicking "Use the World's text" restores the World's text in place

```gherkin
Given a running dashboard on a Game where a Character field has a Player change
When the player opens that Character's card and clicks "Use the World's text"
Then #edit-dialog stays open and the field shows the World's text with no "Changed by you" label
```

#### Scenario 6: A conflict on Save shows the new current text beside the player's typed draft without losing the draft

```gherkin
Given a running dashboard with a Character card open in #edit-dialog
When the World's author updates Scenario before the player types a new Scenario and clicks Save
Then #edit-dialog stays open, shows the new World Scenario beside the player's textarea, and keeps the player's typed draft
When the player clicks Save again after reviewing the conflict
Then #edit-dialog closes and the resolved Scenario is saved
```

#### Scenario 7: Saving while the Game is busy shows the inline error in the form's error slot and keeps the typed draft

```gherkin
Given a running dashboard on a Game whose Job is held inside its narrator call
When the player opens a Character card, types new text into a field, and clicks Save
Then #edit-dialog stays open
And the form's inline error slot shows "The Game is busy, so the card changes were not saved."
And the player's typed text remains in the textarea
```
