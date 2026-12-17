# The PK Girl: areas, cast and turning points

Status: facts for ticket 07, written 2026-12-16 by a scout from [the dossier](pk-girl-dossier.md) and its extracts. Facts only: no design. The classes (main plot, route, extra) are the scout's reading.

Sources: dossier `work/wayfinder-maps/new-worlds/assets/pk-girl-dossier.md` (D§n = its section n); extracts in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/` (rooms/events/chapters/characters .md); decoded text `pk-girl-decoded.txt` (l.N). T/E/R numbers are the dossier's.
Tags: (K) known = read in the dossier or extract, cited; (I) inferred by me. Nothing was run.

## Method and caveats (read first)
- **Event rooms are off by one (K, checked).** The "where:" room in `events.md` names the room before the real one. Checks: E3 "Laurie waits" says R5 Software Shop, the bench is R6; E63 "Laurie goes up to the door" says R47 Side Room, Monika's front is R48; E260 "Katryn and Laurie in detainment" says R105, Detainment is R106; E272 "Octal vs Dustin" says R115 Repository, the roof is R116; E79 "Laurie cooking" says R50 Dining Room, the kitchen is R51; E185 "Laurie at the mirror" says R52, the mirror is in R53 Bedroom (rooms.md R53). I add +1 to every event room below (I for each single use). Character "Starts in" lines look correct (Aileen R11 Game Center). Walk stops may be off too (Jerrick's walk at the Stein house has "Outside the Site", an industrial room, l.206339), so I did not use walks as proof of use.
- **"Used" room (my rule, I):** a room where a task or event named in D§1, D§5, D§6 or a non-flavour `events.md` entry with one room happens, or where a character starts and is met. Pure flavour events (shoppers, birds, music) do not count. Walk-through only does not count.
- **"Unused" counts are upper bounds:** events with "N rooms" (E31 alarm 4, E34 shooting 3, E262-E266 Chadwick 4, E269 17, E257 transmitter 24, E295/E309/E328 flavour) do not say which rooms. I could not resolve them.
- 116 rooms in 12 areas (my grouping, D§4): 64 used, 52 unused by this rule.

## 1. Areas

### A1 Majesty Mall (R1-R11, 11 rooms)
- **Chapters:** Ch1 (start, kidnapping); free travel days 2-3, destination a (K D§4); Cassie goes there in the epilogue, off stage (K T2193).
- **Used (6):** R1 Front of Mall (T9 game start; helicopter, E13/E14; Laurie joins T185). R2 Mall Entrance (T329 Jerrick bumps you; E233 Ray leaves, shifted). R6 Center (bench: T170/E3 Laurie waits, T250 notice her; fountain coin T142). R7 Ice Cream Parlor (E1 scooping T214; E6-E9 girls talk; T301 kidnapping, shifted). R8 Women's Clothing (E231/E232 Jerrick drags Josie out, T1707, shifted; T174). R11 Game Center (Aileen, Ray; T121 guide; E115 pinball, T1023).
- **Unused (5):** R3 South End, R4 Bookstore, R5 Software Shop, R9 North End, R10 Jewelry Shop. R3, R4, R10 are only on Aileen/Ray/Mascot walks.
- **Characters:** Ch1: Jerrick + Vin + Gill (R2); Laurie, Monika, Cassie (R6 then R7); shopkeeper (R7); Aileen, Ray (R11). Ch5-6 days: Josie + Jerrick (R8, T1707); Aileen waits for a ride after T1503 (R2, shifted). Mascot walks R4 after T2045 (when it is triggered is not read).

### A2 Interstitial rooms (R12-R13, 2 rooms)
- **Chapters:** every chapter break (K chapters.md: cutscenes do `MOVE PLAYER -> R12`). R13: the pursuit (E163 "pursued on motorcycle with Cassie", shifted, I; T62-T64 Ch4).
- **Used (2):** R12 Press Enter, R13 Pursued. **Unused: 0.** Neither is a place the player explores.
- **Characters:** none (Cassie rides with you in R13).

### A3 Langston Bridge: streets, bridge, hill, bar (R14-R25 + R77, 13 rooms)
- **Chapters:** Ch1; day 2 free travel destination b; day 3 Gene moves to the bridge (T1715).
- **Used (4):** R14 Roadside (T361 arrival, E19). R16 On the Bridge (E234 Gene at the bridge, shifted). R23 Street in Front of Bar (T410 Laurie waits outside; E22 "where's Laurie?", shifted). R24 Bar (bartender, Gene, Samson, Dustin start; E23-E28, E183-E184, E330, shifted).
- **Unused (9):** R15 Bridge Landing, R17 Top of the Hill, R18 Bottom of the Hill, R19 Vacant Lot, R20 Deserted Street, R21 Near the River, R22 Abandoned Gas Station, R25 Pool Room, R77 Inside the Gas Station. Laurie says "The helicopter went over that hill" (l.55953) but no event sits in R17.
- **Characters:** Ch1: Laurie; bartender, Gene, Samson, Dustin (all in R24); stray cat (walks R21-R28). Samson tells you what R.O.S.A. is and sends you to the plaza peddler (l.204660-204672, K).

### A4 The building by the bridge: alleys, halls, windows, offices (R26-R41 + R76, 17 rooms)
- **Chapters:** Ch1 end (window); Ch2 (hall, windowsill, office); day 2 R28 (drunks, K D§5 #16).
- **Used (9):** R26 Alley East (T509 window; dumpster T498). R28 Street End (E101-E105 drunks and Saffy, shifted; D§5 #16 names R28). R29 Alley West (manhole + helicopter, rooms.md l.784; E55 Saffy leaves the alley; exit of the hatch, I). R30 Security Check (T509 landing, officer starts here). R31 Long Hall North (T510 Ch2 start). R35 Supply Room (E35, shifted). R36 East Window (E36, shifted). R39 Copy Room (E37/E38 Laurie breaks down, T566 hug, shifted + K D§3). R41 An Office (hatch down, rooms.md l.1062; T13).
- **Unused (8):** R27 Street in Front, R32 Long Hall South, R33 Hallway Junction, R34 Long Hall East, R37 On the Windowsill, R38 West Window, R40 Meeting Room, R76 Below the Window.
- **Characters:** Ch1 end/Ch2: Laurie; security officer (R30); "officers" who shoot (E34). Day 2: Saffy and two drunks (R28).

### A5 The cellar under the building (R42-R47, 6 rooms)
- **Chapters:** Ch2 only.
- **Used (5):** R42 Cellar Passageway (T13 you drop in). R43 Behind the Furniture (E40-E43 syringe, shifted). R44 Cellar Main (kidnappers start; fight T596-T615). R46 Passageway End (ladder and hatch T668-T673). R47 Side Room (Saffy tied up, T663; E308 Laurie talks, shifted).
- **Unused (1):** R45 Cellar Annex.
- **Characters:** Ch2: Laurie, Cassie (rescued), three kidnappers, Saffy (R47).

### A6 Monika's house (R48-R55, 8 rooms)
- **Chapters:** Ch2 end/Ch3 (night 1, day 2 morning); Ch4 (cooking, dinner); Ch5 (dinner, the knock, dawn return); Ch6 (Cassie and Monika wait); free travel destination c.
- **Used (8, all):** R48 Front (T678 arrival; E63-E65 door; T21 dawn return). R49 Living Room (E68 reunion; T14 day-2 start). R50 Dining Room (breakfast E87-E93; dinner E166-E172; T17, T1398, T1705). R51 Kitchen (Laurie cooks E79; Monika cooks E136-E149, T1342). R52 By the Stairs (E85 Cassie wakes, I). R53 Bedroom (mattress T803-T805; spider E113/E114; mirror). R54 Upstairs (E74). R55 Monika's Room (a kidnapper is placed here at T678, l.77029; the reason is not read, K D "could not find").
- **Unused: 0** (all shifted-event evidence; R52 and R55 are the weakest, I).
- **Characters:** Laurie, Cassie, Monika (Ch3-Ch5; Cassie + Monika Ch6); one kidnapper (Ch3 start, R55, odd).

### A7 Ethan's building and apartment (R56-R61, 6 rooms)
- **Chapters:** Ch3 (day 2: ask about Rosa, E99; password, T1471/T1474); Ch5 end (wounded, T1697, T1700); Ch6 start (T22); epilogue (T2190).
- **Used (3):** R56 Front of Ethan's (Dustin waits, T1752, Ch6). R59 Inside Apartment (upstairs: T1700 empty chair, K chapters.md). R60 Ethan's Den (Ethan starts; E96-E99 and E303, shifted; T22; T2190).
- **Unused (3):** R57, R58 (neighbour apartments), R61 Ethan's Kitchen (Ethan walk only).
- **Characters:** Ethan (Ch3, Ch5 end, Ch6, epilogue); Dustin outside (Ch6); Laurie + Saffy (epilogue).

### A8 Plaza district: monument, subway, avenue, cafe, plazas, park (R62-R75, 14 rooms)
- **Chapters:** Ch3 end (card, T1218, T15); Ch4 (cafe, Monika, park, van); day 2 night (rain, Bengte E190); Ch6 (peddler, Josie and the pervert).
- **Used (11):** R63 Subway (E124 Jerrick; E129-E130 Monika; E253 Josie, shifted). R64 Intersection (T16 Ch4 start; E125 card; T2098 money). R67 Cafe (T1243-T1246 Katryn, Dustin; E126). R68 West Plaza (Quinn starts; E190 Bengte's story, shifted). R69 Center Plaza (peddler starts; statue-man E123). R70 East Plaza (Bengte starts; E188; E245). R71 Tomato Stand (E128 Monika). R72 Private Courtyard (T1368 Cassie +3; E255 bees). R73 Skateboarders (E162 Cassie, shifted). R74 Park Path (T1367 Cassie +3; E291 squirrel is flavour). R75 Picnic Area (T1782 pervert; E247-E252, shifted).
- **Unused (3):** R62 Monument (guitarist starts; E124 label), R65 Avenue, R66 By the Cafe (deli puzzle T1051 only).
- **Characters:** Ch3 end: Katryn glimpsed. Ch4: Katryn, Dustin (R67); Monika, Cassie; Quinn, Bengte, guitarist, statue-man, tomato vendor; Jerrick + friends (to R63, T1213). Ch6: peddler (R69), Josie, pervert (R70-R75), Bengte (R70).

### A9 The Stein estate (R78-R82, 5 rooms)
- **Chapters:** free travel days 2-3 (door scenes T1510-T1545, chapter not fixed, K D§1); Ch6 (Josie on the porch T1754-T1774).
- **Used (5, all):** R78 Gate Entrance (T1512 Jerrick answers; E195-E197, E239-E244 Josie and the ball, shifted). R79 Front Porch (T1755 Josie, bench T1766; D§6 #13). R80 Foyer (E200-E201). R81 Reception Room (E202, E313 Jerrick; urn T1539-T1581, shifted). R82 Window Side (Josie starts here; piano E312, I).
- **Unused: 0.**
- **Characters:** Jerrick (door, pushes you out T1545), Josie (porch, Ch6).

### A10 Industrial site and warehouse (R83-R87, 5 rooms)
- **Chapters:** Ch5 night (T18 back door; Octal; trap); free travel destination f on day 3 (T60).
- **Used (4):** R83 Outside the Site (T18 door open, T52). R84 Industrial Square (E225 Katryn after saving you, shifted). R86 Warehouse (E206-E221 Octal, trap, Saffy, shifted; T1594). R87 Back Room (E222 Saffy; Samson's locker T1665, shifted).
- **Unused (1):** R85 Scrapyard.
- **Characters:** Ch5: Octal, Katryn, Saffy.

### A11 Roads, valley, silo exterior (R88-R91, 4 rooms)
- **Chapters:** Ch5 end (walk home); Ch6 end (ride to the valley, T906).
- **Used (1):** R88 Road at Night (T19/T20 walk; Katryn E227 shifted; kiss T1684-T1689, I place).
- **Unused (3):** R89 Road Through the Valley, R90 Clearing, R91 The Silo. T906 is the ride (needs T1750); which room it lands in I did not read. T24 moves nobody.
- **Characters:** Ch5: Katryn on the road. None in the valley.

### A12 Research complex in the silo (R92-R116, 25 rooms)
- **Chapters:** Ch7 only (T24, T23, T25).
- **Used (6):** R92 Facility Entrance (T1808 scientists scatter; T1819 booth, E259 Katryn on the monitor). R95 Circular Corridor (E270 Katryn and Dustin, E271 helicopter, shifted; one of 12 corridor rooms R93-R104). R106 Detainment (T23 forcefield; E260-E261; T1955-T1956; sliding wall T1833). R113 Control Room (Chadwick starts; switches T1862, T1953). R115 Repository (map T1877-T1879). R116 Top of the Silo (T25 roof; E272-E289 Octal, Dustin, knives, helicopter, Saffy).
- **Unused (19):** corridor R93, R94, R96-R104 (11); R105 Prep Corner; Labs A-F R107-R112 (6); R114 Checkpoint. Chadwick's fight (E262-E266, 4 rooms) and magnets in the labs (T1919) happen in some of these; not resolved.
- **Characters:** Ch7: Laurie (R106, then free), Katryn, Chadwick, Dustin, Octal (R116), Saffy (R116, T2031).

## 2. Characters (29 records + Terrance Carter)
Class: MP = main plot (drives R.O.S.A. / kidnapping), RT = relationship route only, X = extra (one scene, flavour). Class is my reading (I) unless noted. "Before met" = matters before the player meets them.

| Character | On stage (chapters) | Area | Class | What they do in the plot | Before met |
|---|---|---|---|---|---|
| Laurie | Ch1-5, Ch7, epilogue; absent Ch6 (K D§1) | A1, A3-A6, A12, A7 | MP + RT | Chases the kidnappers with you, strong PK user; taken by Octal between Ch5-6; freed Ch7; turns Octal's knives back | Waits on the bench before you speak (T250) |
| Cassie | Ch1-6; epilogue off stage (K) | A1, A5, A6, A8 | MP + RT | The kidnapping victim; rescued Ch2; stays at Monika's; target of the "kidnapped girls" records Ethan deletes (K T2197) | Seen only in the parlor, then kidnapped |
| Saffy | Ch2, Ch3 (R28), Ch5, Ch7, epilogue if alive | A5, A4, A10, A12 | MP + RT | PK user who hates R.O.S.A.; freed in the cellar; saves you in the warehouse (T1645); falls on the roof | Octal held her "recently" (Katryn l.206502); D§1 lists her in Ch1, I find no scene (doubtful) |
| Monika | Ch1 (parlor), Ch3-Ch6 | A1, A6, A8 | RT | Laurie's friend; shelters you; cooks; home is the base of Ch3-Ch6 (setting, not driver) | Named by the girls in the parlor (E3) |
| Aileen | Ch1; days 2-3 (T1503) | A1 | RT | Arcade worker; stuffed-animal route | No |
| Katryn | Ch3 end (glimpse), Ch4, Ch5, Ch7 | A8, A10, A11, A12 | MP + RT | R.O.S.A. assistant director; sends the card, sets the meeting, saves you or kisses you, defects in Ch7, ends with the complex | Acts off stage: hands you the card (T1218); peddler, Dustin and Laurie speak of her |
| Bengte | Ch3-Ch4, Ch6, rainy night | A8 | RT | Plaza trinket seller; box/ring and rain story; sells love charms | No |
| Josie | Ch1 (with Jerrick near the mall, I), Ch5-Ch6 | A1, A9, A8 | RT | Jerrick's sister; porch, ball, pervert rescue; says she "doesn't play into the main story" (l.206760 K) | Seen with Jerrick at a stoplight (T28) |
| Ethan | Ch3, Ch5 end, Ch6, epilogue | A7 | MP | Hacker; finds the "ROSA central port" (E99); gate for the night meeting (T1474); beaten by Octal; deletes the records | Laurie's old classmate; breakfast talk sends you to him (T859-T862, I) |
| Octal | Ch5, Ch7; epilogue in hospital off stage | A10, A12 | MP | Head of R.O.S.A.; springs the death trap; takes Laurie; roof duel; flees and is stopped | Named by Dustin/peddler/Katryn; his helicopter flies in Ch1; Laurie "the one who took me" |
| Dustin | Ch1 (bar), Ch4, Ch6, Ch7 | A3, A8, A7, A12 | MP | Katryn's ex; warns you about her; waits at Ethan's; gets beaten by Octal | Katryn's hint says do his Ch1 task (not read) |
| Jerrick | Ch1, Ch4, Ch5-Ch6 | A1, A8, A9 | X | Rich boy; mocks you; blocks the Stein door; fetches Josie | No |
| Chadwick | Ch7 | A12 | MP | Complex administrator; attacks you; you spare or finish him | Peddler and Katryn describe him |
| Ray | Ch1, day 2 until T1714 | A1 | X | Arcade kid; guide scene | No |
| Quinn | Ch3-Ch4 | A8 | X | Plaza painter, sells paintings (Bengte gift) | No |
| Gene | Ch1; bridge on day 3 | A3 | X | Bar regular, monologue; sends you to Samson | No |
| Samson | Ch1 | A3 | X | Bar regular; explains R.O.S.A. and the peddler (info source) | No |
| Bartender | Ch1 | A3 | X | Gives hints | No |
| Peddler | Ch6 (in plaza from day 2, I) | A8 | MP | Tells where the complex is; second answer needed for T906 (K D§1) | Samson, statue-man and Dustin send you to him |
| Statue-man | Ch4 | A8 | X | Mime; sends you to the peddler | No |
| Guitarist | Ch4 | A8 | X | Busker; hat puzzle | No |
| Shopkeeper | Ch1 | A1 | X | Sells the ice cream | No |
| Tomato vendor | Ch4 | A8 | X | Sells tomatoes (Monika's walk) | No |
| Pervert | Ch6 | A8 | RT (Josie scene) | Stalks Josie; -10 if you attack him | No |
| Kidnapper(s) | Ch1, Ch2, Ch3 start | A1, A5, A6 | MP | The three raincoat men take Cassie; fought in the cellar; one stands in Monika's room at T678 | The kidnapping is the first story event |
| Security officer | Ch1 end, Ch2 | A4 | X | Chases you in the foyer | No |
| Drunks | Ch3 (day 2) | A4 (R28) | X | Pester a woman; Saffy cuts one (Saffy route +6) | No |
| Stray cat | Ch1 | A3 | X | Flavour | No |
| Mascot | when T2045 fires (not read) | A1 | X | Panda; licorice ice cream; choice 2 gives +1 to every score (K D§2) | No |
| Terrance Carter | never | none | X (background) | Dead founder of R.O.S.A. (K l.207038); named by Katryn, peddler, Dustin | Yes, only a name |

## 3. Turning points
Class: **MP** = main-plot turning point (story cannot go on without it); **RT** = route scene (moves one woman's relationship); **SS** = side scene. Starter = what starts it in the source: place, time, player act, event. Event rooms shifted by +1. Source lines are D§5 unless noted. Class is my reading (I).

| # | Event | Ch | Area | Characters | Class | Starter (K unless I) |
|---|---|---|---|---|---|---|
| 1 | Three girls enter the parlor (E3) | 1 | A1 R6 | Laurie, Monika, Cassie | MP | Time: 5 turns after T170 (what starts T170 not read) |
| 2 | Jerrick bumps you (T329) | 1 | A1 R2 | Jerrick, Vin, Gill | SS | Player act: try to enter the mall |
| 3 | Kidnapping of Cassie (T300/T301) | 1 | A1 R7 | 2 raincoat men, Cassie | MP | Time/event: E6 6-8 turns after T252 (girls move to parlor); cannot be stopped |
| 4 | Helicopter lifts off (E13, E14) | 1 | A1 R1 | none | MP | Event: 1 turn after T301 |
| 5 | Motorcycle starts despite sabotage (T346) | 1 | A1 | Laurie | MP | Player act: try the engine after Laurie asks |
| 6 | Arrival at Langston Bridge (T361) | 1 | A3 R14 | Laurie | MP | Player act: the ride |
| 7 | Alarm and shots (E31, E34) | 1-2 | A4 | Laurie, officers | MP | Event: 1 turn after T509 (player climbs through the window; needs Laurie) |
| 8 | Laurie breaks down (E37, T566 hug +3) | 2 | A4 R39 | Laurie | RT | Time: 2 turns after T556 (a `go north` task) |
| 9 | Kidnappers go for Cassie with a syringe (E41-E43) | 2 | A5 R43 | 3 kidnappers, Cassie, Laurie | MP | Time: 2-3 turns after T578/T586 (you reach the cellar) |
| 10 | All kidnappers down (T580) | 2 | A5 | Kidnappers, Laurie, Cassie | MP | Player acts (blows T601-T615, +3 Cassie each) + Laurie's fury E47/E49 |
| 11 | Saffy freed, leaves (T663, T667) | 2 | A5 R47 | Saffy | RT | Player act: free her (optional, +5) |
| 12 | The three ride off (T677) | 2 | A5/A4 | Laurie, Cassie | MP | Player act: go north after the hatch T673 |
| 13 | Monika at the door; reunion (E63-E68) | 3 | A6 R48 | Monika, Laurie, Cassie | MP | Time: E64 5 turns after T678; E65 after the door opens; E68 after T800 |
| 13a | "Will you stay with us?" (T802) | 3 | A6 | Monika | MP (I) | Event E69 loop; player answers |
| 14 | Day 2 begins (T14) | 3 | A6 R49 | Laurie, Cassie, Monika | MP | Player act: sleep (task trigger not read, I) |
| 14a | Breakfast question about Ethan (T859-T862) | 3 | A6 R50 | Laurie, Cassie, Monika | MP (I) | Event: E91 breakfast talk; from task names |
| 15 | Ethan searches 15 min (E99) | 3 | A7 R60 | Ethan | MP | Player act: ask Ethan about "rosa" (T112), then 4 turns |
| 15a | Password and dictionary (T1471, T1474) | 3-5 | A7 | Ethan | MP (I) | Place: arrive at Ethan's; player act: give the dictionary. T18 needs T1474 done (restriction bytes, l.34891-34925; D§6 #10) |
| 16 | Drunks; Saffy cuts one (E100-E102, T980 +6) | 3 | A4 R28 | Saffy, drunks | RT | Place: you see them on day 2 (E100 loop, T975) |
| 17 | Mugged, dizzy (E103, T981) | 3 | A4 R28 | Drunks | SS | Player act: punch the drunks |
| 18 | Cassie meets the spider (E113/E114, T1014 +6) | 3 | A6 R53 | Cassie | RT | Time: 9 turns after T997, then T998 |
| 19 | Jerrick and friends go down the subway (E124) | 4 | A8 R63 | Jerrick, Vin, Gill | SS | Time: 7 turns after T1213 |
| 20 | Monika buys a tomato (E128) | 4 | A8 R71 | Monika | RT | Player act: Monika comes with you (T1248); then 3 turns |
| 21 | Card in the crowd; Katryn watching (T1218, T15) | 3-4 | A8 R64 | Katryn | MP | Place: plaza on day 2 (needs T14; E125 loop at R64) |
| 22 | Cafe meeting; Dustin's warning (T1243-T1246) | 4 | A8 R67 | Katryn, Dustin | MP | Player act: go in, pick the cafe choice (choice 3 gives Katryn +3) |
| 23 | Cooking; Monika burns her hand (T1288-T1342) | 4 | A6 R51 | Monika | RT | Player act: help at home (+5) |
| 24 | Van chases you and Cassie (E163, T62-T64) | 4 | A2 R13 | Cassie | SS | Player act: take Cassie out on the bike (T5/T31) |
| 25 | Dinner; the knock (T1352, T1398-T1399) | 4-5 | A6 R50 | Monika, Cassie, Laurie | MP | Event/time: dinner starts (E159); knock 2 turns after E172 |
| 26 | Rain; Bengte's story (E189-E190, +2) | 3-4 | A8 R68 | Bengte | RT | Time: night of day 2 (T1475 raining) |
| 27 | Meeting at the site; Octal speaks (T18, E206, T1609) | 5 | A10 R83/R86 | Octal, Katryn | MP | Place + time: evening of day 2 at the site, after T1474 |
| 28 | Death trap; rescue (T1617; T1622/T1645/T1633) | 5 | A10 R86 | Octal, Katryn, Saffy | MP | Event: T1617 after Octal's talk; rescuer varies: Katryn T1622, Saffy T1645, or alone T1633 (Katryn +8, T1683) |
| 29 | Katryn kisses you on the road (T1684-T1689, +5) | 5 | A11 R88 | Katryn | RT | Place: the road home; she is optional |
| 30 | Ethan wounded; empty chair (T1697, T1700) | 5 | A7 R59 | Ethan | MP | Player acts: go home at dawn (T21), go to Ethan's, revive him |
| 31 | Cassie and Monika ask about Laurie (T1705) | 6 | A6 R50 | Cassie, Monika | MP (I) | Place: you enter the dining room |
| 32 | Peddler tells where the complex is (T1749-T1750) | 6 | A8 R69 | Peddler | MP | Player act: ask him twice; T906 needs T1750 |
| 33 | Josie on the porch (T1754-T1774) | 6 | A9 R79 | Josie, Jerrick | RT | Place: go to the estate after T22 |
| 34 | Pervert stalks Josie (T1778-T1802) | 6 | A8 R70-R75 | Josie, pervert | RT | Event: T1778 Josie in the plaza |
| 35 | Enter the complex; "That would be a mistake" (T24) | 6 | A12 R92 | unknown voice | MP | Place: ride to the valley (T906, needs T22) |
| 36 | Katryn on the monitor (E259, T1912, +3) | 7 | A12 R92 | Katryn | MP (I) | Time: 2 turns after T1819 (you enter the booth) |
| 37 | Laurie behind the forcefield (T23) | 7 | A12 R106 | Laurie, Katryn | MP | Event: cutscene chain after T24 |
| 38 | Chadwick attacks; Katryn steps in (E262-E266, T1949/T1950) | 7 | A12 | Chadwick, Katryn | MP | Time: 3 turns after T1858 (you open a door); spare +4 / kill +8 Katryn |
| 39 | Forcefield falls; reunion (T1953-T1956) | 7 | A12 R106 | Laurie, Katryn | MP | Player act: switch it off (Katryn talks, T1953) |
| 39a | Destroy the map (T1879, Laurie +5) | 7 | A12 R115 | none | RT | Player act (optional) |
| 40 | Octal on the roof; Dustin beaten (E270-E280) | 7 | A12 R116 | Octal, Dustin, Katryn, Laurie | MP | Event: 3 turns after T1970 (Dustin enters the corridor); T25 needs T23 |
| 41 | Octal flees; Saffy falls (E283-E286, T2033 catch +6) | 7 | A12 R116 | Octal, Saffy | MP (flight) / RT (catch) | Event chain after T2026 |
| 42 | Fate of Octal (T2037, T2040) | 7 | A12 R116 | Laurie, Katryn, Octal | MP | Event: after Laurie stops the helicopter (T2035) |
| 43 | The sunset (T2044) | 7 | A12 | Laurie | MP | Event: T2041 final scene |
| 44 | Aftermath at Ethan's; records deleted (T2190-T2199) | Epi | A7 R60 | Laurie, Ethan, Saffy | MP | Event: needs T25 done |
| 45 | The ending is chosen (T73, T2201) | End | n/a | one woman or none | RT (8 endings); MP (basic) | Event: T2201 "right before ending"; each ending needs score >= 40 |
| x | Jerrick at the Stein door (T1510-T1545) | 5-6 | A9 R78 | Jerrick | SS | Player act: knock |
| x | Aileen leaves the Game Center (T1503) | 5-6 | A1 R11 | Aileen | RT | Time: 10 turns after T1502; opens her love topic (l.202698) |
| x | Bengte opens the box, ring (T1732-T1733, +10) | 6 | A8 | Bengte | RT | Player act: give the box |
| x | Mascot service (T2045-T2053) | ? | A1 | Mascot | SS | Player act: give licorice ice cream |
