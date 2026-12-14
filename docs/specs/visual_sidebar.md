# Feature Spec: Visual Sidebar

Endpoints:
- `GET /screen?parts=visual-sidebar`
- `GET /data/*`
- `GET /<seed-dir>/images/*`

## Scenarios

#### Scenario 32.1: Each Character portrait shows the Character's name

```gherkin
Given a Game whose current Room contains a Character with a name
When the client GET /screen?parts=visual-sidebar
Then the response body contains one portrait per Character in the Room
And each portrait renders that Character's name as visible label text
```

#### Scenario 32.2: A Character name with HTML-significant characters is escaped

```gherkin
Given a Game whose current Room contains a Character named "Ben & Jerry <Script>"
When the client GET /screen?parts=visual-sidebar
Then the response body renders the name as escaped text, not markup
And the response body contains no raw "<Script>" tag
```

#### Scenario 32.3: Configured seed-dir image folders serve image bytes

```gherkin
Given an app state configured with a --seed-dir containing an image under images/
When the client requests GET /data/images/<image>
Then the response is 200 with the image bytes

Given an app state configured with the relative --seed-dir tests/data
When the client requests GET /tests/data/images/test_room.jpg
Then the response is 200 with the image bytes
```

#### Scenario 32.4: The data and seed-dir image routes reject path traversal and symlink escapes

```gherkin
Given an app state configured with a relative --seed-dir and a --seed-dir containing a symlink pointing outside its images folder
When the client requests paths under /data/ or /<seed-dir>/images/ containing "..", percent-encoded "%2e%2e", leading or repeated slashes, a backslash, or the escaping symlink
Then every response is a 4xx client error
```

#### Scenario 32.5: The sidebar shows the image of the current Room, or the placeholder when the Room has none

```gherkin
Given a Game whose current Room has an image
When the client GET /screen?parts=visual-sidebar
Then the response body holds a `location-image` element whose image is the image of the Room
And the response body holds no "No Room Image" placeholder

Given a Game whose current Room has no image
When the client GET /screen?parts=visual-sidebar
Then the response body holds the "No Room Image" placeholder
And the response body holds no `location-image` element
```
