# The PK Girl: a source dossier

Status: ticket 06, 2026-12-16. Research done; awaiting the owner's read. Facts only: no design, no World, Scenario or Character text.

Line numbers (`l.N`) are lines of `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt` (the decoded text). `T<n>` is the n-th task of the file's task list, `E<n>` the n-th event, `R<n>` the n-th room (1-based, my numbering). Claims marked `inferred` or `guessed` are not read directly from the text.

## Summary

- The game has 7 chapters and an epilogue. A young man (the player, name chosen in play) goes for ice cream at the Majesty Mall in Rittersburg and sees Cassie Hemmings kidnapped by R.O.S.A., a psychic-research group.
- He rescues Cassie with her sister Laurie, shelters at Laurie's friend Monika, and spends three days among the mall, a bridge area, a plaza, an apartment, a mansion, an industrial site and the R.O.S.A. silo complex.
- Eight women carry a relationship score (max 60 each; 40 or more at the end gives that woman's special ending): Laurie, Cassie, Saffy, Monika, Aileen, Katryn, Bengte, Josie. The secret letters shown with the eight endings spell ICE CREAM in score order (inferred from reading the eight ending tasks; not run).
- The file holds 116 rooms, 29 characters, 332 timed events, 2,260 tasks and 1,770 text replacements (conversation lines and descriptions). Twelve characters have a portrait (11 in their own record, Katryn through a task); all eight scored women have one.
- The route notes the author wrote into the game as `ask <name> about hint` answers are in `relationship-scores.md`.
- Two scored characters are minors in the text: Cassie (16, l.203879; 17 in her ending, l.180289) and Josie (17, l.206660). See the open questions.
- Hard-coded structure: the chapter order, a three-day clock, one motorcycle trip menu (a to j) and eight ending tasks. Much of the game text is tied to the parser (commands, objects, puzzles).

## How to read the decoded text

- The file is ADRIFT 4 data, one field per line (CRLF). Order: header and start text (l.1-), 116 rooms (l.48-), 601 objects, 2,260 tasks (l.34147 is task T1, the help text), 332 events (l.182166-), 29 characters (l.202791-), 2 room groups, 92 synonyms, 187 variables (l.208355-), 1,770 text replacements (l.208443-211981), compile date. Known: read from the SCARE parser `/workspace/pk-girl/engine/scare/sctafpar.c` and checked against the file.
- Tasks whose command starts with `#` are the game's named steps (chapters, cutscenes, set-ups). Index: `chapters.md`.
- Conversation menus are text replacements named `[L-3,0,0]` (menu), `[L-3,0,1]` (line), `[LR-3,2]` (reply). A conversation's state number is the choice path: choice `c` from state `s` leads to `3*s+c`. See `conversations.md`.
- Variables named `<name>_doing`, `<name>_talk_situation` and `know_<name>` are each character's current activity, conversation and whether the player knows her name. Descriptions of rooms and characters change with these variables.
- **Correction (2026-12-16, found while preparing ticket 07).** In the extract `events.md`, each `where:` room is one lower than the room numbers of this dossier and of `rooms.md`. For example, E3 (Laurie on the bench) says R5 Software Shop, but the bench is in R6 Majesty Mall Center; E260 says R105, but Detainment is R106. Add 1 to an `events.md` room. This dossier's own room numbers are right (checked for E3, E260 and E272).
- I parsed the file with my own script (`/workspace/chronicler-engine/tmp/ticket06/parse.py`, scratch, not part of the repo). It read all 211,984 lines with no leftover.

## Extract files (full text)

All in `/home/node/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/`:

| File | Size | Holds |
|---|---|---|
| `chapters.md` | 57 KB | The chapter chain, full text of chapter-boundary cutscenes, index of all `#` tasks |
| `characters.md` | 165 KB | All 29 character records: description, starting room, walks, activities, every ASK ABOUT topic |
| `conversations.md` | 158 KB | All conversation trees (menus, lines, replies) by character and situation |
| `rooms.md` | 58 KB | All 116 rooms: full description, exits, alternative descriptions, grouped by area |
| `events.md` | 133 KB | All 332 timed events: starter, delay, place, texts |
| `relationship-scores.md` | 81 KB | What moves each of the 8 scores (tasks and conversation choices), the 9 endings in full, the in-game hints |

## 1. The story by chapter

Full cutscene texts and the chain of tasks are in `chapters.md`. The chapter titles are tasks T65-T72 (l.37176-37361). A title card shows after each cutscene that resets T6 (known, l.34259 ff.; the order is read from the restrictions, not run).

**The clock (known).** The game runs over three in-world days. Day 1 is the evening of Chapters 1-2, then the night at Monika's. Day 2 starts at T14 `awaken on the second day` (l.34679). Day 3 starts when you return home at dawn (T21, l.35007; its text: "It's early morning by the time you arrive back at Monika's house", l.35009).

**The player (known).** The player is a young man with a motorcycle and no stated name at the start; `player_name` is '(name unchosen)' (l.208436) until a girl asks. Laurie says "I never learned your name, did I?" (l.72297).

**Who causes what.** The player causes the choices below. Cutscenes and the events marked *auto* run on their own after a trigger task or a timer (known from the event starters in `events.md`).

### Chapter 1: An Evening of Incident (title l.37178)

- **Where.** Majesty Mall (R1-R11), then the roadside, the bridge, the hill, the bar and the alleys of Langston Bridge (R14-R29).
- **Who.** The player; Jerrick Stein and two friends (mall entrance); Laurie, Cassie and Monika (at the parlor); the ice cream shopkeeper; Aileen and Ray (Game Center); then, at the bridge, Gene, Samson, the bartender, Dustin, officers and Saffy.
- **What happens.** The player parks at the mall for ice cream (T9, l.34461). At the entrance Jerrick, "the rich boy", mocks him (T329, l.53571). The player can notice Laurie waiting on the bench (T250, l.46631). Three girls sit in the parlor: Laurie, Monika and Cassie (E3, l.182374). Two men in raincoats burst in and drag Cassie out (T301, l.52346). A helicopter lifts off (E13-E14). Laurie asks to use the player's motorcycle to follow it. The motorcycle has been sabotaged, but Laurie insists and it starts (T346, l.54167). They go to Langston Bridge (T361, l.55720). Laurie says "The helicopter went over that hill" (l.55953). The player explores the bridge, the bar (Gene, Samson, Dustin) and the alleys, and finds the way into the grey office building: the window (T509, l.64025).
- **How it ends.** The player and Laurie climb through the window into the foyer; the officer sees them; the alarm rings and shots follow (T509 text, l.64034).
- **Player or auto.** The kidnapping is *auto* (the player cannot stop it, text l.52348: "no one, not even yourself, is there to check the malefactors"). Bar, drink, shoplifting, the arcade and the ice cream are the player's own acts.

### Chapter 2: The Rescue of Cassandra (title l.37201)

- **Where.** Inside the grey building (R30-R41) and the cellar under it (R42-R47), then the alley and the hatch.
- **Who.** The player, Laurie, three kidnappers, Cassie, a security officer (foyer), Saffy (tied to a chair in the cellar's Side Room).
- **What happens.** The alarm and gunfire start at once (E31, E34). Laurie breaks down (T570, l.67268; E37 `Laurie falls to her knees`). The player finds a way down to the cellar (T13 `down into the cellar`, l.34642). Three kidnappers with a syringe go for Cassie (E41-E43, l.185531-185625). The player's blows and Laurie's anger (E47 `one turn after Laurie's fury`) put them down (T580 `all kidnappers down`, l.67851). Cassie and Laurie are reunited. Saffy sits tied to a chair in the Side Room; the player can free her and she leaves after a short talk (T663, l.76318; T666-T667; her lines l.209425-209443). The three climb the ladder through the hatch (T673, l.76771).
- **How it ends.** The three ride off into the night: "leaving Langston Bridge and its dark alleys behind" (T677, l.76937).
- **Player or auto.** The fight, whether to free Saffy, and the talk choices are the player's. The kidnappers' attack timing is *auto*.

### Chapter 3: Friends and Clues (title l.37228)

- **Where.** Monika's house (R48-R55) on the night of day 1. On day 2: free travel by motorcycle between the mall, the bridge, Monika's, Ethan's apartment, the plaza and (later) the other sites. The destinations are tasks T890-T906 (l.90893-92366): a Mall, b Bridge, c Monika's, d Ethan's, e Plaza, f Industrial, h Stein Estate, j the Valley.
- **Who.** The player, Laurie, Cassie, Monika; at the house, a kidnapper (placed in R55 at T678, l.77029); Ethan; Saffy; two drunks; Aileen, Ray, Quinn, Bengte and the plaza people.
- **What happens.** Laurie goes up to the door and Monika comes (E63-E64, l.186595); the girls enter and reunite (T796, T800, l.83957, l.84224). Monika asks "will you stay with us?" (T802, l.84415). The player sleeps on a mattress and has a dream of Laurie, Cassie, Monika or nobody (T824-T827). In the morning Laurie cooks breakfast (T833-T840); Cassie wakes and sits down (T857-T858); the breakfast talk ends with a question about seeing Ethan (T859-T862, l.88662-88788; inferred from the task names). At Ethan's, the player asks for help and Ethan works for fifteen minutes (E99, T964-T967). At the bridge on day 2 the player sees two drunks bothering a woman (T975, l.96340). Saffy cuts one drunk's cheek with her sword (E101, l.188439) and tells the player off (E102, l.188486). If the player punches the drunks, the two men beat him (T981, l.96923; E103 `dizzy from being mugged`). If he hits one with the blackjack, that man drops and the other runs (T980, l.96848). Cassie meets a spider at the house (T998, l.98430). In the plaza the player is handed a card, "Meet me in the cafe" (T1218, l.116882), and sees Katryn watching (T15, l.34776).
- **How it ends.** The card and the sight of Katryn (T15).
- **Player or auto.** Which place to visit, what to say, what to carry and whom to help are the player's. The knock, the girls' entry, the drunk fight and the card are *auto* once their trigger task is done.

### Chapter 4: A Suspicious Encounter (title l.37255)

- **Where.** The plaza district (R62-R75), the cafe (R67), then Monika's house for dinner.
- **Who.** The player, Katryn, Dustin, Monika, Cassie, Quinn, Bengte, the guitarist, the statue-man, the tomato vendor, Jerrick and friends (T1213, T1214 go to the subway).
- **What happens.** The player starts at the Intersection (T16, l.34811). Katryn, in the cafe, says "My name is Katryn" and asks him to meet her that night at a private place; her hand touches his under the table (T1243-T1244, l.118572-118621). Dustin, at another table, warns "she can't be trusted, Chief" (T1246, l.118820). Monika can come home with the player (T1248-T1256). Back at Monika's, the player can cook with her (E136-E149: onion, pepper, tomato, fajitas), take Cassie to the park, be chased by a van (T62-T64, E163), and sit down to dinner (T1352).
- **How it ends.** At dinner a knock sounds at the door and "nobody says a word" (T1398, l.128361).
- **Player or auto.** Whom to speak to, cooking and the trip to the park are the player's; the knock is *auto*.

### Chapter 5: The Enemy Revealed (title l.37282)

- **Where.** Monika's dining room (dinner of day 2), then the night: the industrial site's back door and the warehouse (R83-R87), the road at night (R88), and the walk home. The player may also use free travel at night (inferred).
- **Who.** The player, Monika, Cassie, Laurie (at dinner); Katryn, Octal and Saffy at the warehouse.
- **What happens.** A second knock sounds at the dinner table (T1399, l.128393). If the player answers, "just a couple of his buddies" are at the door (T1407, l.128689). At night the player reaches the industrial site's back door, which is open: "The time designated for your clandestine meeting with Katryn is at hand" (T18, l.34893). In the warehouse a man says, "I am Octalus Percy Defoe, head of the organization known as R.O.S.A" and adds "just last night" about the player's PK sighting (T1609, l.138867). He starts a trap: three machines drive together (T1617, l.139687). Katryn hauls the player out (T1622, l.139875), or Saffy pulls him over the bulldozer (T1645, l.140863), or he escapes alone (T1633, l.140271). Octal leaves if the player does not answer him (T1643, l.140802). The motorcycle is gone and the player walks home through the night (T19, l.34936; T1679, l.142628).
- **How it ends.** He reaches Monika's at dawn (T21, l.35009). On the road Katryn can walk up and kiss him (T1684-T1689, l.143042-143209). He finds Laurie gone and goes to Ethan's. Ethan lies hurt and says "He took her. Took Laurie!" (T1697, l.143696). Going down the stairs the player sees the empty chair by the monitor (T1700, l.143797). That task ends the chapter.
- **Player or auto.** Answering the door, whether to answer Octal, who saves him and the walk are the player's. The trap runs on its own once begun (known from the task chain).

### Chapter 6: Missing (title l.37309)

- **Where.** Ethan's den (R60) at the start (T22, l.35161), then Monika's dining room, then free travel by motorcycle (R1-R91 sites; the Stein Estate R78-R82, the plaza R62-R75, Ethan's R56-R61), then the road to Wautomec Valley (R89-R91).
- **Who.** The player, Ethan (wounded), Cassie, Monika, Dustin (waits outside Ethan's, T1752, l.149003), the umbrella peddler, Josie, Jerrick, Bengte, the pervert.
- **What happens.** Laurie is gone. Ethan says "A man....man with PK powers...just like Laurie..." (l.210010) and "That man made off with her. Forced some odd visor thingie onto her head" (l.210016). In the dining room Cassie jumps up: "did you find her, did you?" and Monika says "She'll turn up" but cannot keep the smile (T1705, l.144094). The peddler tells where the R.O.S.A. complex is: "Deep in a secluded valley" (T1749, l.148807); on the second ask he gives directions, two hours by motorcycle (T1750, l.148826). Josie waits on the Stein porch and is glad to see the player (T1755, l.149493); the player can throw a ball and sit with her on the swinging bench (T1762, T1765-T1773). Jerrick fetches her inside (T1774). Later, in the plaza, a pervert stalks her to the picnic area (T1779-T1782); the player can free her (T1785), walk her to the subway and ride her home (T1797-T1802). Bengte has a gift quest: if the player gives her a box she opens it and finds a ring (T1733, l.146517).
- **How it ends.** The player rides to the Valley (T906, l.92368; needs T1750) and enters the complex; a voice behind him warns, "That would be a mistake" (T24, l.35283).
- **Player or auto.** Which of Josie, Bengte and the others to visit on day 3 is the player's choice. The ride to the Valley needs the peddler's second answer and the dawn return (T906 requires T1750, T21, T22, l.92500-92508). The stalker scene is *auto* once Josie is in the plaza (T1778).

### Free-travel content of days 2-3 (known unless marked)

From T14 (day 2) the player can ride to six sites (section 4). Chapter gates are partly unclear; the scenes below are not fixed to one chapter (inferred).
- Ethan's: arriving starts the password task (T38 runs T1471, l.131950); the player can give him a language or dictionary software package (T1474, l.132048).
- Stein Estate: Jerrick answers the knock (T1512, l.134168) and pushes the player out (T1545, l.135708); further knocks give an annoyed Jerrick (T1518), the third day (T1519) and a plaza-excursion variant (T1520, l.134587).
- Aileen leaves the Game Center to wait for her ride (T1503, l.133887).
- Bengte: on the second night it rains and she tells her story (E189-E190, l.193480-193642).

### Chapter 7: Psychokinetic Showdown (title l.37336)

- **Where.** The silo and the R.O.S.A. complex (R92-R115), then the silo roof (R116).
- **Who.** The player, Laurie (in Detainment, then free), Katryn, Chadwick (complex administrator), Dustin, Octal, Saffy.
- **What happens.** People in white coats spill out of the building (T1808, l.154214). Katryn's face appears on a monitor: "You finally made it. And as you can see, there is nobody left in the building to deal with" (T1912, l.160704). In the Detainment room Laurie is behind a forcefield; Katryn steps in and explains that Octal put a band on Laurie's head and built the barrier (T23, l.35206). Chadwick attacks; Katryn intervenes (E262-E264, T1935-T1950). A transmitter in the player's hands stops Chadwick's attack (T1944, l.163538); the player can then spare him (T1949) or finish him (T1950, l.163876). The forcefield falls and Laurie runs into his arms (T1956, l.164407). On the roof, Octal confronts them. Dustin pulls a .357 and tries to cock it (T1983, l.166273); Octal beats him (E280, T1998-T1999). Octal calls his knives; Katryn shouts "Use the battery!" (T2023, l.167763). Laurie turns Octal's knives against him (T2023-T2025; one text applies if she holds the PK battery). Octal runs to his helicopter and lifts off (T2029-T2030). Saffy appears, grabs the rail, loses her grip and falls twenty feet; she is not badly hurt (T2031-T2034, l.168019-168156). Octal turns the helicopter to ram them; Laurie, holding the PK battery, stops its tail rotor (T2035, l.168185). Laurie: "He is a terrible man but he ought not to die" (T2037, l.168265). Katryn says to put him in the cell he held Laurie in (T2040, l.168390).
- **How it ends.** Laurie rests in the player's arms and watches "the close of the first of many sunsets in a new world of hope for her and her sister" (T2044, l.168486).
- **Player or auto.** Whether to fight Chadwick, whether to strike Octal, and how to treat Katryn are the player's. The roof sequence after Laurie's counter-attack is *auto*.

### Epilogue: "One week later . . ." (title l.37363)

- **Where.** Ethan's den.
- **Who.** Laurie, Ethan, Saffy (if she survived), the player. Cassie is at the mall.
- **What happens.** Laurie and the player visit Ethan, whose wounds are bandaged (T2190, l.179495). If Saffy is alive she says R.O.S.A. "will not trouble us anymore" (T2191, l.179549). Laurie hopes Katryn does differently from Octal (T2196, l.179669). Ethan breaks into the R.O.S.A. network and deletes the records of the kidnapped girls (T2197-T2199, l.179697-179743). Laurie says "I've never felt this free" (T2199, l.179743). Ethan's piranha died; he must replace her (same task).
- **How it ends.** T2201 `right before ending` (l.179813) runs the ending task T73 (l.37388), which picks one of the nine endings (section 3).

## 2. The cast

All 29 character records, with every ASK ABOUT topic, are in `characters.md`. Conversation trees are in `conversations.md`. Below: the eight women with a score, then the others. Line numbers point to the decoded text. "Record" is the first line of the character's record; the description sits about five lines below it.

**The player (known).** The "you" of the text. A young man with a motorcycle. He has no name until a girl asks; `%player_name%` then fills the lines. The women call him "boyfriend" (Josie, l.206719), "Chief" (Dustin, l.204787), "darling" (Katryn, l.206506) and "bro" (Quinn, l.205769 "main bro").

**The cast also speaks about the game (known).** In many ASK ABOUT replies the characters talk as actors in a film made by "the director" (Robert Goodwin, nicknamed "Hanadorobou"): Monika, "Laurie was telling me after we finished filming" (l.203542); Ethan, "Monika and I were talking between scenes" (l.205435); Josie, "I had a crush on the director" (l.206763); Katryn, "the director and I have been having an affair" (l.206590); Saffy and Dustin complain about their lines (l.205236, l.204859). They also joke about the IF Competition, ADRIFT and a sequel. These topics sit beside the in-story ones and do not change the plot (inferred from reading the topics; the task field is 0 for most).

### The eight women with a score

Scores are in section 3. Descriptions are the ones shown in play; Laurie, Monika, Cassie and Ethan have two or more, chosen by a variable (l.211791-211806).

**Laurie Hemmings** (record l.203402; ending l.180234; portrait `laurie.jpg`).
- Look: "She is clothed in a silky blue dress. Long vibrant hair cascades over her shoulders" (l.211792). In the complex she has "some bruises" (l.211794).
- Age: "I am 19" (l.203114).
- Voice: formal, no contractions. "I cannot talk tell you anything about myself now.  There is no time!" (l.202958; the doubled word is in the source).
- Situation: Cassie's elder sister and a strong PK user (psychokinesis, moving things by thought). Her father owned a motorcycle (l.203074). She likes to knit and her favourite band is "Spitz" (l.203102, l.203078). She chases the kidnappers with the player, shelters at Monika's, is taken by Octal between Chapters 5 and 6 and is held in the silo (section 1).
- Relationships (all topic text): Cassie, "the best younger sister I could have had" (l.202965); Monika, "the first friend I made when we moved here" (l.202969); Ethan, "I knew him in middle school. I think he...had a crush on me" (l.202998); Saffy, "we both have the same power" (l.202997); Octal, "the one who took me" (l.202985); Katryn, "I am not a good judge of these kind of things" (l.202989).

**Cassie (Cassandra) Hemmings** (record l.204279; ending l.180289; portrait `cassie.jpg`).
- Look: "a cute girl about three years younger than her sister, with a white bow in her hair" (l.211802).
- Age: "Cassandra Hemmings, age 16" (l.203879). Her ending says she is 17 (l.180289; see open questions).
- Voice: bubbly, many exclamations. "Ice cream is what makes the world go round" (l.203906). Her hobby is "eating ice cream" (l.203879).
- Situation: kidnapped at the parlor in Chapter 1, rescued in Chapter 2, stays at Monika's. "Having been kidnapped in the very same shop seems not to have affected her one tiny bit" (l.203902). Has weaker PK than Laurie (Monika, l.203438). Fears spiders (l.204030; E113-E114).
- Relationships: Laurie, "My sister is the greatest!" (l.203882); Monika, "Laurie's best best friend" (l.203886); the player, "a great big brother" (l.204050).

**Monika** (record l.203853; ending l.180460; portrait `monika.jpg`).
- Look: "Her eyes are tender, her smile warm, her demeanor equable" (l.211798).
- Age: "I'm only 20" (l.203530).
- Voice: warm, calm. "My food is %player_name%'s food.  Think like that!" (l.203458).
- Situation: Laurie's best friend. She works as a receptionist at a clinic (l.203482). Her grandmother left her the house (l.203434). She is LDS (Mormon), joined two years ago (l.203534). She says "Yes, for dinner I'm making chicken fajitas" (l.203454). She burns her hand while cooking (l.203578).
- Relationships: Laurie (met "at a social event some months ago", l.203430); Cassie; Ethan, whom she has not met (l.203446).

**Saffy (Saffron Lee)** (record l.205331; ending l.180515; portrait `saffy.jpg`).
- Look: "young, yet mature beyond what her appearance might imply. The fiery red eyes..." (l.205119). She carries a sword (E101, l.188439; her topic l.205196).
- Age: "18" (l.205192).
- Voice: curt. "I've none." about friends (l.205208). "Revenge. I want revenge." (l.205220).
- Situation: a PK user who hates R.O.S.A.: "There is a price to be paid for all that they have done" (l.205132). Katryn says Octal took her "recently, against my admonition" (l.206502). The sword was her father's gift (l.205196). Her home town is Rittersburg (l.205184). The player finds her in the cellar in Chapter 2, sees her fight the drunks on day 2, and she saves him in the warehouse in Chapter 5 (T1645).
- Relationships: Laurie and Cassie, "They're <i>your</i> girls... not a concern of mine" (l.205149); Octal, "I utterly despise him" (l.205143); Katryn, "not without blame" (l.205145); the player, "The debt that I owe you, yeah, I'm not forgetting it" (l.205257).

**Aileen** (record l.202791; ending l.180576; portrait `aileen.jpg`).
- Look: "pretty, brown-haired, and has lovely eyes... she speaks slowly and stammeringly" (l.202633).
- Age: "I'm 17" (l.202743).
- Voice: shy, with "..." pauses. "I...I'm not very interesting... Am I?" (l.202675).
- Situation: works at the Game Center in the mall. "I wish I didn't have to work so much" (l.202666). Collects stuffed animals; the hint says to find six (l.202758).
- Relationships: Ray plays the machine every day (l.202642); "I don't think she likes me, but I don't care" says Ray (l.206929).

**Katryn Bellacue** (record l.206463; ending l.180753; portrait `katryn.jpg`, found at l.182163 outside her record).
- Look: "a black leather jacket beneath which is a stylish white dress" (l.206469).
- Age: "not less than 25 and not more than 30" (l.206546).
- Voice: formal, ironic, "darling". "Do not ask such ponderous questions" (l.206514).
- Situation: assistant director of R.O.S.A., "right hand woman to the leader" (the peddler, l.207018). R.O.S.A. "was founded ten years ago by a man named 'Terrance Carter'" and she joined as a subject (l.206482). She was Dustin's girlfriend when she joined (l.206498). She does not approve of all R.O.S.A. does (l.206570). She meets the player in Chapter 3 and 4 and in the complex in Chapter 7.
- Relationships: Octal, "does not realize" what leading needs (l.206478); Dustin (l.206498); Chadwick, "I do not care for him at all" (l.206522); the Hemmings girls (l.206490); the player, "I think that you may be different" (l.206494).

**Bengte** (record l.205977; ending l.180808; portrait `bengte_smaller.jpg`).
- Look: "a lovely green dress that verges on being out of place... an air of dreaminess" (l.205806).
- Age: "I am 22 years old" (l.205875).
- Voice: soft, formal. "I have never had a serious boyfriend. It's...a distant thing." (l.205843).
- Situation: sells trinkets and charms at the East Plaza. "I'm...usually hungry" (l.205832). Her story is told on the rainy second night (E189-E190). A treasure quest ends with a box that holds a ring (T1733, l.146517).
- Relationships: Quinn, "I've always admired Quinn's artistic talent" (l.205815). I found no tie to R.O.S.A. in her topics.

**Josie (Joseline Stein)** (record l.206830; ending l.180869; portrait `josie_smaller.jpg`).
- Look: "Petite, dainty, and cute as peaches" (l.206654).
- Age: "My name is Joseline Stein, age 17" (l.206660).
- Voice: bubbly, exclamations, calls the player "boyfriend". "Let's do it... Get married, why that sounds like <i>heaps</i> of fun!!" (l.206756).
- Situation: Jerrick's younger sister, rich, likes tennis, ballet, shopping, baseball (l.206660-206676). "Oh, that horrid pervert" (l.206690). The player can throw her a baseball, be stalked-and-rescued in the park and take her home (T1754-T1802). She says she "doesn't play into the main story at all" (l.206760).
- Relationships: Jerrick, "He's my brother!" (l.206679); the player.

### The other characters

| Character | Record | Portrait | What the record says |
|---|---|---|---|
| Ethan | l.205345 | `ethan.jpg` | Hacker, 19, "the same age as Laurie" (l.205411). "The only woman for me is Laurie" (l.205379). Keeps a piranha named Laureen (l.205391). Two descriptions: well, then wounded (l.211804, l.211806). |
| Octal (Octalus Percy Defoe) | l.206844 | `octal.jpg` | Head of R.O.S.A. "His manner is all confidence" (l.206851). Has no ASK ABOUT topics; he speaks in cutscenes. The peddler: he has "a special interest" in Laurie (l.207014). After the fight: "Bloody, beaten, and humiliated" (l.206853). |
| Dustin | l.204772 | `dustin_smaller.jpg` | "A tall young man of dark complexion. His manner is aloof" (l.204778). Wants Octal gone (l.204795). Calls the player "Chief". Beaten by Octal in Chapter 7 (l.204780). |
| Jerrick Stein | l.206211 | `jerrick_smaller.jpg` | "The very picture of snideness" (l.206215). "I, Jerrick Stein, can have any woman that I desire." (l.206228). Appears first at the mall (l.53573). |
| Chadwick | l.207422 | none | Complex administrator, "a man short of stature who wears a magenta-colored suit" (l.207429). Only reply: "You will get nothing out of him!" (l.207434). |
| Ray | l.206882 | none | Arcade kid, "high-school age" (l.206888). "Life is about being the best there is (at Street Scrapper)." (l.206921). |
| Quinn | l.205646 | none | Plaza painter; calls everyone "bro" (l.205769). |
| Gene | l.204507 | none | Bar regular in blue work clothes, "a good-natured fellow" (l.204512). |
| Samson | l.204633 | none | Bar regular, "a continual scowl on his face" (l.204639). |
| The bartender | l.204354 | none | "in his forties, has a dull face and a big pot belly" (l.204358). Gives hints on Chapter 1 (l.204427). |
| The umbrella peddler | l.207000 | none | Old man with umbrellas on his back (l.207005). Explains R.O.S.A., Octal, Katryn, Dustin, Carter and Chadwick (l.207010-207042). |
| The statue-man | l.206103 | none | Plaza mime. "You'll want to ask that question to the umbrella peddler." (l.206119). |
| The guitarist | l.205991 | none | Plaza busker; a hat of coins is a small puzzle (T1126). |
| The ice cream shopkeeper | l.202805 | none | Runs "Heavenly 21" (l.202848). |
| The tomato vendor | l.205572 | none | "a short balding man missing many of his teeth, but grinning perpetually" (l.205577). |
| The pervert | l.207371 | none | "a middle-aged man with a round head, tiny eyes, a shady complexion" (l.207376). Stalks Josie. |
| The kidnapper | l.205078 | none | One record for the three men in dark raincoats (l.205084). |
| The security officer | l.204971 | none | "big ears and a Hitler moustache" (l.204977). Guards the foyer in Chapter 2. |
| The drunks | l.205538 | none | Two men on the bridge street; one in formal clothes (l.205543). |
| The stray cat | l.204293 | none | "a dirty scrawny little thing" (l.204298). |
| The Mascot | l.206388 | none | A panda costume; "I only grant the one service of your choice in exchange for licorice-flavored ice cream" (l.206398). Choice 1 pays $3 (T2050); choice 2 adds +1 to every score (T2051, l.168752 ff.). |
| Terrance Carter | no record | none | R.O.S.A.'s founder, dead; named by Katryn, the peddler and Dustin (l.206482, l.207038, l.204839). |

**Portraits (known).** Eleven records name a picture file: Aileen, Laurie, Monika, Cassie, Dustin, Saffy, Ethan, Bengte, Jerrick, Josie and Octal. Katryn's file name sits outside her record (l.182163), so twelve characters have a portrait. All eight scored women have one. The web player shows a portrait pane (`/workspace/pk-girl/src/ui/PortraitPane.tsx`); the game file `/workspace/pk-girl/public/game/the_pk_girl.taf` holds the images. I did not extract any.

## 3. The relationship routes

Full lists (every task, conversation choice, condition and text) and the nine endings in full are in `/home/node/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/relationship-scores.md`. Here is the shape; numbers are the task's score change.

**How the scores work (known).**
- Eight variables `laurie_score` ... `josie_score` (l.208355-208376). "All scores are out of a possible 60" (T101, l.38334).
- A task sets `change_score`, then runs `# change <girl> score` (T2142-T2149, l.177621-177985). A switch (`display_scoring`, T74-T75, l.37444-37469) shows or hides the line "(<girl> score increased by N)".
- The help text (T1, l.34150) says choices in conversation, tasks and reactions to events move the scores. The ending needs a score of 40 or more (l.34170; each ending task tests `>= 40`).
- Scores can fall. Vomiting in front of the girls, shoplifting, being arrested and hitting people cost points (examples below).
- Shared costs: T464 (l.62485) sets -6 and each girl who sees the vomit loses 6 (T465-T472, l.62526-62757). Being "busted by cops" costs Cassie -5, Monika -5, Aileen -5 and Josie -3 (T1498-T1501, l.133732-133831).
- "Love charm": T2203-T2210 (l.179911-180161) add +3 to the girl named in `charm_girl`. Bengte sells love charms: "They can bring success to any romance in the wishing" (l.205863).
- The SCORE command lists the scores (T76, l.37494; T101, l.38329).
- Count of ways to gain points, from my parse: Laurie 11 task rows and 18 conversation rows; Cassie 21 and 3; Saffy 9 and 10; Monika 11 and 12; Aileen 12 and 20; Katryn 14 and 4; Bengte 21 and 8; Josie 15 and 10. Not all can be earned in one game (inferred).

**The ending (known).** T73 `# ENDING` (l.37388) runs the eight ending tasks in this order: Laurie, Cassie, Monika, Saffy, Aileen, Katryn, Bengte, Josie, then the basic ending. Each needs its score at 40 or more and `name_of_girl == 'no girl'`. The first that passes sets the name and blocks the rest (inferred from the restrictions: if two scores pass 40, the earlier in that order wins). Saffy's, Aileen's, Bengte's and Josie's endings also need `know_<name>` to be 2, 1, 1 and 2 (l.180513, l.180574, l.180806, l.180867). The final screen prints the score and "You got <girl>'s ending" with a secret letter (T2221-T2223, l.180968-181040). The letters, in the order Laurie, Cassie, Saffy, Monika, Aileen, Katryn, Bengte, Josie, spell ICE CREAM (inferred).

All endings start the same: the player rides up to a quiet house "early in the evening" (l.180234, l.180930). In the basic ending Cassie opens the door and says Laurie left for college in Kaynes two days ago; Laurie leaves a letter (l.180930).

### Laurie (ending T2212, l.180232)

- **Raises.** Hug her in the Copy Room, +3 (T566, l.66916). Comb her hair in the bedroom, +5 (T1468, l.131623). Destroy the map in the Repository, +5 (T1879, l.159100). Give Ethan the password software, +5 (T1959, l.164519). Punch Octal, +3 (T2021, l.167659). Put an air freshener in Ethan's den, +3 (T2200, l.179769). 18 conversation choices give +2 or +3 (for example l.50157-50482).
- **Lowers.** Take a coin from the fountain, -2 (T142, l.40670). Shoplift with her near, -4 (T166, l.41546). Swim in the pool, -1 (T247, l.46545). The vomit, -6 (T465). A few conversation choices give -1 or -2.
- **Ending.** The player comes to the Hemmings house in the evening; Laurie is the one he thinks of (l.180234; letter I, l.180232 actions).

### Cassie (ending T2213, l.180287)

- **Raises.** Hit or kick the kidnappers, +3 each (T601-T615, l.69890-71748). Get a plum from her, +2 (T843, l.87348). Crush the spider, +6 (T1014, l.99306). Her remark when leaving Monika's, +5 (T1355, l.124718). Take her to the park path, the courtyard and wake the statue, +3 each (T1367-T1372). Give her ice cream: a bar +3, a cup or a bowl +6 (T2069-T2072, l.170133-170508). Hug her, +3 (T2123, l.175132).
- **Lowers.** Not paying, -2 (T1063, l.101550). Cops, -5 (T1501, l.133831). The vomit, -6 (T466).
- **Ending.** Evening; Cassie says "I'm 17 now" (l.180289; letter C). 

### Saffy (ending T2215, l.180513)

- **Raises.** Talk to her in the warehouse, +6 (T652, l.75020). Chat a lot with her, +5 (T662, l.76274). Release her from the Side Room, +5 (T663, l.76308). Hit a drunk with the blackjack, +6 (T980, l.96843; her hint says to "deal with the drunks", l.205224). Give her the photo, +5 (T989, l.97823). Push her in the warehouse, +6 (T1648, l.140970). Catch her when she falls, +6 (T2033, l.168096).
- **Lowers.** The vomit, -6 (T468).
- **Condition.** `know_saffy == 2` (l.180513).
- **Ending.** Late afternoon (l.180515; letter E). Her hint also says "there is a short scene with me at the end" (l.205224).

### Monika (ending T2214, l.180458)

- **Raises.** Ride her home, +6 (T30, l.35568; it needs `go_home_with_monika == 1`). Put the mattress on the floor, +3 (T805, l.84567). Cook with her; she praises him and burns her hand, +5 (T1342, l.123743). Give her peas (so named in the task), +8 (T1348, l.124134). Give her fajita seasoning, +5 (T1381, l.127101). Put a glass in the cupboard, +3 (T1412, l.128847). Give her the blow dryer, +5 (T1452, l.130571). Wipe her counter, +3 (T2082, l.171562).
- **Lowers.** Cops, -5 (T1498). The vomit, -6 (T467).
- **Ending.** Evening at Monika's house (l.180460; letter C). Her hint: cook with her; look for her in the plaza in Chapter 4 (l.203522).

### Aileen (ending T2216, l.180574)

- **Raises.** Read the strategy guide in the Game Center, +5 (T121, l.39118). Move the pinball machine, +5 (T1023, l.99676). Give her a stuffed animal, +5 each (six): bunny, elephant, unicorn, dolphin, squirrel, aardvark (T2088-T2093, l.171972-172787).
- **Lowers.** Hit Ray, -2 (T126, l.39455). Cops, -5 (T1499). The vomit, -6 (T469).
- **Condition.** `know_aileen == 1`. Her love topic opens after T1503 (l.202698).
- **Ending.** Evening (l.180576; letter R).

### Katryn (ending T2217, l.180751)

- **Raises.** The cafe talk, +3 if the player picks choice 3 (T1243, l.118572). Saved yourself in the warehouse, +8 (T1683, l.143010). Be kissed on the road, +5 (T1689, l.143209). See her on the monitor, +3 (T1912, l.160702). Disable Chadwick, +4; finish him, +8 (T1949-T1950, l.163836-163876). Katryn clutches you, +10 (T2000, l.166793). Strike Octal: with the head +5, the knee +5, put the band on him +5 (T2019, T2020, T2039). Hug +2, kiss +3 (T2135-T2136).
- **Lowers.** The vomit, -6 (T471).
- **Ending.** Morning; she shows a large office next to hers (l.180753; letter E). Her hint: meet Dustin in Chapter 1 and finish his task (l.206598).

### Bengte (ending T2218, l.180806)

- **Raises.** Gifts of food and a pillow: +1 to +2 each (T1093-T1102, l.105453-106909). Her story in the rain, +2 (T1112, l.108517). An umbrella, +5; a blanket, +2 (T1480-T1481). The box, +10 (T1732, l.146439). Paintings, +5; a necklace, +3 (T2059-T2060). Give her a romance-video notice, +2 (T2056-T2057, l.169219).
- **Lowers.** The vomit, -6 (T470).
- **Condition.** `know_bengte == 1`.
- **Ending.** Midday (l.180808; letter A). Her hint: give things and find money, then help her dream, which starts on the second rainy night (l.205903).

### Josie (ending T2219, l.180867)

- **Raises.** Come to the door after the plaza trip, +3 if `jerrick_annoyed` is 17 (T1520, l.134587). Ask her about favourites, how long she has lived here and a date, +1 each (T1562-T1564). Throw her a ball, +5 (T1762, l.149917). Meet her at the subway, +2 (T1797, l.153487). Take her home, +5 (T1800, l.153611). Give a blouse, +6; a flower, +3 (T2074-T2076, l.170704-170900). Hug her hand or hug +3 each; kiss +5 (T2118-T2122).
- **Lowers.** Attack the pervert, -10 (T1790, l.153095). Cops, -3 (T1500). The vomit, -6 (T472).
- **Condition.** `know_josie == 2`.
- **Ending.** Evening (l.180869; letter M). Her hint repeats the route (l.206739).

### The basic ending (T2220, l.180928)

If no score reaches 40, the game ends with a plain final scene (known; l.180930).

### The in-game hints (known)

Each character's reply to `ask <name> about hint` is in `relationship-scores.md`. They are the author's route notes and are the shortest summary of each route.

## 4. The places

There are 116 rooms (R1-R116, my numbering by file order). The full descriptions and exits of all of them are in `/home/node/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/rooms.md`. The area grouping is mine (inferred from room names, the exits and the day-2 destination tasks); the file has only two room groups. The chapters per area are inferred from section 1. Each room line gives the first sentence of its long description (known, decoded text), shortened.

**Travel (known).** From day 2 the player can travel by motorcycle: tasks T890-T906 (l.90893-92366) with destinations a Mall, b Bridge, c Monika's, d Ethan's, e Plaza, f Industrial, h Stein Estate, j the Valley (the Valley needs the peddler's answer, T906 / T1750).

### Majesty Mall (and its front)

Used in: Ch1 (start); free travel on days 2-3 (destination a); Cassie goes there in the epilogue (inferred).

- **R1 Front of Mall (l.48)**, l.49: Although four-wheeled vehicles do pass through, this autonomous spot of pavement is too narrow a place for them to stall.
- **R2 Mall Entrance (l.67)**, l.68: You stand at the mall's canopied entrance.
- **R3 Majesty Mall South End (l.89)**, l.90: The interior of the mall is spacious, with several yards separating the shops on the west from the shops on the east.
- **R4 Bookstore (l.117)**, l.118: This is only an average-sized bookstore, but it gets good business.
- **R5 Software Shop (l.152)**, l.153: The latest software for your personal computer is available here, arrayed on shelves.
- **R6 Majesty Mall Center (l.171)**, l.172: This, the center of the mall, is occupied and graced by a beautiful fountain around which is a bench that patrons may sit on to rest or to wait for acquaintances.
- **R7 Ice Cream Parlor (l.199)**, l.200: The ice cream served in this shop is excellent; it more than justifies a trip to this mall, even if the route is slightly out of the way.
- **R8 Women's Clothing Store (l.218)**, l.219: For the female shopper, fashion here abounds.
- **R9 Majesty Mall North End (l.253)**, l.254: This is the northernmost end of the mall, and the part with the least amount of shopper activity.
- **R10 Jewelry Shop (l.278)**, l.279: Expensive jewelry waits patiently in glass cases to be purchased by folks with too much money on their hands.
- **R11 Game Center (l.297)**, l.298: This dark room is alive with the lights and sounds of recreational machines.

### Interstitial rooms used by cutscenes

Used in: Ch1 and others (holding rooms for cutscenes) (inferred).

- **R12 Press Enter (l.332)**, l.333: 
- **R13 Pursued (l.348)**, l.349: You are riding your motorcycle through the streets in daylight.

### Langston Bridge area: streets, bridge, hill, bar

Used in: Ch1; day 2 (the drunks, R28); Ch5 (the bar at night) (inferred).

- **R14 Roadside (l.364)**, l.365: This is the north side of a road that runs east to west on the outskirts of the city.
- **R15 Bridge Landing (l.383)**, l.384: The bridge that supports the road that you traveled by to reach these parts of the city begins here and continues on to the east.
- **R16 On the Bridge (l.408)**, l.409: You are standing on a magnificent suspension bridge that crosses over a still river.
- **R17 Top of the Hill (l.427)**, l.428: You are at the top of a grassy hill that overlooks the city to the north and west, and the river to the east.
- **R18 Bottom of the Hill (l.452)**, l.453: Down here where the slope lessens, very little can be seen of the city, the river, or anything.
- **R19 Vacant Lot (l.477)**, l.478: This is a small parking lot, or something of that nature.
- **R20 Deserted Street (l.515)**, l.516: This back street runs through a mostly deserted part of town.
- **R21 Near the River (l.543)**, l.544: There is a sign here to mark that the road ends.
- **R22 Abandoned Gas Station (l.562)**, l.563: A run-down building identifiable as a gas station occupies this area, the door lying directly north.
- **R23 Street in Front of Bar (l.584)**, l.585: The street continues on east and west.
- **R24 Bar (l.628)**, l.629: The interior of this simple bar is dimly lit by two lights hanging from the ceiling.
- **R25 Pool Room (l.650)**, l.651: This back room of the bar has little to offer to anyone who is not a fan of pool.
- **R77 Inside the Gas Station (l.1996)**, l.1997: There really isn't much left here, just several empty shelves and a cash register.

### The building by the bridge (kidnappers' building): alleys, halls, windows, offices

Used in: Ch1 (the entry); Ch2 (inferred).

- **R26 Alley East of Building (l.685)**, l.686: This is the east side of the large grey building.
- **R27 Street in Front of Building (l.720)**, l.721: The lonesome street continues on east and west.
- **R28 Street End (l.761)**, l.762: The street ends at a chain-linked fence that angles west and north, blocking further passage in those directions.
- **R29 Alley West of Building (l.783)**, l.784: This is the west side of the large grey building.
- **R30 Security Check (l.802)**, l.803: This is the foyer of the large building, now apparent to be just a large office building.
- **R31 Long Hall North (l.824)**, l.825: You are in the hallway of an office building running north to south and you don't have a lot of time to look around!
- **R32 Long Hall South (l.843)**, l.844: You are in the hallway of an office building running north to south and you don't have a lot of time to look around!
- **R33 Hallway Junction (l.865)**, l.866: This is where the north-south hallway ends.
- **R34 Long Hall East (l.887)**, l.888: The hallway continues east and west, with the entrance to some darkened room to the south.
- **R35 Supply Room (l.909)**, l.910: Light from the hallway north of you allows you to quickly observe the following features in this closet-type room.
- **R36 Standing Outside the East Window (l.931)**, l.932: You are standing on a windowsill that continues to the west.
- **R37 On the Windowsill (l.953)**, l.954: You are standing on a windowsill, hugging the north wall to keep from falling.
- **R38 Standing Outside the West Window (l.975)**, l.976: You are standing on a windowsill that continues to the east.
- **R39 Copy Room (l.997)**, l.998: There are no furnishings here other than a copy machine in one corner and stacks of papers all around.
- **R40 Meeting Room (l.1022)**, l.1023: This large room looks to be a sort of meeting room.
- **R41 An Office (l.1041)**, l.1042: This is a one-person office with a nice carpet and a desk.
- **R76 Below the Window (l.1977)**, l.1978: You are standing in a crevice between two walls of separate adjoining parts of the building.

### The cellar under the building

Used in: Ch2 (inferred).

- **R42 Cellar Passageway (l.1079)**, l.1080: You stand in a short cellar passageway full of shadows cast by light from around a corner up ahead.
- **R43 Behind the Furniture (l.1098)**, l.1099: This is where the cellar passageway from the south opens into a spacious room to the west.
- **R44 Cellar Main (l.1136)**, l.1137: The main body of the cellar is a very large room that contains a good deal of spare office furniture lying about in a less than organized fashion.
- **R45 Cellar Annex (l.1158)**, l.1159: Light cast from the large room to the south permits some visibility in this dark cellar passageway that leads north.
- **R46 Passageway End (l.1183)**, l.1184: The passageway ends here at a ladder ascending to a circular hatch on the ceiling.
- **R47 Side Room (l.1202)**, l.1203: From the look of the moldering walls it is clear that this room was recently added on.

### Monika's house

Used in: Ch2 (arrival); Ch3; Ch4 (dinner); Ch5; Ch6 (morning of day 3) (inferred).

- **R48 Front of Monika's House (l.1221)**, l.1222: The house before you is not large, nor is it attractive in any way other than in the domestic atmosphere that permeates it, made possible by cleanliness and simple feminine decor.
- **R49 Living Room (l.1240)**, l.1241: Monika's living room is satisfactorily filled with the amenities that any home sweet home must include, such as a couch, a coffee table, a rug, and wall decorations adorning the walls.
- **R50 Dining Room (l.1265)**, l.1266: A dining table stands before a broad window with curtains, which serves to make mealtimes pleasant when the weather is nice, and comfortable when it is not.
- **R51 Kitchen (l.1287)**, l.1288: Monika's kitchen sports the usual accommodations, including a counter, a sink, and a stovetop.
- **R52 By the Stairs (l.1309)**, l.1310: The stairway here ascends up to a second floor.
- **R53 Bedroom (l.1337)**, l.1338: This small room contains only a bed and a nightstand with a mirror.
- **R54 Upstairs (l.1372)**, l.1373: The upstairs is more like a pantry.
- **R55 Monika's Room (l.1394)**, l.1395: Besides a bed and a dresser, there are many female furnishings in the room that serve to make it liveable as well as presentable.

### Ethan's building and apartment

Used in: Ch3 (day 2); Ch5; Ch6; epilogue (inferred).

- **R56 Front of Ethan's (l.1413)**, l.1414: You stand at a plain concrete apartment complex.
- **R57 Apartment to the Left (l.1438)**, l.1439: The door to somebody's apartment is here to the south.
- **R58 Apartment to the Right (l.1457)**, l.1458: The door to somebody's apartment is here to the south.
- **R59 Inside Apartment (l.1476)**, l.1477: The interior of Ethan's apartment is hopelessly messy.
- **R60 Ethan's Den (l.1533)**, l.1534: The downstairs of Ethan's apartment is only slightly less cluttered than above.
- **R61 Ethan's Kitchen (l.1568)**, l.1569: So much rotten food is here than it is questionable whether or not it is safe merely to be standing in this room.

### The plaza district (monument, subway, avenue, cafe, plazas, park)

Used in: Ch3 (the card); Ch4; Ch5; Ch6 (Josie, Bengte, the peddler) (inferred).

- **R62 Monument (l.1587)**, l.1588: Some kind of modern artistic structure stands here on the grass beside the street.
- **R63 Subway (l.1609)**, l.1610: A ramp descends to the entrance to a subway.
- **R64 Intersection (l.1631)**, l.1632: You stand in the midst of a spacious four-way crossing for pedestrians only.
- **R65 Avenue (l.1675)**, l.1676: Small shops line the side of the walk through this, the trendier part of the city of Rittersburg.
- **R66 By the Cafe (l.1716)**, l.1717: The avenue from the west ends here beside a fashionable cafe with a row of rose bushes in front.
- **R67 Cafe (l.1741)**, l.1742: The interior of this cafe is lit primarily by a tiny window on the east wall; the place really doesn't seem to require any more lighting than that.
- **R68 West Plaza (l.1760)**, l.1761: This is the west end of a friendly cobblestone thoroughfare several yards wide that continues on to the east.
- **R69 Center Plaza (l.1798)**, l.1799: Colored cobblestones have been arranged on the ground so as to create a stylish image of a handsome tree, or at least that's how it appears from where you are.
- **R70 East Plaza (l.1823)**, l.1824: Although the cobblestone ends here, a separate paved area begins to the east.
- **R71 Tomato Stand (l.1864)**, l.1865: A tomato stand has been set up here, with many ripe and juicy-looking tomatoes on display.
- **R72 Private Courtyard (l.1889)**, l.1890: Whose courtyard this is one cannot say, but it is beautiful to behold.
- **R73 Skateboarders (l.1905)**, l.1906: Half a dozen young folks are using this spacious concrete area to do some serious skateboarding.
- **R74 Park Path (l.1930)**, l.1931: Here a path winds from south to east pleasantly amidst a natural arrangement of oaks.
- **R75 Picnic Area (l.1952)**, l.1953: Resting beneath a wooden shelter that is elevated slightly above the ground are some picnic tables and benches.

### The Stein estate (Josie's home)

Used in: Ch5 (the door); Ch6 (Josie) (inferred).

- **R78 Gate Entrance (l.2015)**, l.2016: A prominent black gate, ornate in design, marks the entrance to a house northward so large and lustrous it might be considered a mansion.
- **R79 Front Porch (l.2034)**, l.2035: This porch is elevated two feet above the ground and is wide enough to host a small party.
- **R80 Foyer (l.2088)**, l.2089: Not too surprisingly perhaps, the rich furnishing of the interior of the Stein Estate match the splendorous face of the exterior.
- **R81 Reception Room (l.2113)**, l.2114: There are two large and expensive-looking sofas here, an end table, and a couple of plush armchairs.
- **R82 Window Side (l.2132)**, l.2133: A grand piano rests here, adjacent to a brilliant bay window facing southward.

### Industrial area (site, warehouse)

Used in: Ch5 (the warehouse trap) (inferred).

- **R83 Outside the Site (l.2151)**, l.2152: This is the back entrance to an industrial site situated to the west, most of which cannot be seen past a high stone wall, save for a distant chimney-like structure or two.
- **R84 Industrial Square (l.2186)**, l.2187: This large open area is punctuated here and there by oil drums, scattered steel beams, and miscellaneous machinery.
- **R85 Scrapyard (l.2227)**, l.2228: Tall mounds of scrap metal encompass this ground.
- **R86 Warehouse (l.2246)**, l.2247: This room is quite large.
- **R87 Back Room (l.2300)**, l.2301: The room adjoining the main warehouse is much smaller, but just as poorly lit.

### Roads, valley and the silo exterior

Used in: Ch5 (the long walk); Ch6 (the ride); Ch7 (the silo) (inferred).

- **R88 Road at Night (l.2370)**, l.2371: You've come this far by foot on a lonesome road that runs straight for a great distance.
- **R89 Road Through the Valley (l.2386)**, l.2387: Encircled by mountains, this twisty road runs north-south.
- **R90 Clearing (l.2421)**, l.2422: Few would expect to find so wide an expanse of flat open space among mountains such as these.
- **R91 The Silo (l.2443)**, l.2444: The sun beats down against you now that you are out of the shade that the west mountains provided.

### The research complex inside the silo

Used in: Ch7 (inferred).

- **R92 Facility Entrance (l.2462)**, l.2463: This is a compact room with a rectangular booth filling much of the space.
- **R105 Prep Corner (l.3063)**, l.3064: This short hall originating from the north comes to an end beside a door to the west.
- **R106 Detainment (l.3085)**, l.3086: This room of average dimensions is entirely bare.
- **R107 Research Lab A (l.3104)**, l.3105: There is a great deal of scientific equipment here, devices, instruments, and machines both small and large.
- **R108 Research Lab B (l.3123)**, l.3124: There is a great deal of scientific equipment here, devices, instruments, and machines both small and large.
- **R109 Research Lab C (l.3142)**, l.3143: There is a great deal of scientific equipment here, devices, instruments, and machines both small and large.
- **R110 Research Lab D (l.3161)**, l.3162: There is a great deal of scientific equipment here, devices, instruments, and machines both small and large.
- **R111 Research Lab E (l.3180)**, l.3181: There is a great deal of scientific equipment here, devices, instruments, and machines both small and large.
- **R112 Research Lab F (l.3199)**, l.3200: There is a great deal of scientific equipment here, devices, instruments, and machines both small and large.
- **R113 Control Room (l.3218)**, l.3219: This is a tiny room with a switchboard occupying much of one of the walls, and a chair beside it.
- **R114 Checkpoint (l.3237)**, l.3238: There is a door to the east at the end of this hall.
- **R115 Repository (l.3259)**, l.3260: Against the far wall is a large square case with a door set into it; a vault of some kind.
- **R116 Top of the Silo (l.3310)**, l.3311: A panoramic view of the mountains is once again to be had outside the silo.
- **R93-R104 Circular Corridor** (12 rooms, first at l.2498): the corridor that runs a circuit around the complex; its rooms differ by the doors to the labs and other rooms. "Three person widths across, this corridor runs a circuit around the complex." (l.2498 text).

## 5. Events that could become Triggers

Source: the 332 timed events (`events.md`) and the named tasks (`chapters.md`). A timed event has a starter task and a delay in turns. "Cause" says what starts it. Lines are decoded-text lines. This is a selection of turning points (arrivals, discoveries, attacks); lesser flavor events (shoppers passing, birds, music) are in `events.md` and are not listed. Which events are Triggers is for ticket 07.

| # | Event | Cause (as read) | Where and who | Line |
|---|---|---|---|---|
| 1 | Laurie waits, then three girls enter the parlor | E3: five turns after T170 (Laurie starts waiting for friends) | Ch1, mall; Laurie, Monika, Cassie | l.182374 |
| 2 | Jerrick bumps into the player | T329, when the player tries to enter the mall | Ch1, mall entrance; Jerrick, Vin, Gill | l.53573 |
| 3 | The kidnapping of Cassie | T300 `kidnapping about to happen` runs E9 (loop); T301 `the kidnapping` follows (E6: 6-8 turns after T252 `move Laurie-tachi to parlor`) | Ch1, parlor; two men in raincoats | l.52348 |
| 4 | A helicopter lifts off and flies away | E13: one turn after T301; E14: six turns after T334 | Ch1, mall front | l.183069, l.183115 |
| 5 | The motorcycle starts despite its damage | T346, the player tries the engine | Ch1; Laurie | l.54178 |
| 6 | Arrival at Langston Bridge | T361: the helicopter descends beyond a hill | Ch1, R14 | l.55722 |
| 7 | Alarm rings, officers shoot | E31: one turn after T509 (the window); E34: five turns after T510 (start of Chapter 2) | Ch2, building; Laurie | l.184718, l.185088 |
| 8 | Laurie falls to her knees | E37: two turns after T556 (a `go north` task) | Ch2 | l.185344 |
| 9 | Kidnappers go for Cassie with a syringe | E41: two turns after T578; E43: three turns after T586 | Ch2, cellar | l.185531-185625 |
| 10 | All kidnappers down | T580, after the player's blows (T601-T615) | Ch2, cellar | l.67851 |
| 11 | Saffy is freed, then leaves | T663 (the player frees her), T667 (timer) | Ch2, Side Room | l.76318, l.76475 |
| 12 | The three leave Langston Bridge | T677, after the hatch (T673) | Ch2 end | l.76937 |
| 13 | Monika comes to the door; the girls enter; they reunite | E64: five turns after T678; E65: one turn after T795 (open front door); E68: one turn after T800 (reunion) | Ch3, Monika's house | l.186595, l.186642, l.186783 |
| 14 | The second day begins | T14 `awaken on the second day` | Ch3, Monika's house | l.34679 |
| 15 | Ethan finishes his search (15 minutes) | E99: four turns after T112 (asking Ethan about "Rosa", l.38741) | Ch3, Ethan's | l.188346 |
| 16 | The player sees drunks; Saffy cuts one | E100: loop after T976; E101: three turns after T975 `notice drunks`; E102: one turn after T977 `saffy slices cheek` | Ch3, R28 Street End; Saffy | l.188393-188486 |
| 17 | The player is mugged and dizzy | E103: four turns after T8 `after being mugged` | Ch3 | l.188533 |
| 18 | Cassie sees a spider | E113: nine turns after T997 `Cassie goes to the bedroom`; E114: three turns after T998 | Ch3, Monika's | l.189115, l.189277 |
| 19 | Jerrick and friends enter the subway | E124: seven turns after T1213 `Jerrick and friends go to Subway` | Ch4, plaza | l.189857 |
| 20 | Monika buys a tomato | E128: three turns after T1249 `Monika at tomato stand` | Ch4 | l.190044 |
| 21 | The player is handed a card; sees Katryn | T1218, T15 | Ch3 end, plaza | l.116882, l.34776 |
| 22 | The cafe meeting with Katryn and Dustin's warning | T1243-T1246, after the cafe choice | Ch4, R67 Cafe | l.118572-118820 |
| 23 | Monika cooks with the player and burns her hand | T1288-T1304, T1342 | Ch4, kitchen | l.121555-123743 |
| 24 | The van chases the player and Cassie | E163: two turns after T62 | Ch4, motorcycle | l.191914 |
| 25 | Dinner, and the knock at the door | T1352, T1398-T1399 | Ch4 end, Ch5 start, dining room | l.124441, l.128361 |
| 26 | Rain; Bengte tells her story | E189: one turn after T1475 `raining`; E190: two turns after T1091 | Day 2 night, plaza | l.193480, l.193642 |
| 27 | The meeting at the industrial site; Octal speaks | T18 (industrial area when the door is open; needs T1474, the dictionary given to Ethan); E206: one turn after T1594 `enter warehouse`; T1609 `octal tells who he is` | Ch5, warehouse | l.34893, l.194620, l.138867 |
| 28 | The death trap; the player is saved | T1617 `begin the trap`; E211: three turns after T1644; E218: three turns after T1625 `Saffy appears on the scene`; the rescue is T1622 (Katryn), T1645 (Saffy) or T1633 (the player alone) | Ch5, warehouse; Katryn or Saffy | l.139687, l.194855, l.195180 |
| 29 | Katryn walks up on the road and kisses the player | T1684-T1689 | Ch5 end | l.143042-143209 |
| 30 | Ethan is found wounded; the chair is empty | T1697, T1700 | Ch5 end, Ethan's | l.143685, l.143797 |
| 31 | Cassie and Monika ask about Laurie | T1705 | Ch6 start, dining room | l.144094 |
| 32 | The peddler tells where the complex is | T1749, T1750 | Ch6, plaza | l.148807, l.148826 |
| 33 | Josie waits on the porch; Jerrick fetches her | T1755, T1774 | Ch6, Stein Estate | l.149493, l.151005 |
| 34 | A pervert stalks Josie in the plaza | T1778-T1782 | Ch6, plaza and picnic area | l.151347-151956 |
| 35 | The player enters the complex; a voice behind him | T24 | Ch6 end, R92 | l.35283 |
| 36 | Katryn's face on the monitor | E259: two turns after T1819 (enter the security booth); T1912 | Ch7, R92 | l.197215, l.160704 |
| 37 | Laurie in Detainment behind the forcefield | T23; E260: two turns after T23 | Ch7, R106 | l.35206, l.197261 |
| 38 | First meeting with Chadwick; Katryn intervenes | E262: three turns after T1858 (open a door); E263: three turns after T1922; E264: two turns after T1936 | Ch7 | l.197355-197679 |
| 39 | The forcefield falls; Laurie is reunited | T1956 | Ch7 | l.164405 |
| 40 | Octal on the silo roof; Dustin fights him | E270: three turns after T1970 (Dustin enters the corridor); E272: after T1983; E280: after T1998 | Ch7, R116 | l.198535-199005 |
| 41 | Octal flees; Saffy falls | E283: after T2026; E284: after T2029; E285: after T2031; E286: after T2032 | Ch7, roof | l.199146-199285 |
| 42 | The fate of Octal | T2037, T2040 | Ch7 | l.168263, l.168388 |
| 43 | The sunset | T2044 | Ch7 end | l.168481 |
| 44 | The aftermath at Ethan's; records are deleted | T2190-T2199 | Epilogue | l.179495-179743 |
| 45 | The ending is chosen | T73, T2201 | End | l.37388, l.179813 |

**Walking characters (known, corrected 2026-12-21).** 67 walks over 16 characters: Cassie has 15, Laurie 14, Monika 13 and others fewer. Katryn, Octal and Chadwick have none. A story task starts a walk, not a clock (for example, T185 starts the walk in which Laurie follows the player, l.203207). After that, the walk moves on by counting turns. The room names of the walks in `characters.md` are wrong, because room code 1 means "follow the player". The right list is in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/walks.out`.

**Flavor events (known).** The plaza and the bridge have repeating flavor events (T1027-T1031, T972-T974) that print short lines of ambience. They are in `events.md`.

## 6. Possible starting points for Scenarios

Each point is a moment the file itself sets up: a start task places the player and the characters and sets the state. The next choice is open. "Present" is the characters the file puts there or that the scene text names. I do not say which of these are good Scenarios.

| # | Moment | Start | Place | Present | Open choice |
|---|---|---|---|---|---|
| 1 | The game start: the player parks at the mall | T9, l.34461 | R1 Front of Mall, evening, day 1 | none; Laurie on the bench, the shopkeeper, Aileen, Ray, Jerrick are in the mall | go in, buy ice cream, meet Laurie (T250), shop, play games |
| 2 | In the parlor as the three girls sit down | E3, l.182374 | R7 Ice Cream Parlor | Laurie, Monika, Cassie, the shopkeeper | talk to them before the kidnapping (T301) |
| 3 | The chase ends at Langston Bridge | T361, l.55722 | R14 Roadside, night | Laurie (talk situation 3) | explore the bridge, the bar, the alleys; find the way in |
| 4 | Inside the building with the alarm ringing | T510, l.64079 | R31 Long Hall North | Laurie | go down to the cellar; fight; talk |
| 5 | The cellar: Cassie, the kidnappers, Saffy tied up | E41, l.185531; T663 | R42-R47 | Laurie, Cassie, three kidnappers, Saffy | free Saffy; fight |
| 6 | Night one at Monika's | T678, l.76974 | R48 Front of Monika's House | Laurie (talk 21), Cassie (talk 4), Monika arrives (E64) | sleep, talk, choose who sleeps where |
| 7 | Morning of day 2 | T14, l.34679 | R49 Living Room (the task moves the player there, l.34697; it moves Laurie to R51 Kitchen, l.34705) | Laurie (kitchen), Cassie and Monika (inferred) | breakfast; decide where to go; free travel opens |
| 8 | The plaza after the card | T16, l.34811 | R64 Intersection, day 2 | Katryn nearby, Dustin in the cafe; plaza people | follow Katryn; talk to Quinn, Bengte, the peddler |
| 9 | Dinner at Monika's with the knock | T17, l.34851 | R50 Dining Room, evening of day 2 | Monika, Cassie, Laurie | answer the door or not |
| 10 | The meeting place at night | T18, l.34891 (needs T1426, T1472, T1474) | the task moves nobody; the scene is the warehouse (E206 in R86, T1594 `enter warehouse`, l.138321) | Octal and Katryn (T1609, T1617) | go in; meet Octal |
| 11 | Dawn at Monika's after the long walk | T21, l.35007 | R48 Front, day 3 | Monika, Cassie | find Laurie; go to Ethan's |
| 12 | Ethan hurt, Laurie gone | T22, l.35161 | R60 Ethan's Den, day 3 | Ethan | ask, revive, search; free travel |
| 13 | Josie on the porch | T1755, l.149493 | R79 Front Porch, day 3 | Josie; Jerrick inside | talk, throw, sit on the bench |
| 14 | At the complex entrance | T24, l.35281 (needs T22) | R92 Facility Entrance (inferred: T24 moves nobody; E259 and T1819 name the security booth in R92) | Katryn appears on the monitor two turns after the booth (E259) | find Laurie; follow Katryn |
| 15 | Laurie behind the forcefield | T23, l.35204 | R106 Detainment | Katryn, Laurie | find the switch; deal with Chadwick |
| 16 | The silo roof | T1982-T1983, l.166220 | R116 Top of the Silo | Laurie, Katryn, Octal; Dustin if he lived | fight Octal or talk |
| 17 | The epilogue visit | T2190, l.179495 | R60 Ethan's Den, one week later | Laurie, Ethan, Saffy if alive | choose answers; the ending follows |

Rows 1, 6, 8, 9, 11, 12, 14 and 15 are chapter starts or chapter-start tasks listed under T7 (l.34315). Rows 5, 10 and 14 place the player by inference, as noted.

## 7. The puzzles

The help text says the game "should be possible to complete all seven chapters of the game and achieve a basic ending with a minimal amount of puzzle-solving", and "the game should never get into an incompletable state" (l.34150). The list below is what I found in the tasks. It is a list of what they are, not of how to solve them.

- **Ch1.** Money: coins in the fountain (T142, l.40670), money under a stone (T397, l.57662), a pool room and a bar. The ice cream choice and the cost (T214, l.43784). The sabotaged motorcycle. Getting through the window: the player must stand on something to reach it, and Laurie must be present (T509, l.64046-64056). Looking in the dumpster (T498), the gas station boards (Saffy's topic l.205264), the manhole (T482-T483).
- **Ch2.** Fighting three kidnappers with punches, kicks, a blackjack and a dodge (T596-T615, l.69522-71748). Opening the hatch, the manhole cover and the ladder (T668-T673).
- **Ch3.** Kitchen tasks: the faucet thaws peas and ice (T709-T714, l.77942-78119); the shaved-ice machine (T772); the mattress (T803-T805); the hairbrush for Laurie's hair (T1468). The spider (T1008-T1015). Ethan's password: the player must find and give him a language or dictionary package (T1474, l.132048) and feed his piranha (l.205391). Pushing and pinball in the Game Center (T1022-T1023). The strategy guide (T121, T1708) for the arcade game Street Scrapper.
- **Ch4.** Cooking with Monika: onion, pepper, skillet, fajitas (T1288-T1304, l.121555-122170). Buying paintings from Quinn (T1082), giving money to the guitarist (T1148-T1150), the tomato stand. Waking the statue-man (T1372, l.125988).
- **Ch5.** The warehouse trap and who saves the player (T1617-T1650, l.139687-141075). Saffy's sword and the falling crates (T1646-T1650).
- **Ch6.** The peddler's two answers (T1749-T1750). The ball, the bench and the pervert (T1762-T1790). The box for Bengte (T1732). The envelope, certificate and the urn at the Stein house (T1539-T1581).
- **Ch7.** The sliding wall (T1833-T1834). Destroying the map (T1879). The transmitter and the static switch (T1856, T1944, T1958). The control-room switches and the forcefield (T1862, T1953; Katryn l.206530-206534, l.206622). The magnets against the machine guns (Dustin, l.204827, l.204875; T1919). The PK battery (T1968, T2023). The inhibitor band (T2013, T2039). Chadwick.
- **Side tasks.** Licorice ice cream for the Mascot (T2045-T2053, l.168516-168752). Vomiting in the bar costs points (T464, l.62485).
- **The score tasks are also puzzles of a kind:** gifts to the girls (section 3).

Not counted here: the parser itself (commands such as GIVE, PUSH, ASK ABOUT, which the player types) and mapping. In the source the player moves by typing directions or choosing a destination letter (T890-T906).

## 8. The portraits

Known from the records (`characters.md`, `Portrait:` lines) and from the tasks.

| Character | Portrait file | Where it is named (l.) |
|---|---|---|
| Aileen | `aileen.jpg` | record l.202791 |
| Laurie | `laurie.jpg` | record l.203402; task T250 (l.46683) |
| Monika | `monika.jpg` | record l.203853 |
| Cassie | `cassie.jpg` | record l.204279 |
| Dustin | `dustin_smaller.jpg` | record l.204957; task T437 (l.60259) |
| Saffy | `saffy.jpg` | record l.205331 |
| Ethan | `ethan.jpg` | record l.205524 |
| Bengte | `bengte_smaller.jpg` | record l.205977 |
| Jerrick | `jerrick_smaller.jpg` | record l.206374; task T329 (l.53592) |
| Josie | `josie_smaller.jpg` | record l.206830 |
| Octal | `octal.jpg` | record l.206868 |
| Katryn | `katryn.jpg` | no character record; the file name sits at l.182163 and tasks T15 and T1222 show her (inferred: both are in the Katryn scenes) |

- Characters with no portrait: Quinn, Gene, Samson, the bartender, Ray, Chadwick, the peddler, the shopkeeper, the vendor, the statue-man, the guitarist, the pervert, the kidnappers, the officer, the drunks, the cat and the Mascot.
- All eight scored women have one. Ethan, Octal, Dustin and Jerrick have one; Chadwick has none.
- Other pictures: `mag.jpg` for a magazine (l.152250). The ending tasks T2226-T2233 are named `display <name>'s graphic` (for example T2226, l.181135); I did not find an image file name in them (so the pictures are probably chosen by the player's own task, inferred).
- **How the web player finds them (known).** The player (`/workspace/pk-girl/src/engine/scareEngine.ts`, l.213-243) takes the path, offset and length that the SCARE engine passes when the game shows a graphic, reads the bytes from the game file and keeps a gallery of the pictures seen. `PortraitPane.tsx` shows the current one. Portraits therefore appear when the game displays them (a task or a look), not by character name.
- I did not extract any image.

## Open questions for the owner

1. **Two minors with a relationship score.** Cassie is 16 (l.203879; "17 now" in her ending, l.180289) and Josie is 17 (l.206660); Aileen is 17 too (l.202743). The text treats them as romance routes ("boyfriend", an ending where the player takes Cassie to a park, l.204022). The map says the game is not adult. Should the World keep these routes, change the ages or drop them? (Facts only; decision is yours.)
2. **The fourth wall.** About a third of the characters' topics talk about the film, the director, the IF Competition and ADRIFT (examples in section 2). Do you want those left out of the World? They do not appear in the story proper.
3. **How much of the 116 rooms?** The complex has 13 near-identical corridor rooms and 11 interstitial or support rooms. The story uses far fewer. This is a shape decision (ticket 07).
4. **Which chapters?** The cast of the first three chapters is small (Laurie, Cassie, Monika, Saffy); chapters 4-7 add Katryn, Dustin, Octal, Chadwick, Josie, Bengte and others.
5. **Names.** The player has no name and is addressed by name. Jerrick's friends Vin and Gill, the author "Hanadorobou" and Carter are named in the text.
6. **The score of 40.** The about text says the fourth release lowered it to 40 (l.34170). My list shows the sum of points possible per girl (section 3). I did not play the game, so I do not know which scores are reachable in one run (`guessed`: not all).

## What I could not find or confirm

- **Not run.** I did not run the game. The chapter order and the order of the events within a chapter are read from the task chain and the restrictions, so they are `inferred`.
- **Chapter of free-travel scenes.** Ethan's password, the Stein door scenes, Bengte's story and Aileen's leaving are not tied to one chapter by the file (inferred).
- **Why a kidnapper is moved to Monika's room** at the start of Chapter 3 (T678, l.77029). The purpose is not read.
- **Dustin in Chapter 1.** His Chapter 1 task is "that the player must accomplish a task Dustin assigns" per Katryn's hint (l.206598). I did not read what the task is.
- **Dream scenes and the room of the second-day start.** I list the dream tasks (T824-T827) but did not read them in full; see `chapters.md`.
- **Exact point totals.** The score totals depend on conditions I did not run.
