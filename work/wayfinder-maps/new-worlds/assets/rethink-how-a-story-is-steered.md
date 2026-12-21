# Rethink: how a story is steered

This is a snapshot of the talk with the owner on 2026-12-21. It says what we found, what is decided, and what is still open. [Ticket 55](../issues/55-grilling-rethink-how-a-story-is-steered.md) takes the open questions. The current design is in [how a story moves on](how-a-story-moves-on-design.md).

Labels: **known** (checked in a file), **inferred** (my reading of the facts), **owner** (he said it).

## In short

The owner asked whether the way we keep adding Objectives, Nudges and events around The PK Girl has a deeper problem. The answer is yes, and it has two halves (inferred):

1. **A Trigger cannot ask where the story stands.** It can only count Narrations or look at the place. So the dinner knock came during breakfast.
2. **A scene has no home of its own.** One scene is spread over an Objective, lore entries, Nudges, events and counts. Nothing says that a scene is open, over, or no longer possible.

Day 2 shows both. We fixed it twice, and each fix caused the opposite fault.

## The evidence

### Day 2 swung from one bad shape to the other (known)

| Shape | What went wrong |
|---|---|
| Six Objectives in a strict line (before [ticket 40](../issues/40-build-simplify-the-pk-girl-flow.md)) | Two of them could only end in one Region. The story got stuck, and one Game spent 19 Messages on baking. |
| One free Objective, `the_second_day` (ticket 40, owner's Option B) | The knock came during breakfast and the night ended during an escape. The plaza, the cafe and the warehouse were not played as written. |

Our repair was to raise the counts from 7 to 14 and from 13 to 26. That moves the fault, but does not remove it (inferred).

The engine offers a strict line or one open space. What is missing is the middle: several scenes open at once, some of them optional, each with its own moment.

### Other findings

- **Triggers guess (known).** 17 of the 29 Triggers wait for a count. `dinner_knock`, `octal_at_the_warehouse` and `second_night_backstop` carry "if he is here, if he is there" branches, because they do not know what has happened.
- **The engine knows more than a Trigger can ask (known).** The Swipe state holds which Objectives ended and which Characters are present. A Trigger cannot test that an Objective ended, or that a Character is absent.
- **An optional scene cannot close (known).** An Objective that no other Objective needs stays current for the rest of the Game.
- **The narrator invents what it was not shown (known for one Game).** In the Round-2 Autoplay Game from the second morning, no narrator prompt named the Gammex site, the cafe or the umbrella seller. The narrator invented a front company on Kestrel Street. Those scenes were inside the current Objective, so showing later Objectives would not have helped.
- **Clear, ordered scenes play best (known).** The ending chapters had the best scores and no inventions.
- **Nothing lies between a Nudge and an event (known).** A Nudge changes the next Narration. It has about 230 characters, and the engine always tells the narrator that it "may" bring it up and that the player may decline. An event adds a Message of its own, right after the last Narration. It has about 1,120 characters and always happens.
- **An event has to fit on whatever was just written (inferred).** The player did not act in between. So 8 of the 15 events say "do not move" the player, and two of them also say to finish the earlier scene first (known).
- **One model (known).** All 40 stored trial Games used `deepseek-v4.1-flash`. We cannot tell which faults come from the model.
- **No full Game (known).** No Game has gone from the opening to the ending. The Round-2 report says that Objectives 1 to 16 were all completed. Its pack tables show that `monikas_house` was not.

## What the owner decided or said

- **The map ends** with The PK Girl played through and the written way to choose and build Worlds. A second World gets its own map.
- **Nudges stay.** They push the plot along.
- **No whole plot in the prompt.** It is a hack, and it does not scale to a bigger story.
- **Later Objectives must not end early.** Code should make sure of it. This is already built ([ticket 38](../issues/38-build-objective-check-respects-needs-and-recent-proof.md)): the Objective check asks only about current Objectives and the next one.
- **Nudges and events are too vaguely divided.** Entering the bar and Laurie's breakdown should be events. Events should be lighter and more flexible, so that they do not feel out of place.
- **Dinner waits for the player to leave and come back.** The dinner event must not happen while he is still in the house after breakfast.
- **Two roles for a Character.** Cassie comes to the player and wants to sneak out. Monika is someone the player may happen to meet.
- **An extra Message has its own meaning.** An event adds a Message, and a Nudge only changes the next one. Working the push into the story feels more natural. An extra Message feels more special, as if something dramatic happens. He is not sure whether to keep both.
- **Time and days are left out for now.** They would be one more variable to control.
- **Character walks matter little.** The timed walks of the source game are mostly local colour.

He called three ideas interesting, but decided nothing about them:

- promises that the story must keep
- Characters with their own list of things to do
- a push that grows as the story drifts

## How the ideas fit together

Each idea is one property of the same thing: a scene (inferred).

| Idea | As a property of a scene |
|---|---|
| Promises | The scenes that are open now |
| Places that light up | Where the scene can happen |
| A Character's own list | Whose scene it is, and which scene comes before it |
| A push that grows | Background text, then a Nudge, then an event |
| Lighter events | Background text that is loaded before the player arrives |
| Show what is still to come | The narrator sees the open scenes and the next one |
| No more counting | The scene opens when the scenes before it are over |
| Time and days | The order of the scenes: it is evening because the dinner scene opened |

A scene can reach the player in three ways:

| Way | Example | Nearest thing today |
|---|---|---|
| Someone comes to him | Cassie wants to sneak out | Nudge |
| He comes upon it | Monika is shopping in the plaza | Event tied to a Region |
| It happens anyway | The knock at dinner | Event on a count |

### Three tools, and no fourth one

An earlier draft said that a tool was missing: something that happens inside the next Narration. The owner found that it is not needed (2026-12-21). If the narrator already knows what is in the bar, the bar works when the player walks in.

| What the author wants | Tool |
|---|---|
| Something is there when the player arrives | Background text (`material`), loaded before he arrives |
| The player should think of going there | Nudge |
| The world interrupts the player | Event, with its own Message |

**The bar works this way today (known).** In the Round-2 Socialiser Game, the player wrote "Head into the bar with Laurie". The reply had the pool table, the sea lion, both regulars and the bartender's "Can't help you there". No event fired and no Nudge was in that prompt (`design-round-2/s1/socialiser/trial-1/calls/00061-narration.md`). The bar's text had loaded with its Objective.

**The plaza and the warehouse do not (known).** Their texts are not in the `material` of `the_second_day`. The event `card_in_the_crowd` loads the plaza and the cafe, and `octal_at_the_warehouse` loads the warehouse. An event fires after the arrival, so the narrator writes the arrival without that text.

**The limit.** Background text and a Nudge only make a thing likely. What must happen needs an event.

### Time without a clock

[Ticket 21](../issues/21-grilling-how-a-story-moves-on.md) (decision 35) already left out an engine clock. A story like this one does not need it (inferred): the order of the scenes is its time. The dinner scene opens when the plaza is over and the player is back home, and that makes it evening.

One case stays open: the player who lingers and never moves on. Something must end his day. That can be one late count, or the Time Skip that [rooms and transitions](../../rooms-and-transitions/map.md) will design.

### No new word needed

`CONTEXT.md` already calls an Objective "one beat of the story". So this needs no new word: `the_second_day` is simply too big to be an Objective.

## The direction I recommend (not decided)

1. **Make each Objective one scene.** Several can be open at once.
2. **Let a scene be optional.** It can close without being played, for example when dinner starts.
3. **Let a Trigger ask about the state.** The first two questions are "has this Objective ended?" and "is this Character here?".
4. **Keep the pushes with the scene,** from background text to an event.
5. **Keep background text, Nudges and events, each for its own job.** Load the text of a place before the player gets there.

Parts 1 and 3 need each other. Small scenes give the engine facts, and the questions use them. Without part 3, a smaller scene still counts and guesses.

**Try it in World data first.** Several current Objectives and `needs` already work, so day 2 can be written this way with no engine change. [Ticket 56](../issues/56-build-the-pk-girl-day-2-as-small-scenes.md) holds the plan. An optional scene belongs to the Objective around it, and closes with it. The trial shows which engine changes are worth it.

**What this does not fix:**

- wrong Room choices by the Quantifier ([ticket 54](../issues/54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md))
- wrong answers by the Objective check, which gets more questions when more scenes are open
- leaks in Options ([ticket 43](../issues/43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md))
- limits of the model

**The main risk:** several open scenes may pull the narrator in several directions at once.

## Day 2 in the source game

Our World has the wrong order. Cassie asks for the plaza at breakfast, so the plaza is an outing and not a search for clues. The source runs like this (known, `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`):

1. Breakfast. Laurie asks the player to go to Ethan, and she stays at home (l.187889). Ethan finds a way in, but the password can take all day: "you may want to come back later" (l.188355).
2. Back in the kitchen, Laurie says "There must be something else we can do..." (l.98193). Cassie remembers that the kidnappers talked about a "silo" (l.188974). Laurie suggests the plaza, because somebody there may know (l.189030). So Ethan's wait and Cassie's memory are the reason for the plaza.
3. The player goes alone. Someone hands him Katryn's card, and she talks to him in the cafe. Monika is there shopping, and can ride home with him.
4. Back home, Cassie is bored and whispers "wanna take me to the park?" (l.209178). The choices are to refuse, to send her to her sister, or to sneak out. The chance ends when dinner is almost ready (l.123360 to 123400).
5. At dinner, Laurie asks how the plaza went (l.128193). Then comes the knock.
6. That night, the player meets Katryn, and it is Octal's trap. Meanwhile Ethan phones Laurie about a "breakthrough". She goes to him early the next morning, and is taken there (l.209256).

Our World kept none of the links between these scenes (known): Cassie's memory of the silo, Ethan's "come back later", and his phone call to Laurie.

Cassie never goes to the plaza alone. She goes only when the player takes her.

## Ideas we left, and why

- **The whole plot with a "you are here" mark.** The owner rejected it (see above). The paid test for it ($1.50 cap) was never run.
- **Remove the Nudges.** I proposed it and was wrong. The best Game had none only because it was the linear ending.
- **An engine clock.** See "Time without a clock".
- **The engine tracks where every Character is.** The source game does less of this than I claimed. A scene can say in its text where someone is.
- **Four Objectives in a line for day 2.** I proposed it before I reread ticket 40. It would bring back the first bad shape.
- **Objectives per Region.** Day 2 spans several Regions, so it does not fit well.
- **The narrator writes state changes with its prose.** Retry, streaming and the player's edits would leave the state out of step with the text.
- **No Objective check, only Triggers.** Players reach the same point by different routes.

Eight advisors looked at the design in two rounds. In the second round, two of three said that smaller scenes alone would only rename the counts. That is why part 3 is in the direction above. The third said to prove the shape in World data before any engine change.

## What waits for this

- **Can go ahead:** [ticket 53](../issues/53-build-the-pk-girl-kidnapping-names-where-the-helicopter-waits.md), the helicopter fix.
- **Needs the owner, but not this:** [ticket 13](../issues/13-grilling-jerrick-and-josie.md) (Jerrick and Josie) and [ticket 50](../issues/50-grilling-protagonist-gender-neutrality-in-worlds.md) (protagonist gender).
- **Should wait:** the full test Game, the owner's own play, and the Go port of these parts ([go-port ticket 28](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md)).
