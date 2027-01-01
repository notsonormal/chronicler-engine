# Feature Spec: The Map of a World

Endpoints:
- `GET /screen?parts=worlds&world_address=world/:key/map[/:kind/:part]`
- `GET /fragment/worlds/:key/rooms/new` and `/regions/new`
- `POST /worlds/:key/rooms`, `/rooms/:id`, `/rooms/:id/image` and `/rooms/:id/delete`
- `POST /worlds/:key/regions`, `/regions/:id` and `/regions/:id/delete`

## Scenarios

#### Scenario 1: The Map draws every Room, and marks the hidden ones and the exits without a way back

```gherkin
Given a World with a hidden Room, and an exit without a way back
When the client opens the Map
Then every Room is on it once, under the name of its Region
And the hidden Room is marked, and the exit without a way back shows its direction
When the client selects a Room
Then its fields stand beside the Map, with a plus sign on each side that has no exit
```

#### Scenario 2: A Room added beside another one gets an exit and a way back, and the Map stays

```gherkin
Given the Map with a Room that has no exit north
When the client adds a Room north of it
Then each of the two has an exit to the other
And the address is that of the new Room on the Map
When the client deletes that exit on the page of the Room
Then the answer says that the way back is removed
```

#### Scenario 3: The Map at a moment of the story has only what the player knows then

```gherkin
Given a World with a hidden Room, an Objective that shows it, and an Event in a Room
When the client opens the Map at the Event
Then the hidden Room is not on the picture
When the client opens the Map at the Objective
Then the picture has it
And "Show" also offers each starting scenario, with what the player sees when a Game starts with it
```

#### Scenario 4: A Room warns when its Description does not mention an exit

```gherkin
Given a Room with an exit north, and a Description that says nothing of it
When the client opens its page
Then the page says that the Description does not seem to mention the exit north
When the client saves a Description that mentions it
Then the warning is gone
```

#### Scenario 5: A World with one Room or without a Region has a Map

```gherkin
Given a World without a Region
When the client opens its Map
Then the Map says that the World has no Room yet
Given a World with one Room
When the client opens its Map
Then the Map draws that Room
```

#### Scenario 7: The Map at an Objective without a Place says which Place it took, and guesses none

```gherkin
Given an Objective without a Place that needs another one
When neither of them has a Place or an Event in a Place
Then the Map at the first one says that the World does not say where the player is, and draws no map
When the needed one has an Event in a Room
Then the Map puts the player there and says which Event of which Objective it took
```

#### Scenario 8: The page of a hidden Room lists the Objectives that show it

```gherkin
Given a hidden Room
When the client opens its page
Then the page says which field of an Objective shows it, and that a name in a Direction does not
When the client adds an Objective under "Shown by Objectives"
Then the Objective has the Room under "Shows hidden Rooms"
When the client removes it there
Then the Objective no longer has it
```

#### Scenario 9: A stored exit or Travel Room that leads to no Room shows on its page

```gherkin
Given a stored exit and a Travel Room that name no Room of the map
When the client opens the page of the Room and of the Region
Then each names the missing Room, and does not say that there is none
```
