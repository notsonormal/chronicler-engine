# Feature Spec: Browser Personas

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Tabbed Free Persona editor switches ARIA tabs cleanly across all three sections and submits hidden-tab invalid input

```gherkin
Given the list of Worlds has a Free Persona
When the user opens Edit to open the tabbed editor dialog
Then only the Card tabpanel is visible with aria-selected="true"
When the user clicks Inventory and Portrait tabs (and navigates with keyboard arrow keys)
Then each matching tabpanel becomes visible while others are hidden
And Cancel closes the dialog without sending a save request
When the user clears Name, switches to a hidden tab, and submits Save
Then novalidate allows the POST so the server 400 renders in the error slot
```

#### Scenario 2: Free Persona key auto-fills from Name on create until manually edited (`data-touched`), and stays read-only on edit

```gherkin
Given the New Free Persona dialog is open
When the user types "Lady Evelyn!" into Name
Then the Key input fills with "lady_evelyn"
When the user edits the Key input directly to "custom_evelyn" and then changes Name to "Changed Name"
Then Key receives data-touched="1" and remains "custom_evelyn"
When editing an existing Free Persona
Then the Key input is readOnly and typing into Name does not change Key
```

#### Scenario 3: Creating, editing, and deleting a World Persona and a Free Persona from the Worlds tab updates what shows them

```gherkin
Given the list of Worlds is open in a live app with an active Game using Free Persona "test_player"
When the user tries to delete "test_player" from the Free Personas on the list
Then the delete is refused and #notice names the active Game
When the user clicks New Free Persona, fills Card, Inventory, and picks a seed portrait, and submits
Then the new Free Persona appears on the list with the chosen portrait image
When the user edits that Free Persona's description and saves, then deletes her
Then her row updates after the edit and leaves the list after the delete
When the user opens the editor of a World and adds a World Persona by name
Then her page opens with the name kept
When the user changes her description and leaves the field
Then it is saved
When the user deletes her from her page
Then she leaves the list of parts and the World settings show
```

#### Scenario 4: Copying a Persona shows the copy and opens its editor

```gherkin
Given the editor of a World is open in a live app with World Persona "test_resident"
When the user opens Copy…, sees only the allowed targets, chooses Free Personas, and submits
Then the list of Worlds opens, with the copy "test_resident_2" under Free Personas
And the copy's editor opens with its copied fields and the screen converges without another reload
```
