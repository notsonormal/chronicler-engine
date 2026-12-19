# Sketch: A Game of Thrones, King's Landing under the new Hand

Labels: (known) means a page I cite says it. (inferred) means my memory of the book. (guessed) means a guess. The Westeros wiki and SparkNotes refused a full fetch (HTTP 403), so I read search excerpts only.

## 1. The part and the Persona

**The part.** The Persona's first council as Hand of the King, up to Ned's arrest in the throne room (known: Wikipedia, Westeros wiki). Winterfell, the Wall and Essos stay out. I don't know how many days the part spans.

**The Persona.** Ned Stark, the new Hand. My pick. Ned holds every choice that the story turns on: whom to trust, what to tell Robert, whether to take Renly's swords. A newcomer would make Ned a Character, and the narrator would own the outcomes that the player may change.

## 2. Regions

- `tower_of_the_hand`: Ned's household, daughters and guards (known).
- `red_keep`: council chamber, throne room, Pycelle's tower (known).
- `godswood`: a private garden for Ned and Cersei (inferred).
- `street_of_steel`: armorers and Tobho Mott's forge (known).
- `city_streets`: crowds, inns, brothels (known).
- `tourney_field`: the lists of the Hand's tourney (known).
- `kingswood`: the royal hunt (known).

## 3. Objectives

Side goals: nothing needs them. `the_throne_room` ends the part, and nothing needs it either.

| key | needs | region | direction | done when / done_by |
|---|---|---|---|---|
| hand_takes_office | none | red_keep | Robert wants Ned on the small council now. Each councillor is friendly and wants something. Cersei watches. | {{user}} has sat a small council as Hand and heard each councillor speak. |
| before_the_tourney | none | none | Robert holds a tourney in Ned's honour. The city fills with knights. | done_by `tourney_opens` |
| lead_the_book | hand_takes_office | red_keep | Pycelle is guarded. Jon Arryn read an old book of noble lineages, and his last words were "The seed is strong". | {{user}} has learned what Jon Arryn read and said before he died. |
| lead_the_squire (side) | hand_takes_office | city_streets | Ser Hugh, Jon Arryn's squire, is rude and tells nothing. He will joust soon. | {{user}} has questioned Ser Hugh about Jon Arryn. |
| lead_the_bastard | hand_takes_office | street_of_steel | Jon Arryn and Stannis visited an apprentice armorer. Tobho Mott guards the boy and his secret. | {{user}} has seen that Gendry is Robert's son. |
| the_secret | lead_the_book, lead_the_bastard | none | Varys and Littlefinger watch what Ned learns. Cersei's spies watch Ned. | {{user}} has found that Cersei's children are Jaime's, and that Jon Arryn died for it. |
| the_tourney | before_the_tourney | tourney_field | Crowds and lords from every house. Robert wants to fight in the melee. Gregor Clegane hates to lose. | done_by `tourney_ends` |
| the_hunt | the_tourney | kingswood | Robert rides out after a boar. Lancel Lannister keeps his cup full. Ned stays in the city to rule. | done_by `robert_carried_in` |
| ned_and_cersei (side) | the_secret | godswood | Robert is away. Ned feels he must warn Cersei before he tells the king. Cersei gives nothing away. | {{user}} has told Cersei or Robert what he knows about her children. |
| the_king_is_dying | the_hunt | red_keep | Robert lies gored and cannot heal. He makes Ned Regent. Renly and Cersei crowd the room. | done_by `robert_dies` |
| the_succession | the_king_is_dying | tower_of_the_hand | Renly offers a hundred swords and says to strike now. Littlefinger offers to buy the City Watch. Stannis is far away. | {{user}} has chosen a plan against Cersei and set it moving. |
| the_throne_room | the_succession | red_keep | Joffrey sits the Iron Throne and Cersei demands oaths. The gold cloaks stand at the door. | {{user}} is held by Cersei's men, or Cersei and her children are held by his. |
| arya_and_syrio (side) | none | tower_of_the_hand | Arya slips away to learn the sword from Syrio Forel. Sansa wants the court. | {{user}} has let Arya keep her lessons with Syrio. |

Arya's lessons are inferred. Syrio is known.

## 4. The needs as a diagram

An arrow means "is needed by".

```mermaid
flowchart LR
  hand_takes_office --> lead_the_book --> the_secret --> ned_and_cersei
  hand_takes_office --> lead_the_squire
  hand_takes_office --> lead_the_bastard --> the_secret
  before_the_tourney --> the_tourney --> the_hunt --> the_king_is_dying --> the_succession --> the_throne_room
  arya_and_syrio
```

At the start, three Objectives are current. The leads join them.

## 5. Triggers

1. **`tourney_opens`** (timed). Objective `before_the_tourney`, after 18 Narrations, no repeat. Event: the heralds open the tourney. The prompt follows `cassie_taken` and works wherever the Persona stands. *Today: yes.* The clock counts Narrations, not days.
2. **`hugh_falls`** (must not replay). Objective `the_tourney`, after 6, no repeat. Event: Gregor Clegane kills Ser Hugh in the joust (known). *Today: the scene yes. Its effect on `lead_the_squire` no.*
3. **`robert_carried_in`** (timed). Objective `the_hunt`, after 8, no repeat. Event: riders bring Robert in with a boar wound (known). *Today: yes. A Persona at the hunt cannot stop the wine.*
4. **`the_watch_turns`** (the arrest). Objective `the_throne_room`, Room `throne_room`, meetings with Janos Slynt Gte 1, no repeat. Event: Cersei tears up the will, the Watch kills Ned's guards, and Littlefinger holds a knife to him (known). *Today: partly. It fires on a meeting, not on Ned's order to seize Cersei. It cannot check whether Ned trusted Littlefinger.*

`tourney_ends` and `robert_dies` have the same shape as trigger 1.

## 6. Story frame and writing style

**Story frame.** This is a story of court politics. Honour meets ambition in a capital where every kindness has a price. The conflict comes from people. Death is sudden and does not respect rank. The narrator may add servants, guards, knights, rumours, spies, heat and crowds. It may not add magic, monsters, miracles or a lucky rescue. It may not kill or save a named Character outside an Objective. It may not reveal a secret before the Persona earns it.

**Writing style.** Plain, concrete prose, close on the Persona, in the present tense. Speech is polite and says two things at once. Threats come as courtesy. Sentences are short and physical: cold stone, wine, steel, sweat. No modern slang.

## 7. What this source needs that the engine cannot express

- **A clock in days.** `before_the_tourney` and `the_hunt` show it. Today only "after N Narrations of that Objective" exists. It counts Narrations, not days, and ticks only while the Objective is current. Matters in every play. It is the core of this source.
- **Different outcomes of one Objective.** `the_king_is_dying` cannot end with Robert alive. `the_throne_room` ends in arrest or in Cersei's fall, and the next part cannot tell them apart. Matters in every play.
- **A choice that ends an Objective in two ways.** `lead_the_squire` should end as "questioned" or as "Hugh is dead". An Objective has one ending, either "done when" or `done_by`. Matters a few times per play.
- **"Needs any N of M".** `the_secret` is really "any two of three clues". A strict "needs all" can stall the investigation. Matters in every investigation.
- **An Objective failing or becoming impossible.** After `hugh_falls`, `lead_the_squire` stays current. The narrator keeps pressing the Persona to question a dead man. Matters once per play, for each lead that a timed event can kill.
- **State other than Objectives.** What Ned told Cersei, whether he trusts Littlefinger, and who knows about Gendry all change the finale. The sketch relies on prose in the direction. The narrator reads the history, so this may work (guessed). Matters in every play.
- **A Trigger on a Persona's action.** "Ned orders the Watch to seize Cersei" is an action. A Trigger sees only meetings, Rooms, Regions and counts. Matters at the finale and at every confrontation.
- **A skip that fits discoveries.** Ending a later Objective ends those it needs. That is right for the tourney. It is wrong for `the_secret`: a Persona who never learned it would be told he did. Matters when a player runs ahead.
- **Several clocks at once.** The spec does not say whether each current Objective counts its own Narrations (I don't know).
- **An ending mark.** `the_throne_room` looks like a side goal. Matters little.
- **A Scenario that starts mid-story.** A start at the hunt needs several Objectives marked done. A Scenario names one Objective. Matters for each new Scenario.

**Where decisions 1-3 work well.**
- *Needs:* the three leads, the clock and the investigation run side by side, as the source does. The skip rule fits the clock events.
- *Region:* a lead shows its full direction only in its Region. Six current Objectives do not flood the narrator.
- *Two World texts:* the frame can ban magic and rescue. The old preset line "add twists" would break this story.

## 8. Sources

- https://en.wikipedia.org/wiki/A_Game_of_Thrones
- https://awoiaf.westeros.org/index.php/Arrest_of_Eddard_Stark (excerpt)
- https://awoiaf.westeros.org/index.php/A_Game_of_Thrones-Chapter_47, Chapter_27, Chapter_30 (excerpts)
- https://www.sparknotes.com/lit/a-game-of-thrones/section6/ (excerpt)
- https://gameofthrones.fandom.com/wiki/Execution_of_Eddard_Stark (excerpt)
