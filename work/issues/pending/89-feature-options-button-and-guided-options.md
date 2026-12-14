# Options button and guided `/options`

Source: owner discussion while planning [prompt-evals ticket 14](../../wayfinder-maps/prompt-evals/issues/14-options-preset-and-system-deduplication.md) (2026-12-14).

## Problem

Today, the dashboard action bar holds only the text input, Send/Stop, and Autoplay. When `options_always_on` is off (or after Options clear), there is no button to request Options — the player must type `/options` or pick it from the slash menu. The only Options button in the UI is the small refresh icon inside `#options-dock` once Options are already visible.

In addition, `/options` takes no argument (`src/domain/model/action.rs` only matches `/options` when the argument is empty, and falls through to `FreeAction` otherwise). Unlike `/impersonate <direction>`, a player cannot steer what kind of Options the Options Agent generates (for example, asking for suspicious, cautious, or confrontational next moves).

## Goal

1. Add a visible **Options** button in the dashboard action area so players can request Options on demand without typing `/options`.
2. Allow an optional steering direction on `/options` (`Action::Options(Option<String>)`, matching `Action::Impersonate(Option<String>)`), passed into `OptionsPromptContext` so the Options Agent tailors its suggestions to the player's angle.

## To decide before it is ready

- Where the Options button sits in the action bar (beside Send, or in a small action toolbar alongside Impersonate/Guide) and its disabled/busy behaviour.
- What clicking the Options button does when `#command-input` already holds text: treat that text as the steering direction and clear the input, or leave the input untouched and request unguided Options.
- How the steering direction is framed in `OptionsPromptBuilder::build_user_prompt` and whether `/options <direction>` shows a distinct status line while generating.
- Whether the slash menu (`/options`) documents the optional direction argument, matching `/impersonate`.

## Done when

`Action::Options(Option<String>)` and `JobRequest::Options(Option<String>)` carry an optional direction into `OptionsPromptBuilder`, the dashboard exposes an Options trigger button, `docs/specs/options.md` and `docs/specs/browser_*.md` cover both the button and guided `/options` with HTTP and stub browser tests, and `docs/diataxis/reference/` is updated.
