# Research: prose styles and turn structures that interactive stories use

- Ticket: [65](../issues/65-research-prose-styles-and-turn-structures.md).
- All web sources were read on 2026-12-24 unless a section says otherwise.
- Marks: `known` means a cited source says it. `inferred` means this pack draws the conclusion from cited facts. `guessed` means no source supports it.
- A **Narration** is one Message the narrator writes. A **turn** here means the text between two choices or Actions of the player.
- Words for craft ideas are explained the first time they appear.

## Summary

- `known`: Interactive stories use a small set of repeatable turn shapes. A **parser** turn (the program reads a typed command) describes a place and what can be done in it. A choice-game passage is a short scene that ends in a choice. A **storylet** is a small piece of story with a condition and an effect. A visual-novel line is one short line at a time. A gamebook section is a few short paragraphs that end in a branch. **Scene and sequel** are larger units: a fight for a goal, then a reaction that chooses a new goal. A game master describes a situation that asks for a response. (tables below)
- `known`: Several sources treat long blocks of text before the next action as a cause of lost interest. Jon Ingold of inkle says three or four paragraphs before a choice caused a "significant tail-off" in readers of *Frankenstein*, so *Sorcery!* was broken into "ruthlessly short chunks". (Ingold, 2013)
- `known`: Writers name these causes of dragging inside one turn: too much description, an adjective for every noun, worn phrases, filler verbs and adverbs, explaining feelings instead of showing them, exposition dumps, and sentences that do neither reveal character nor move the plot. (Nelson; Short; Orwell; Leonard; Choice of Games)
- `known`: Across turns, sources name a second set of causes: every turn the same shape, the same choice asked again, rehashing the same argument, and always ending at maximum tension. (Wrede; Writing Excuses; Swain; Choice of Games)
- `known`: Good endings to a turn do not need a question or a list. A **partial ending** closes something and leaves something else open. A **cliffhanger** stops just before a danger or question is resolved. Sources advise variety: some turns end on a sharp open question, some on a decision, some on a satisfying small close. A steady diet of cliffhangers is called exhausting, cheap or numbing. (Wrede; Writing Excuses; Fictorians)
- `known`: Visual novels leave out what the screen shows: faces, clothes, places, time of day, and sounds that have effects. The text then carries voice, interior life, memories, implications, and anything the art cannot show. Some developers also warn that the text must still say where the characters are when a background change alone does not tell the player. (Steamberry Studio; VN Paths; Ren'Py)
- `inferred`: Chronicler's dashboard (Room image and portraits) gives a Narration the same bargain as a visual novel, but only for what the image actually shows. A Narration should not repeat visible appearance or room layout. It should still name who is present, what changed, and what matters.
- `inferred`: The owner's idea (scene and action, then dialogue, then a last paragraph that moves the story on) is close to a small **scene** followed by the start of a **sequel** in Swain's terms. It is also close to the shape that most interactive sources use: a situation, an exchange, then a change that points forward.
- `inferred`: No source supports "end every turn on a hook". The sources that discuss turn endings ask for variation and for endings that fit the genre and the moment. The owner's warning against overdoing hooks is supported by these sources.

## Turn structures

A turn structure is the order of parts in one turn of text. "Usual length" is what the cited source describes, not a rule for Chronicler.

| Name | Parts in order | When writers use it | Usual length | What moves the story | Fit for one Narration in Chronicler | Sources |
|---|---|---|---|---|---|---|
| Parser turn (Inform and the Infocom tradition) | Room or situation description; objects and exits; then the answer to the player's command | When the player types a short command, such as `look`, `take`, `north` | A room description is a few sentences; a command reply is often one sentence | The reply shows a change in the world and names what the player can now do | Fits Interactive Fiction mode, where the player gives short Actions. A Narration can use the same habits: name the few things that matter and hint at what can be tried | Nelson; Short, "The Prose Medium and IF" |
| Choice-game passage (Choice of Games and inkle) | A short piece of scene or dialogue, then a choice | When the player picks from a menu of Options | A few short paragraphs; inkle cut *Sorcery!* into "ruthlessly short chunks" | The choice changes a stat, a relationship or the next passage; the passage ends on a decision point | Fits Interactive Fiction mode with Options. It also fits Novel mode if the last lines leave a decision to the player without listing choices | Ingold; Choice of Games blog |
| Storylet | A piece of content; a condition (prerequisite) that must be true; an effect on the world state | In games with many small scenes that unlock by state, such as *Fallen London* | Failbetter wrote storylets in three or four chunks, each shorter than a paragraph; about 200 words | The effect changes the world state, which unlocks other storylets; the situation asks the player to decide quickly | Fits Chronicler's Triggers, Objectives and state: each Narration can be a storylet whose condition is the current state and whose effect changes it | Short, "Storylets: You Want Them"; Failbetter, "From the Word Mines" |
| Disco Elysium short exchange | One short spoken line or a short paragraph, often with a skill's aside, then the next click | In dialogue-heavy role-playing games where text is read in a column | One to a few sentences per click; the lead writer compared it to Twitter | A sharp voice, a personal jab or a new fact pulls the next click | Fits a dialogue-heavy Narration, but Chronicler delivers one Narration per Action, not one line per click. A Narration can hold several such lines | Kotaku on Kurvitz's GameSpot interview |
| Visual novel line (ADV) or page (NVL) | ADV: one line in a box at the bottom of the screen, then click. NVL: several lines on a full-screen page, then clear | In visual novels, with sprites (character pictures) and backgrounds on screen | ADV: one line. NVL: several lines per page | Voice, expression changes, art and sound carry the beat; the click moves to the next line | Fits a dashboard with Room image and portraits. The text should not repeat what the art shows, but must carry what it cannot | Ren'Py NVL tutorial; Steamberry Studio |
| Gamebook section | A few short paragraphs of situation and consequence, then two or three numbered choices, or a single "turn to" | In choose-your-own-adventure and Fighting Fantasy books | A few short paragraphs; Jonathan Green planned about 20 scenes in a 400-paragraph book | A consequence happens now, and the branch hands control back to the reader | Fits Interactive Fiction mode with Options. Green warns that a "turn to" with only one option is lazy; a section should offer a real choice | Green; Fabled Lands guidelines (Morris) |
| Swain's **scene** | Goal, then conflict, then disaster | When a character fights for a clear goal against opposition | A scene can span a chapter; in a game it can span several turns | The disaster changes the character's situation and points the story into the future | Fits across turns better than inside one Narration. A Narration can be a small scene: a want, an obstacle, a setback | Swain, *Techniques of the Selling Writer* |
| Swain's **sequel** | Reaction, then dilemma, then decision | After a disaster, to show the character absorbing it and choosing what to do next | Shorter than a scene; a bridge between two scenes | The decision turns the disaster into a new goal | Fits a Narration that is mostly aftermath and a choice. It can also be the last paragraph of a Narration: a reaction that leads to a decision | Swain |
| **Motivation-reaction unit** (Swain) | A sentence about the world outside the character, then a sentence about the character's reaction | At sentence level, inside any scene | Usually one or two sentences per unit | It makes cause and effect clear: the reader sees what caused the reaction | Fits inside a Narration as a sentence pattern. It can make action and dialogue feel immediate | Swain |
| Game-master scene and handback | Describe the immediate situation with concrete senses; give something to react to; make a move; hand the turn back | At a tabletop role-playing game | A few sentences, then the players act | A situation that demands a response: a threat, an opportunity with a cost, a person in a spot | Fits Interactive Fiction mode. Dungeon World says to end with "What do you do?"; Chronicler avoids a question to the player, so the Narration must show the pressure and stop | Dungeon World SRD |
| Opening overture (an opening that sets the scene) | Who the player is; where they are; what is going on; an initial task | At the start of a game or story | Two short paragraphs in Nelson's example from *Trinity* | It gives the player a place, a role and a reason to act | Fits the opening Narration of a Game. It is a strong model for the first Narration of a World | Nelson, *The Craft of Adventure* |

## Prose styles

A **prose style** is the surface a reader hears: sentence length, word choice, how much is described, how close the narrator stands to the protagonist (the main character), and how much humour is allowed. The styles below differ from each other. They are not ranked.

| Style | What a reader notices | 3 to 5 plain traits a writer can follow | A known work | A story it fits badly | Sources |
|---|---|---|---|---|---|
| Plain and transparent | The words get out of the way; the meaning is easy to follow | 1. Prefer short, common words. 2. Prefer active verbs. 3. Cut every word that can go. 4. Avoid worn metaphors and jargon. 5. Say concrete things, not vague ones | Orwell's *Animal Farm*; Orwell's essay "Politics and the English Language" | A gothic or comic story where the sound of the words is the pleasure; Orwell's rules would flatten the voice | Orwell, "Politics and the English Language" |
| Hard-boiled and noir (tough crime story) | A tough, dry voice; talk and physical details carry the scene; the city feels dangerous | 1. Keep sentences short and direct. 2. Let dialogue carry much of the scene. 3. Use ordinary speech, not fancy slang. 4. Show weather, light and objects through the narrator's mood. 5. Do not fake toughness; Chandler says brutality is not strength | Hammett's *The Maltese Falcon* (named in Chandler's essay); Chandler's own detective stories | A gentle village mystery or a lyrical romance; the hard voice would sound like a costume | Chandler, "The Simple Art of Murder" |
| Minimalist (the iceberg style) | Much is left unsaid; short sentences; dialogue sounds ordinary; the reader feels the feeling under the surface | 1. Use short declarative sentences. 2. Use plain words. 3. Let dialogue stand without adverbs or fancy tags. 4. Leave out what the reader can infer. 5. Show physical action instead of explaining feelings | Hemingway's "Hills Like White Elephants" | A story whose point is rich interior politics or a lush invented world; the style would starve it | Hemingway, "Hills Like White Elephants" |
| Lyrical and ornate | Long sentences with rhythm; unusual words; the narrator's voice is a pleasure in itself; details feel enchanted | 1. Use long, rhythmic sentences. 2. Choose words for sound as well as meaning. 3. Let the narrator's voice dominate. 4. Use detail as enchantment, not inventory. 5. Keep a strong inner music | Nabokov's *Lolita*; Nabokov's lectures describe the writer as an enchanter | A fast chase, a spare dialogue scene, or a visual novel whose art already shows the surface; the prose would slow the action and repeat the picture | Nabokov, "Good Readers and Good Writers" |
| Stream of consciousness (the flow of a mind) | The reader is inside a mind; thoughts jump and circle; time bends; outer events arrive through impressions | 1. Follow the mind's jumps. 2. Use fragments and associative links. 3. Let impressions arrive from all sides. 4. Let time bend. 5. Keep outer plot secondary to inner flow | Joyce's *Ulysses* (discussed by Woolf); Woolf's *Mrs Dalloway* | A fair puzzle or a mystery where clues must be clear and ordered; the reader could lose the clue in the flow | Woolf, "Modern Fiction" |
| Gothic and weird | A mood of dread or wonder; slow build; one strange thing in an otherwise real world; atmosphere over action | 1. Put mood before action. 2. Keep everything real except one marvel. 3. Build awe or fear slowly. 4. Choose a few suggestive details, not a catalogue. 5. Use a single strong effect | Lovecraft's "The Call of Cthulhu" | A light comedy or a fast adventure; also a scene where the picture already shows the monster, which can make a long description funny instead of scary | Lovecraft, "Notes on Writing Weird Fiction" |
| Comic and absurd (joke-telling, surreal) | A deadpan voice; unexpected comparisons; jokes in the narration; serious things treated lightly | 1. Keep a straight face. 2. Use unexpected comparisons. 3. Let digressions be short. 4. Put jokes in the narration as well as in speech. 5. End a joke quickly | Douglas Adams's *The Hitchhiker's Guide to the Galaxy* | A story of grief, horror or serious danger; a joke in the narration breaks the mood | Adams, MacWorld interview (1985) |
| Dialogue-forward visual novel | Mostly people talking; short lines; little description; the picture carries faces and places; the voice carries feeling | 1. Keep lines short. 2. Let speech carry most of the scene. 3. Do not describe what the sprite (the character picture) or background shows. 4. Keep inner monologue sparse, especially for a blank-slate protagonist (one with little fixed personality so the player can fill it). 5. Use silence and pauses | *Clannad*; *Doki Doki Literature Club*; *Ace Attorney* | A story with a large cast and many locations, or a mystery whose clues live in described detail; visual novels often have a small cast and few places | Steamberry Studio; VN Paths; Ren'Py |
| Second-person parser interactive fiction | "You" are in a place; the text names a few objects and exits; the prose is terse and exact | 1. Use "you" and the present tense. 2. Keep it terse. 3. Foreground the objects and exits that matter. 4. Use a few exact sensory details. 5. Hint at useful things; do not promise what the world cannot do | *Zork*; *Trinity*; *Curses* | A story about a fixed protagonist's inner life, or a dialogue scene where the player cannot type free commands; the "you" and object focus would fight it | Nelson; Short, "The Prose Medium and IF" |

## What makes text drag, and what to do

### Causes inside one turn

| Cause | What it looks like | What writers do about it | Sources |
|---|---|---|---|
| Too much description | A room or person described in every part; adjectives stacked on every noun; detail for its own sake | Cut to one to three essentials; use one particular detail; let the player examine for more; make each detail do work | Nelson; Short; Leonard |
| Explaining feelings instead of showing them | "She felt afraid" or a paragraph of inner explanation where an action would do | Show a physical reaction, a gesture, or a choice; let the reader infer the feeling | Swain; Choice of Games; Leonard |
| Exposition dump (a block of background information) | Backstory or world rules explained all at once before anything happens | Give information when it matters; reveal it bit by bit; use a glossary or a scene where the rule is about to be broken | VN Paths; Steamberry Studio; Short |
| Long blocks before the next action | Three or four paragraphs before the player can act | Break the text into shorter paragraphs or chunks; end sooner; cut the part readers skip | Ingold; Leonard; Steamberry Studio |
| Worn phrases, filler verbs and adverbs | "Suddenly", "and then", "he admonished gravely", "render inoperative", ready-made metaphors | Use concrete verbs; cut adverbs and exclamation marks; replace worn phrases; read the prose aloud | Orwell; Leonard; Choice of Games |
| Sentences that do not work | A sentence that neither reveals character nor moves the plot; a scene with no job | Cut the sentence; make every scene advance plot, develop character, set tone, or contrast with its neighbour | Choice of Games; VN Paths |
| A situation that asks for no decision | The text spends its time on what the problem is instead of what to do about it | Present a compelling situation quickly and let the player decide | Failbetter, "From the Word Mines" |
| A monotonous scene | Characters go over the same ground; the opposition is weak; the disaster is not disastrous | Add an external twist; strengthen the opposition; make the setback real; give the character a new problem | Swain |
| Too many choices that do not matter | A choice that only changes a picture or leads to an immediate game over | Make choices reveal values, pose a real dilemma, or change the path in a way the player can feel | VN Paths; Green |

### Causes across turns

| Cause | What it looks like | What writers do about it | Sources |
|---|---|---|---|
| Every turn has the same shape | Narration, speech, narration again; the same rhythm and length every time | Vary the shape: some turns dialogue-only, some action-only, some a single image; let the story's needs pick the shape | Inferred from the ticket's measurements; Wrede on variety; Writing Excuses on varying breaks |
| The same choice asked again | The player is offered the same kind of decision in the same register | Offer choices in different registers (kinds of choice, such as a joke, a threat or a kindness), about different plotlines, at cross-purposes | Choice of Games (Jason's judging note) |
| Always at maximum tension | Every turn ends on a cliffhanger or a threat; the reader becomes numb | Vary the emotion at the end: fear, anxiety, sadness, satisfaction, curiosity; let some turns end calmly | Writing Excuses; Wrede; Fictorians |
| A steady diet of shut-down endings | Every scene ends with the character going to sleep or the conversation simply stopping | Make the ending look forward as well as back; close one thing and open another | Wrede |
| The same cliffhanger trick | A threat that is always cancelled at the start of the next turn; a fake-out | Pay off promises; do not cry wolf; use a cliffhanger when the moment earns it | Fictorians; Writing Excuses |
| The same mood in every unit | Every storylet or scene has the same tone, so a long run feels flat | Let units carry different moods; support slapstick, tragedy and action in separate units, as long as each unit works | Failbetter, "From the Word Mines" |

## How they end a turn

The last lines of a turn do several different jobs. They do not have to be a question to the player or a list of choices.

- `known`: A **partial ending** closes one thing and leaves another open. Patricia C. Wrede says every scene or chapter ending should tell the reader something is over and also pull the reader on. The pull can be emotional, physical or intellectual. (Wrede, 2019)
- `known`: A scene can end on a decision, a disaster, a new fact, a physical action, or a quiet thought that points to the next thing. Swain says a scene should end with the story pointed into the future, and a sequel ends with a decision that becomes a new goal. (Swain)
- `known`: A good ending lets the reader know the scene is over. Writing Excuses calls this a **dramatic break** and quotes the rule "in late, out early". It also says a break can be a pause to take a breath, not only a threat. (Writing Excuses, 2009)
- `known`: The same source warns that if every ending is at the same high tension, "the ten becomes a five". It recommends varying the emotion and, in some genres such as epic fantasy, letting a chapter end with satisfaction rather than a cliffhanger. (Writing Excuses)
- `known`: The Fictorians warn that cliffhangers used too often feel cheap and numb the reader. They list three kinds: a threat to a beloved character, a moment before an explosion, and a major event before the characters react. (Fictorians, 2015)
- `known`: Gamebook sections usually end with two or three choices or a "turn to" number. Jonathan Green calls a section with only one option lazy unless the structure forces it, and says a gamebook should give the reader real choices. (Green, 2012)
- `known`: Dungeon World tells the game master to end every move with "What do you do?" That is an explicit question. Chronicler's product rule is no question and no list in the Narration, so the equivalent is to show a situation that demands a response and stop. (Dungeon World SRD)
- `inferred`: The last lines can do one of these jobs without a question: show a change in the situation, show a consequence of the player's Action, put a person or thing in a spot, offer an opportunity with a cost, reveal an unwelcome truth, or show a sign of an approaching threat. These are Dungeon World's moves, turned into narration. (Dungeon World SRD; inferred)
- `inferred`: The owner's warning is supported: if every turn ends with a hook, the hooks become the same shape and the reader stops feeling them. The sources ask for a mix: some turns end on a sharp open edge, some on a small satisfaction, some on a decision, some on a quiet image.
- `known`: No cited source gives a fixed ratio or count of hooked versus quiet endings. The sources tie the choice to genre and to the moment: thrillers use more open edges, epic fantasy and slice-of-life (quiet everyday scenes) use more satisfying or quiet closes. (Writing Excuses; Wrede; VN Paths)
- `inferred`: A practical reading of the sources for Chronicler: end on a hook when the turn has earned one; otherwise end on a consequence, a decision, a small close, or an image that points forward. Do not add a question or a list of choices to make the turn feel open.

## Pictures: what visual novels leave out and what the text must still do

- `known`: Visual novels have two common text boxes. In **ADV** style, dialogue and narration appear one line at a time, usually in a box at the bottom of the screen. In **NVL** style, several lines appear at once on a full-screen page. The player clicks to advance. (Ren'Py NVL tutorial)
- `known`: Because visual novels show character art and backgrounds, they reduce description. Steamberry Studio says some developers remove all description of what can be seen; others reduce it. The same can happen to sound when the game has sound effects. (Steamberry Studio, 2025)
- `known`: Visual novels also tend to be dialogue-forward, with less narration and inner monologue. Some have no narration at all. (Steamberry Studio)
- `known`: VN Paths says to write to the art: when a sprite changes expression, the image says it, so the text should not repeat "she smiled". Save description for what art cannot convey: interior states, memories and implications. (VN Paths, 2026)
- `known`: Steamberry Studio warns that a location change must still be stated in the text when a background change alone does not tell the player where they are. (Steamberry Studio)
- `known`: Visual novels often use a smaller cast and fewer locations because every place and person needs art. They also cut transition scenes because a hard cut can be shown with a background change. (Steamberry Studio)
- `known`: Visual novels use silence and pauses: a line that is only "..." or a beat with no text can carry weight. (VN Paths)
- `inferred`: For Chronicler, the Room image and portraits can carry appearance, clothing, posture and place. The Narration must still carry who is present, what changed, what a character wants or hides, what the player should notice, and any sound or smell the image cannot show.
- `inferred`: A picture can make some description redundant, but it can also weaken a description that repeats it. A portrait that shows a smile makes "she smiled" a wasted sentence; a portrait that shows a neutral face makes "she forced a smile" useful.

## Open questions for the owner

1. Which Narrator Mode should the first prose style serve: Novel, Interactive Fiction, or both? The parser and gamebook sources fit Interactive Fiction; the visual novel and novel sources fit either.
2. Should one Narration be one beat (one exchange, one small change) or can it hold a whole scene-and-sequel cycle? The measured Narrations are 148 to 194 words; most interactive sources prefer shorter chunks.
3. When the dashboard shows a Room image and portraits, which facts should the narrator still state? For example, who is present, what changed, what is hidden.
4. Does the owner want quiet endings sometimes? If so, how should a World or Narrator Mode say "do not hook every turn" without naming a prompt? (How to make a model keep a style is ticket 66.)
5. Are Options shown next to free text? If yes, a Narration should not also ask a question or list choices. If no, the last lines still should not ask a question, per the product rule.
6. Should prose styles belong to a World, a Character, or a Narrator Mode? The owner picks by taste; this pack does not rank them.
7. Which of these styles should be tried on The PK Girl first? The ticket asks for the causes of dragging, not a prompt.

## Detail and sources

All URLs below were read on 2026-12-24. Each section names the claim marks and at most two quoted sentences per source.

### Turn structures and interactive writing

**Graham Nelson, *The Craft of Adventure* (second edition, plain text).**
https://www.ifarchive.org/if-archive/info/Craft.Of.Adventure.txt

- `known`: Nelson describes the parser room description. He says a room usually has "one to three essentials to get across, and the rest should be cut." He warns against a "mediocre room description" that gives every important noun its own adjective: "Each important noun - 'cavern', 'stream', 'waterfall', 'whirlpool' - has its own adjective." (two sentences quoted)
- `known`: He advises avoiding flippant descriptions for rooms the player revisits, varying vocabulary, and using more than sight: "smell, touch and sound are powerfully evocative."
- `known`: He describes the opening **overture** of *Trinity*: two paragraphs that tell the player who they are, where they are, and what is going on. He says the opening "ought to be striking and concise." (one sentence quoted)
- `known`: He says the first paragraph of *Trinity* is in "tense, blunt, headline-like sentences" while the second is "much more relaxed."

**Emily Short, "The Prose Medium and IF" (2008).**
https://emshort.blog/how-to-play/writing-if/my-articles/the-prose-medium-and-if/

- `known`: Short says IF prose has a special job: "constantly giving the player hints and directions without seeming to do so, building mood through specific physical detail, measuring the amount of exposition out into manageable pieces, and avoiding any commitments in prose that you're not willing to honor in the world model." (one sentence quoted)
- `known`: She calls text like "Something glints at the bottom of the lake" a direction to the player to examine, smash or kiss. She names this the **suggester** role of IF text (after Nick Montfort).
- `known`: She argues for economy: details with no purpose are "probably best omitted. This is a medium that rewards restraint." (two sentences quoted)
- `known`: She says a few particular details can create mood better than many common details, because players inspect every object.

**Emily Short, "Storylets: You Want Them" (2019).**
https://emshort.blog/2019/11/29/storylets-you-want-them/

- `known`: Short defines a storylet by three parts: "there is a piece of content," "there are prerequisites that determine when the content can play," and an effect on the world state after it plays. (two quoted fragments)
- `known`: She says storylets can reproduce many branching shapes (gauntlet, branch-and-bottleneck, loop-and-grow) and let a story be extended later without rewriting all existing content.
- `known`: She says a storylet is not only for procedural games; authors can test the design on index cards.

**Failbetter Games, "From the Word Mines" (2010).**
https://www.failbettergames.com/news/from-the-word-mines

- `known`: Failbetter wrote storylets in "three or four chunks, each of which is shorter than this paragraph." The whole piece was about 200 words.
- `known`: The method was: "think of an interesting situation that allows choice, present it quickly and see what the player wants to do." The writer says this comes from tabletop role-playing games.
- `known`: "the goal with writing a storylet is to present a compelling situation that the player has to do something about, and do it quickly." (one sentence quoted)
- `known`: The writer says finding out what the problem is "rarely turns out to be as interesting as deciding what to do about that problem."
- `known`: Fallen London content mixes slapstick, tragedy, action-adventure and horror; the writer says "you can support different moods" as long as each unit works on its own.
- `known`: The writer says if a story is flagging, his first thought is often to have something unsympathetic leap out and try to pull the protagonist's face off.

**Ren'Py documentation, "NVL-Mode Tutorial".**
https://www.renpy.org/doc/html/nvl_mode.html

- `known`: The docs say "There are two main styles of presentation used for visual novels." ADV-style games present dialogue and narration one line at a time in a window at the bottom of the screen. NVL-style games present multiple lines at once on a full-screen page. (one sentence quoted)
- `known`: In NVL mode the writer adds `nvl clear` to break the script into pages; the tutorial says NVL games "generally have more text per paragraph."
- `known`: The player clicks to dismiss each line or page.

**Dungeon World SRD, "Gamemastering".**
https://www.dungeonworldsrd.com/gamemastering/

- `known`: The GM's first job is to "describe the immediate situation around the players at all times." The text says to use detail and senses and to give the players something to react to.
- `known`: "When you describe the situation, always end with 'What do you do?'" (one sentence quoted)
- `known`: The GM moves include "Offer an opportunity, with or without cost", "Put someone in a spot", "Reveal an unwelcome truth", and "Show signs of an approaching threat."
- `known`: A **soft move** has no immediate irrevocable consequence; a **hard move** does. A soft move ignored becomes a golden opportunity for a hard move.

**Jon Ingold interview by Joe Köller, *Haywire Magazine* (2013).**
https://haywiremag.com/features/wordplay-jon-ingold/index.html

- `known`: Ingold says the long pages of *Frankenstein* caused a "significant tail-off in people's interest in reading" when three or four paragraphs came before the next choice. For *Sorcery!* inkle "broke everything up into ruthlessly short chunks." (two sentences quoted)
- `known`: He says "You make the reading too much like hard work, and you'll have a thousand players checking Twitter instead." (one sentence quoted)
- `known`: He calls text a visual medium and compares breaking up long text to breaking long emails into paragraphs.

**Kotaku, "Disco Elysium's Dialogue Is Like A Good Tweet" (2020), reporting Robert Kurvitz's GameSpot interview.**
https://kotaku.com/disco-elysiums-dialogue-system-is-as-addictive-as-any-s-1841046831

- `known`: Kurvitz said the team "wanted to build a dialogue engine that's as addictive and as snappy as Twitter." (one sentence quoted)
- `known`: The article says each dialogue option "begets a punchy, Twitter-length response" and that text "rarely overwhelms or intimidates." (two quoted fragments)
- `known`: Kurvitz said the most compelling dialogue is "personal" and often "confrontational."
- `known`: The article is a report on the GameSpot interview; the quotes are Kurvitz's, not the reporter's.

**Patricia C. Wrede, "Partial Endings" (2019).**
https://pcwrede.com/pcw-wp/partial-endings/

- `known`: Wrede says every partial ending has two jobs: to tell the reader something is over, and to pull the reader further on. (paraphrase of her definition)
- `known`: She says a steady diet of cliffhanger endings "gets exhausting and annoying"; a steady diet of shut-down endings (character falls asleep, conversation stops) "quickly gets boring or irritating." (two quoted fragments)
- `known`: The middle road is a partial ending: something is resolved or ended, but something else is not. The pull can be emotional, physical or intellectual.
- `known`: She warns about variety: it is easy to end every chapter the same way, and "Ending every scene with the protagonist saying 'Let's meet at the coffee shop in two hours' is just as irritating..." (one quoted fragment)

**Writing Excuses, Season 3 Episode 6, "Dramatic Breaks" (2009).**
https://writingexcuses.com/writing-excuses-season-3-episode-6-dramatic-breaks/

- `known`: The episode defines a dramatic break as a cut at the end of a scene or chapter. It quotes the rule "in late, out early" and says a break can be a pause to take a breath.
- `known`: Brandon Sanderson says: "If you're always at a ten, the ten becomes a five. It becomes the average." Dan Wells adds that the reader becomes desensitized to the tension. (two sentences quoted)
- `known`: Dan Wells says he varies the emotion at chapter ends (anxiety, sadness, fear) so the endings do not fall into a rut.
- `known`: Sanderson says in epic fantasy he wants a chapter to end with satisfaction, not a cliffhanger; Howard Tayler summarizes the two views as "leave them wanting more" versus "it is now OK to go get a sandwich." (two quoted fragments)
- `known`: The episode says a satisfying installment should progress the character or the plot, and the writer should let the reader know the scene is over.

**The Fictorians, "Always (or Never?) Leave Your Readers Hanging" (2015).**
https://www.fictorians.com/2015/03/18/always-or-never-leave-your-readers-hanging/

- `known`: The writer says cliffhangers are an effective tool but "Used too often, they begin to feel cheap and lose their effectiveness." (one sentence quoted)
- `known`: "over use of cliffhangers will numb your reader to threats against the character." (one sentence quoted)
- `known`: The writer lists three cliffhanger types: a threat to a beloved character, a pause before an anticipated explosion, and a major event before the characters react.
- `known`: The writer says a cliffhanger is a promise the author must pay off; a fake-out can work once, but repeated fake-outs drive readers away.

**Jonathan Green, "How to write an adventure gamebook - Part 3" (2012).**
http://jonathangreenauthor.blogspot.com/2012/03/how-to-write-adventure-gamebook-part-3.html

- `known`: Green calls it a "personal bugbear" when a gamebook gives the reader no real choice, such as a paragraph that ends "Now turn to..." with only one option. He calls that "lazy plotting." (two quoted fragments)
- `known`: He says he plans about 20 scenes or encounters in a 400-paragraph adventure and writes scene by scene.
- `known`: He says gamebook paragraphs have a lower word count than novel chapters, and that speech is a quick way to give a character character.
- `known`: He says the writer must "keep the reader wanting to keep turning the pages" by moving from set-piece (a big action scene) to intrigue to monster or trap to another set-piece. (one quoted fragment)

**Dave Morris, "So you want to write a gamebook" (2018), quoting his 1993 Virtual Reality guidelines.**
https://fabledlands.blogspot.com/2018/03/so-you-want-to-write-a-gamebook.html

- `known`: The guidelines say a gamebook is 430 to 500 sections, about 65,000 words. They say the story must be fun, not only a hard game.
- `known`: They say the book should read like a good fantasy novel, or "several parallel intertwining fantasy novels."
- `known`: They warn against "save-the-world" plots and say personal goals work better.
- `known`: They give two ways to present a skill choice: name the skills that might help, or describe the actions and let the reader pick the one that fits their skills.

### What makes text drag

**George Orwell, "Politics and the English Language" (1946).**
https://orwell.ru/library/essays/politics/english/e_polit

- `known`: Orwell says vague prose uses "dying metaphors", "verbal false limbs", "pretentious diction" and "meaningless words." He says the writer either has a meaning and cannot express it, or "inadvertently says something else," or is "almost indifferent" whether the words mean anything. (quoted fragments)
- `known`: His rules include: "Never use a long word where a short one will do." "If it is possible to cut a word out, always cut it out." (two sentences quoted, from a numbered list)
- `known`: He says the great enemy of clear language is insincerity, and that ready-made phrases can "think your thoughts for you" to a certain extent.

**Elmore Leonard, "Elmore Leonard's rules for writers" (*The Guardian*, 2010, from *10 Rules of Writing*).**
https://www.theguardian.com/books/2010/feb/24/elmore-leonard-rules-for-writers

- `known`: Leonard's rules include: "Try to leave out the part that readers tend to skip." "If it sounds like writing, I rewrite it." (two sentences quoted)
- `known`: He says not to go into great detail describing places and things, because "You don't want descriptions that bring the action, the flow of the story, to a standstill." (one sentence quoted)
- `known`: He says to use "said" to carry dialogue, not other verbs, and never to modify "said" with an adverb. He calls adverbs "a mortal sin" in this use.
- `known`: He says to keep exclamation points under control and avoid "suddenly" and "all hell broke loose."

**Choice of Games, "How We Judge a Good Game—Part 3" (2017, via Wayback Machine).**
https://web.archive.org/web/20250120115630/https://www.choiceofgames.com/2017/04/how-we-judge-a-good-game-part-3/

- `known`: Judge Mary writes: "The dictum of fiction is: 'Does this sentence reveal character or move the plot forward?' If it doesn't, cut it." (two sentences quoted)
- `known`: Judge Jason says: "The thing that I want is to not be asked the same question repeatedly. I want the choices to be in different registers; about different plotlines; to be at cross-purposes." (two sentences quoted)
- `known`: Judge Adam wants variety of choices, "not a repetition of the same choices over and over again."
- `known`: The post says games that are "boring to read" or contain "odd, confusing, or difficult writing" score lower in prose styling.

**Dwight V. Swain, *Techniques of the Selling Writer* (1965), PDF text from the Internet Archive.**
https://ia601900.us.archive.org/31/items/TechniquesOfTheSellingWriterCUsersvenkatmGoogleDrive4FilmMakingBsc_ChennaiFilmSchoolPractice_Others/Techniques%20of%20the%20Selling%20Writer.pdf

- `known`: Swain says "A story is a chain of scenes and sequels." A **scene** is a unit of conflict lived through by character and reader; a **sequel** is a unit of transition that links two scenes. (one sentence quoted)
- `known`: A scene has three parts: goal, conflict, disaster. A sequel has three parts: reaction, dilemma, decision.
- `known`: A **motivation-reaction unit** alternates a sentence about the external world (the motivating stimulus) and a sentence about the focal character's reaction. Swain's rule: "Write a sentence without your character. Follow it with a sentence about your character." (two sentences quoted)
- `known`: Swain says the right reaction is the product of the right stimulus; the wrong stimulus "bores or confuses or irritates the reader." (one quoted fragment)
- `known`: He says a scene becomes monotonous when characters "go over and over the same ground, haggling and rehashing the same issues endlessly." The cure is more external development and unanticipated twists. (one quoted fragment)
- `known`: He says a disaster that is not disastrous enough, or not rooted in the scene, weakens the scene. He also says a scene should end "pointed into the future."

**Steamberry Studio, "My Writing Style in VNs" (2025).**
https://steamberrystudio.com/2025/12/12/my-writing-style-in-vns/

- `known`: The developer says visual novels have a "reduced narrative style" because visuals accompany the whole story. Some developers remove all description of what can be seen; others reduce it.
- `known`: "Because VNs have visuals ... they describe less of what is happening so there is a reduced amount of description." (one sentence quoted, with ellipsis)
- `known`: Some authors describe no sounds when the game has sound effects; others reduce sound description.
- `known`: Many VNs are dialogue-forward with less narration and inner monologue; some are 100% dialogue.
- `known`: "If characters move to a new location, it needs to be stated in the text vs demonstrated by a background change on the screen. Otherwise the reader won't know where they are." (two sentences quoted)
- `known`: VNs often have a smaller cast and fewer locations because every place and person needs art; they cut transition scenes because a hard cut can be shown with a background change.
- `known`: The developer says some players find long narration or internal dialogue tedious.

**VN Paths, "How to Write a Good Visual Novel Story" (2026).**
https://vnpaths.com/how-to-write-a-good-visual-novel-story/

- `known`: "When a character sprite changes expression, you do not need to write 'she smiled' — the image says it." (one sentence quoted)
- `known`: "Save description for what the art cannot convey: interior states, memories, implications." (one sentence quoted)
- `known`: The guide says padding is more noticeable in a visual novel because the reader reads slowly, line by line.
- `known`: It says visual novels allow pauses, such as a line that is only `...` or a beat of music with no text advancing.
- `known`: It says scenes need a job: advance the plot, develop a character, establish tone, or create contrast with an adjacent scene.
- `known`: It warns against exposition dumps and says to weave information into scenes where it is relevant.

### Prose styles

**Raymond Chandler, "The Simple Art of Murder" (1950 essay).**
http://jacksharman.com/wp-content/uploads/2014/08/Raymond-Chandler-Simple-Art-of-Murder.pdf

- `known`: Chandler says Hammett "gave murder back to the kind of people that commit it for reasons, not just to provide a corpse; and with the means at hand..." and "made them talk and think in the language they customarily used for these purposes." (two quoted fragments)
- `known`: Chandler describes Hammett's style as "spare, frugal, hardboiled" and says he wrote scenes that "seemed never to have been written before." (two quoted fragments)
- `known`: Chandler says "The realistic style is easy to abuse" and "brutality is not strength, flipness is not wit, edge-of-the-chair writing can be as boring as flat writing." (two sentences quoted)
- `known`: He describes the hard-boiled detective as a man of honor who goes "down these mean streets" and is "neither tarnished nor afraid."

**Virginia Woolf, "Modern Fiction" (1925, *The Common Reader*).**
https://en.wikisource.org/wiki/The_Common_Reader/Modern_Fiction

- `known`: Woolf says life "is not a series of gig lamps symmetrically arranged; but a luminous halo, a semi-transparent envelope surrounding us from the beginning of consciousness to the end." (one sentence quoted)
- `known`: She says the mind receives "a myriad impressions—trivial, fantastic, evanescent, or engraved with the sharpness of steel." (one quoted fragment)
- `known`: She asks whether the novelist's task is to convey "this varying, this unknown and uncircumscribed spirit" with as little mixture of the "alien and external" as possible.
- `known`: She says any method is right "that expresses what we wish to express."

**Vladimir Nabokov, "Good Readers and Good Writers" (lecture, *Lectures on Literature*).**
https://moodyap.pbworks.com/f/nbkv.GoodReaders_Writers.pdf

- `known`: Nabokov says "In reading, one should notice and fondle details." (one sentence quoted)
- `known`: He says "The art of writing is a very futile business if it does not imply first of all the art of seeing the world as the potentiality of fiction." (one sentence quoted)
- `known`: He describes the writer as a storyteller, a teacher, and an "enchanter," and says a major writer creates a new world.
- `known`: He says "great novels are great fairy tales" and that the writer "must create" values rather than borrow them.

**H. P. Lovecraft, "Notes on Writing Weird Fiction" (1934 essay).**
https://www.hplovecraft.com/writings/texts/essays/nwwf.aspx

- `known`: "Atmosphere, not action, is the great desideratum of weird fiction." (one sentence quoted)
- `known`: Lovecraft says a weird story should keep "a careful realism in every phase of the story except that touching on the one given marvel." The marvel needs "a careful emotional 'build-up'." (two quoted fragments)
- `known`: He says "A casual style ruins any serious fantasy." (one sentence quoted)
- `known`: He says weird fiction should use "subtle suggestion—imperceptible hints and touches of selective associative detail" and avoid "bald catalogues of incredible happenings." (quoted fragments)
- `known`: He says he removes "all possible superfluities—words, sentences, paragraphs, or whole episodes or elements."

**Ernest Hemingway, "Hills Like White Elephants" (1927, in *Men Without Women*).**
https://en.wikisource.org/wiki/Men_Without_Women/Hills_Like_White_Elephants

- `known`: The story opens with one short paragraph of setting ("The hills across the valley of the Ebro were long and white.") and then is almost entirely dialogue. (one sentence quoted)
- `known`: Dialogue is mostly plain speech with "said" or no tag; the story rarely names feelings. The man and the girl talk around an operation without naming it.
- `known`: Physical details are few and specific: the bead curtain, the hills, the bags, the drinks.
- `known`: The story ends on a short line of speech: "I feel fine." (one sentence quoted)

**Douglas Adams, MacWorld interview by Jeffrey S. Young (May 1985, transcript posted 2021).**
https://www.chrisrcook.com/2021/05/11/douglas-adams/

- `known`: Adams says: "The hardest part of writing for me is making it simple." (one sentence quoted)
- `known`: He says *Hitchhiker's* began as radio and "was always meant to be read out loud." He says on radio "an idea can't last more than a page or two," so he throws in ideas and cuts "maniacally." (two quoted fragments)
- `known`: He says his first, second and third drafts are "usually hopeless"; maybe by the twentieth there is "a glimmer of hope."
- `known`: The interview includes short excerpts from *The Hitchhiker's Guide* and shows deadpan narration and dialogue.

### Sources not opened or not used

- `known`: The **Choice of Games Style Guide for Authors** (Google Doc, April 2025 revision) could not be read: Google Docs required sign-in. URL: https://docs.google.com/document/d/1kiuE4AuhoH6ra-V5TOmV2jKVlJdXDxhsd_RHCUAjGVs/edit . The Choice of Games blog post above quotes parts of its advice and is used instead.
- `known`: The original URL of the Choice of Games blog post returned 404 on 2026-12-24. The Wayback Machine copy listed above was read.
- `known`: The Paris Review original page for Hemingway's interview returned 403; a Wayback copy was read but its material on rewriting was not needed in the final pack, so the story itself is the source for the minimalist style.
- `known`: These pages were tried and could not be opened: National Centre for Writing (403), Lemma Soft forum (403), Writing Stack Exchange (403), Medium copy of Ian Livingstone's tips (403), Palahniuk "Thought Verbs" (404), Writers Digest micro-tension (404). They are not cited.
