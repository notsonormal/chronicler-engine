# Feature Spec: Browser Map

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: A person adds a Room beside another one on the Map, renames it in the drawer, and deletes it

```gherkin
Given the Map of Redmist Estate
When the client presses Enter on the box of "Front Gates"
Then the fields of the Room stand beside the Map, and the box has the focus
When the client deletes this Room, where a starting scenario starts, and answers yes
Then a notice names "Front Gates" and says why it was not deleted
When the client presses a plus sign of the box
Then the notice is gone, and the dialog does not repeat it
When the client creates "Gate House"
Then "Gate House" is on the Map, selected, with its fields beside it
When the client types a new name and leaves the field
Then the box has the new name
When the client deletes the Room and answers yes
Then the box is gone
```

#### Scenario 2: The Map can show what the player sees at a moment

```gherkin
Given the Map of The PK Girl
When the client chooses a moment of the story
Then the picture has fewer Rooms, and says that it is what the player sees
When the client chooses "Every Room"
Then every Room is on the picture again
When the window is as narrow as a phone and the client chooses a moment with a few Rooms
Then the picture fits the window
```

#### Scenario 3: A large Map scrolls, and shows the Room that is chosen

```gherkin
Given the Map of a World with a Region of 150 Rooms
When the client turns the wheel over the picture, and then presses an arrow key in it
Then the picture scrolls down and to the side
When the client chooses the last Room in the list of Rooms
Then its box is in view, with its fields beside the Map
```

#### Scenario 4: The notice of a refused delete ends when the delete works

```gherkin
Given a Room whose delete was refused, with its notice
When the client deletes it again and the delete works
Then the Room is gone, and so is the notice
```
