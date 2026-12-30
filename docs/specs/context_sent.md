# Feature Spec: Context for the Last Prompt Sent

Reads:
- `GET /screen?parts=context&context_mode=sent`
- `views.Reader.ContextSent`
- `calls.SentParts`

Context can inspect the prompt that wrote the active Swipe of the last Narration Message (including an Event Narration, or an Opening Narration that was Retried or Rewritten). It reads stored state, makes no model call, and writes nothing.

Each recorded call stores structural prompt part spans with no prompt text inside the list. Each generated Swipe (from Narration, Retry, Event, Impersonate, or a used Rewrite Draft) keeps the ID of its LLM message. Without sliced prompt text (`StopStoringPrompts`, purged prompts, or `SingleUserMessage`), `"Changed since call"` detects removed persistent items and token-size shifts on unwrapped parts, while full text comparison requires stored sliced prompt text.

## Scenarios

#### Scenario 1: Sent prompt shows the old sent text, provider metadata, and "Changed since call" markers after a later change

```gherkin
Given a Game whose last Narration has a linked LLM message
When a Character card is changed afterwards with a Player change
And the client reads Context for the last prompt sent
Then Sent prompt shows the model, provider, timestamp, and provider token counts extracted from the raw response
And Sent prompt holds the seven slices in order with the old Character card text that was sent
And Next prompt holds the new Character card text while Sent prompt marks the changed Character item as "Changed since call"
```

#### Scenario 2: Stored prompt part spans slice all five Swipe-writing call kinds with zero gaps and zero overlaps

```gherkin
Given a Game that runs Narration, Retry, Event, Impersonate, and a Rewrite Draft (including a prompt holding a Markdown image)
When each call is recorded with its prompt parts after image removal
Then walking PromptParts sequentially across calls.SentParts(rawRequest) slices every sent message from byte 0 to len(text) with zero gaps and zero overlaps
```

#### Scenario 3: Retry and Rewrite Draft link each Swipe to its own LLM message across Swipe switches

```gherkin
Given a Narration Message with Swipe 0 linked to call A and a Retry creating Swipe 1 linked to call B
When the player switches back to Swipe 0
And the client reads Context for the last prompt sent
Then Sent prompt shows call A, not call B
When the player creates a Rewrite Draft (call C) and uses it as Swipe 2
Then Swipe 2 links to call C and Sent prompt shows call C
```

#### Scenario 4: Older records without stored part spans show raw sent messages undivided with a reason

```gherkin
Given a Narration Message whose linked LLM message has non-empty RawRequest and no PromptParts
When the client reads Context for the last prompt sent
Then Sent prompt shows the raw sent messages undivided with a clear reason explaining why part breakdown is unavailable
```

#### Scenario 5: Prompt storing off or purged prompts show part names and sizes without prompt text

```gherkin
Given a Game whose Narration call ran with StopStoringPrompts enabled (or whose stored prompts were purged)
When the client reads Context for the last prompt sent
Then PromptParts contains zero prompt text
And Sent prompt shows the part names and sizes across the seven slices with no prompt text and a clear reason
```

#### Scenario 6: SingleUserMessage connections show raw sent text undivided beside the list of parts

```gherkin
Given a Connection with SingleUserMessage enabled
When a Narration call runs and the client reads Context for the last prompt sent
Then the LLM message records SingleUserMessage as true
And Sent prompt shows the undivided raw sent text beside the list of parts with a clear reason
```

#### Scenario 7: Pruned LLM messages and unlinked or imported replies explain why no sent prompt is available

```gherkin
Given a Narration Message whose linked LLM message ID was pruned from storage
And a second Game whose Narration Message has no linked LLM message ID
When the client reads Context for the last prompt sent on each Game
Then each response reports clearly that no sent prompt is available and why (pruned vs unlinked or authored opening)
```

#### Scenario 8: Edited replies still show their linked call with an edited notice

```gherkin
Given a Narration Message whose active Swipe has a linked LLM message
When the player edits that Message's text
And the client reads Context for the last prompt sent
Then Sent prompt still shows the linked call's prompt and marks that the reply text was edited after the call
```

#### Scenario 9: GET /screen?parts=context&context_mode=sent renders per-tab Game sent prompts, metadata, Changed since call, and all five failure modes

```gherkin
Given two saved Games G1 and G2 where G1 and G2 hold distinct sent prompts, Edited replies, Prompt storing off, SingleUserMessage, Older records, Pruned or unlinked calls, and later Player changes
When the client requests GET /screen?parts=context&context_mode=sent with X-Chronicler-Game set to G1 or G2
Then each response renders only that Game's Context sent template with no edit, save, filter, or search controls
And Sent prompt displays the mode toggle, call metadata (Provider, Model, Timestamp, Provider tokens), the seven clickable slices, Changed since call badges, and clear notices for every failure mode
```
