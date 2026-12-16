# Feature Spec: Browser Prompt Presets

Endpoint: browser DOM.

## Scenarios

#### Scenario 28.1: Duplicating, editing and saving a preset through its buttons

```gherkin
Given a custom system preset exists that allows only Novel
When the client opens the Prompt Presets tab
And clicks the preset card's Duplicate button
Then the panel loads with a copy named "<preset> (Copy)"
And the copy offers only "Make Novel default"
When the client clicks the copy's Edit button
Then the edit dialog opens with the edit form and the mode checkboxes
When the client ticks the Interactive Fiction checkbox and submits Save
Then the dialog closes and the panel loads the saved card
When the page is reloaded
Then the re-opened panel's copy card offers both "Make Novel default" and "Make Interactive Fiction default"
```

#### Scenario 28.2: Opening a preset editor moves focus into the form

```gherkin
Given a custom system preset exists
When the client opens the Prompt Presets tab
And the client clicks the preset card's Edit button
Then the edit dialog opens with the edit form
And the form's Name field has focus
```

#### Scenario 28.3: Deleting a preset card keeps focus on a card

```gherkin
Given the Prompt Presets tab shows two custom presets in one section
And the first card's Delete control has focus
When the client confirms the delete
Then the panel loads and that card is removed
And a control in the next card has focus
When the client confirms the delete of the last custom card
Then that card is removed
And a control in the card before it has focus
```

#### Scenario 28.4: Opening a preset editor moves focus straight into the form

```gherkin
Given a custom system preset exists beside another card
When the client clicks the preset card's Edit button
Then the edit dialog opens with the edit form
And the form's Name field is the only control the opening moved focus to
```

#### Scenario 28.5: An invalid preset editor open reports in the notice and keeps focus

```gherkin
Given the Prompt Presets tab shows its preset cards
And a custom card's Edit control has focus
When the client clicks Edit and the engine answers 400 for that card's editor
Then no dialog opens
And #notice shows "The form was not opened: <the engine's message>."
And every card stays in place, as the same element
And the Edit control keeps focus
```

#### Scenario 28.6: The View of a built-in preset opens in the dialog, and Close returns focus to the control

```gherkin
Given the Prompt Presets tab shows a built-in preset card with a View control that has focus
When the client clicks View
Then the edit dialog opens with a read-only form of the preset
When the client closes the dialog
Then focus is on the View control
```

#### Scenario 28.7: The panel marks the presets the active Game uses, and reloads when Game settings or the active Game changes

```gherkin
Given an active Game using the Novel default System preset and a copy of that preset
When the client opens the Prompt Presets tab
Then the Novel default's card carries "Built-in", "Novel default" with its tooltip, and "Used by this Game"
And the copy's card carries "Make Novel default" and no "Used by this Game"
When the client changes the active Game's System preset to the copy in Game settings and saves
And the client opens the Prompt Presets tab
Then the copy's card carries "Used by this Game" and "Make Novel default"
And the Novel default's card carries "Novel default" and no "Used by this Game"
When the page reloads and the client opens the Prompt Presets tab
Then the copy's card still carries "Used by this Game" and the Novel default's card carries no "Used by this Game"
When the active Game switches while the Prompt Presets tab stays open
Then the Prompt Presets tab reloads and moves "Used by this Game" to the new active Game's preset
```

#### Scenario 28.8: Duplicating a System preset and changing its response length persists across reloads

```gherkin
Given the Prompt Presets tab shows the built-in Default System preset
When the client clicks the Default preset card's Duplicate button
Then the panel loads with a copy named "Default (Copy)"
When the client opens Edit on "Default (Copy)", selects "short" in the Response Length select, and clicks Save
Then the dialog closes and the panel reloads
When the page is reloaded and the client reopens Edit on "Default (Copy)"
Then the Response Length select has "short" selected
```
