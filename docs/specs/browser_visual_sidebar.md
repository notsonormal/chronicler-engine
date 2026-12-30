# Feature Spec: Browser Visual Sidebar

Endpoint: browser DOM.

The sidebar is the `visual-sidebar` part. Its box shows the Map tab first, and the Picture tab when the Room has an image or the World has a default Room image. Below the box sit the clickable portraits of present Characters (`#sidebar-portrait-<id>`), each opening the read-only Character preview (`GET /fragment/game/characters/:id/view`) in `#edit-dialog`; there is no `#sidebar-characters-btn` button.

#### Scenario 1: The box opens on the Map tab and switches to the Picture tab

```gherkin
Given a Game whose current Room has an image
When the dashboard is loaded
Then the box shows the Map tab selected and the map panel visible
And the Picture tab is unselected and the picture panel is hidden
When the player clicks the Picture tab
Then the Picture tab is selected and shows the Room image
And the Map tab is unselected and the map panel is hidden
And the box has the same size on both tabs
```

#### Scenario 2: The box has no tab row when only one tab has content

```gherkin
Given a Game whose current Room has no image and whose World has no default Room image
When the dashboard is loaded
Then the box has no tab row and no Picture tab
And the map is visible
```

#### Scenario 3: The browser remembers the chosen tab across a reload

```gherkin
Given the player chose the Picture tab
When the page is reloaded
Then the Picture tab is selected and the picture panel is visible
When the player chooses the Map tab again
And the page is reloaded
Then the Map tab is selected and the map panel is visible
```

#### Scenario 4: The tabs follow the ARIA tab pattern

```gherkin
Given the box has a tab row
When the Map tab has focus and the player presses ArrowRight
Then the Picture tab has focus and is selected, and its panel is visible
When the player presses ArrowLeft
Then the Map tab has focus and is selected
When the window is a phone and the tab row is vertical
Then the tablist reports vertical orientation and ArrowDown moves to the next tab
```

#### Scenario 5: A map larger than the box can be dragged with the mouse, touch and arrow keys, and a click does nothing

```gherkin
Given a Game whose Room map is larger than the box
When the player presses a map and drags it with the mouse
Then the map moves and stops at its edges
When the player drags it with a touch
Then the map moves and stops at its edges
When the player focuses the map and presses ArrowRight
Then the map moves and stops at its edges
When the player clicks the map without dragging
Then the map stays where it was
```

#### Scenario 6: The map opens centred on the current Room and centres again after a move

```gherkin
Given a Game whose Room map is larger than the box and whose current Room is not at the edge
When the dashboard is loaded
Then the current Room's box is centred in the map view
When an Action moves the Persona to another Room
Then the map shows the new current Room as here
And the new current Room's box is centred in the map view
```

#### Scenario 7: The map position survives a screen load and a tab switch

```gherkin
Given the player dragged the map away from its centre
When the part loads a screen again
Then the map keeps its dragged position
When the player switches to the Picture tab and back to the Map tab
Then the map keeps its dragged position
```

#### Scenario 8: A move and a swipe switch show the active Swipe's Room map

```gherkin
Given a Game whose World has a hidden Room east of the current Room
When an Action moves the Persona into the hidden Room
Then the map shows the hidden Room as here and the way to it
And the previous Room stays on the map
When the last Message gets another Swipe that stays in the previous Room
And the player switches to that Swipe
Then the map shows the previous Room as here and the hidden Room is not on the map
When the player switches back
Then the map shows the hidden Room as here again
```

#### Scenario 9: A current Objective highlights its place, and a long line of places wraps without covering a Room

```gherkin
Given a Game whose current Objective names another Room as its place
When the dashboard is loaded
Then the map draws a highlight on that Room with text for a screen reader that the story points there
And the current Room has no highlight
Given a Game whose World has many other visible Regions
When the dashboard is loaded
Then the name of the current Region stands above the map
And below it "Other places:" lists the areas that the map does not draw
And the line wraps onto more than one line
And the line's top stays below the map view and inside the box
```

#### Scenario 10: The portraits are at most 150 px in two columns, smaller only when height runs out

```gherkin
Given a Game with one Character present at a desktop window
When the dashboard is loaded
Then the portrait is at most 150 px square
Given a Game with four Characters present at a desktop window
When the dashboard is loaded
Then the portraits stand two in a row, side by side
And each portrait is at most 150 px square and smaller than with one Character
When the window is a phone
Then each portrait is at most 96 px square
And when a portrait is below 60 px, its name label and padding are smaller than on a larger portrait
When the window is 1280 by 501
Then each portrait is still at least 48 px square
```

#### Scenario 11: On a phone the box sits beside the portraits with the tabs at the left edge

```gherkin
Given the window is 390 by 844
When the dashboard is loaded
Then the story log sits above the box and the portraits
And the box and the portraits share the 162 px band below it
And the Map and Picture tabs stand at the left edge of the box, stacked vertically, as tall as the box
And the map sits to the right of the tabs
And the map labels are at least 13 px
And no part of the page overflows sideways
```

#### Scenario 12: Room names are 14 px on a desktop and at least 13 px on a phone, inside their boxes

```gherkin
Given a Game whose Room map has many Rooms and is larger than the box
When the dashboard is loaded at a desktop window
Then every Room label is 14 px
And each label fits inside its Room box, not cut off
When the window is 390 by 844
Then every Room label is at least 13 px
And each label fits inside its Room box, not cut off
```

#### Scenario 13: Without the map script the box shows the server's Room list and places line

```gherkin
Given the browser cannot load dashboard-room-map.js
When the dashboard is loaded
Then the box shows the Room list with the current Room marked here
And the list holds the next area, and the box shows the "Other places:" line
And no drawn map is added
And the empty map view element is hidden
```


#### Scenario 14: A refresh that brings a Room without a picture shows the map and no tab row

```gherkin
Given a Game whose current Room has a picture and whose World has no default Room picture
And the player chose the Picture tab
When an Action moves the Persona to a Room without a picture and the sidebar loads again
Then the box has no tab row and no Picture tab
And the map panel is visible and drawn
```

#### Scenario 15: The chosen tab survives a screen load when localStorage is blocked

```gherkin
Given localStorage throws when it is read or written
And the player chose the Picture tab
When the sidebar loads a screen again
Then the Picture tab is still selected and the picture panel is visible
```

#### Scenario 16: The map position belongs to the Game and the Room, and a Reset centres again

```gherkin
Given the player dragged the map away from its centre in one Game
When another Game of the same World starts in the same Room
Then the map opens centred on the current Room
When the player drags it away again and the Game is Reset
Then the new Game opens with the map centred on the current Room
```

#### Scenario 17: A screen load during a mouse or touch drag keeps the drag

```gherkin
Given the player holds a mouse button down and drags the map
When the sidebar loads a screen again
Then the map view is the same element
And moving the mouse again still moves the map
Given the player holds a finger down and drags the map
When the sidebar loads a screen again
Then the map view is the same element
And moving the finger again still moves the map
```

#### Scenario 18: Long Room names wrap inside the view and rows grow, while The PK Girl names stay on one line

```gherkin
Given a Room with a 58-character name beside another Room on the Redmist Estate map
When the dashboard is loaded at 1280 by 800 and at 390 by 844
Then the name wraps onto more than one line, each line at most about 130 px at 14 px
And the label fits inside its Room box, not cut off
And no Room box is wider than the map view
And only its own box grows, while the other boxes stay one line high
Given maps of The PK Girl with "Ice Cream Parlor" and "Side Room"
When the dashboard is loaded
Then those names stay on one line
```

#### Scenario 19: A long place name wraps and the places line scrolls within two rows on a phone

```gherkin
Given a Game whose World has many other visible Regions, one with a long name, and no Travel Room
When the dashboard is loaded at a desktop window
Then the places line wraps the long name without overflowing sideways
When the window is 390 by 844
Then the places line is limited to two rows and scrolls inside them
And the highlighted places stay first
And the places line stays below the map view and inside the box
```

#### Scenario 20: A phone on its side keeps room for the story, the map and the portraits

```gherkin
Given the window is 812 by 375 or 667 by 375
When the dashboard is loaded
Then the story log is more than 100 px high
And the current Room is in view on the map
And a portrait is more than 48 px high
And no part of the page overflows sideways
```

#### Scenario 21: A touch drags a map that is taller than its box up and down on a phone

```gherkin
Given a Game whose map is taller than its box at 390 by 844
When the player drags the map down and then up with a touch
Then the map follows the touch each time
```

#### Scenario 22: A move during a drag ends the drag and centres the map on the new Room

```gherkin
Given a Game whose map is larger than its box
And the player holds a drag of the map
When the Persona moves to another Room
Then the map centres on the new Room
And moving the held pointer does not move the map
```

#### Scenario 23: The map keeps the keyboard focus across a screen load

```gherkin
Given a Game whose map is larger than its box and has the keyboard focus
When the screen loads the sidebar again
Then the map still has the focus
```

#### Scenario 24: Arrows lead from the current Room to the next area, which is an exit of the map

```gherkin
Given a Game whose current Objective names a Region to the west, and whose current Room joins the Travel Room
When the dashboard is loaded
Then the map draws the Region as one box to the west of the Travel Room
And an arrow points from the current Room to the Travel Room
And a dashed arrow points from there to the Region
```

#### Scenario 25: An empty column between Room columns is narrower than a Room

```gherkin
Given a World whose current Region has Rooms with multi-word names in three Room columns: two side by side, and the third beyond one empty column
When the dashboard is loaded at a desktop window
Then the map draws one empty column between Room columns
And the empty column is wider than the gap between columns
And the empty column is narrower than every Room column
```
