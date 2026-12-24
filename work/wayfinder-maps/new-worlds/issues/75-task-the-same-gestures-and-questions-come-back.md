# Task: the same gestures and the same questions come back

Type: task
Status: resolved
Blocked by: [74](74-task-control-the-style-and-structure-from-a-clean-page.md)

## Question

How do we stop a Character from doing the same gesture, and from asking the same thing, again and again?

## Context

- **Gestures (known, 2026-12-24).** Someone grabs a sleeve, an arm or a jacket in about 3 of 10 Narrations. Today's prompt and the short one written for The PK Girl do it equally often. The Games are in `~/.local/share/chronicler-evidence/new-worlds/pk-prompt-play/`.
- **Questions (known).** In one Game, Monika asked in three Narrations whether the grey building was "only a stop".
- **Suspects (guessed).** The model copies its own earlier Narrations. The World also asks for some of it: `alarm_and_the_shots` in `data/worlds/the_pk_girl/triggers.json` says twice that Laurie grabs the player's arm, and some Nudges repeat every few Narrations.
- **Already tried:** a list of forbidden phrases does not lower stock phrases (the prompt-eval trials).

## Done when

A repair lowers both in a played Game, or the answer says why not.

## Answer

Resolved 2026-12-24, with one repair and one "no". See the last sections of [the report](../assets/style-control-trial.md).

- **The gesture stays.** Two prompt lines and a line in Laurie's card did not lower it. It is a habit of the model for a person who is afraid or begs. Copying is not the cause. More wording is not worth another trial.
- **The questions** did not repeat in the new Games. Their preset says that what was asked and answered is not asked again, and that the next step of the story comes up once. It was not tested alone.
- **A repair that came out of it:** the player speaks once at most, with the words of the command.
- `alarm_and_the_shots` no longer tells Laurie to grab the player's arm (branch `new-worlds/start-and-chase`).
