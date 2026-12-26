# Grilling: the Quantifier adds a Room close to a map Room

Type: grilling
Status: open
Blocked by: —

## Question

A Narration can name a place that is close to a Room on the World's map. Then the Quantifier often adds a new Room instead of choosing the map Room. How often does it happen, which part causes it, and what should change: the Quantifier prompt, the model, the World's map, or nothing?

## Context

- **Origin (known, demo playthrough of `new-worlds/integration@42cdc565`, 2026-12-21).** After the kidnapping Event Narration sent Cassie "toward the parking lot", the Quantifier added "Majesty Mall Parking Lot". The map has `Majesty Mall: Front`, the pavement outside the entrance. The demo database is deleted, so only the reviewer's report remains.
- **The same Narration had its own fault.** The kidnapping Event did not say where the helicopter waits, so the Narrator made up the parking lot. [Ticket 53](53-build-the-pk-girl-kidnapping-names-where-the-helicopter-waits.md) fixes that. This ticket is about the Quantifier's choice, whatever the Narration says.
- **Replay evidence (known, [ticket 45](45-build-fix-quantifier-event-room-lag-and-added-room-region.md), "Five-run tallies").** At `S1 Socialiser #70`, the Persona is in the grey building's hallway, and the map Room is `copy_room`. The old prompt chose `copy_room` in 0 of 10 calls and added "Grey Building Long Hall" or a similar Room. The new prompt, in a version with a softened rule about Characters, chose it in 2 of 5.
- **The opposite error (known, the map's "Not yet specified" section).** At `S2 Autoplay #62`, the Quantifier chose a map Room that was wrong: Monika's `living_room` for Ethan's apartment.
- **Added Rooms in the stored packs (inferred from names only, `~/.local/share/chronicler-evidence/new-worlds/`: `demo-check`, `design-round-2`, `owner-play-2026-12-20`).** Some added Rooms look like map Rooms under another name. The count is the number of times each id appears in the packs:

  | added Room | count | possible map Room |
  |---|---|---|
  | `added_gammex_industrial` | 12 | `outside_the_site` |
  | `added_ethans_apartment_main_room` | 10 | `ethans_den` |
  | `added_langston_bridge` | 5 | `roadside` |
  | `added_street_outside_the_grey_building` | 5 | `street_end` |
  | `added_grey_building_long_hall` | 4 | `security_check` or `copy_room` |
  | `added_grey_building_alley` | 2 | `alley_east` or `alley_west` |

  Some packs are older than [ticket 46](46-build-the-pk-girl-round-2-data-polish.md), which renamed Rooms such as "Gammex Industrial Site". So a few of these may be fixed already.
- **Why it matters.** An added Room has no Lore keyed to its map Room, no picture, and none of the map's exits. A Trigger or a Nudge with a `room` or `region_id` condition does not fire there. A wrong Region also spreads to later added Rooms (ticket 45, the Kestrel Street cascade).
- **Earlier decisions to weigh.** Decision 53 ([map Out of scope](../map.md)): do not hide context to steer a model. On event moves, the owner said that "we should be able to trust the quantifier", and that constant second-guessing causes problems (2026-12-21, ticket 45).

## Questions to settle

1. **How often, on the current build.** Replay the Quantifier calls of the stored packs that produced each added Room in the table, on the current prompt and `opencode-go-deepseek-v4.1-flash`, 3 calls each (cap `$0.03`). Ticket 45's "Replay" section shows how it replayed stored Quantifier requests. Count how many choose the map Room. Mark each case right or wrong by reading the Narration, not by the name.
2. **Model or prompt.** Replay the wrong cases on one stronger model. If it chooses the map Room, the cause is the model, not the prompt.
3. **Map data.** Do the map Room names and descriptions match the words a Narrator uses? For example, does `Majesty Mall: Front` need to say the street and parking area are there? Name the Rooms where a better description is the cheapest fix.
4. **Accept.** Which near-duplicates are harmless for play, given what an added Room loses (see "Why it matters")?

Use `/grilling`. Words are from `CONTEXT.md`.

## Output

Under `## Answer`: the counts from questions 1 and 2, the chosen direction, and any build ticket it calls for. Move the Room-choice part of the map's "Characters heard or seen only through a screen or a phone" fog line here when this ticket closes.
