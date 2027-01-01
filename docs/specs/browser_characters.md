# Feature Spec: Browser Characters

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Each field of a Character is saved when the client leaves it and stays after a reload

```gherkin
Given the page of a Character is open in the editor of a World
When the client changes Description, Secrets and Loading mode and leaves each
Then each is saved on its own
When the page reloads
Then the fields hold the changed values
```

#### Scenario 2: A new Character asks for a name and opens its page with the name kept

```gherkin
Given the editor of a World is open
When the client activates "+ Character", types a name and adds it
Then the page of the new Character opens with the name kept
```

#### Scenario 3: A Relationship is added, changed and removed on the page of a Character

```gherkin
Given the page of a Character is open
When the client chooses a partner, writes how they know each other and adds the relationship
Then the page shows it
When the client changes its text and leaves the field
Then the text is saved
When the client removes the relationship
Then it leaves the page
```

#### Scenario 4: A picture is picked and removed on the page of a Character, and each is saved

```gherkin
Given the page of a Character is open
When the client picks an existing image as Headshot
Then it is saved and stays after the screen loads
When the client removes it
Then the slot is empty after the screen loads
```

#### Scenario 5: A deleted Character comes back with its picture after Undo

```gherkin
Given the page of a Character with a Headshot is open
When the client activates Delete, reads what else changes and confirms
Then the Character leaves the list of parts and the World settings show
When the client activates Undo
Then the Character is back with the same Headshot
```

#### Scenario 6: An uploaded picture is saved, and a file that is no image leaves the old picture

```gherkin
Given the page of a Character is open
When the client uploads a file that is no image as Headshot
Then the slot says why and keeps the old picture after the screen loads
When the client uploads a PNG file
Then the slot holds the new picture and the reason is gone
```
