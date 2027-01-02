# Feature Spec: Browser Personas

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Tabbed Persona editor switches ARIA tabs cleanly across all three sections and submits hidden-tab invalid input

```gherkin
Given the Worlds tab preview shows a Persona
When the user opens Edit to open the tabbed editor dialog
Then only the Card tabpanel is visible with aria-selected="true"
When the user clicks Inventory and Portrait tabs (and navigates with keyboard arrow keys)
Then each matching tabpanel becomes visible while others are hidden
And Cancel closes the dialog without sending a save request
When the user clears Name, switches to a hidden tab, and submits Save
Then novalidate allows the POST so the server 400 renders in the error slot
```

#### Scenario 2: Persona key auto-fills from Name on create until manually edited (`data-touched`), and stays read-only on edit

```gherkin
Given the New World Persona or New Free Persona dialog is open
When the user types "Lady Evelyn!" into Name
Then the Key input fills with "lady_evelyn"
When the user edits the Key input directly to "custom_evelyn" and then changes Name to "Changed Name"
Then Key receives data-touched="1" and remains "custom_evelyn"
When editing an existing Persona
Then the Key input is readOnly and typing into Name does not change Key
```

#### Scenario 3: Creating, editing, and deleting a World Persona and a Free Persona from the Worlds tab updates the tree and preview

```gherkin
Given the Worlds tab is open in a live app with an active Game using Free Persona "test_player"
When the user tries to delete "test_player" from the Free Personas preview
Then the delete is refused and #notice names the active Game
When the user opens Free Personas, clicks New Free Persona, fills Card, Inventory, and picks a seed portrait, and submits
Then the new Free Persona appears in the tree and her preview renders the chosen portrait image
When the user edits that Free Persona's description and saves, then deletes her
Then the preview updates after edit and the Free Persona leaves the tree after delete, falling back to Free Personas
When the user opens World Personas of a World, clicks New World Persona, creates, edits, and deletes a World Persona
Then the tree and preview update at each step and fall back to her World after delete
```

#### Scenario 4: Copying a Persona selects the copy and opens its editor

```gherkin
Given the Worlds tab is open in a live app with World Persona "test_resident"
When the user folds the Free Personas node and scrolls the preview pane down
And the user opens Copy…, sees only the allowed targets, chooses Free Personas, and submits
Then the copy "test_resident_2" appears under Free Personas as the selected item
And the folded Free Personas node opens, so the copy is visible in the tree
And the preview pane is scrolled to its top
And the copy's editor opens with its copied fields and the screen converges without another reload
```

#### Scenario 5: Persona speech colour can be set with the picker, cleared with None, and stays free of overflow at 1280 and 375 px

```gherkin
Given the Worlds tab is open and the Persona editor is open on a Persona with no speech colour
When the user checks the editor at 1280 px and 375 px widths
Then neither the page nor the editor dialog overflows horizontally
When the user chooses "#8ee6a8" in the colour picker and submits Save
Then the hex input updates to "#8ee6a8", None becomes enabled, and the Persona preview shows "#8ee6a8"
When the user reopens Edit, clicks None, and submits Save
Then the hex input clears to "", None becomes disabled, and the Persona preview returns to the palette default
```
