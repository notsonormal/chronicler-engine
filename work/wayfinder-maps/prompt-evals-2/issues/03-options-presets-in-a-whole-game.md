# Check the Options presets in a whole Game and calibrate a judge for them

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Do the Options presets of ticket 14 (`options_default`, `options_if_default`) hold up when the player clicks an Option in a whole Game, and which cheap judge, once it has passed a check, can score their semantic faults?

## Context

- **Known.** Autoplay never clicks an Option, so a clicked Option is not in the story of any whole-Game run. The case sets `options-{third,second,if}-low` measure the Options answer only ([options-rewrite.md](../../../_closed/prompt-evals/assets/options-rewrite.md#what-ticket-14-did-not-do)).
- **Known.** Only two faults have a script checker, `options_format` (0.0 % after the rewrite) and `options_short_action` (0.0 %, Interactive Fiction). The semantic faults (`writes_outcome` 28/29 → 0/29, `wrong_voice` 27/29 → 0/29, `off_genre` 7/29 → 0/29, `false_reference` 1/29 → 2/29) rest on one blind Opus reading of 29 scenes.
- **Known.** Nobody has calibrated a judge for the Options. A judge counts only after it catches planted faults and agrees with the reference reader ([criteria.md](../../../_closed/prompt-evals/assets/criteria.md), [judges.md](../../../_closed/prompt-evals/assets/judges.md)).
- **Known.** The Options slot is per Mode (migration 43), and the Interactive Fiction Options are bare commands.
- **Known (2026-12-16).** Issue 89 shipped, and [ticket 07](07-autoplay-picks-an-offered-option.md) makes an Autoplay run send the first Option that the Options dock offers as an ordinary Action. With options generated, the offered Option is picked from the second Cycle on: the first Cycle answers the opening with an Impersonate Input, then a Continue Job writes the Narration that offers the first Options.
- **Guessed.** A clicked Option may change the Narration that follows it (an Option that writes a long passage becomes the Input), so the Narration criteria may need a second look in a Game that uses Options.
- **Evidence (copies, 2026-12-15).** `~/.local/share/chronicler-evidence/prompt-evals-2/ticket-14/` (`capture/`, `stage2/`, `blind-opus/`).

## Done when

- A 100-Cycle Autoplay Game per Mode (Novel, Interactive Fiction) with `options_always_on` set picks the offered Option from the second Cycle on, with the shipped presets, and the packs are scored with the passing checkers and one blind reading of the Options and of the Narrations after a click.
- A cheap judge for the Options' semantic faults passes the check of [criteria.md](../../../_closed/prompt-evals/assets/criteria.md) (catches 80 % of planted faults, agrees with the reference reader on real answers), or the answer says that none passes and the reading stays a blind one. A judge prompt gets a document review before it is measured.
- The findings are in `../assets/` and linked here.

## Answer

Full findings: [options-whole-game.md](../assets/options-whole-game.md).

- **The Options presets hold up in a whole Game.** Two 100-Cycle Autoplay Games (Novel third past, Interactive Fiction second present) sent the first offered Option on every Cycle after the first. `options_format` reads 0.0 % (Novel) and 1.0 % (Interactive Fiction), and `options_short_action` 0.0 %. A blind `judge-sonnet` reading found 2 faults in 60 Option sets (one `writes_outcome`, one `wrong_count`).
- **A clicked Option does not make the Narration worse (inferred).** Post-click Narrations had a fault in 4/30 (Novel) and 5/30 (Interactive Fiction) items, close to ticket 11's whole-Game reading. Two of three Interactive Fiction `writes_julian` faults answer an "ask" or "tell" Option.
- **No cheap judge passes for the semantic faults, so the Options stay on a blind reading.** `glm-5.3-flash` and `hy4-flash` catch 89-100 % of planted faults, but real faults are too rare (2 in 60) for their flags on real answers to reach 70 % precision. `options_wrong_count` passes but repeats the `options_format` script; all six stay report-only.
- **Fixed on the way.** `options_short_action` took the period of "Mrs." or "E." as a sentence end (9.1 % false alarms, now 0.0 %). `loop.py score-pack` could not score Options in a pack.
- **Caveat.** An OpenCode Go outage (HTTP 503) stopped both runs at Cycle 66 and 98; each was continued on the same Game.

