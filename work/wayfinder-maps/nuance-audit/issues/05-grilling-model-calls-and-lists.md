# Decide model calls and the preset lists

Type: grilling (HITL)
Status: resolved
Blocked by: 01

## Question

What does the owner intend at these two sites?

1. **A new preset type, Role or Agent (N05).** A fifth `PresetType` fails the build only at the exhaustive `match` sites. Six hand-written lists and one wildcard `match` miss it silently. A failure to build the `AgentRunner` is dropped with `unwrap_or_default`.
2. **A model call: recorded or not, retried or not, what a bad answer becomes (N13).** The Quantifier retry returns a default reading, the Options retry returns the last error, and the narrator does not retry. Story memory records a refused answer as a failed call; the narrator records an empty answer as a success. The connection test calls the provider directly.

## Context

- For each site: read its entry in [the sites](../assets/sites-2.md): the readings, the evidence, the options. Re-check each cited line against the current tree first, because the evidence cites the tree at `dad238e1`.
- The answer for each site is its intended reading and its disposition: delete the other forms, enforce one form with a type or a guardrail, or write one rule sentence. Prefer the first two.
- For each site that touches another map, record whether this map or the other map makes the change (map Notes, "Other maps").
- The answer graduates one task ticket per site (or per group of sites that one change closes). Each task blocks [Run the closing repeat probe](08-task-closing-repeat-probe.md).
- N13 overlaps the tickets "One call plan for each model call" and "Narrow the second try" of [uncomplect audit](../../uncomplect-audit/map.md). Read their state first.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. There is one list of preset types, and the `exhaustive` linter fails a missed `switch`. One recorder judges each answer, and one helper gives the second try to the Quantifier and the Options. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
