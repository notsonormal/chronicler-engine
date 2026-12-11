# Decide the length rule and check that the model follows it

Type: grilling (HITL)
Status: open
Blocked by: 01, 07, 08

## Question

What length does the owner want for each kind of scene, and does the model follow the new rule?

## Context

- **Today (known).** "Response Length: flexible, based on the current scene. During a conversation, keep it concise (under 150 words) to allow back-and-forth. For scene transitions, travel, or plot developments, build content (above 150 words), but allow the player to react."
- **Marinara's rule, before the copy shortened it (known, issue 73 comments).** In a conversation, one dialogue line plus an optional beat, then stop. In action with high player agency, up to 150 words. Scene changes and plot developments, above 150 words. Marinara v13 asks for 10 to 50 words by default in a conversation.
- **The model ignores the rule (known).** An earlier Layout trial counted 83 of 102 Narrations over 150 words. In the issue 73 fixed points, 12 to 18 of 40 per version went over 150 words.
- **The owner (2026-12-09).** 150 is too small to be practical. He wants to decide the rule separately from the style block.
- Scoring by script: words per Narration for each scene kind, from labelled cases.

## Done when

The owner has chosen the rule, a trial shows whether the model follows it, and a kept rule is in both system presets.
