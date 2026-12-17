//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::collections::{HashMap, HashSet};

use crate::domain::model::agent::Cast;
use crate::domain::model::character::{CharacterCard, CharacterSheet, PersonaCard, Relationship};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::template::TemplateVars;

/// Identifies which card in one Game a `CardChange` touches.
#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub enum CardTarget {
    /// A Character of the World, named by its `CharacterCard.id` key.
    Character(String),
    /// The Game's Persona card.
    Persona,
}

impl CardTarget {
    pub fn card_kind(&self) -> &'static str {
        match self {
            Self::Character(_) => "character",
            Self::Persona => "persona",
        }
    }

    pub fn character_id(&self) -> Option<&str> {
        match self {
            Self::Character(id) => Some(id.as_str()),
            Self::Persona => None,
        }
    }

    pub fn from_storage(kind: &str, character_id: Option<String>) -> Result<Self, String> {
        match kind {
            "character" => character_id
                .filter(|id| !id.is_empty())
                .map(Self::Character)
                .ok_or_else(|| "character card target is missing its character id".to_string()),
            "persona" => Ok(Self::Persona),
            other => Err(format!("unknown card target kind `{other}`")),
        }
    }
}

/// The subset of card fields that may change over the course of one Game.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum CardChangeField {
    /// The opening role sentence before `Appearance:` in `description`.
    Role,
    /// The `scenario` field.
    Scenario,
    /// The `secrets` field.
    Secrets,
    /// One relationship line toward another person.
    Relationship { with: CardTarget },
}

impl CardChangeField {
    pub fn as_str(&self) -> &'static str {
        match self {
            Self::Role => "role",
            Self::Scenario => "scenario",
            Self::Secrets => "secrets",
            Self::Relationship { .. } => "relationship",
        }
    }

    pub fn with_target(&self) -> Option<&CardTarget> {
        match self {
            Self::Relationship { with } => Some(with),
            Self::Role | Self::Scenario | Self::Secrets => None,
        }
    }

    pub fn from_parts(field: &str, with: Option<CardTarget>) -> Result<Self, String> {
        match field {
            "role" => Ok(Self::Role),
            "scenario" => Ok(Self::Scenario),
            "secrets" => Ok(Self::Secrets),
            "relationship" => match with {
                Some(target) => Ok(Self::Relationship { with: target }),
                None => Err("relationship change names no person".to_string()),
            },
            other => Err(format!("unknown card change field `{other}`")),
        }
    }
}

/// Whether a card change was written by the memory writer or edited by a person.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CardChangeOrigin {
    /// Written at a history cut by the story memory writer and bound to a Swipe.
    Writer,
    /// Edited directly by a person in the Game.
    Person,
}

impl CardChangeOrigin {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Writer => "writer",
            Self::Person => "person",
        }
    }

    pub fn parse(value: &str) -> Result<Self, String> {
        match value {
            "writer" => Ok(Self::Writer),
            "person" => Ok(Self::Person),
            other => Err(format!("unknown card change origin `{other}`")),
        }
    }
}

/// One durable edit to a Character or Persona card inside one Game.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct CardChange {
    pub target: CardTarget,
    pub field: CardChangeField,
    /// Exact passage replaced, or empty when adding a new relationship line.
    pub replaces: String,
    /// Replacement text, or empty to remove `replaces`.
    pub text: String,
    pub origin: CardChangeOrigin,
    /// Story Message the writer change comes from (`None` for a person's edit).
    pub source_message: Option<u64>,
}

impl CardChange {
    const APPEARANCE_MARKER: &str = "Appearance:";

    pub fn role_of_description(description: &str) -> Option<&str> {
        let (before, _) = description.split_once(Self::APPEARANCE_MARKER)?;
        let role = before.trim();
        (!role.is_empty()).then_some(role)
    }

    pub fn replace_role_in_description(
        description: &str,
        replaces: &str,
        text: &str,
    ) -> Option<String> {
        let (before, after) = description.split_once(Self::APPEARANCE_MARKER)?;
        let role = before.trim();
        if role.is_empty() || !role.contains(replaces) {
            return None;
        }
        let updated = role.replacen(replaces, text, 1);
        let updated = updated.trim();
        if updated.is_empty() {
            return Some(format!("{}{}", Self::APPEARANCE_MARKER, after));
        }
        let lead_len = before.len() - before.trim_start().len();
        let leading = &before[..lead_len];
        let sep = &before[before.trim_end().len()..];
        Some(format!(
            "{leading}{updated}{sep}{}{after}",
            Self::APPEARANCE_MARKER
        ))
    }

    /// Re-aims a non-empty `replaces` to the field or relationship line that holds it,
    /// keeping the named field first so writer mislabelling does not drop a true change.
    pub fn apply_or_place_in_cards(
        &self,
        characters: &mut [CharacterCard],
        persona: &mut PersonaCard,
        persona_label: &str,
    ) -> Result<Self, String> {
        let mut deck = EditableDeck::new(characters, persona, persona_label);
        deck.apply_one(self, true)
    }
}

/// Output of one joint memory-writer call at a history cut.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct MemoryWrite {
    pub entries: Vec<MemoryEntry>,
    pub card_changes: Vec<CardChange>,
}

/// Cards with one Game's active changes overlaid on the author's World and Persona text.
#[derive(Debug, Clone, PartialEq)]
pub struct AppliedCards {
    pub characters: Vec<CharacterCard>,
    pub persona: PersonaCard,
}

/// Applied in chronological write order over the author's cards.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct CardChanges(Vec<CardChange>);

impl CardChanges {
    pub fn new(changes: Vec<CardChange>) -> Self {
        Self(changes)
    }

    pub fn none() -> &'static Self {
        static NONE: CardChanges = CardChanges(Vec::new());
        &NONE
    }

    pub fn changes(&self) -> &[CardChange] {
        &self.0
    }

    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    pub fn len(&self) -> usize {
        self.0.len()
    }

    /// Holds back writer changes whose source Message is still in the kept history,
    /// matching `MemoryEntries::shown_before` so cards before history stay stable between cuts.
    pub fn shown_before(&self, first_kept: Option<u64>) -> Self {
        Self(crate::domain::model::history_cut::HistoryCut::items_before(
            &self.0,
            first_kept,
            |c, cut| c.source_message.is_none_or(|msg| msg < cut),
        ))
    }

    pub fn with_written(&self, written: &[CardChange]) -> Self {
        let mut changes = self.0.clone();
        changes.extend_from_slice(written);
        Self(changes)
    }

    pub fn apply(&self, characters: &[CharacterCard], persona: &PersonaCard) -> AppliedCards {
        let mut applied_chars = characters.to_vec();
        let mut applied_persona = persona.clone();
        if !self.0.is_empty() {
            let persona_label = Cast::label_for(&persona.sheet.name);
            self.apply_in_place(&mut applied_chars, &mut applied_persona, persona_label);
        }
        AppliedCards {
            characters: applied_chars,
            persona: applied_persona,
        }
    }

    pub fn apply_to_map(
        &self,
        characters: &mut HashMap<String, CharacterCard>,
        persona: &mut PersonaCard,
    ) {
        if self.0.is_empty() {
            return;
        }
        let keys: Vec<String> = characters.keys().cloned().collect();
        let mut list: Vec<CharacterCard> =
            keys.iter().filter_map(|k| characters.remove(k)).collect();
        let persona_label = Cast::label_for(&persona.sheet.name).to_string();
        self.apply_in_place(&mut list, persona, &persona_label);
        for character in list {
            characters.insert(character.id.clone(), character);
        }
    }

    pub fn apply_in_place(
        &self,
        characters: &mut [CharacterCard],
        persona: &mut PersonaCard,
        persona_label: &str,
    ) {
        if self.0.is_empty() {
            return;
        }
        let mut deck = EditableDeck::new(characters, persona, persona_label);
        for change in &self.0 {
            if let Err(reason) = deck.apply_one(change, false) {
                tracing::warn!(
                    target = ?change.target,
                    field = change.field.as_str(),
                    "Skipping stale card change over live card: {reason}"
                );
            }
        }
    }

    /// Formats the changeable fields of every Character (in id order) and the Persona for `<Cards>`.
    pub fn render_changeable_cards(
        characters: &[CharacterCard],
        persona: &PersonaCard,
        persona_label: &str,
    ) -> String {
        let ordered = CharacterCard::in_id_order(characters);
        let mut blocks = Vec::with_capacity(ordered.len() + 1);
        for character in ordered {
            blocks.push(Self::render_one_card(
                &format!("--- {} ---", character.sheet.name),
                &character.sheet,
                &character.relationships,
                persona_label,
                |with| {
                    characters
                        .iter()
                        .find(|other| other.id == with)
                        .map_or(with, |other| other.sheet.name.as_str())
                },
            ));
        }
        blocks.push(Self::render_one_card(
            &format!("--- {persona_label} (the player character) ---"),
            &persona.sheet,
            &persona.relationships,
            persona_label,
            |with| with,
        ));
        blocks.join("\n\n")
    }

    fn render_one_card<'a>(
        header: &str,
        sheet: &CharacterSheet,
        relationships: &'a [Relationship],
        persona_label: &str,
        resolve_partner: impl Fn(&'a str) -> &'a str,
    ) -> String {
        let mut lines = vec![header.to_string()];
        let description = TemplateVars::replace_user_placeholder(&sheet.description, persona_label);
        if let Some(role) = CardChange::role_of_description(&description) {
            lines.push(format!("Role: {role}"));
        }
        let scenario = TemplateVars::replace_user_placeholder(sheet.scenario.trim(), persona_label);
        if !scenario.is_empty() {
            lines.push(format!("Scenario: {scenario}"));
        }
        let secrets = TemplateVars::replace_user_placeholder(sheet.secrets.trim(), persona_label);
        if !secrets.is_empty() {
            lines.push(format!("Secrets: {secrets}"));
        }
        if relationships.is_empty() {
            lines.push("Relationships: (none)".to_string());
        } else {
            lines.push("Relationships:".to_string());
            for rel in relationships {
                let partner = resolve_partner(&rel.with);
                let text = TemplateVars::replace_user_placeholder(&rel.static_text, persona_label);
                lines.push(format!("- {partner}: {text}"));
            }
        }
        lines.join("\n")
    }
}

struct EditableCard<'a> {
    target: CardTarget,
    display_name: String,
    sheet: &'a mut CharacterSheet,
    relationships: &'a mut Vec<Relationship>,
    rel_targets: Vec<CardTarget>,
}

impl EditableCard<'_> {
    fn field_text(&self, field: &CardChangeField) -> Option<&str> {
        match field {
            CardChangeField::Role => CardChange::role_of_description(&self.sheet.description),
            CardChangeField::Scenario => {
                let s = self.sheet.scenario.trim();
                (!s.is_empty()).then_some(s)
            }
            CardChangeField::Secrets => {
                let s = self.sheet.secrets.trim();
                (!s.is_empty()).then_some(s)
            }
            CardChangeField::Relationship { with } => self
                .rel_targets
                .iter()
                .position(|target| target == with)
                .map(|pos| self.relationships[pos].static_text.as_str()),
        }
    }

    fn candidate_places(&self, named: &CardChangeField) -> Vec<CardChangeField> {
        let mut places = Vec::with_capacity(4 + self.rel_targets.len());
        places.push(named.clone());
        places.push(CardChangeField::Role);
        places.push(CardChangeField::Scenario);
        places.push(CardChangeField::Secrets);
        for target in &self.rel_targets {
            places.push(CardChangeField::Relationship {
                with: target.clone(),
            });
        }
        places
    }
}

struct EditableDeck<'a> {
    cards: Vec<EditableCard<'a>>,
    partner_names: HashMap<CardTarget, String>,
    persona_name: String,
}

impl<'a> EditableDeck<'a> {
    fn new(
        characters: &'a mut [CharacterCard],
        persona: &'a mut PersonaCard,
        persona_label: &str,
    ) -> Self {
        let mut char_ids = HashSet::with_capacity(characters.len());
        let mut names_to_ids = HashMap::with_capacity(characters.len());
        let mut partner_names = HashMap::with_capacity(characters.len() + 1);
        for character in characters.iter() {
            char_ids.insert(character.id.clone());
            names_to_ids.insert(character.sheet.name.clone(), character.id.clone());
            partner_names.insert(
                CardTarget::Character(character.id.clone()),
                character.sheet.name.clone(),
            );
        }
        let effective_persona = Cast::label_for(persona_label).to_string();
        partner_names.insert(CardTarget::Persona, effective_persona.clone());

        let mut cards = Vec::with_capacity(characters.len() + 1);
        for character in characters.iter_mut() {
            Self::expand_card_user(
                &mut character.sheet,
                &mut character.relationships,
                &effective_persona,
            );
            let rel_targets = character
                .relationships
                .iter()
                .map(|rel| Self::char_rel_target(&rel.with, &char_ids, &effective_persona))
                .collect();
            cards.push(EditableCard {
                target: CardTarget::Character(character.id.clone()),
                display_name: character.sheet.name.clone(),
                sheet: &mut character.sheet,
                relationships: &mut character.relationships,
                rel_targets,
            });
        }

        Self::expand_card_user(
            &mut persona.sheet,
            &mut persona.relationships,
            &effective_persona,
        );
        let persona_rel_targets = persona
            .relationships
            .iter()
            .map(|rel| Self::persona_rel_target(&rel.with, &names_to_ids))
            .collect();
        cards.push(EditableCard {
            target: CardTarget::Persona,
            display_name: effective_persona.clone(),
            sheet: &mut persona.sheet,
            relationships: &mut persona.relationships,
            rel_targets: persona_rel_targets,
        });

        Self {
            cards,
            partner_names,
            persona_name: effective_persona,
        }
    }

    fn expand_card_user(
        sheet: &mut CharacterSheet,
        relationships: &mut [Relationship],
        persona_label: &str,
    ) {
        if persona_label.trim().is_empty() {
            return;
        }
        sheet.description =
            TemplateVars::replace_user_placeholder(&sheet.description, persona_label);
        sheet.scenario = TemplateVars::replace_user_placeholder(&sheet.scenario, persona_label);
        sheet.secrets = TemplateVars::replace_user_placeholder(&sheet.secrets, persona_label);
        for rel in relationships {
            rel.static_text =
                TemplateVars::replace_user_placeholder(&rel.static_text, persona_label);
        }
    }

    fn char_rel_target(with: &str, char_ids: &HashSet<String>, persona_label: &str) -> CardTarget {
        if char_ids.contains(with) {
            return CardTarget::Character(with.to_string());
        }
        if !persona_label.is_empty() && with == persona_label {
            return CardTarget::Persona;
        }
        CardTarget::Character(with.to_string())
    }

    fn persona_rel_target(with: &str, names_to_ids: &HashMap<String, String>) -> CardTarget {
        match names_to_ids.get(with) {
            Some(id) => CardTarget::Character(id.clone()),
            None => CardTarget::Character(with.to_string()),
        }
    }

    fn placed(
        &self,
        target: &CardTarget,
        field: &CardChangeField,
        replaces: &str,
    ) -> CardChangeField {
        if replaces.is_empty() {
            return field.clone();
        }
        let Some(card) = self.cards.iter().find(|card| &card.target == target) else {
            return field.clone();
        };
        for candidate in card.candidate_places(field) {
            if card
                .field_text(&candidate)
                .is_some_and(|text| text.contains(replaces))
            {
                return candidate;
            }
        }
        field.clone()
    }

    fn apply_one(&mut self, change: &CardChange, allow_placed: bool) -> Result<CardChange, String> {
        let resolved_field = if allow_placed {
            self.placed(&change.target, &change.field, &change.replaces)
        } else {
            change.field.clone()
        };

        let allow_missing_partner = !allow_placed;
        if let CardChangeField::Relationship { with } = &resolved_field {
            if with == &change.target
                || (!allow_missing_partner && !self.partner_names.contains_key(with))
            {
                return Err(format!(
                    "{} cannot have a relationship line toward `{:?}`",
                    self.card_display_name(&change.target),
                    with
                ));
            }
        }

        let rel_info = resolved_field.with_target().map(|with| {
            let partner_label =
                self.partner_names
                    .get(with)
                    .cloned()
                    .unwrap_or_else(|| match with {
                        CardTarget::Character(id) => id.clone(),
                        CardTarget::Persona => self.persona_name.clone(),
                    });
            let stored_with = self
                .partner_relationship_with(&change.target, with)
                .unwrap_or_else(|| partner_label.clone());
            (partner_label, stored_with)
        });
        let card = self
            .cards
            .iter_mut()
            .find(|card| card.target == change.target)
            .ok_or_else(|| format!("card `{:?}` does not exist", change.target))?;

        match &resolved_field {
            CardChangeField::Role => {
                Self::apply_role(card, &change.replaces, &change.text)?;
            }
            CardChangeField::Scenario => {
                let name = card.display_name.clone();
                Self::apply_plain_field(
                    &mut card.sheet.scenario,
                    &name,
                    "scenario",
                    &change.replaces,
                    &change.text,
                )?;
            }
            CardChangeField::Secrets => {
                let name = card.display_name.clone();
                Self::apply_plain_field(
                    &mut card.sheet.secrets,
                    &name,
                    "secrets",
                    &change.replaces,
                    &change.text,
                )?;
            }
            CardChangeField::Relationship { with } => {
                if let Some((partner_label, stored_with)) = rel_info {
                    Self::apply_relationship(
                        card,
                        with,
                        &partner_label,
                        stored_with,
                        &change.replaces,
                        &change.text,
                    )?;
                }
            }
        }

        Ok(CardChange {
            field: resolved_field,
            ..change.clone()
        })
    }

    fn card_display_name(&self, target: &CardTarget) -> &str {
        self.partner_names
            .get(target)
            .map_or("unknown card", String::as_str)
    }

    fn partner_relationship_with(&self, owner: &CardTarget, with: &CardTarget) -> Option<String> {
        match (owner, with) {
            (CardTarget::Character(_), CardTarget::Character(id)) => Some(id.clone()),
            (CardTarget::Character(_), CardTarget::Persona) => Some(self.persona_name.clone()),
            (CardTarget::Persona, CardTarget::Character(_)) => {
                self.partner_names.get(with).cloned()
            }
            (CardTarget::Persona, CardTarget::Persona) => None,
        }
    }

    fn apply_role(card: &mut EditableCard<'_>, replaces: &str, text: &str) -> Result<(), String> {
        if CardChange::role_of_description(&card.sheet.description).is_none() {
            return Err(format!("the card of {} has no role", card.display_name));
        }
        if replaces.is_empty() {
            return Err(format!("names no passage of {}'s role", card.display_name));
        }
        let Some(updated) =
            CardChange::replace_role_in_description(&card.sheet.description, replaces, text)
        else {
            return Err(Self::missing_passage(&card.display_name, "role", replaces));
        };
        card.sheet.description = updated;
        Ok(())
    }

    fn apply_plain_field(
        value: &mut String,
        card_name: &str,
        field_name: &str,
        replaces: &str,
        text: &str,
    ) -> Result<(), String> {
        if value.trim().is_empty() {
            return Err(format!("the card of {card_name} has no {field_name}"));
        }
        if replaces.is_empty() {
            return Err(format!("names no passage of {card_name}'s {field_name}"));
        }
        if !value.contains(replaces) {
            return Err(Self::missing_passage(card_name, field_name, replaces));
        }
        *value = value.replacen(replaces, text, 1).trim().to_string();
        Ok(())
    }

    fn apply_relationship(
        card: &mut EditableCard<'_>,
        with: &CardTarget,
        partner_label: &str,
        stored_with: String,
        replaces: &str,
        text: &str,
    ) -> Result<(), String> {
        let existing = card.rel_targets.iter().position(|target| target == with);
        if replaces.is_empty() {
            if existing.is_some() {
                return Err(format!(
                    "adds a line toward {partner_label}, but {}'s card has one: name the passage it replaces",
                    card.display_name
                ));
            }
            let added = text.trim();
            if added.is_empty() {
                return Err("adds an empty relationship line".to_string());
            }
            card.relationships.push(Relationship {
                with: stored_with,
                static_text: added.to_string(),
            });
            card.rel_targets.push(with.clone());
            return Ok(());
        }
        let Some(pos) = existing else {
            return Err(format!(
                "{}'s card has no line toward {partner_label}",
                card.display_name
            ));
        };
        let before = &card.relationships[pos].static_text;
        if !before.contains(replaces) {
            return Err(format!(
                "the passage is not in {}'s line toward {partner_label}: {:?}",
                card.display_name,
                Self::preview(replaces)
            ));
        }
        let updated = before.replacen(replaces, text, 1).trim().to_string();
        if updated.is_empty() {
            card.relationships.remove(pos);
            card.rel_targets.remove(pos);
        } else {
            card.relationships[pos].static_text = updated;
        }
        Ok(())
    }

    fn missing_passage(card_name: &str, field_name: &str, replaces: &str) -> String {
        format!(
            "the passage is not in {card_name}'s {field_name}: {:?}",
            Self::preview(replaces)
        )
    }

    fn preview(text: &str) -> String {
        let mut preview: String = text.chars().take(80).collect();
        if text.chars().count() > 80 {
            preview.push_str("...");
        }
        preview
    }
}
