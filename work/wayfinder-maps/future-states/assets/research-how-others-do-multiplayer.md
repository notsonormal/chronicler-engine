# How other apps let several people play one AI story

Ticket: [04](../issues/04-research-how-other-apps-share-a-story.md). Web research made on
2026-12-12. The question is the owner's idea 6 in [the idea list](ideas.md). No decision is here.
Ticket 05 decides.

## Pins, marks and method

| Subject | Pin | Source |
|---|---|---|
| Chronicler Engine | `dd8de2b6` (HEAD when this file was written). HEAD also answered `376db49d` at the start of the ticket. | `git rev-parse --short HEAD` |
| The web | each page read on 2026-12-12, with its own publication date in [the source list](#sources) | `web_search` and `fetch_content` |
| The sample | nine entries: AI Dungeon, Voyage, SillyTavern, Marinara Engine, NovelAI, Character.AI, Kindroid Rooms, the Discord bots, and Friends & Fables | this file |

- **Marks.** (known) means a page says it, and I read that page. (inferred) means I reasoned from
  known facts. (guessed) means I have no source.
- **The code.** No claim below rests on the code of this repo. I read `CONTEXT.md`, the ticket and
  the idea list only.
- **Words.** Other apps say "turn". That word appears here only inside a quotation. One player's
  Action and the Narration that answers it is a Cycle, as `CONTEXT.md` says.
- **The sample is not a survey.** Part of the evidence is vendor copy, vendor help pages and SEO
  blogs. One page, the AI Dungeon blog post of 2020-04-09, answered 403, so its title and date come
  from the search index and not from the page. Most player reports come to me as search snippets of
  Reddit threads, not as whole threads. The search provider refused some queries with a rate limit.
- **Two caveats.** A vendor page states what the product does, not whether players like it. A
  Reddit post states one player's experience, not a pattern. A count of posts would show a pattern,
  and this pass did not count.

## The apps at a glance

| App | Who acts, and when | Each player has a Persona of their own | Accounts | Hosting | Invite |
|---|---|---|---|---|---|
| AI Dungeon | anyone, any time; no order | a name per player, from the Third Person setting; no character sheet | required, also to join | central server | eight-character code |
| Voyage (Latitude) | a room with a timer and a player cap, owned by a server owner who need not play | yes, a Character per player, kept when the player steps away | required | central server | room, public or friends |
| SillyTavern | one person per server; several people only with a mod | a Persona per sender, only through the mod | a handle per user in multi-user mode, password optional | self-hosted server; the mod adds a relay | the mod's link to its own front-end |
| Marinara Engine | Game rooms wait for every player to submit or pass | yes, a seat and a Persona, host Persona for `{{user}}` | no account; each guest runs their own Marinara and holds a seat key | guest connects directly to the host | room password, approval, pinned certificate |
| NovelAI | one account, one story | — | required | central server | none; export and import only |
| Character.AI | people and Characters in one group; a person may pick who answers | no choice of Persona in a group | required | central server | someone adds you to the group |
| Kindroid Rooms | Automatic (Kins take their place) or Manual (a member picks the Kin) | yes, a Persona and a Room bio per person | required; free accounts join as read-only Viewers | central server | invite link with an expiry and a join cap |
| Discord bots (Party Lore, Quillroll, Taverna, MythWobble, AI Storyteller) | a timer, a vote, or the bot with no order | Party Lore and MythWobble give each player a Character | the Discord account | a bot inside a Discord server | the server, or a Join Game button |
| Friends & Fables | each player acts when they like; no shared sitting | yes, a Character per player | required | central server | a campaign the host invites you to |

## AI Dungeon

- **The shape (known).** One Adventure, several people, one model call that answers all of them.
  The host starts the Adventure, opens the game menu, chooses "Invite players", and shares an
  eight-character code. Anyone who has the code can join. Joining needs a signed-in account.
  (Latitude help page "Do you support Multiplayer?", updated 2026-12-08.)
- **Who acts, and when (known).** Nobody is asked to wait for anybody. Latitude's own words are
  "Adventures can get a little crazy with overlapping actions when there are tons of people playing
  together! But that can also be part of the fun". There is no set player cap, and the "(1/4)" next
  to "Invite Players" is "simply a suggestion". (The same page.)
- **A name, not a Persona record (known).** The Third Person setting asks every player for a
  character name, and that name replaces "You" in that player's Do and Say Actions. Latitude says
  this setting is "primarily used for Multiplayer games". There are no character sheets, no dice and
  no per-player state (the last part inferred from the page's silence and from the Arcanum guide of
  2026-09-25, which lists "no separate character sheets").
- **One memory for the table (inferred).** The Adventure holds one history and one context window.
  Each extra player fills it faster, so the story forgets its early Messages sooner. The Arcanum
  guide reaches this from Latitude's published context allocation, with arithmetic I did not repeat.
  Latitude's page does not state it.
- **The host owns the Game (known).** The host's model settings and safety settings apply to every
  player, and only the host changes them. Only the host can Kick a player (who may rejoin with the
  code) or Block one (who may not). An NSFW Game needs every player at 18 or more, and the host sets
  Mature. (The same page.)
- **Two ways out (known).** "Leave Multiplayer" removes the player, who then needs the code again.
  "Exit game" keeps the player in the Game and only leaves the screen. The Arcanum guide says most
  "I lost the multiplayer adventure" reports are a player who chose Leave.
- **What players say goes wrong (known, player reports).**
  - "it seems the AI is confusing both of us as one person" (r/AIDungeon, 2024-08-04).
  - "the AI always treats the host like the mc and any other people as like npcs and it'll
    misconstrue their words", and scenarios with character creation give joining players no way to
    make their own Character (r/AIDungeon, 2025-11-25).
  - The Third Person setting changes the inputs and not the output, so the Narration still says
    "you" (r/AIDungeon, 2025-08-27).
  - Groups look for each other in the #multiplayer channel of the official Discord (known, the
    Latitude page), which suggests that finding people is its own problem (inferred).

## Voyage, from the same studio

- **Known.** Voyage is Latitude's newer product, and it is the successor shape: a Game Master
  narrates inside a simulated world, and each player has a Character (Latitude Guidebook; the
  AI Dungeon vs Voyage comparison page of 2026-11-08).
- **Known (official patch notes).** Multiplayer rooms can be owned and managed by a server owner who
  is not playing. Owners open public rooms or friends-only rooms, and they set the maximum players
  and the timer. A player can step away and rejoin without losing their Character
  (r/Voyage patch notes, 2026-06-12).
- **Known (official patch notes).** A public room removes an inactive player after five missed
  Actions ("five missed turns" in the note), and the Auto Kick value is fixed while the room is
  public (r/Voyage patch notes, 2026-08-25).
- **Inferred.** This is the timer pattern at the level of a whole room: the group waits for each
  player until the timer, and the room carries on.

## SillyTavern

- **Multi-user mode isolates people (known).** `docs.sillytavern.app` says multi-user mode "allows
  several people to use one SillyTavern server. Each user has their own settings, extensions, and
  data." Each user gets a data directory under their handle. The roles are Admin, who manages users,
  and User, who cannot. A password is optional. The page says in its own words: "User passwords
  provide basic privacy between users of a multi-user setup. They are not a security feature", and
  all user data "including chat history, API keys, and other sensitive information, is stored in
  plain text on the server".
- **So the server is shared, and the Game is not (inferred).** Several people on one SillyTavern
  server do not play one story. Each has their own stories.
- **Group chats are one person and many Characters (known).** The group chat page gives the reply
  order strategies: Manual, Natural Order (name mentions plus a Talkativeness value), List Order,
  and Pooled Order. It gives two ways to build the prompt: "Swap character cards" (only the speaker's
  card is in the context) and "Join character cards" (all cards in one prompt, with a warning that
  this causes "characters being confused about themselves, having merged personalities"). It also
  gives Mute, Force Talk and Auto-mode.
- **Several people in one story needs a mod (known).** `github.com/LiamDobbelaere/sillytavern-mp`
  is "an unofficial extension for SillyTavern that adds multiplayer". The host installs the
  extension, a small Node server holds the history and a queue of messages, and the friends read and
  write in that server's own front-end. The README says the extension "mimics user actions, choosing
  a different persona automatically for each person that sends a message", and that it "requires you
  to expose the server to the internet".
- **Inferred.** The mod shows the seam: SillyTavern has no idea that a second person exists. It
  fakes one by swapping the Persona before it sends the Action.
- **What players say goes wrong (known, player report).** "the AI seems to have a REALLY hard time
  figuring out who's taking or taking actions. Usually narrating as only one player is in the
  conversation, or impersonating us" (r/SillyTavernAI, 2025-04-24, with two Personas, one per
  player).
- **Known.** Another project, STMP by a core SillyTavern maintainer, is "a separate frontend that's
  not integrated into the ST ecosystem" (r/SillyTavernAI, 2026-07-13). People still ask in 2026
  whether several humans in one story is possible (r/SillyTavernAI, 2026-05-18).

## Marinara Engine

Marinara is the closest neighbour of Chronicler, so its document is read in full.

- **Known.** Multiplayer is optional and off by default. It needs `MULTIPLAYER_ENABLED=true` in
  every participating Marinara, then a second activation in Settings. Neither setting starts
  networking.
- **Known.** One host owns a fresh shared room, the saved game state and its AI connections. The
  host chooses the human roster and the AI roster, with "no fixed participant or card count". The
  three modes are Conversation, Roleplay and Game.
- **Known.** Each guest uses their own trusted Marinara, and it connects directly to the host. There
  is "no central relay". Guests need no AI account, because the host provides the AI accounts. The
  host "can read and keep shared content".
- **Known.** The transport is an HTTPS listener on a separate port, with a room password, an
  approval step, expiring random sessions and a pinned certificate fingerprint. The guest view runs
  in an opaque-origin sandbox as text only.
- **Known.** A seat belongs to a player, not to a name. A player who leaves gets the seat back only
  with the private rejoin key of that seat. Without it the request gets a name conflict.
- **Known (a requirement, not shipped behaviour).** The doc lists, as a proof that the build must give:
  "two Game players produce one round only after both submit or explicitly pass", and retries,
  disconnects, cancellation and a restart "cannot double-apply state". (Coordinator correction,
  2026-12-12: the sentence starts with "Prove".)
- **Known.** Whisper Messages reach only their recipient. A Message keeps the Persona snapshot it
  was written with, even when its player later changes Persona. `{{user}}` is the host's Persona,
  "never the last guest to speak".
- **Known (status).** The page says it "is not a claim that multiplayer is available or that a
  platform has passed testing". The release note of v2.5.1 still calls multiplayer "work in
  progress", and says a guest who restarts their Marinara loses the old seat until the host removes
  it.
- **Inferred.** Marinara answers "how does a guest reach the host" with a direct connection and a
  pinned certificate, and it answers "who is this player" with a seat key. Both answers assume that
  every player already runs the app.

## NovelAI

- **Known.** A story can be stored on NovelAI's servers, and the documentation says "All remotely
  stored stories are fully encrypted and only accessible by your account". Stories export in several
  formats, and remote storage is offered as the way to carry a story between browsers and devices.
  (docs.novelai.net, story settings.)
- **Inferred.** NovelAI has no shared play. A second person cannot write into the same story at the
  same time, and the only sharing is an exported file that the other person imports.
- **Known.** Players ask for exactly that, and they name AI Dungeon's sharing as the model: "so that
  we can edit the same story, like how Dungeon ai way of sharing stories where another person can
  continue/ edit the story" (r/NovelAi, 2023-03-25).
- **Guessed.** NovelAI's silence on shared play is a product choice about a single writer and a
  single account, not a technical limit.

## Character.AI

- **Known.** "Character Group Chat" opened on 2023-10-11 as an early preview for c.ai+ subscribers,
  first on the mobile app, with a web version promised. The announcement says users "can interact
  with multiple AI Characters and humans in the same room" and "collaborate in real-time". (The
  Character.AI blog.)
- **Known.** Earlier, Rooms put two or more bots into one chat, and a person could watch the bots
  talk. (approachableai.com, 2023-05-09, a third-party guide.)
- **Who answers (known, player report).** A person used to get an answer without asking for one.
  Since a 2025 change, "I have to choose who responds to my message" (r/CharacterAI, 2025-07-02).
  An "even better group chats" update on 2025-10-12 broke the habits of long-time players
  (r/CharacterAI, 2025-10-12).
- **What players say goes wrong (known, player reports).**
  - "the characters often act as my character, in addition to changing names and acting like the
    other character": Character A acts as B, and B acts as both (r/CharacterAI, 2025-10-18).
  - "specially when 1 character replies in behalf of the other" (r/CharacterAI, 2025-10-24).
  - "The group chat feature is straight up broken" (r/CharacterAI, 2025-01-27).
- **Inferred.** A person in a group has no Persona of their own to choose, because the same report
  says "we haven't been able to choose personas". The model therefore has only the account's own
  name to work with.

## Kindroid Rooms

- **Known.** Rooms are a private shared conversation of people and Kins (Kindroid's Characters).
  Subscribers create Rooms. Free accounts join as read-only Viewers, up to four Rooms. A Room holds
  up to 10 people, including the owner and the Viewers, and up to 11 Kins. The owner brings up to
  two Kins, and each other member brings one. (kindroid.ai help, Rooms, updated 2026-10-06.)
- **Known.** The owner sets a name, a description, rules, and a short Room Context that Kins
  receive. Each person writes a Room bio of at most 200 characters, which everyone sees and which
  is "supplied to the Kins as shared context". Each Kin can run on its Original Personality or a
  Room-only version.
- **Known.** Two reply styles. In Automatic, Kins take their place by themselves, with a setting for
  how readily they join (Talks less, Balanced, Talks more) and "Wait after human messages", which is
  20 seconds by default and 5 to 60 seconds otherwise. A follow-up Message discards a reply that is
  still being written. In Manual, a member taps the Kin that speaks next, including another
  member's Kin.
- **Known.** Invites are links. The owner sets an expiry (1 hour, 1 day, 7 days, 30 days, or never)
  and a maximum number of joins from 1 to 1000, and can revoke a link at any time.
- **Known.** The owner can remove a person or a Kin, block a person, and transfer ownership to a
  paying member. A moderated account goes read-only for a set number of days.
- **Inferred.** The wait after a human Message is a skip that needs no control: silence is the
  default, and the Kins wait for the group.
- **Known (status).** Rooms left beta and opened to everyone on 2026-09-23 (Kindroid update log).
- **Guessed.** A new feature of a paid product has few public complaints yet, so a search for them
  found none. That is not evidence that it works.

## Discord bots that run AI stories

- **Party Lore (known).** Two ways in: a browser app, or a bot in a Discord server. `/create` asks
  for a realm and a "turn timer" from one minute to one hour, and creates a thread. An invite embed
  carries a Join Game button, and each player picks a class and may name a Character. "Each player
  submits actions, and the story advances when everyone has responded (or when the timer runs
  out)". The AI Game Master offers action choices as buttons, and a player may type their own
  Action. `/quit` leaves, and `/newcharacter` rejoins after a death. The host pays for play time.
  (partylore.com/how-it-plays, read 2026-12-12.)
- **Quillroll (known).** `/adventure start` in a channel makes the caller the host. Each scene ends
  with three choices, and "everyone votes on what happens next". A vote closes 30 seconds after the
  first vote, plus 10 seconds for each other voter, to a maximum of a minute, and ties are broken at
  random. The host or an admin can press "Go now" to close the vote early, or `/adventure do` to
  play a move of their own. A server gets 30 free narrator messages a day. (quillroll.com/discord.)
- **MythWobble (known).** A Discord bot with "up to 4 players per game, with turn-based response
  collection and per-player targeting". Players use buttons and text input in a thread. The
  repository keeps a PostgreSQL queue with advisory locks, and it has tests named
  `multiplayer-race-condition` and `multiplayer-timeout` (github.com/nesquikm/mythwobble).
- **AI Storyteller (known).** The bot is the Game Master of a simplified tabletop game in one
  channel. A player Message is an Action, and "2d6 are rolled to help the Bot determine" the result
  (github.com/JiFish/discord-ai-storyteller).
- **Taverna (known, from its help page).** An AI Game Master bot where "one channel hosts one
  world", with `/start` and `/createworld` (tavernadm.com/how-to-play).
- **Inferred.** The Discord account is the login. The bot needs no account of its own, and the
  Discord server is the invite. The chat platform also gives typing indicators, threads and
  mentions for free, which is most of what a shared story needs.

## Friends & Fables

- **Known.** The studio's own post says campaigns need no shared sitting: "Campaigns no longer
  require everyone to be present at the same time. The AI engine allows you and your friends to take
  turns any time of the day." The Game Master, Franz, summarises what happened while a player was
  away. (fables.gg blog, 2025-09-23.)
- **Inferred.** Parties of three players, and a free plan of 25 "turns" a day, come from a
  third-party listing (aitools.fyi, undated in the snippet) and from the Arcanum pricing guide of
  2026-09-24. Treat both as secondary.
- **Inferred.** Asynchronous play moves the waiting problem out of the live sitting: a player who is
  absent delays only their own Action.

## What players say goes wrong

| What goes wrong | Where it is said | Date |
|---|---|---|
| The narrator treats two players as one person | r/AIDungeon | 2024-08-04 |
| The host is the protagonist, and the guests are Characters | r/AIDungeon | 2025-11-25 |
| A joining player cannot make a Character in a scenario that makes Characters | r/AIDungeon | 2025-11-25 |
| The third-person setting does not reach the Narration | r/AIDungeon | 2025-08-27 |
| The story forgets faster with more players, because the context is shared | Arcanum guide (inferred analysis) | 2026-09-25 |
| Overlapping Actions make the story incoherent when nobody orders the group | Latitude's own copy | 2026-12-08 |
| The model cannot tell which of two humans acts | r/SillyTavernAI | 2025-04-24 |
| Several humans in one story needs an exposed relay server and a mod | the mod's README | read 2026-12-12 |
| A Character speaks for another Character, or for the person | r/CharacterAI | 2025-10-18, 2025-10-24 |
| The group feature changes under the players and breaks their habit | r/CharacterAI | 2025-10-12 |
| A player who leaves by the wrong button thinks the Game is lost | Arcanum guide, from Latitude's copy | 2026-09-25 |
| A Game waits for a player who has gone away | Arcanum guide; Voyage removes such a player after five missed Actions | 2026-09-25, 2026-08-25 |

## Patterns that recur

No pattern is a recommendation. Ticket 05 decides.

1. **The group settles who acts in one of three ways (known).** A timer, as in Party Lore, Quillroll
   and Voyage. A person who picks the next speaker, as in Kindroid's Manual mode and SillyTavern's
   Manual reply order. Or no order at all, as in AI Dungeon, where the group agrees its own order
   outside the app.
2. **A skip is silence plus a clock (known).** Kindroid waits 20 seconds after a human Message
   before a Kin answers, by default. Party Lore waits for the timer. Quillroll closes a vote on a
   clock. Marinara waits for a submit or an explicit pass from each player. AI Dungeon has nothing to
   skip.
3. **The model learns who acts from a name in the text (known).** AI Dungeon's Third Person
   replaces "You" with a name. The SillyTavern mod swaps in a different Persona for each sender.
   Kindroid gives each person a Room bio as shared context. Marinara attributes each Message to the
   authenticated player and freezes the Persona snapshot.
4. **One shared history is the unit, and it costs memory (known for AI Dungeon, inferred
   otherwise).** Every app that shares a story shares one context window. More players means the
   same window covers less of the story. No app in this sample gives each player a separate history
   of the same Game.
5. **The same failure repeats everywhere (known).** The model merges the players, or writes for one
   of them. Three apps in this sample carry a player report of exactly that: AI Dungeon,
   SillyTavern and Character.AI.
6. **A host holds the Game (known).** The host brings the model and the settings (AI Dungeon, Party
   Lore, Marinara). The host can remove a player (AI Dungeon Block, Kindroid block and remove,
   Marinara kick). Ownership can be handed over (Kindroid transfer, Voyage server owner).
7. **An invite is a code or a link, and the code is the only door (known).** AI Dungeon: "anyone who
   has the code can join". Kindroid: an expiry and a join cap on each link. Marinara: password,
   approval and a pinned certificate. Voyage: public rooms, or friends-only rooms.
8. **Accounts follow the platform (known).** A central app needs an account (AI Dungeon, Voyage,
   Character.AI, Kindroid, Friends & Fables). A Discord bot uses the Discord account. A self-hosted
   app uses a server handle (SillyTavern) or a direct connection between two installs (Marinara).
9. **Hosting has three shapes (known).** A central server. A bot inside a chat platform. A
   self-hosted server, reached directly or through a relay.
10. **Several humans in one story is usually an add-on (known).** SillyTavern needs a mod. Marinara's
    support is work in progress. NovelAI has none. AI Dungeon, Voyage, Character.AI, Kindroid and the
    Discord bots ship it as a feature of the app.

## What this research does not answer

- How a shared story keeps our story model: a Swipe per Message and a Retry of the last Message.
  No page here says what a Retry does once another player has acted, and most of these apps let a
  Message be retried only by the player who wrote it (inferred).
- Who holds the Busy state when two Actions arrive in the same second. Marinara names the problem
  and answers it with a round collector and one generation lock. (known for Marinara, unknown
  elsewhere)
- Whether a Game setting such as the Author's Note or the Narrator Mode belongs to the host or to
  the group. Only AI Dungeon states an answer: the host's settings apply to all. (known)
- Whether an Autoplay run could stand in for an absent player. No app in this sample has a model
  that plays one seat of a shared Game. (known as absent from the sample)
- How many people actually use these features. No page here gives a count of shared Games or of
  players in one. (known absent)

## Sources

All pages read on 2026-12-12.

- Latitude, "Do you support Multiplayer?", help.voyage.io/faq/do-you-support-multiplayer, page
  updated 2026-12-08.
- Latitude, "How do I play AI Dungeon?", help.voyage.io/faq/how-to-play, updated 2026-12-08.
- Latitude, AI Dungeon vs Voyage comparison, masterofdungeon.com/en/compare/ai-dungeon-vs-voyage,
  2026-11-08 (third party).
- Arcanum RPGs, "AI Dungeon Multiplayer (2026): How It Works, What It Costs, and Why the Table
  Forgets Faster", arcanumrpgs.com/blog/ai-dungeon-multiplayer/, 2026-09-25 (third party; quotes
  Latitude's copy).
- Latitude Team, "AI Dungeon Multiplayer is Out!", aidungeon.medium.com/ai-dungeon-multiplayer-is-out-84177419bf7a,
  2020-04-09. The page answered 403; the title and the date come from the search index.
- GamingOnLinux, "The AI generated text adventure 'AI Dungeon' can now be played online with
  others", gamingonlinux.com, 2020-04-15.
- r/AIDungeon "How to have 2 players in multiplayer?", reddit.com/r/AIDungeon/comments/1ejn3as/,
  2024-08-04.
- r/AIDungeon "How to best go about Multipayer, and which model is best for it?",
  reddit.com/r/AIDungeon/comments/1j9e5e5/, 2025-03-12.
- r/AIDungeon "AI Dungeon, Multiplayer, and Third Person",
  reddit.com/r/AIDungeon/comments/1n1tk3b/, 2025-08-27.
- r/AIDungeon "Multiplayer", reddit.com/r/AIDungeon/comments/1p61nlu/, 2025-11-25.
- r/Voyage "[Beta/Alpha] June 12th 2026 Patch Notes",
  reddit.com/r/Voyage/comments/1u432q4/, 2026-06-12.
- r/Voyage "[Prod] August 25th 2026 Patch Notes", reddit.com/r/Voyage/comments/1vyh3i3/, 2026-08-26.
- SillyTavern documentation, "Multi-user mode", docs.sillytavern.app/administration/multi-user/.
- SillyTavern documentation, "Group chats", docs.sillytavern.app/usage/core-concepts/groupchats/.
- L. Dobbelaere, "sillytavern-mp", github.com/LiamDobbelaere/sillytavern-mp, README.
- r/SillyTavernAI "SillyTavern Multiplayer (Unofficial)",
  reddit.com/r/SillyTavernAI/comments/1k3m07s/, 2025-04-20.
- r/SillyTavernAI "Ant tricks to play multiuser (Multiplayer) RPG in sillytavern",
  reddit.com/r/SillyTavernAI/comments/1k7059v/, 2025-04-24.
- r/SillyTavernAI "Multiple {{User}} RP?", reddit.com/r/SillyTavernAI/comments/1th5fev/, 2026-05-18.
- r/SillyTavernAI "Is there a need for multiplayer roleplays in ST?",
  reddit.com/r/SillyTavernAI/comments/1uvb453/, 2026-07-13.
- Marinara Engine, "Optional multiplayer", github.com/Pasta-Devs/Marinara-Engine/blob/main/docs/development/multiplayer.md,
  read 2026-12-12.
- Marinara Engine, release v2.5.1, github.com/Pasta-Devs/Marinara-Engine/releases/tag/v2.5.1.
- NovelAI documentation, "Story settings", docs.novelai.net/en/text/editor/storysettings/.
- r/NovelAi "Can you share your story to another user?",
  reddit.com/r/NovelAi/comments/121ble9/, 2023-03-25.
- Character.AI blog, "New Feature Announcement: Character Group Chat",
  blog.character.ai/new-feature-announcement-character-group-chat/, 2023-10-11.
- Character.AI blog, "AMA Recap and January 2024 FAQ",
  blog.character.ai/ama-recap-and-january-2024-faq/, 2024-01-24.
- approachableai.com, "Character AI Rooms: Everything You Need to Know", 2023-05-09 (third party).
- r/CharacterAI "What's the difference between group chats and rooms?",
  reddit.com/r/CharacterAI/comments/17h341v/, 2023-10-26.
- r/CharacterAI "Group chats rant", reddit.com/r/CharacterAI/comments/1iax27t/, 2025-01-27.
- r/CharacterAI "C.ai's groups", reddit.com/r/CharacterAI/comments/1lq5me7/, 2025-07-02.
- r/CharacterAI "Genuine question, why aren't they investing resources into group-chats?",
  reddit.com/r/CharacterAI/comments/1lri1ft/, 2025-07-04.
- r/CharacterAI "What did they do to group chats?", reddit.com/r/CharacterAI/comments/1o4x4wj/,
  2025-10-12.
- r/CharacterAI "Groups", reddit.com/r/CharacterAI/comments/1o9lfku/, 2025-10-18.
- r/CharacterAI "Anyone else having trouble with groups?",
  reddit.com/r/CharacterAI/comments/1ofcwjn/, 2025-10-24.
- Kindroid help, "Rooms", kindroid.ai/v2/docs/rooms/, updated 2026-10-06.
- Kindroid help, "Update log", kindroid.ai/v2/docs/update-log/, 2026-11-30.
- r/KindroidAI "9/23: Rooms are now open in V2", reddit.com/r/KindroidAI/comments/1woio3e/,
  2026-09-23.
- Party Lore, "How It Plays", partylore.com/how-it-plays/.
- Quillroll, "AI Text Adventure Discord Bot: Play Together and Vote", quillroll.com/discord.
- nesquikm, "mythwobble", github.com/nesquikm/mythwobble, README.
- JiFish, "discord-ai-storyteller", github.com/JiFish/discord-ai-storyteller, README.
- Taverna, "How to Play", tavernadm.com/how-to-play.
- Friends & Fables, "Multiplayer AI RPGs Can Fit Into Any Schedule",
  fables.gg/blog/multiplayer-ai-rpgs-can-fit-into-any-schedule, 2025-09-23.
- Arcanum RPGs, "Friends & Fables Pricing (2026)", arcanumrpgs.com/blog/friends-and-fables-pricing/,
  2026-09-24 (third party).
- aitools.fyi, "Friends & Fables Pricing, Reviews, Alternatives" (third party, undated in the
  snippet).
