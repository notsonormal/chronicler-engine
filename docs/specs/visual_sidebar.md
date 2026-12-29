# Feature Spec: Visual Sidebar

Endpoints:
- `GET /screen?parts=visual-sidebar`
- `GET /data/*`
- `GET /<seed-dir>/images/*`

## Scenarios

#### Scenario 1: Each Character portrait shows the Character's name

```gherkin
Given a Game whose current Room contains a Character with a name
When the client GET /screen?parts=visual-sidebar
Then the response body contains one portrait per Character in the Room
And each portrait renders that Character's name as visible label text
```

#### Scenario 2: A Character name with HTML-significant characters is escaped

```gherkin
Given a Game whose current Room contains a Character named "Ben & Jerry <Script>"
When the client GET /screen?parts=visual-sidebar
Then the response body renders the name as escaped text, not markup
And the response body contains no raw "<Script>" tag
```

#### Scenario 3: Configured seed-dir image folders serve image bytes

```gherkin
Given an app state configured with a --seed-dir containing an image under images/
When the client requests GET /data/images/<image>
Then the response is 200 with the image bytes

Given an app state configured with the relative --seed-dir tests/data
When the client requests GET /tests/data/images/test_room.jpg
Then the response is 200 with the image bytes
```

#### Scenario 4: The data and seed-dir image routes reject path traversal and symlink escapes

```gherkin
Given an app state configured with a relative --seed-dir and a --seed-dir containing a symlink pointing outside its images folder
When the client requests paths under /data/ or /<seed-dir>/images/ containing "..", percent-encoded "%2e%2e", leading or repeated slashes, a backslash, or the escaping symlink
Then every response is a 4xx client error
```

#### Scenario 5: The Picture tab shows the image of the Room, or the World default, and no Picture tab appears when there is no image

```gherkin
Given a Game whose current Room has an image
When the client GET /screen?parts=visual-sidebar
Then the response body holds a `location-image` element whose image is the image of the Room
And the response body holds a Map tab selected first and a Picture tab unselected
And the response body holds no `placeholder` element

Given a Game whose current Room has no image and whose World has a default Room image
When the client GET /screen?parts=visual-sidebar
Then the Picture tab's image is the default Room image of the World

Given a Game whose current Room has no image and whose World has no default Room image
When the client GET /screen?parts=visual-sidebar
Then the response body holds no tab row and no Picture tab
And the response body holds no `location-image` element and no `placeholder` element
```

#### Scenario 6: The Room map shows the current Region, its Rooms, ways and other places

```gherkin
Given a World whose current Region has a Room to its east and another Region has a visible Room
When the server reads the sidebar Room map
Then the map is titled with the current Region's name
And it shows the current Room as here and the Room to its east at column +1
And it draws the way between them even though the player has not used it
And labels leave out the prefix before ": "
And the other Region appears once in the places line without highlight
```

#### Scenario 7: A move updates the Room map and reveals a visited hidden Room

```gherkin
Given a Game whose World has a hidden Room east of the starting Room in the same open Region
When an Action moves the Persona into that hidden Room
Then the Room map shows the new current Room as here
And the hidden Room appears on the map
And the starting Room stays visible
And the way between them is drawn
```

#### Scenario 8: A swipe switch shows the map of the active Swipe's state

```gherkin
Given a Game with two Swipes on its last Message, one ending in a hidden Room and one staying in the starting Room
When the active Swipe is switched
Then the Room map shows the Room of the active Swipe as here
And Rooms visited only by the inactive Swipe stay off the map
```

#### Scenario 9: Deleting the last Message removes what its Swipe showed

```gherkin
Given a Game whose last Message moved the Persona into a hidden Room
When that Message is deleted
Then the Room map shows the current Room of the new last state as here
And the hidden Room is no longer on the map
```

#### Scenario 10: A Room visited earlier stays visible after leaving it

```gherkin
Given a Game where the Persona visited a hidden Room and then returned to the starting Room
When the server reads the sidebar Room map
Then the hidden Room is still on the map
And the starting Room is shown as here
And the way between them is drawn
```

#### Scenario 11: A hidden Region shows only the Room that was visited

```gherkin
Given a Game whose current Room has an exit into a hidden Region with two Rooms, one of them hidden
When the Persona visits the open Room of that Region
Then the map shows that visited Room and the way into it
And it does not show the other hidden Room of that Region
```

#### Scenario 12: An Objective that starts shows and highlights its place, and after done shows it without highlight

```gherkin
Given a Game whose Objective names a hidden Room as its place
When the Objective is waiting
Then the Room is not on the map
When the Objective is current
Then the Room is on the map with highlight
When the Objective is done
Then the Room is still on the map without highlight
```

#### Scenario 13: A skipped Objective shows its place only if it was current

```gherkin
Given a Game whose Objective names a hidden Room as its place
When the Objective is skipped from waiting
Then the Room is not on the map
When an Objective is skipped after it was current
Then its Room is on the map without highlight
```

#### Scenario 14: A Region as a place shows its open Rooms and no highlight while the player is inside it

```gherkin
Given a Game whose current Objective names a hidden Region as its place
And that Region has two open Rooms and one Room hidden on its own
When the player is in another Region
Then the two open Rooms are on the map with highlight
And the Room hidden on its own is not on the map
When the player is inside the named Region
Then its open Rooms are still on the map without highlight
And the Room hidden on its own is still not on the map
```

#### Scenario 15: A current Objective highlights a Room, never the current Room, and highlighted places come first

```gherkin
Given a Game with current Objectives naming the current Room, another Room in the same Region, a hidden Region and an open Region as places
When the server reads the sidebar Room map
Then the other Room has highlight and the current Room does not
And the places line lists the highlighted hidden Region first, then the unhighlighted open Region
```

#### Scenario 16: An added Room that joins a Room stays on its map and draws a way

```gherkin
Given a Game whose state has an added Room with no Region that joins a Room to its east
When the Persona is in the added Room
Then the map keeps the title of the joined Room's Region
And both Rooms are shown with the added Room as here and at column +1
And the way between them is drawn and marked added
And the added Room is not listed as another place
```

#### Scenario 17: An added Room with a Region and no join stays on that Region's map without a way

```gherkin
Given a Game whose state has an added Room with a Region and no join
When the server reads the sidebar Room map
Then the added Room appears on that Region's map
And it has no way
And it is not beside another Room
And it is not listed as another place
```

#### Scenario 18: An added Room with no Region and no join is a new place with its own map

```gherkin
Given a Game whose state has an added Room with no Region and no join
When the Persona is elsewhere
Then the added Room is not on the local map
And it is listed as another place under its name without highlight
When the Persona is in the added Room
Then the map is titled with its name and shows only that Room as here
And the previous Region is listed as another place without highlight
```

#### Scenario 19: On the Road shows no Rooms and keeps the places line

```gherkin
Given a Game whose current Room is On the Road and whose current Objective names a hidden Region
When the server reads the sidebar Room map
Then the map is titled "On the Road" and is marked On the Road
And it has no Rooms and no ways
And the places line lists the highlighted Objective Region first, then the visible Town
```

#### Scenario 20: An unknown Objective place is ignored

```gherkin
Given a Game whose current Objective names a place that is not in the World map
When the server reads the sidebar Room map
Then the map shows the ordinary local map with no highlight
And the places line is empty
```

#### Scenario 21: Layout follows exits, starts a new block on a clash, and keeps a block with no way apart

```gherkin
Given a Region whose exits agree in direction and have two different Rooms claiming the same cell
And one Room of the Region has no way
When the server reads the sidebar Room map
Then every Room has its own cell
And each agreeing exit keeps its direction order after the clash starts a new block later
And no way passes through a Room it does not join
And the Room with no way is not beside any other Room
```

#### Scenario 22: A hidden Room takes its place before trimming, and appearing does not reorder others

```gherkin
Given a Game with a hidden Room north of the starting Room and another Room east of it
When the hidden Room is not shown
Then every empty row or column that can be removed without putting a way through a Room is gone
When the hidden Room is visited and appears
Then the hidden Room is placed north of the starting Room
And the starting Room and the eastern Room keep their relative order
And every empty row or column that can be removed without putting a way through a Room is gone
```

#### Scenario 23: Contradicting exits still give a map with separate Rooms

```gherkin
Given a Region whose Rooms give contradicting exits for the same directions
When the server reads the sidebar Room map
Then every Room is shown in its own cell
And no way passes through a Room it does not join
```

#### Scenario 24: The map markup holds every Room with its cell, the ways, the highlights and the text for a screen reader

```gherkin
Given a World whose current Region has a Room to the east and a hidden Room north that a current Objective names, and another Region has a visible Room
When the client GET /screen?parts=visual-sidebar
Then each visible Room is a `room-map-room` item carrying `data-column` and `data-row`
And the current Room's item carries `data-here`
And the highlighted Room's item carries `data-highlight`
And the highlighted Room and highlighted place each carry text that the story points there
And each Way is a `room-map-way` item naming its two Rooms
And a visually hidden `room-map-say` paragraph names the map, the current Room, the highlighted place, the Rooms and the other places
```

#### Scenario 25: The On the Road markup shows the words and the line of places with no Rooms

```gherkin
Given a Game whose current Room is On the Road and whose current Objective names a hidden Region
When the client GET /screen?parts=visual-sidebar
Then the map shows the words "On the Road"
And the map holds no `room-map-room` item and no `room-map-way` item
And the line of places lists the highlighted place first
```
