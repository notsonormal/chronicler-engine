//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::prompting::builders::sections::{
    render_character_cards_block, render_memory_entry,
};
use crate::domain::model::agent::StoryMemoryHookInput;
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::template::TemplateVars;

const WRITER_SYSTEM: &str = "You write the memory entries of the memory of an interactive story. \
The oldest Messages of the story leave the narrator's context now. You record them as memory entries, \
so that the narrator can continue the story without contradicting them. An entry is written once and \
never changes. You also keep the Character cards true: you change a card only where the Messages make \
a passage of it no longer true. Answer with one JSON object only.";

const NO_PREVIOUS_ENTRY: &str = "(none: these are the first Messages of the story)";

const NARRATION_LABEL: &str = "Narration";

/// No preset type holds the writer's instructions, so they are code.
pub struct StoryMemoryPrompt<'a> {
    input: &'a StoryMemoryHookInput<'a>,
}

impl<'a> StoryMemoryPrompt<'a> {
    pub fn new(input: &'a StoryMemoryHookInput<'a>) -> Self {
        Self { input }
    }

    pub fn build(&self) -> (String, String) {
        (WRITER_SYSTEM.to_string(), self.build_user_prompt())
    }

    fn build_user_prompt(&self) -> String {
        let persona = self.input.cast.persona_label();
        let cast = std::iter::once(persona)
            .chain(self.input.cast.character_names().iter().map(String::as_str))
            .collect::<Vec<_>>()
            .join(", ");
        let previous_entry = self
            .input
            .previous_entry
            .map_or_else(|| NO_PREVIOUS_ENTRY.to_string(), render_memory_entry);
        let first = self.input.oldest();
        let last = self.input.newest();
        let vars = TemplateVars::new(persona)
            .with_story_frame_and_writing_style(self.input.story_frame, self.input.writing_style);
        let character_cards = render_character_cards_block(self.input.characters, None, &vars);
        let world_guidance = vars.render("{{story_frame}}\n\n{{writing_style}}");
        let world_guidance_section = if world_guidance.is_empty() {
            String::new()
        } else {
            format!("{world_guidance}\n\n")
        };
        let changeable_cards = CardChanges::render_changeable_cards(
            self.input.characters,
            self.input.persona,
            persona,
        );
        let entries = self
            .input
            .leaving()
            .iter()
            .map(|row| self.transcript_entry(row))
            .collect::<Vec<_>>()
            .join("\n\n");
        format!(
            "The cast: {cast}. {persona} is the player character.\n\n\
{character_cards}\n\
{world_guidance_section}\
The last memory entry written before these Messages. Use it only for the story time and the place. Do not repeat it.\n\n\
<PreviousEntry>\n{previous_entry}\n</PreviousEntry>\n\n\
These are the story Messages #{first} to #{last}, which leave the narrator's context now. Messages marked {persona} are written by the player character. Messages marked {NARRATION_LABEL} are written by the narrator.\n\n\
<Messages>\n{entries}\n</Messages>\n\n\
Split the Messages into scenes. A new scene starts when the place changes, when the story time jumps, or when the people who take part change. The first Messages can continue the scene of the previous entry, and the last scene can go on after #{last}. Write each part as its own entry.\n\n\
For each scene, write one entry with these fields:\n\
- \"from\", \"to\": the numbers of its first and its last Message. The entries cover #{first} to #{last} in order, with no gap and no overlap.\n\
- \"time\": the story time, as the day of the story and the time of day, for example \"Day 1, evening\". Count the days from the start of the story. If the Messages do not say, carry on from the previous entry.\n\
- \"place\": where the scene happens.\n\
- \"took_part\": the names of the people who were in the scene, or spoke in it by phone. Use only names from the cast. A character merely mentioned, remembered, discussed, or addressed while absent is NOT a participant.\n\
- \"others\": the people outside the cast who took part, by the name the story uses. An empty list if none.\n\
- \"what_happened\": 60 to 150 words, in the past tense. Record what happened and its outcomes without treating past states as current. Keep the exact names, numbers, sums, dates and times, the objects and where they were left, the promises, plans and appointments with their times, the reasons that people gave, and who learned which fact (who was told, who overheard, who was not there).\n\n\
Also write the card changes of these Messages. The current cards, each with only the fields that can change:\n\n\
<Cards>\n{changeable_cards}\n</Cards>\n\n\
A card says who a person is and where they stand: their role, their situation, their goals, how they stand toward each person, and their secrets. Change a card only when these Messages make one of its passages no longer true, or when the author would now write a new relationship line into it if the story started today. A false change costs more than a missed one. Most Messages change no card.\n\n\
Rules:\n\
- Change only these fields: \"role\" (the role sentence), \"scenario\" (their situation, their past and their goals), \"secrets\" (what they hide), and \"relationship\" (their line toward one person). The look and the personality are not shown and never change.\n\
- Keep each character's secrets out of \"role\", \"scenario\", and relationship lines. A secret intent or motive belongs only in \"secrets\", not in a relationship line.\n\
- A card changes only from a scene that they took part in: their name is in \"took_part\" of your entry that holds the Message. What happened while they were absent does not change their card, even when it concerns them.\n\
- A change is lasting. Ignore a mood, a place, clothes, a wound, an object, a plan for the next hours, and anything that may change back soon.\n\
- What they did, saw, were told or learned is their memory, not their card. Change a card only when it changes who they are or where they stand. Who learned a secret does not change the card of the person who hides it.\n\
- The past stays as the author wrote it. Change a goal that they reached, dropped or changed, a situation that ended, and a relationship that turned. When a relationship or outcome makes a passage in \"scenario\" or \"role\" no longer true, replace that passage too so no stale claim remains beside the new line.\n\
- Replace the smallest passage that is no longer true. Copy it word for word from the current card into \"replaces\" — without field labels (\"Role:\", \"Scenario:\", \"Secrets:\") or the \"- Name: \" prefix — and write the text that takes its place in \"text\". Keep the rest of the card as it is. To remove a passage, give an empty \"text\".\n\
- A relationship line is a stance: in one or two concise sentences (under 45 words total), how they feel about the person now and what they want from them, such as trust, respect, wariness, a grudge or a plan for them. The story memory keeps the events behind it: when updating an existing line, rewrite the whole line cleanly to stay under 45 words instead of appending another clause.\n\
- To add a line toward a person that their card has no line for, give \"field\": \"relationship\", \"with\": the person's name, an empty \"replaces\", and the new line in \"text\". Only a relationship line can be added. To change an existing line, give \"with\" and copy the passage of that line into \"replaces\".\n\
- The changes apply in order. A later change of the same passage copies the text that the earlier change wrote.\n\
- \"card\" is the name of the card, from the cast. \"message\" is the number of the Message that the change comes from.\n\
- If nothing lasting changed, give an empty list.\n\n\
Answer with this JSON object and nothing else:\n\
{{\"entries\": [{{\"from\": 0, \"to\": 0, \"time\": \"\", \"place\": \"\", \"took_part\": [], \"others\": [], \"what_happened\": \"\"}}], \"card_changes\": [{{\"card\": \"\", \"field\": \"role|scenario|secrets|relationship\", \"with\": \"\", \"replaces\": \"\", \"text\": \"\", \"message\": 0}}]}}"
        )
    }

    fn transcript_entry(&self, row: &StoryRow) -> String {
        let label = match row.message_type {
            MessageType::Input => self.input.cast.persona_label(),
            MessageType::Narration => NARRATION_LABEL,
            MessageType::System => "System",
        };
        format!("[#{} {label}]\n{}", row.id, row.text.trim())
    }
}
