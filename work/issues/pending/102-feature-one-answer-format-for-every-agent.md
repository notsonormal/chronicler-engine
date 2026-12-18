# One answer format (JSON) for every Agent

Source: owner, 2026-12-18 (chat), while confirming the verdicts of [uncomplect-audit ticket 16](../../wayfinder-maps/uncomplect-audit/issues/16-task-model-workarounds-behind-one-connection-seam.md) and the measures of weekly-retro R10.

## Problem

- **known** The Agents answer in three formats:
  - Quantifier: a JSON object. Its parser accepts plain JSON, JSON in a code fence, or a JSON object inside other text, and finally scans the text for Character names (`src/application/agents/quantifier/utils/parser.rs`).
  - Story memory writer: one JSON object (`src/application/agents/memory/parser.rs`).
  - Options: `<suggestion>…</suggestion>` tags in `data/prompt_presets/options/default.json` and `if_default.json`, a numbered list in `roadway_domains.json`, and `Suggestion N:` as a documented fallback (`src/application/agents/options/utils/parser.rs`).
- **known** These forms come from the presets and the Agents, not from a model: the Quantifier and the narrator can run on the same model or on different ones (owner, 2026-12-18). Ticket 16 left them in the Agents' parsers.
- **known** Nothing records which form or fallback a parser used. The parsers write it only to the server log, so nobody can tell whether a fallback is still needed (weekly-retro R10).

## Goal

1. **Investigate first:** can every Agent answer in JSON, Options included? Run a trial of Options with a JSON answer on the models in use, and compare its failure rate with today's tags.
2. If the trial holds: give every Agent one JSON answer format, change the shipped Options presets, and drop the parser forms that no shipped preset asks for.
3. **Record which path each parser took** with each call in the model call log (R10 measure b, approved by the owner on 2026-12-18): which form it read, and whether a fallback saved the answer. This adds one stored field.

## Open points for the owner

- What happens to an Options preset that a player edited and that still asks for tags or a numbered list: keep its parser form, convert it, or refuse it?
- Whether the Quantifier's name scan stays once the JSON forms are measured (it is today's accepted "keep the Characters present" fallback, U18).

## Done when

- The trial result is written here, with the decision it led to.
- Every shipped Agent preset asks for the format its parser reads, with spec scenarios for any change the player sees.
- The model call log shows the parser path of each Agent call, with a test.
