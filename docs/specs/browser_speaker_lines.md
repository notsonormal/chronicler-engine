# Feature Spec: Browser Speaker Lines

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Story log and Story history render speaker runs, headerless inner thought boxes, raw text in edit mode, and zero horizontal overflow across viewports

```gherkin
Given a Game whose System preset enables speaker markup, with Characters with and without portraits
And Narrations with consecutive speaker lines, mixed speech and action, an inner thought, and a prose narration paragraph with quotes
When the player views the Story log and opens the Story history tab
Then each speaker run shows the round portrait on its first line and hangs continuation lines underneath without a second portrait
And a speaker without a portrait renders without an avatar gutter
And each inner thought renders in an italic tinted box with no header label
And speech uses the speaker's colour rather than the narration quote colour while narration quotes keep their styling
And clicking Edit on a speaker-markup Narration opens the edit textarea with the exact raw text
And neither Story log nor Story history overflows horizontally at 1280 px, 768 px, and 375 px widths
```

#### Scenario 2: Story log and Story history apply readable card colours and fall back to the palette for low-contrast colours

```gherkin
Given a Game whose System preset enables speaker markup
And a Character with a readable speech colour "#7fd9ff" and a Character with a low-contrast dark speech colour "#1a1a2e"
When the player views the Story log and opens the Story history tab
Then the first Character's speech uses "#7fd9ff" in both Story log and Story history
And the second Character's speech falls back to a readable palette colour rather than "#1a1a2e"
```
