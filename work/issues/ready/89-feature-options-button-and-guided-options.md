# Options button and guided `/options`

Source: owner discussion while planning [prompt-evals ticket 14](../../_closed/prompt-evals/issues/14-options-preset-and-system-deduplication.md) (2026-12-14). Decisions: owner, 2026-12-16 (lplan session).

Blocked by: [issue 95, the compact action bar](../ready/95-feature-compact-action-bar.md), for part 2 only. Part 1 can ship first.

## Problem

Today, the dashboard action bar holds only the text input, Send/Stop, and Autoplay. When `options_always_on` is off (or after Options clear), there is no button to request Options. The player must type `/options` or pick it from the slash menu. The only Options button in the UI is the small refresh icon inside `#options-dock` once Options are already visible.

In addition, `/options` takes no argument (`src/domain/model/action.rs` only matches `/options` when the argument is empty, and falls through to `FreeAction` otherwise). Unlike `/impersonate <direction>`, a player cannot steer what kind of Options the Options Agent generates (for example, asking for suspicious, cautious, or confrontational next moves).

## Decisions (owner, 2026-12-16)

1. **Two parts on one branch, in two steps:** part 1 is the guided `/options`; part 2 is the Options entry in the "More actions" menu of issue 95.
2. **A click never reads the input.** The menu entry always asks for Options with no direction, and leaves any typed text in the input. A direction is only typed: `/options <text>`. A plain `/options` means "any Options"; `/options <text>` means guided Options.
3. **The direction travels like the Impersonate direction:** `Action::Options(Option<String>)` → `JobRequest::Options(Option<String>)` → `OptionsRun::OnDemand(Option<String>)` → a new `direction: Option<&str>` on `HookInput` → `OptionsPromptContext`. `JobRequest::with_user_placeholder_replaced` replaces `{{user}}` in it. It is not saved: Options have no Retry. `OptionsRun` stops being `Copy`.
4. **Prompt framing:** a `<Direction>` block in the Options user prompt, before `CLOSING_LINE` (`src/application/agents/options/prompt.rs`), worded like the `<Guide>` layer (`render_guide_layer` in `src/application/prompting/assembler.rs`): "Take the following into special consideration for these options: …". The text goes through `sanitize_for_prompt`. With no direction there is no block, so the unguided prompt does not change by one byte. It works with every Options preset; no new template variable.
5. **Status line** stays "Generating options…". The dock does not show the direction.
6. **Slash menu:** the `/options` description becomes "Offer Options to pick from — add text to steer them" (`assets/dashboard-slash-menu.js`).
7. **The dock's refresh icon stays** (issue 95, decision 6), and stays unguided.
8. **Button state:** the menu entry follows issue 95 (⋯ is disabled during a Job). The engine already accepts `/options` while it makes Options after a Narration (`allows_during_send_free` in `src/application/generation/gate.rs`). With no story text, the server keeps its refusal "No scene to generate options for yet".

### Amendment (owner, 2026-12-16, prototype review)

Decision 2 changed to **prefix-and-focus**: clicking **Options** in the More actions menu puts `/options ` at the front of `#command-input` (preserving any typed text, or replacing a leading slash command) and focuses `#command-input` without sending immediately. Pressing Enter runs unguided `/options` when nothing else is typed or guided `/options <text>` when text follows. The Options dock's refresh icon stays one-click unguided `/options`.

## Blast radius

- `src/domain/model/action.rs` and its test (`/options combat` now parses as guided Options, not `FreeAction`).
- `src/domain/model/generation.rs` (`JobRequest`, `OptionsRun`, `JobPlan::for_request`), `src/application/generation/gate.rs` (`allows_during_send_free`, `is_options`), `src/application/pipeline/job.rs` (`options_step`), `src/domain/model/agent.rs` (`HookInput`), `src/application/agents/options/` (context, prompt builder, orchestration).
- Changes to `gate.rs` and `job.rs`: run the `verify-gate` skill.

## Not in scope

- Autoplay picking an Option ([prompt-evals-2 ticket 03](../../wayfinder-maps/prompt-evals-2/issues/03-options-presets-in-a-whole-game.md)). Update that ticket's "Blocked by" note: it needs the Options trigger only, not the direction.
- Saving the direction, or reusing it on refresh.

## Done when

- `/options <direction>` puts a `<Direction>` block in the Options prompt, and a plain `/options` prompt is unchanged: unit tests for the parser and the prompt builder, and tier 1 scenarios in `docs/specs/options.md`.
- The **Options** entry of the issue 95 menu prefixes `/options ` into `#command-input` (preserving typed text) and focuses it so pressing Enter populates the dock (unguided or guided): a browser scenario in `docs/specs/browser_options.md`.
- `docs/specs/browser_slash_menu.md`, `docs/diataxis/reference/`, and the **Options** entry in `CONTEXT.md` mention the direction.
