# Feature Spec: Speaker Lines

Endpoints:
- `GET /screen?parts=story-log`
- `GET /screen?parts=story-history`

## Scenarios

#### Scenario 1: Speaker-markup Narrations render speaker runs, boxed inner thoughts, portraits, and deterministic colours in both Story log and Story history

```gherkin
Given a Game with Characters (one with a headshot portrait, one with a profile portrait, and one with no portrait) and a Persona
And a System preset with speaker markup enabled on both the World and the Game
And an authored opening Narration with an image line and speaker lines
And a Narration containing prose paragraphs, consecutive lines by the same speaker, mixed speech, action, and inner thought, a portraitless speaker line, an unknown label, a non-authored image line, and a plain closing comment
When the client requests GET /screen?parts=story-log and GET /screen?parts=story-history
Then both responses render each prose paragraph in a narration container, keeping the authored opening image in position and dropping the non-authored image without an empty container
And each consecutive run for one speaker puts the portrait on the first line and an empty avatar slot on continuation lines
And the portraitless speaker line renders without a portrait image or empty avatar gutter
And each speech-or-action line begins with a bold speaker label, renders speech in the speaker's palette colour and action in normal text, and boxes each inner thought without a header
And the same speaker keeps the same deterministic palette colour across every Message in both Story log and Story history
And the unknown label, malformed markup, and plain closing comment stay plain narration text
```

#### Scenario 2: The Game's System preset controls Narrations, the World's System preset controls the opening Narration, and Inputs stay plain

```gherkin
Given a Game whose World has a System preset with speaker markup disabled and whose Game settings have a System preset with speaker markup enabled
And a story with an opening Narration, a typed Input, an Impersonate Input, an Event Narration, and a Narration
When the client requests GET /screen?parts=story-log and GET /screen?parts=story-history
Then the opening Narration, typed Input, and Impersonate Input render as plain Markdown without speaker lines
And the Event Narration and regular Narration render as speaker lines
When the Game switches mid-Game to a System preset with speaker markup disabled
Then the stored Narrations re-render as plain Markdown without per-Swipe storage
When the World's System preset enables speaker markup while the Game's System preset disables it
Then the opening Narration renders as speaker lines while regular Narrations render as plain Markdown
```

#### Scenario 3: Stored Swipe text stays unchanged for editing, Rewrite, Impersonate, exports, and narrator prompt history

```gherkin
Given a Game whose System preset enables speaker markup
And a stored Narration written with speaker labels, speech, action, and inner thoughts
When the client loads Story log
Then the entry keeps the exact raw stored text in data-raw-text
When the client edits the Narration, starts a Rewrite, sends /impersonate, exports the Game file, and inspects the narrator prompt context
Then editing, Rewrite, Impersonate, the exported Game file, and the narrator prompt history all receive and preserve the raw stored text unchanged
```

#### Scenario 4: Characters and Personas with readable card colours use them in Story log and Story history, while empty or low-contrast colours fall back to the palette

```gherkin
Given a Game with speaker markup enabled on both the World and the Game
And a Character with a readable card colour, a Character with a low-contrast dark card colour, a Character with an empty card colour, and a Persona with a readable card colour
When the client requests GET /screen?parts=story-log and GET /screen?parts=story-history
Then the Character and Persona with readable card colours render speech with their card colours in both Story log and Story history
And the Character with a low-contrast card colour and the Character with no card colour fall back to deterministic palette colours meeting 4.5:1 contrast against #1f1f1f
```
