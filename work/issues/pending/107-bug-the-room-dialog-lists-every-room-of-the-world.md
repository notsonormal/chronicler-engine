# The Room dialog lists every Room of the World

Type: bug
Source: the owner, 2026-12-20, while he played The PK Girl on `main`.

## What the owner saw

The Room dialog offers every Room of The PK Girl, also places that the story reaches only at its end, such as "R.O.S.A. Complex: Top of Silo". One click moves the Persona there. In a World with a story, this shows a late place early, and it lets the player jump over the story.

## Today (known, 2026-12-20)

- The Room button sits on the control row of the last Message. It opens the Room dialog (`docs/specs/browser_room.md`).
- The dialog lists the World's map Rooms, the Game's added Rooms, and "Create a new Room…". It was built to correct the Room after a wrong answer of the Quantifier ([rooms and transitions map](../../wayfinder-maps/rooms-and-transitions/map.md), ticket 01).
- A change of Room runs no model call and fires no Trigger. So a jump to the silo plays none of the story's events.

## Open questions

- What the dialog is for: a correction tool, a way to travel, or both.
- Which Rooms it lists. For example: the Rooms that the Persona has been in, the Rooms of the current Region, or every Room only in a debug view.
- Whether a World with Objectives treats the dialog in another way than a free World.
- How this fits the Scene Transition and the Time Skip that the [rooms and transitions map](../../wayfinder-maps/rooms-and-transitions/map.md) plans (tickets 02 and 03).
