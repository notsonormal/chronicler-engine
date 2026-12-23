# Research: what makes a story or World work for LLM play

- Date read for all web sources: 2026-12-15.
- Repo commit at start of research: `62bd96255107420f9f4e25095f6a9d0cb68e4405` (`git rev-parse HEAD`). By the end of writing, HEAD had moved to `bf492acba782545e62133209257ba79aebd8262c`. The later commit changes only the map (`work/wayfinder-maps/new-worlds/map.md`); `data/` and `src/` are unchanged between the two commits.
- Terms use `CONTEXT.md`: World, Scenario, Room, Character, Persona, Trigger, Narrator Mode, Autoplay. A Region is a group of Rooms on a World's map (`src/domain/model/map.rs`); `CONTEXT.md` does not define Region yet.
- Every claim is marked `known`, `inferred` or `guessed`. A known claim cites a URL read on 2026-12-15 or a repo path at the commit above.

## Summary

Each line summarizes sourced claims in the section named in brackets. All web URLs were read on 2026-12-15.

- `known`: Guides agree that a playable Scenario or World gives the Persona a situation with a direction, a live pressure and something to discover. An opening that only recaps backstory is weak. (§1; pixi, NG, LLMAdventurersGuide, Sukino)
- `known`: Guides agree that a cast needs clear separation, a size the model can track, and Characters with their own wants, not only service to the Persona. [§1, §2]
- `known`: World, group and scenario content changes the job of the card. The model must be told what it plays (Game Master, multiple Characters, a place), and shared facts move into a common definition or lorebook. [§2]
- `known`: Existing fiction helps because the model already knows it. Name the source, write only gaps and overrides, and avoid wiki dumps. Model knowledge can also flanderize or pull toward fan canon. [§3]
- `known`: Community guides mostly handle places as keyword lorebook entries or headers, not as maps of exits. No fetched guide sets a Room count or a grid. [§4]
- `known`: Guides disagree on context size and lorebooks, on how much plot railroading is good, and on what belongs in the Scenario field. [§1, §5]
- `inferred`: Death Flag has a strong premise, but its only Scenario opens with about 5,788 characters of backstory, it has 3 Rooms, 8 Characters and 0 Triggers. [current Worlds section]
- `inferred`: Redmist Estate has polished Character prose and rich relationships, but no goal, opponent or clock. It has 11 Rooms in one house, 1 Trigger, and a Scenario that is mainly a bodyguard greeting. [current Worlds section]

## 1. What makes a scenario or World fun or dull

### Direction and the opening

- `known`: pixi says the greeting has three jobs: "Describe the circumstances. Time, place, situation." "Introduce the character to the user." "Set a direction for the chat. This can be a problem to solve, a task that needs doing, personal tensions to focus on, an activity {{char}} is interested in." (https://rentry.org/pixiguide, 2026-12-15)
- `known`: NG says the First Message should include "Information that pertains to the coming chat, not included in the Character Description. How the NPC feels right now, how they're dressed, where everyone is." (https://rentry.org/NG_Context2RAGs, 2026-12-15)
- `known`: Sukino says "The `First Message` and `Example Messages` will strongly dictate how your bot will speak and behave." (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Chub's documentation defines Scenario as "The current circumstances and context of conversation and character." It says the initial message "can have a huge effect on how the character behaves throughout the rest of the conversation". (https://docs.chub.ai/docs/the-basics/character-creation, 2026-12-15)
- `known`: Advanced Card Writing Tricks says varied greetings "multiply the chances of inspiration striking the user", and "the first greeting should contain all information which you want the user to have about your character". (https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)

### Pressure, conflict and secrets

- `known`: The LLMAdventurersGuide system prompt asks for "a compelling and engaging story that challenges the player and puts {{user}} in to interesting, sometimes dangerous, situations." Its main rule is "Guide, don't dictate. Always suggest what the player might do rather than doing things for them. Describe the way the world reacts to the player's choices." (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: lunarFrogs instructs the model that "AI must fully embrace the role of {{char}} as a live real being that has own agenda, wants, faults, delusions and hidden desires" and that the Character is "allowed and encouraged to contradict {{user}} if he goes against her agenda." (https://rentry.org/lunarFrogs, 2026-12-15)
- `known`: Advanced Card Writing Tricks says a distance counter in every message "gives the story a clear focus and ending condition. This paces the story; without it the story would either end too early or never end at all." (https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)
- `known`: pixi recommends a spoiler tag for secrets: "Information inside <spoiler></spoiler> tags is unknown to {{user}} or other characters, and shouldn't be revealed in the story. Use it to inform the story events, but keep it secret until it's discovered naturally via interactions with the world." (https://rentry.org/pixiguide, 2026-12-15)
- `known`: Advanced Card Writing Tricks calls railroading "a necessary evil" for multi-stage stories, and cites a card that changes the story at a set diary entry as a strong example. (https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)
- `inferred`: A World needs at least one pressure the model can use in play: a goal, an opponent, a clock or a secret. System prompts and card examples alone do not create pressure in a Game.

### Cast size

- `known`: The LLMAdventurersGuide author reports "some mild difficulty with the model trying to track more than one companion, but it seems to handle a single companion just fine. More than that and it sometimes loses track of who is who." (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: uncoolreisen writes "For multi-bot rooms I often like to keep messages short, especially with more than 2 bots." The author uses the all-characters macro "only ... with no more than 2 characters, and only when it actually makes sense for both characters to know about each other." (https://uncoolreisen.neocities.org/multibot, 2026-12-15)
- `known`: SillyTavern group chats share one history. In the default "Swap character cards" mode, "only the character card information of the active speaker is included in the context." In "Join character cards" mode, all cards are combined, and the docs warn of "characters being confused about themselves, having merged personalities, uncertain traits, etc." (https://docs.sillytavern.app/usage/core-concepts/groupchats/, 2026-12-15)
- `known`: Sukino's tip for a forgotten Character in a multi-character card is to "start a new paragraph with that character's name and hit Continue", because the model then continues in that pattern. (https://rentry.org/Sukino-Guides, 2026-12-15)

### What makes content dull

- `known`: Sukino says "LLMs aren't trained to stay in character, remember and build on plot details, challenge you, or push narratives forward on their own." (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: NG warns against overdefinition: "By overdefining the {{char}}, or the situation, you limit, by definition, where the RP can go." (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: NG's lorebook guide calls a generic, detailed nightclub entry "AI-redundant", and says to add "information that the AI wouldn't know". (https://rentry.co/SillyT_Lorebook, 2026-12-15)
- `inferred`: Dull content is usually generic filler, a static scene with no direction, or too many fixed details. Fun comes from a clear situation plus room for the Persona to act.

### Where guides disagree

- `known`: LLMAdventurersGuide requires "a bare minimum of 30k context" and says "More is always better." (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: Sukino says "Capacity and attention are not the same thing", reports that many models "start degrading at just 8,000 tokens, and take a serious hit at 60,000", and calls huge contexts bad for creative writing. (https://rentry.org/Sukino-Findings, 2026-12-15)
- `known`: pixi says modern models have 100k contexts, that lorebooks "were invented primarily to be a token-saving measure", and that "A massive bot that's well-formatted and cross-referenced will function perfectly fine without a lorebook." (https://rentry.org/pixiguide, 2026-12-15)
- `known`: NG warns against overdefining, while Advanced Card Writing Tricks endorses some railroading for multi-stage stories. (https://rentry.org/NG_CharCard and https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)
- `known`: Chub's docs call Scenario the "current circumstances" of the chat; Sukino says temporary events like "{{user}} is walking down the street with their date {{char}}" do not belong in Scenario and should be in the First Message. (https://docs.chub.ai/docs/the-basics/character-creation and https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: LLMAdventurersGuide says "I usually don't fill in scenarios", while pixi builds whole scenario cards around Scenario and lore. (https://rentry.co/LLMAdventurersGuide and https://rentry.org/pixiguide, 2026-12-15)

## 2. Group, world and scenario content against single-Character cards

### What changes

- `known`: pixi says a scenario card "expands on the concept, adding extra characters, worldbuilding and lore." The name may be a location or concept, not a Character. The definition becomes a "card definition" that holds the World. The guide suggests sections such as Premise, World, Locations and Characters, and gives 2k to 5k tokens as a guideline. (https://rentry.org/pixiguide, 2026-12-15)
- `known`: The LLMAdventurersGuide says its Character Card "isn't really where a lot of the worldbuilding context takes place. It's a lesson for the LLM on how to be a proper Game Master, above all else." (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: The same guide says "I don't tell the LLM it's running a game for {{user}}, I tell the LLM it's running a game for the player, who plays {{user}}. I feel like this better emphasizes that {{user}}, the character, is controlled by the human." (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: NG has a section called "Writing Cards with no Central Character". Its advice is to "Reconsider using {{char}} at all in defs", "Tell the LLM what you want to happen", and "Tell the LLM where you are". (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: Advanced Card Writing Tricks says for multiple Characters, use a system prompt such as "Play as the mongirls that visit the clinic." It warns that "narrate the story" "increases the chances of the AI speaking for {{user}}". (https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)
- `known`: Chub's lorebooks are "a series of defined keywords that, when activated, insert specific content into the prompt", used for "backstory, setting, environment, etc without needing to have it be in character definitions taking up permanent token space." (https://docs.chub.ai/docs/advanced-setups/lorebooks, 2026-12-15)
- `known`: Chub's lorebook entries support keywords, secondary keywords, constant insertion, probability, insertion order and priority. (https://docs.chub.ai/docs/advanced-setups/lorebooks, 2026-12-15)
- `known`: Chub's prompting docs list the prompt parts: system prompt, character definitions (including scenario/setting and lorebook), chat history, post-history instructions, prompt note and assistant prefill. (https://docs.chub.ai/docs/advanced-setups/prompting, 2026-12-15)
- `known`: Chub's character creator says tags have no effect on the Character, only on search, and cards with fewer than three tags are hidden. (https://docs.chub.ai/docs/the-basics/character-creation, 2026-12-15)
- `known`: NG says lorebook entries "allow you to add new NPCs to the chat without group chat, and closely define the NPCs." (https://rentry.co/SillyT_Lorebook, 2026-12-15)
- `known`: NG also says detailed NPCs are "best included in Lorebook, then inserted during First Message, unless the NPC is so pivotal to the RP that they _need_ to be considered every time a RP is started." (https://rentry.org/NG_Context2RAGs, 2026-12-15)

### What breaks

- `known`: SillyTavern's "Join character cards" mode can merge personalities and make Characters confused about themselves. (https://docs.sillytavern.app/usage/core-concepts/groupchats/, 2026-12-15)
- `known`: uncoolreisen notes a special problem in two-bot rooms: "you sometimes want '{{user}}' in the character defs to refer not to you, but to the other character!" (https://uncoolreisen.neocities.org/multibot, 2026-12-15)
- `known`: The LLMAdventurersGuide loses track of who is who when it has more than one companion. (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: Sukino says to enclose every Character and lorebook entry with tags or brackets. "If you're making a multi-character or scenario card, this is a good way to keep them separate." (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Chub's character creator has a separate Scenario field and alternate greetings, and a scenario card's main definition is separate from its lorebook. (https://docs.chub.ai/docs/the-basics/character-creation, 2026-12-15)
- `known`: Chub's character info uses a short tagline as an "elevator pitch, think about who your character is and why people should want to chat with them" and says tags are for search. (https://docs.chub.ai/docs/the-basics/character-creation, 2026-12-15)
- `known`: The Chatbots Webring page lists mostly single-Character card sites, plus one multibot guide and some lorebook pages. It has no world or map guide. (https://chatbots.neocities.org/, 2026-12-15)
- `known`: lunarFrogs is a prompt and jailbreak page for one-on-one roleplay. It states that a Character has its own agenda and may contradict the Persona, but it gives no World-building method. (https://rentry.org/lunarFrogs, 2026-12-15)
- `known`: NG's guides warn that placing Persona actions or dialogue in the intro gives the model permission to speak for the Persona. pixi says the same about greetings. (https://rentry.org/NG_CharCard and https://rentry.org/pixiguide, 2026-12-15)
- `inferred`: Group, world and scenario content breaks in three common ways: the Persona's control is lost, Characters merge or disappear, and static lore crowds out the live scene.

## 3. Adapting existing fiction

- `known`: pixi says: "If your character is from an existing piece of fiction, mention the source to get anything the model knows about them for free. The rest of the definition will override and augment this background knowledge. There are reasons why you might not want to do it though - for example if most of the model's knowledge is based on fan content, flanderizing your character." (https://rentry.org/pixiguide, 2026-12-15)
- `known`: NG says: "Just tell the AI who NPC is, you don't need 1,000 tokens of wiki cut/paste description for 'famous' NPCs." (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: NG says this works because "the AIs were, themselves, trained on the internet. Any wiki(s) that covered those NPCs were ingested as part of that training." The guide calls wiki cut-and-paste "terrible craftsmanship". (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: NG's failure case is Nancy from the film *The Craft*: "ChatGPT knew who I was talking about, but Turbo didn't. This falls into the gaps of obscurity, but basic testing ... will tell you if you need to actually write something." (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: NG says a minimal card for Harry Potter still needs a line such as "{{char}}", because "AI will eventually forget who Harry is if you don't include that one line." (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: Trappu's Ali:Chat guide says example dialogue can be copied from a source ("transcripts from a movie/anime/book/manga, only include lines from the character") to reinforce traits, and that exchanges between multiple Characters teach the model to play more than one. (https://wikia.schneedc.com/bot-creation/trappu/introduction, 2026-12-15)
- `known`: Sukino says Ali:Chat is "great for keeping already existing characters highly in character". (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: NG's RAG guide says the use case is "being able to insert a story (or book) as a vector into the roleplay without having to dissect it into a Lorebook." In its example, "RAG does everything" and the Character Description just names the NPC. (https://rentry.org/NG_Context2RAGs, 2026-12-15)
- `known`: The first version of the map said "Distil, do not lift". The owner corrected it the same day: it is a general principle, not a rule, and some source text is allowed. The map then said: "A source gives the premise, the Characters, the Scenarios, the events that become Triggers and the high-level ideas." (`work/wayfinder-maps/new-worlds/map.md`, 2026-12-15)
- `inferred`: Community methods include lifting source text: RAG inserts the book, and Ali:Chat can copy transcripts. The owner allows some source text, so this is no conflict (corrected 2026-12-15).
- `inferred`: Model knowledge helps most when the source is famous and the World keeps canon. It pulls toward canon when the World changes things, so a World description or Character note must state the override. Too little text makes the model forget; too much wiki text flattens the Character.
- `inferred`: What fails: wiki dumps, generic summaries, and naming a source whose model knowledge is thin. What works: name the source, state the local changes, reinforce voice with a few examples, and keep only the facts the model must not invent.

## 4. Places

- `known`: NG's lorebook guide treats places as keyword entries. Its example is "Key: clothes store,clothing store" with "Place: Clothes Store Description: Owned by Carol." (https://rentry.co/SillyT_Lorebook, 2026-12-15)
- `known`: NG says to define a place only when the AI could not generate it on its own. "Do you really need to closely define a 'Restaurant?' Or a 'Club?' If the setting is really important, then perhaps. If not, it might be better to let the AI fill in the blanks." (https://rentry.co/SillyT_Lorebook, 2026-12-15)
- `known`: NG says a place entry should hold details the AI would not know, and suggests "~50-75 tokens" per lorebook entry. (https://rentry.co/SillyT_Lorebook, 2026-12-15)
- `known`: NG links NPCs to places with keys. "If the AI knows that {{user}} is in at the Clothes Store, and Carol works there ... Carol will appear", and "anytime {{user}} sees a group of jocks, or goes on the field ... there is Chad." (https://rentry.co/SillyT_Lorebook, 2026-12-15)
- `known`: pixi's scenario structure includes a Locations section with specific places such as a village and a dimensional crossroad. The card definition holds them; lorebooks are optional at that level. (https://rentry.org/pixiguide, 2026-12-15)
- `known`: The LLMAdventurersGuide uses lorebook entries for a continent, a river and cities, and says the lorebook "is basically your memory from session to session". (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: Advanced Card Writing Tricks says a tracked current location "actually helps the AI produce location changes instead of staying at the same location all the time." (https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)
- `known`: Advanced Card Writing Tricks also notes that "lorebook entries are not inserted mid-generation", so a Character can mention a topic before its lore entry enters the prompt. (https://rentry.org/AdvancedCardWritingTricks, 2026-12-15)
- `known`: None of the fetched guides gives a Room count, a map of exits or a Region hierarchy. (reviewed sources below, 2026-12-15)
- `inferred`: The community uses places as facts tied to keywords or headers, not as a traversable map. Chronicler's Room graph and Regions are its own design, so the guides cannot settle how fine they should be.
- `inferred`: Room text should hold only unique, story-bearing detail. Generic corridors add little. Location tracking can help movement, but a Room graph only helps if Rooms differ in what can happen there.

## 5. Misconceptions about context and card writing

- `known`: Sukino says the frontend's fields are only a UI. "None of those things exist. To the AI, everything is just a giant, plain block of text." And "Telling the LLM to ignore a lorebook entry and focus on the author's note won't mean anything." (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Sukino says "the AI makes predictions based on the words you use, not what they mean." (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Sukino says "Only Permanent Details in Permanent Fields". Putting a temporary scene in the permanent Scenario field causes it to return after the story has moved on. (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Sukino says "copying and pasting wiki dumps doesn't work", because "AIs always try to use every bit of information you give them" and "A concise, well-written description makes it much easier to focus the AI on what's actually important." (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Sukino says "Even saying `{{char}} isn't interested in sex` may not have the effect you expect. By mentioning the concept, even negatively, you introduce the word `sex` into the context". (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: The LLMAdventurersGuide says "LLMs don't handle negative instructions particularly well. If you say 'Unicorns should not exist in this world,' the LLM is going to see that instruction and eventually be like 'Hey, someone said "unicorn," I guess that means I need to mention a unicorn!'" (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: NG says "avoid negative prompts and use positive prompts instead", with examples such as "Never jump off the cliff" becoming "Always stay on solid ground". (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: NG says the Main Prompt, NSFW and Jailbreak prompts have a large effect on behavior; blank them in a test to see what the card itself does. (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: pixi says "A good card is a card that behaves. It uses every field for its intended purpose, and for nothing else." (https://rentry.org/pixiguide, 2026-12-15)
- `known`: Sukino says "The chat history is like a bible for the AI." A bad message teaches the model to keep writing that way, so edit or swipe it at once. (https://rentry.org/Sukino-Guides, 2026-12-15)
- `known`: Sukino says "Capacity and attention are not the same thing." Most modern models "start degrading at just 8,000 tokens", and "What makes good prose for humans becomes more and more noise for AIs." "Token efficiency matters." (https://rentry.org/Sukino-Findings, 2026-12-15)
- `known`: The LLMAdventurersGuide warns: "The more specific the instructions, the less likely the LLM is to follow them the way you want. If you say 'Encourage fights and conflict' it'll probably do fine, but if you say 'The only fights that happen should be one on one fights with katanas at dawn' it's not really going to follow that instruction very well." (https://rentry.co/LLMAdventurersGuide, 2026-12-15)
- `known`: NG's KISS section says "I see authors putting way too much info into their cards", which causes "self-inconsistencies", hard diagnosis and "no room for creativity". (https://rentry.org/NG_CharCard, 2026-12-15)
- `known`: The LLMAdventurersGuide says it uses the lorebook in place of most of the Author's Note; NG uses the Author's Note to track live facts such as a dinner date. (https://rentry.co/LLMAdventurersGuide and https://rentry.org/NG_Context2RAGs, 2026-12-15)
- `inferred`: The guides agree that placement and wording matter more than the UI label. They disagree on context size, on how much fixed plot to provide, and on whether temporary facts belong in Scenario, Author's Note or the First Message.

## Findings mapped onto parts of a World

| Finding | Part of a World | What it means here |
| --- | --- | --- |
| A scenario needs a direction: a problem, task, tension or activity. `known` (pixi; NG) | Scenario, World description | Put one clear hook in the Scenario opening. State the pressure in the World description. `inferred` |
| An opening should show the current situation, not permanent backstory. `known` (pixi; NG_Context2RAGs; Sukino) | Scenario, Character | The Scenario opening holds the starting Room, present Characters, mood and immediate hook. Move permanent history to World description or Character files. `inferred` |
| Pressure, goals, clocks and secrets keep play moving. `known` (LLMAdventurersGuide; AdvancedCardWritingTricks; lunarFrogs) | Scenario, Trigger, World description | A Trigger can fire an event when a state is met. A clock needs a state field or a Trigger that changes the situation. Do not rely only on free text in the World description. `inferred` |
| Secrets should inform events but stay hidden until discovered. `known` (pixi; AdvancedCardWritingTricks) | Trigger, Character, World description | Put secret facts in a place the narrator can use without revealing them. Trigger text can reveal them at the right moment. `inferred` |
| A cast must be small enough to track and each Character needs its own wants. `known` (LLMAdventurersGuide; uncoolreisen; lunarFrogs) | Character, Scenario, World description | Size the cast to the engine and the Scenario. Give each Character a goal that can conflict with the Persona or another Character. `inferred` |
| Multiple Characters need clear separation and a defined speaker role. `known` (Sukino; AdvancedCardWritingTricks; SillyTavern docs; uncoolreisen) | Character, Scenario | Use clear delimiters in Character files and name the cast present in the Scenario. Do not mix Persona speech into their text. `inferred` |
| Permanent facts belong in permanent fields; temporary facts belong in the opening or live notes. `known` (Sukino; NG_Context2RAGs; pixi) | World description, Character, Scenario | Split static world lore from the Scenario start state. Keep the opening short. `inferred` |
| Generic place descriptions are filler; unique details are useful. `known` (NG lorebook) | Room | A Room needs a reason to exist and details the narrator would not invent. `inferred` |
| Location tracking helps movement, but community guides use keyword entries, not exit maps. `known` (NG; pixi; AdvancedCardWritingTricks) | Room, Region | Room structure is Chronicler's own layer. A Region has no behaviour today, so treat it as a label or give it a purpose. `inferred` |
| Events can be triggered by keywords, chance, time or state. `known` (NG_CharCard; NG lorebook; Sukino; AdvancedCardWritingTricks) | Trigger | Use Triggers for events and pacing, not for general lore. `inferred` |
| Short, positive, concrete wording works better than negatives or info dumps. `known` (Sukino; NG_CharCard; LLMAdventurersGuide) | All parts | Audit World description, Scenarios, Room and Character text for "do not" lists and redundant prose. `inferred` |
| A known source gives free model knowledge; write only gaps and overrides. `known` (pixi; NG_CharCard) | Character, World description | Name the source in the World or Character only where it helps. State differences from canon. `inferred` |
| RAG and transcript copying lift source text. `known` (NG_Context2RAGs; Trappu) | Not a World part; process | Allowed in part: most of a source is distilled because of its size |

## Draft checklist (recommendation)

This is a recommendation built from the findings. It is not a rule from any guide. Each item names its basis.

1. **Premise in two sentences.** A reader can say who the Persona is, what they want, and what stands in the way. Basis: `known` pixi greeting jobs; NG central-character guide. `inferred`
2. **Scenario opens in a live situation.** The first text shows a place, people and something to do now. It is not a recap of past events. Basis: `known` pixi; NG_Context2RAGs; Sukino. `inferred`
3. **At least one pressure exists.** There is a goal, an opponent, a clock or a secret that can surface in play. Basis: `known` LLMAdventurersGuide; AdvancedCardWritingTricks; lunarFrogs. `inferred`
4. **Permanent and temporary facts are split.** World description and Character files hold lasting facts. The Scenario holds the starting state. Basis: `known` Sukino; NG_Context2RAGs; pixi. `inferred`
5. **The cast is trackable and each Character has a role.** Cast size fits the engine. Each Character has a want and at least one link or tension with another Character. Basis: `known` LLMAdventurersGuide; uncoolreisen; lunarFrogs. `inferred`
6. **Character text is concise, positive and consistent.** No wiki dumps, no contradictory traits, no long "do not" lists. Speech and manner are shown in a short line or example. Basis: `known` NG_CharCard; Sukino; pixi. `inferred`
7. **Each Room earns its place.** It has a unique detail or a possible event. Generic rooms and corridors are cut or merged. Basis: `known` NG lorebook; AdvancedCardWritingTricks. `inferred`
8. **Place hierarchy has a job.** A Region means something, or it is only a label. The Room count follows what can happen there, not a walk-through grid. Basis: `known` absence of community maps; owner map note that many Rooms is not the goal. `inferred`
9. **Triggers carry events, not lore.** A Trigger fires on a clear condition and changes the story: an arrival, a discovery, a deadline, a consequence. Basis: `known` NG_CharCard; NG lorebook; AdvancedCardWritingTricks. `inferred`
10. **Secrets stay hidden until found.** Secret facts inform events but are not dumped in the opening. Basis: `known` pixi spoilers; AdvancedCardWritingTricks invisible text. `inferred`
11. **The opening never writes for the Persona.** No Persona dialogue or forced action in the Scenario text or Character examples. Basis: `known` NG_CharCard; pixi; Sukino. `inferred`
12. **An adapted source is tested before it is written.** Check what the model already knows. Write only gaps and overrides. Do not paste wiki articles or long source text. Basis: `known` NG_CharCard; pixi; owner map rule. `inferred`
13. **The source can be distilled.** It has a premise, a cast, a contained place and period, and open situations rather than a fixed plot. Basis: `inferred` from the findings and the owner's map notes; this is still open in the map.

## The two current Worlds against the checklist

### Facts read from the repo (known)

- `known`: Commit when the files were read is `62bd96255107420f9f4e25095f6a9d0cb68e4405`; current HEAD is `bf492acba782545e62133209257ba79aebd8262c`. `data/` is unchanged between them (`git diff --stat 62bd9625..HEAD -- data/ src/domain/model/map.rs`).
- `known`: Death Flag has 1 Region ("Royal Capital"), 3 Rooms (`dungeon`, `estate`, `academy`), 1 Scenario (`dungeon`), 8 Character files, 0 Triggers and empty `global_rules`. The Scenario opening is 5,788 characters and lists `alec` as its only starting Character. (`data/worlds/death_flag/`, `data/characters/death_flag/`, at the commit above)
- `known`: Redmist Estate has 1 Region ("Redmist Mansion"), 11 Rooms in one house, 2 Scenarios that are the same bodyguard greeting with a pronoun change, 5 Character files, 1 Trigger on Gabriella in `entrance_hall`, and 6 `global_rules`. (`data/worlds/redmist_estate/`, `data/characters/redmist_estate/`, at the commit above)
- `known`: The map records that Redmist Estate has "no goal, no opponent and no clock", and that Death Flag's opening is about 5,800 characters of backstory. It also records that Redmist came from separate single-Character cards by one creator. (`work/wayfinder-maps/new-worlds/map.md`, 2026-12-15)

### Verdict table (all verdicts are inferred)

| # | Criterion | Death Flag | Redmist Estate |
| --- | --- | --- | --- |
| 1 | Premise in two sentences | Pass. Family of villains, coup, doom in two games. Strong premise. `inferred` | Partly. Inheritance and a resentful widow, but no central theme. `inferred` |
| 2 | Opening in a live situation | Fail. Most of the Scenario is backstory. The live situation starts at the end. `inferred` | Partly. Carla greets the Persona and asks for a phone, but it barely touches the inheritance. `inferred` |
| 3 | Pressure exists | Partly. The coup and doom are in the World description, but no clock or Trigger carries them. `inferred` | Fail. No goal, opponent or clock in the World, Scenario or Triggers. `inferred` |
| 4 | Permanent and temporary facts split | Partly. The long backstory sits in one Scenario and repeats the World description. `inferred` | Pass with caveat. The Scenario is a clean start state, but two copies differ only by pronoun. `inferred` |
| 5 | Trackable cast with roles | Partly. 8 Characters have roles and ties, but only Alec is present at the start and relationships are sparse. `inferred` | Partly. 5 is trackable, but every Character serves the Persona and none opposes them. `inferred` |
| 6 | Concise, positive, consistent Character text | Pass. Descriptions are short and plain. `inferred` | Pass with caveat. Descriptions are short and relationships are rich. Example dialogues are long. `inferred` |
| 7 | Each Room earns its place | Fail. 3 Rooms have one-line descriptions and little unique detail. `inferred` | Partly. A few Rooms have unique detail (Bernard's papers, the guest wing). Most are generic. `inferred` |
| 8 | Place hierarchy has a job | Partly. One Region with 3 Rooms cannot carry the academy and capital premise. `inferred` | Fail. 11 Rooms in one house, many of them circulation or decoration. `inferred` |
| 9 | Triggers carry events | Fail. 0 Triggers. `inferred` | Fail. 1 Trigger, a single greeting. No clock or consequence. `inferred` |
| 10 | Secrets stay hidden until found | Partly. The World description tells the reader the whole secret; the opening also reveals it. `inferred` | Partly. `global_rules` tell the whole inheritance setup up front. Gabriella's Trigger is a good start. `inferred` |
| 11 | Opening never writes for the Persona | Pass. The opening is narration and asks a question at the end. `inferred` | Pass. Carla speaks and acts; the Persona is not scripted. `inferred` |
| 12 | Adapted source tested and not pasted | N/A. Appears to be an original world with game parodies. `inferred` | N/A. Built from separate single-Character cards, not an adapted fiction. `inferred` |
| 13 | Source can be distilled | N/A for the built World. Premise is strong enough to distil. `inferred` | Fail as a source method. Cards were fitted into one house without a shared story. `inferred` |

### Short verdicts

**Death Flag (inferred).** The premise is the best part. The World description and Character files are readable and compact. The weaknesses are play structure: the only Scenario opens with a long flashback, the map has three thin Rooms, and nothing in the data creates pressure or events. A cheap test is a new Scenario that starts in the dungeon or at the academy with the doom already pressing. This fits the map's note that Scenarios need no engine change.

**Redmist Estate (inferred).** The Character prose, relationships and one Trigger show care. The World is still a set of single-Character introductions around a house. There is no shared goal, no opponent, no clock, and most Rooms have no reason to be visited. The inheritance premise could carry a story, but the current data does not choose one.

## Open questions for the owner

- Should the goal, opponent and clock live in the World description as prose, in Scenario text, or in Triggers with conditions? Chronicler Triggers fire events; the guides use lorebooks and random entries for pacing.
- What cast size counts as trackable for Chronicler today? The map says the engine does not handle many Characters well. Death Flag has 8.
- Should the Scenario opening have a size limit and a rule to start in action? Death Flag's opening is 5,788 characters; pixi and NG put permanent backstory elsewhere.
- Should long backstory move into the World description or Character files, or be cut? The guides warn that info dumps weaken play.
- What should Region do, if anything? The guides offer no community model for Regions, and the engine flattens them today.
- Should Triggers be used for secrets and conditional lore as well as event narrations? The guides use keyword lorebooks for conditional facts, but note that lorebook entries do not enter mid-generation.
- Is any source text allowed in a World? Answered 2026-12-15: yes, some. Community practice includes RAG text and copied transcripts.
- How should a World handle canon drift when it adapts known fiction? Guides say the local definition overrides, but models also pull toward canon and fan versions.
- Is adult content part of the Worlds to build? The guides warn that sexual wording pulls the context in that direction, and both current Worlds contain such traits.
- Does the checklist need a separate source-suitability test, such as a contained place and period, a small cast and an open situation? The map leaves this question open.

## Sources

All read on 2026-12-15.

Read in full or paged through:

- https://rentry.co/LLMAdventurersGuide
- https://chatbots.neocities.org/
- https://rentry.org/Sukino-Guides
- https://rentry.org/Sukino-Findings
- https://rentry.org/lunarFrogs
- https://uncoolreisen.neocities.org/
- https://uncoolreisen.neocities.org/multibot
- https://wikia.schneedc.com/bot-creation/trappu
- https://wikia.schneedc.com/bot-creation/trappu/introduction
- https://rentry.org/pixiguide
- https://rentry.org/NG_CharCard
- https://rentry.co/SillyT_Lorebook
- https://rentry.org/NG_Context2RAGs
- https://rentry.org/AdvancedCardWritingTricks
- https://docs.chub.ai/docs/advanced-setups/lorebooks
- https://docs.chub.ai/docs/advanced-setups/prompting
- https://docs.chub.ai/docs/the-basics/character-creation
- https://docs.sillytavern.app/usage/core-concepts/groupchats/

Could not fetch:

- https://chub.ai/ — JavaScript-rendered; the fetch tool returned no page content.
- https://chub.ai/search?tags=Scenario — JavaScript-rendered; no page content.
- https://chub.ai/characters/NG/welcome-to-hogwarts-36c0129385e9 — JavaScript-rendered; no page content.
- https://www.chub.ai/characters/NG/american-high-school-card — JavaScript-rendered; no page content.

No single-Character chub.ai card was judged. No chub.ai scenario, world or group card page was available through the fetch tool, so all Chub evidence comes from Chub's documentation and the community guides.
