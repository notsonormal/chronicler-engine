# Allow Retry from any opening Swipe in the dashboard swipe controls

Source: surfaced by the Spec review of [issue 81](../closed/81-feature-multiple-starting-scenarios-as-opening-swipes.md) (2026-12-12) and approved as a follow-up by the owner.

## Problem

The dashboard swipe controls (`src/adapters/driving/http/templates.rs:21` and `src/adapters/driving/http/view_models.rs:168-172`) render the **Retry** button only when `next_swipe_index` is `None` (the last Swipe of the Message). On earlier Swipes, that slot renders the **Next** arrow (`>`).

Now that [issue 81](../closed/81-feature-multiple-starting-scenarios-as-opening-swipes.md) loads every starting scenario of a World as a `Maker::WorldOpening` Swipe on the opening Message, a World with two or more scenarios (such as Redmist Estate, which defaults to Swipe 1 `bodyguard_intro` with Swipe 2 `bodyguard_intro_second`) shows Next instead of Retry on its default opening Swipe. A player can trigger `POST /swipe/new` on Swipe 1 only over HTTP, not from the dashboard — from the dashboard they can Retry only from the last scenario Swipe.

## Goal

Decide the swipe-controls layout for the opening Message (for example, showing a separate Retry button alongside `< 1 / 2 >` on every Swipe of the last Message, or specifically on `Maker::WorldOpening` Swipes) so a player can Retry from any starting scenario, update the relevant spec in `docs/specs/story_log.md` (and `tests/browser/stub/swipes.rs` / `tests/http/`), and ship the change.
