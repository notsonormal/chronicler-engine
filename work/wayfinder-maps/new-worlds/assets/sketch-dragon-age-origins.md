# Sketch: Dragon Age: Origins, from Ostagar to the Landsmeet

Marks: **known** means a page in section 8 says it. **Inferred** and **guessed** are mine.

## 1. The part and the Persona

The part runs from the Warden's waking in Flemeth's hut to the Battle of Denerim (known).

The Persona is the Warden, a surviving Grey Warden. This is my pick. The Warden is the only Character who links every goal. A newcomer would need a reason to travel to each place. The origin stays open.

## 2. Regions

1. **Korcari Wilds**: Flemeth's hut. The start.
2. **Lothering**: a refugee town with an inn and a Chantry.
3. **Redcliffe**: village, castle and dungeon.
4. **Circle Tower**: Kinloch Hold on Lake Calenhad.
5. **Brecilian Forest**: the Dalish camp, the forest and the ruins.
6. **Orzammar**: the dwarf city, Dust Town and the Deep Roads below.
7. **Haven**: the sealed village, the temple and the mountain caverns.
8. **Denerim**: the capital, with Eamon's estate, Howe's estate and the Alienage.
9. **The Road**: the Imperial Highway and the party camp.

## 3. Objectives

Side goals are marked (side).

| key | needs | region | direction | done when |
|---|---|---|---|---|
| `flemeths_hut` | none | Korcari Wilds | Flemeth tends the wounded. Alistair is grim and guilty. Morrigan scorns the Wardens. Darkspawn roam the wilds. | {{user}} has chosen to raise an army from the treaties, and Morrigan has joined the party. |
| `the_refugee_road` (side) | `flemeths_hut` | Lothering | Refugees crowd the town and bandits prey on them. Loghain's soldiers hunt Wardens. Leliana prays and Sten sits caged. | {{user}} has left Lothering, with or without new companions. |
| `the_possessed_boy` | `flemeths_hut` | Redcliffe | Teagan holds the village against nightly undead. Isolde begs for her son. Jowan waits in the dungeon with a confession. | The demon in Connor is gone. |
| `the_missing_scholar` | `the_possessed_boy` | Denerim | Eamon is dying and only the Urn of Sacred Ashes may heal him. Genitivi's house is empty and his "assistant" lies. | {{user}} has learned that Genitivi went to Haven. |
| `the_cult_of_haven` | `the_missing_scholar` | Haven | The village is closed. A cult serves a dragon. Kolgrim offers a bargain. Genitivi is a prisoner. | {{user}} holds the Ashes of Andraste, whole or defiled. |
| `the_arl_wakes` | `the_cult_of_haven` | Redcliffe | Teagan and Isolde wait. Eamon wants Alistair crowned and offers his troops. | Eamon is healed and has pledged his troops. |
| `the_broken_circle` | `flemeths_hut` | Circle Tower | Templars seal the tower. Greagoir weighs the Right of Annulment. Wynne's mages hide behind a barrier. | The Circle's fate is settled, and mages or templars will join the army. |
| `the_werewolf_feud` | `flemeths_hut` | Brecilian Forest | Cursed Dalish hunters are dying. Zathrian wants Witherfang slain. The werewolves say he lies. | The feud is over and one side has pledged to the army. |
| `the_dwarven_crown` | `flemeths_hut` | Orzammar | King Endrin is dead. Bhelen and Harrowmont both court the Wardens. Oghren seeks his wife, the Paragon Branka. | A new king rules Orzammar and has pledged its army. |
| `the_landsmeet_is_called` | the four above | Redcliffe | Loghain rules as Regent and hunts the Wardens. Eamon waits for allies. | done_by `eamon_calls_the_landsmeet` |
| `the_queen_in_howes_hands` (side) | `the_landsmeet_is_called` | Denerim | Erlina begs for help. Howe holds Queen Anora and may kill her. | Anora is free of Howe's estate. |
| `unrest_in_the_alienage` (side) | `the_landsmeet_is_called` | Denerim | Elves vanish. Tevinter "healers" quarantine them. Shianni begs for help. Loghain took their gold. | The slavers are stopped and {{user}} holds proof against Loghain. |
| `the_landsmeet` | `the_landsmeet_is_called` | Denerim | Loghain says the Wardens killed Cailan. The banns weigh both sides. Anora and Eamon court {{user}}. | Ferelden has a new ruler and Loghain's fate is settled. |
| `the_battle_of_denerim` | `the_landsmeet` | none | The horde sacks Denerim. Riordan says a Warden must strike the last blow. Morrigan offers a ritual. | The Archdemon is dead. |

## 4. The needs

```mermaid
graph TD
  H[flemeths_hut] --> L[the_refugee_road: side]
  H --> P[the_possessed_boy]
  P --> S[the_missing_scholar] --> C[the_cult_of_haven] --> A[the_arl_wakes]
  H --> B[the_broken_circle]
  H --> W[the_werewolf_feud]
  H --> D[the_dwarven_crown]
  A & B & W & D --> J[the_landsmeet_is_called]
  J --> Q[the_queen_in_howes_hands: side]
  J --> E[unrest_in_the_alienage: side]
  J --> M[the_landsmeet] --> F[the_battle_of_denerim]
```

After `flemeths_hut`, five Objectives are current at once.

## 5. Triggers

1. **`eamon_calls_the_landsmeet`** is the joining point. It is the `done_by` event of `the_landsmeet_is_called`. The condition is one meeting with Eamon in Redcliffe while that Objective is current. One-time. **Today's vocabulary expresses it**, because the four needs already gate the Objective.
2. **`connor_is_driven_off`** is a scene that must not replay. The condition is one meeting with Connor in the Redcliffe throne room while `the_possessed_boy` is current. One-time. **Expressible.**
3. **`lothering_falls`** is a timed event. It should fire when the Persona leaves for any goal. Today's closest condition is "after 12 Narrations of `the_refugee_road`", in the Region Lothering. **Partly expressible.** The real cause is another Objective's end, which a Trigger cannot name.
4. **`morrigans_ritual`** is the eve-of-battle offer. The condition is one meeting with Morrigan in Redcliffe Castle while `the_battle_of_denerim` is current. One-time. **Expressible as a scene.** The outcome depends on the Persona's answer and on who else is a Grey Warden.

## 6. Story frame and writing style

**Story frame.** This is a war story with court intrigue. Ferelden fights the Darkspawn and itself. Loghain's coup splits the nobles. No ally comes free, and each price hurts someone. The narrator may add rumours, companion scenes and minor nobles. The narrator may not add new treaties, armies or gods. The Archdemon does not appear before the end. A clean heroic crusade does not fit.

**Writing style.** Grim, plain and a little wry. Use short, concrete sentences. Let Alistair joke when things are bad. Let Morrigan cut with dry words. Describe cold, smoke and mud. Never praise the Persona's choices. Let the world answer them.

## 7. What this source needs that the engine cannot express

- **Different outcomes of one Objective.** `the_dwarven_crown` ends with Bhelen or Harrowmont, and with the Anvil kept or destroyed. `the_broken_circle` ends with mages, templars or annulment. `the_werewolf_feud` ends with Dalish or werewolves. `the_landsmeet` ends with four possible rulers and two fates for Loghain. Each choice changes who fights at the end. It matters in almost every Objective.
- **State other than Objectives.** The final battle uses the allies that came, the votes won, companion approval and the Persona's origin. The engine records only "done". In `the_battle_of_denerim`, the narrator cannot tell whether dwarves or golems came. The skipped-part rule makes it worse. A skipped `the_dwarven_crown` looks done, and nothing says the dwarves never came. It matters constantly in the second half.
- **Needs any N of M and alternate routes.** `the_possessed_boy` ends by killing Connor, by Jowan's ritual or by help from the Circle, and the Circle route needs `the_broken_circle` first. The Landsmeet page says Eamon calls it once the Warden has "all possible allies" (known). Whether a player may call it earlier, I don't know. `the_landsmeet_is_called` needs all four, so a player cannot skip one. It matters once or twice per play.
- **An Objective that expires or fails.** Lothering is destroyed after another plot ends, and Denerim places close once the Landsmeet starts (known). The two Denerim side goals stay current forever. If Irving dies, annulment is certain (known). It matters for 3 to 4 Objectives.
- **A Trigger that tests another Objective's end.** `lothering_falls` needs "any of four goals is done". A Trigger names only the current Objective. It matters rarely, but it matters for every "world moves on" event.
- **Time.** The Blight advances while the Persona waits, as in the Connor interval (known). The source gives no day count (inferred). A clock matters little here.
- **An Objective in two Regions.** `the_battle_of_denerim` runs Redcliffe to Denerim, so its Region is none. I merged the Deep Roads into Orzammar and split the Urn trail into three Objectives. It matters for about three of 14 Objectives.
- **A scene with several Characters.** The Landsmeet needs Loghain, Anora, Eamon, Howe and Cauthrien together. A Trigger counts meetings with one Character. It matters at every set piece.

**Where decisions 1 to 3 work well.**

- **Needs and Regions** fit the treaties well. Four goals are current at once, each at its own place. In the Circle Tower, only that tower's direction is full. The others are one-line names.
- **Fan-in** works. `the_landsmeet_is_called` joins four goals with no new rule.
- **Side goals** work for Lothering and Denerim. But three Objectives are current in Denerim, so the Region does not focus the narrator there.
- **The two World texts** carry the tone.

## 8. Sources

- https://dragonage.miraheze.org/wiki/Storyline_for_Dragon_Age:_Origins (fan wiki, read in full)
- https://dragonage.miraheze.org/wiki/The_Landsmeet (read the first part)
- https://dragonage.miraheze.org/wiki/Main_quests_(Origins) (read)
- https://dragonage.miraheze.org/wiki/The_Urn_of_Sacred_Ashes (search excerpt only)

I read no Wikipedia page.
