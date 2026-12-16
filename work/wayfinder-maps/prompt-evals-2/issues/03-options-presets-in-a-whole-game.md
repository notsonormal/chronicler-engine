# Check the Options presets in a whole Game and calibrate a judge for them

Type: research (AFK)
Status: claimed
Blocked by: 07

## Question

Do the Options presets of ticket 14 (`options_default`, `options_if_default`) hold up when the player clicks an Option in a whole Game, and which cheap judge, once it has passed a check, can score their semantic faults?

## Context

- **Known.** Autoplay never clicks an Option, so a clicked Option is not in the story of any whole-Game run. The case sets `options-{third,second,if}-low` measure the Options answer only ([options-rewrite.md](../../../_closed/prompt-evals/assets/options-rewrite.md#what-ticket-14-did-not-do)).
- **Known.** Only two faults have a script checker, `options_format` (0.0 % after the rewrite) and `options_short_action` (0.0 %, Interactive Fiction). The semantic faults (`writes_outcome` 28/29 → 0/29, `wrong_voice` 27/29 → 0/29, `off_genre` 7/29 → 0/29, `false_reference` 1/29 → 2/29) rest on one blind Opus reading of 29 scenes.
- **Known.** Nobody has calibrated a judge for the Options. A judge counts only after it catches planted faults and agrees with the reference reader ([criteria.md](../../../_closed/prompt-evals/assets/criteria.md), [judges.md](../../../_closed/prompt-evals/assets/judges.md)).
- **Known.** The Options slot is per Mode (migration 43), and the Interactive Fiction Options are bare commands.
- **Known (2026-12-16).** Issue 89 shipped on 2026-12-16, so the blocker of ticket 14 is gone. Autoplay cannot pick an Option without a code change: `JobRequest::next_in_autoplay` (`src/domain/model/generation.rs`) returns `Action("")` when the last Message is an Input and `Impersonate(None)` otherwise, and never reads Options. A click in the dashboard fills `#command-input` with the Option's raw text and sends it as an ordinary Action (`useOption` in `assets/dashboard-action-area.js`). The change is [ticket 07](07-autoplay-picks-an-offered-option.md).
- **Inferred (before 2026-12-16).** Why this waits for issue 89: a click on an Option needs the Options trigger to exist as a button (part 2 only — it does not need the guided `/options` direction), and Autoplay would have to pick one. Whether Autoplay can click an Option without a change in `src/` is not known. If it cannot, the change is a build ticket on this map.
- **Guessed.** A clicked Option may change the Narration that follows it (an Option that writes a long passage becomes the Input), so the Narration criteria may need a second look in a Game that uses Options.
- **Evidence (copies, 2026-12-15).** `~/.local/share/chronicler-evidence/prompt-evals-2/ticket-14/` (`capture/`, `stage2/`, `blind-opus/`).

## Done when

- A 100-Cycle Autoplay Game per Mode (Novel, Interactive Fiction) with `options_always_on` set picks the offered Option every Cycle, with the shipped presets, and the packs are scored with the passing checkers and one blind reading of the Options and of the Narrations after a click.
- A cheap judge for the Options' semantic faults passes the check of [criteria.md](../../../_closed/prompt-evals/assets/criteria.md) (catches 80 % of planted faults, agrees with the reference reader on real answers), or the answer says that none passes and the reading stays a blind one. A judge prompt gets a document review before it is measured.
- The findings are in `../assets/` and linked here.
