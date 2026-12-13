# Per-Game response length setting

Source: [ticket 09's length trial](../../wayfinder-maps/prompt-evals/assets/trial-results.md#length-length--cost-0937) and [criteria.md](../../wayfinder-maps/prompt-evals/assets/criteria.md#length) (owner, 2026-12-13).

## Problem

Today, Narration length is hard-coded inside each Narrator preset's `output_format` as a single fixed paragraph (a Flexible rule). Different Games and writing styles want different Narration lengths, and players cannot pick a length per Game without cloning and editing a Prompt Preset by hand.

Ticket 09's length trial (`narration-issue73`, 60 answers per option at reasoning effort `low`) showed that plain word-range instructions produce reliable, distinct Narration lengths:

- **Short** (`under 150 words`): **60 / 60** in range, median **116** words, AI prose `0.9`.
- **Moderate** (`between 150–300 words`): **60 / 60** in range, median **192** words, AI prose `1.1`.
- **Flexible** (today's default): median **122–132** words, AI prose `0.9–1.0`.
- **One Sentence** and **Long** (`above 300 words`) missed their target in ~52% of answers (`Long` also raised AI prose to `1.2` and doubled latency), so they are not good default options.

## Goal

Add a per-Game response length choice (starting with **Flexible**, **Short**, and **Moderate**) stored on the Game, editable in the Game settings, and rendered into the Narrator prompt (for example via a template variable such as `{{length}}` in the preset's `output_format`).

## To decide before it is ready

- Exact option set and labels exposed in Game settings (default `Flexible`, plus `Short` and `Moderate`; whether `Long` or custom text is offered later).
- Template variable name and behaviour when a user-edited Narrator preset does not include the placeholder (no-op vs appended instruction) and when a Game predates the migration (default `Flexible`).
- Whether changing response length mid-Game takes effect on the next Narration and follows the existing mid-Job `save_config` rules.

## Done when

The setting has a DB migration and domain type, renders into the Narrator prompt, is exposed in Game settings, has scenarios in `docs/specs/` with HTTP and stub browser tests, and is documented in `docs/diataxis/reference/`.
