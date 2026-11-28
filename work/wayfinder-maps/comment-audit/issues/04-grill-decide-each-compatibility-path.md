# Decide each backward-compatibility path

Type: grilling (HITL)
Status: open
Blocked by: 03

## Question

For each path in the table of [List the backward-compatibility paths](03-research-backward-compatibility-paths.md), does the code stay, with its comment recorded as an owner decision, or does the code go?

## Context

- `CODING_STANDARDS.md`: "Do not preserve backward compatibility unless the user asks for it."
- **A kept path needs a comment** that says it is a choice, so the next agent does not "fix" it. Decide whether that comment links a record, such as an ADR or `CONTEXT.md`, or only states the reason.
- **A removed path** becomes cleanup work after the map. Decide whether old data must first be migrated, for example the dev DB or World files.
- **Group the paths** where one decision covers several, such as every `npcs` alias.

## Done when

The answer has one verdict per path or group (keep, with the reason, or remove, with the migration need). It also says where a kept decision is recorded.
