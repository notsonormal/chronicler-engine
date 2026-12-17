# Edit the token limit of a Connection on the dashboard

Source: owner, 2026-12-17 (chat), while deciding [the spent-budget line](../../wayfinder-maps/uncomplect-audit/issues/20-task-name-a-budget-spent-on-reasoning.md) of the uncomplect audit.

## Problem

A Connection has a token limit, `max_tokens_ceiling` (`src/domain/model/settings.rs`), but the Connection form never shows it. A new Connection gets no limit, and an edit keeps the stored value (`src/adapters/driving/http/settings/handlers/settings.rs`). Only the settings file can change it. So a player whose model spends its whole budget on reasoning can Retry or lower the reasoning effort, but cannot raise the limit. The Prompt Presets "Response Length" option changes only the prompt's wording, not the token limit.

## Goal

The Connection form shows the token limit and saves it: empty means no limit; a value must be a positive whole number.

## Open points for the owner

- The field's name and help text on the form.
- Whether a value below what the prompt budget needs is refused, warned about, or accepted.

## Done when

- The Connection form edits `max_tokens_ceiling`, with spec scenarios in `docs/specs/settings.md` and a test for a refused value.
- Scenario 38.7 and its test still hold: the spent-budget line names no setting.
