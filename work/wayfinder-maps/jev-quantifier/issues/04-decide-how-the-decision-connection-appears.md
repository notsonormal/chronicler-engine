# Decide how the decision Connection appears to the player

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Where does a Connection for decision models appear in Settings and in the Connection slots, does it get a line of its own in the Role health, and what do its calls show in the LLM messages panel?

## Context

- **Known, code.** Connection slots resolve through `PresetType`, and an empty slot falls back to the narration slot. A Jev call answers probabilities, not text, and gives no reason, so the LLM messages panel cannot show it as a chat.
- **Reads** [Research the decision-model API](01-research-the-decision-model-api.md) when it is done, for the fields a decision Connection holds.

## Done when

The owner has decided each point, and the decisions are recorded here.
