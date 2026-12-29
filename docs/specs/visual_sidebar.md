# Feature Spec: Visual Sidebar

Endpoints:
- `GET /screen?parts=visual-sidebar`
- `GET /data/*`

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

#### Scenario 3: Configured data folders serve image bytes in order

```gherkin
Given an app state configured with ordered data folders containing images under images/
When the client requests GET /data/images/<image> from the first folder or an extra folder
Then the response is 200 with the image bytes
```

#### Scenario 4: The data image route rejects path traversal and symlink escapes across all data folders

```gherkin
Given an app state configured with ordered data folders containing symlinks pointing outside their images folders
When the client requests paths under /data/ containing "..", percent-encoded "%2e%2e", leading or repeated slashes, a backslash, or an escaping symlink
Then every response is a 4xx client error
```

#### Scenario 5: The sidebar shows the image of the current Room, or the placeholder when the Room has none

```gherkin
Given a Game whose current Room has an image
When the client GET /screen?parts=visual-sidebar
Then the response body holds a `location-image` element whose image is the image of the Room
And the response body holds no `placeholder` element

Given a Game whose current Room has no image
When the client GET /screen?parts=visual-sidebar
Then the response body holds the `placeholder` element
And the response body holds no `location-image` element
```
