# Feature Spec: Browser Characters

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Tabbed Character editor switches ARIA tabs cleanly across all four sections

```gherkin
Given the Worlds tab preview shows a Character
When the user opens Edit to open the tabbed editor dialog
Then only the Card tabpanel is visible with aria-selected="true"
When the user clicks Relationships & Inventory, Portrait, and Triggers tabs (and navigates with keyboard arrow keys)
Then each matching tabpanel becomes visible while others are hidden, and Triggers shows plain text without links
When the user goes back to the Card tab and scrolls the editor down past its title, with Name still in view
Then Cancel closes the dialog without sending a save request
When the user opens New Character, a dialog taller than the screen
Then the dialog opens scrolled to its top
When the user clears Name, switches to a hidden tab, and submits Save
Then novalidate allows the POST so the server 400 renders in the error slot
```

#### Scenario 2: Key auto-fills from Name on create until manually edited (`data-touched`), and stays read-only on edit

```gherkin
Given the New Character dialog is open
When the user types "Elara Vance!" into Name
Then the Key input fills with "elara_vance"
When the user edits the Key input directly to "custom_elara" and then changes Name to "Changed Name"
Then Key receives data-touched="1" and remains "custom_elara"
When editing an existing Character
Then the Key input is readOnly and typing into Name does not change Key
```

#### Scenario 3: Relationship rows can be added and removed in the editor dialog and are posted on Save

```gherkin
Given the Character editor is open for a Character in a World with another Character
When the user switches to Relationships & Inventory, clicks Add relationship, selects another Character, and fills description text
And adds a second row and removes it before saving
When the user submits Save
Then POST /worlds/{world_key}/characters or POST /worlds/{world_key}/characters/{key} sends relationships_json containing only the remaining row
```

#### Scenario 4: Portrait slot picks an existing seed image, shows preview and path, and Remove clears it

```gherkin
Given the Character editor is open with seed images from "data/images/"
When the user switches to the Portrait tab
Then the image picker grid of Headshot is not visible
When the user clicks Pick existing… in Headshot
Then the image picker grid becomes visible
When the user chooses an existing seed image
Then the preview image and path update, the hidden input holds the chosen path, and aria-disabled on Remove becomes "false"
When the user clicks Remove
Then the hidden input and preview clear and aria-disabled on Remove becomes "true"
```

#### Scenario 5: Creating, editing, and deleting a Character from the Worlds tab updates the tree and preview

```gherkin
Given the Worlds tab is open in a live app
When the user opens Characters of a World, clicks New Character, fills Card, Relationships, Inventory, and picks a seed portrait on the Portrait tab, and submits
Then the new Character appears in the tree and group list and her preview renders the chosen portrait image
When the user opens that Character's preview, clicks Edit, updates her description and secrets, and saves
Then the preview pane displays the updated fields
When the user clicks Delete in the Character preview header, checks the confirmation effects, and confirms delete
Then the Character leaves the tree and the preview falls back to her World
```

#### Scenario 6: A file chosen in a portrait slot previews in the editor, and picking a seed image or Remove discards the file

```gherkin
Given the Character editor is open on the Portrait tab
When the user chooses a PNG file in the Headshot slot
Then the preview shows the file, the path line shows the file name, aria-disabled on Remove becomes "false", and the slot's file input holds the file
When the user picks an existing image in the same slot
Then the file input is empty and the hidden input holds the picked path
When the user chooses a file again and clicks Remove
Then the file input is empty, the hidden input and preview clear, and aria-disabled on Remove becomes "true"
```

#### Scenario 7: Speech colour can be set with the picker, cleared with None, and stays free of overflow at 1280 and 375 px

```gherkin
Given the Worlds tab is open and the Character editor is open on a Character with no speech colour
When the user checks the editor at 1280 px and 375 px widths
Then neither the page nor the editor dialog overflows horizontally
When the user chooses "#7fd9ff" in the colour picker and submits Save
Then the hex input updates to "#7fd9ff", None becomes enabled, and the Character preview shows "#7fd9ff"
When the user reopens Edit, clicks None, and submits Save
Then the hex input clears to "", None becomes disabled, and the Character preview returns to the palette default
```
