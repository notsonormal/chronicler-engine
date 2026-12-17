//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::utils::template_helpers::select_options_html;
use crate::adapters::driving::http::view_models::{SafeHtml, SelectOptionView};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::trigger::{ComparisonOperator, Trigger};
use crate::domain::model::world::WorldDetails;

pub struct TriggerFormFlagView {
    pub kind_label: &'static str,
    pub missing_key: String,
    pub place_label: &'static str,
}

struct RoomOptionGroupView {
    region_name: String,
    rooms: Vec<SelectOptionView>,
}

#[derive(Template)]
#[template(
    ext = "html",
    source = r##"<option value=""{% if any_selected %} selected{% endif %}>Any Room</option>
{% if let Some(missing) = missing_room %}<option value="{{ missing }}" selected>{{ missing }} — not on the map</option>
{% endif %}{% for group in groups %}<optgroup label="{{ group.region_name }}">{% for room in group.rooms %}<option value="{{ room.value }}"{% if room.selected %} selected{% endif %}>{{ room.label }}</option>{% endfor %}</optgroup>
{% endfor %}"##
)]
struct RoomOptionsTemplate {
    any_selected: bool,
    missing_room: Option<String>,
    groups: Vec<RoomOptionGroupView>,
}

#[derive(Template)]
#[template(
    ext = "html",
    source = r##"
<div class="world-form-container trigger-editor" id="trigger-form-container" data-dialog-form>
    <h2 id="edit-dialog-title">{% if is_edit %}Edit Trigger{% else %}New Trigger{% endif %}</h2>
    <p class="place-line">Trigger of {{ world_name }}</p>

    <form hx-post="{{ form_action }}" hx-swap="none" enctype="application/x-www-form-urlencoded" data-trigger-form>
        {% for flag in flags %}
        <p class="world-flag-banner"><svg class="icon" aria-hidden="true"><use href="#i-triangle-alert"/></svg> <span>Kept, but never fires: {{ flag.kind_label }} <code>{{ flag.missing_key }}</code> {{ flag.place_label }}.</span></p>
        {% endfor %}

        <label>Name <input type="text" name="name" value="{{ name }}" required{% if !is_edit %} data-autokey-src{% endif %} /></label>

        <label>Key <input type="text" name="key" value="{{ key }}" {% if is_edit %}readonly{% else %}data-autokey{% endif %} required />
            <span class="form-field-hint">{% if is_edit %}Fixed after create: Games record firings against this key.{% else %}Filled from the name. Fixed once you create it.{% endif %}</span>
        </label>

        <fieldset class="trigger-cond">
            <legend>Condition</legend>
            <div class="cond-line">
                <span>Fires when the player has met</span>
                <select name="character_id" aria-label="Character">
                    {% if no_characters_option %}<option value="" selected disabled>No Characters in this World</option>
                    {% endif %}{{ character_options }}
                </select>
                <select name="operator" aria-label="How many times">
                    {{ operator_options }}
                </select>
                <input type="number" name="threshold" min="0" step="1" value="{{ threshold }}" aria-label="Number of times" required />
                <span>times.</span>
            </div>
            <label><span>Only in this Room <span class="muted">(optional)</span></span>
                <select name="room_id">
                    {{ room_options }}
                </select>
            </label>
            <label class="checkbox-label"><input type="checkbox" name="repeat" value="true" {% if repeat %}checked{% endif %} /> Repeat: it may fire again each time the condition holds</label>
        </fieldset>

        <label>Direction
            <textarea name="narration_prompt" rows="5" required>{{ narration_prompt }}</textarea>
            <span class="form-field-hint">What the narrator is told to write when this Trigger fires.</span>
        </label>

        <p class="form-field-hint">The first matching Trigger in the World’s list fires. Order it in the Triggers section of {{ world_name }}.</p>

        <div class="inline-error-slot" data-error-slot="trigger-form" hidden></div>
        <div class="form-actions"><button type="submit" class="btn-primary">{% if is_edit %}Save{% else %}Create Trigger{% endif %}</button><button type="button" class="btn-cyan" data-close-dialog>Cancel</button></div>
    </form>
</div>
"##
)]
pub struct TriggerFormTemplate {
    pub is_edit: bool,
    pub world_name: String,
    pub form_action: String,
    pub key: String,
    pub name: String,
    pub narration_prompt: String,
    pub no_characters_option: bool,
    pub character_options: SafeHtml,
    pub operator_options: SafeHtml,
    pub threshold: u32,
    pub room_options: SafeHtml,
    pub repeat: bool,
    pub flags: Vec<TriggerFormFlagView>,
}

impl TriggerFormTemplate {
    pub fn from_world_details(
        details: &WorldDetails,
        trigger: Option<&Trigger>,
    ) -> Result<Self, askama::Error> {
        let mut characters: Vec<&CharacterCard> = details.characters.iter().collect();
        characters.sort_by(|left, right| {
            (left.sheet.name.to_lowercase(), &left.id)
                .cmp(&(right.sheet.name.to_lowercase(), &right.id))
        });

        let is_edit = trigger.is_some();
        let selected_character = trigger
            .and_then(|t| t.character_id.as_deref())
            .or_else(|| characters.first().map(|c| c.id.as_str()))
            .unwrap_or("");
        let selected_operator = trigger
            .and_then(|t| t.requirement.as_ref())
            .map(|requirement| requirement.operator)
            .unwrap_or(ComparisonOperator::Eq);
        let threshold = trigger
            .and_then(|t| t.requirement.as_ref())
            .map(|requirement| requirement.threshold)
            .unwrap_or(0);
        let selected_room = trigger.and_then(|t| t.room_id.as_deref());

        let mut flags = Vec::new();
        let mut char_opts = Vec::new();
        let character_missing = !selected_character.is_empty()
            && !characters.iter().any(|c| c.id == selected_character);
        if character_missing {
            char_opts.push(SelectOptionView {
                value: selected_character.to_string(),
                label: format!("{selected_character} — not in this World"),
                selected: true,
                description: None,
            });
            flags.push(TriggerFormFlagView {
                kind_label: "Character",
                missing_key: selected_character.to_string(),
                place_label: "is not in this World",
            });
        }
        for c in &characters {
            char_opts.push(SelectOptionView {
                value: c.id.clone(),
                label: c.sheet.name.clone(),
                selected: c.id == selected_character,
                description: None,
            });
        }

        let operator_opts = [
            (ComparisonOperator::Eq, "Eq", "exactly"),
            (ComparisonOperator::Lt, "Lt", "fewer than"),
            (ComparisonOperator::Gte, "Gte", "at least"),
        ]
        .into_iter()
        .map(|(op, value, label)| SelectOptionView {
            value: value.to_string(),
            label: label.to_string(),
            selected: op == selected_operator,
            description: None,
        })
        .collect();

        let missing_room = selected_room
            .filter(|room_id| details.map.get_room_by_id(room_id).is_none())
            .map(|room_id| {
                flags.push(TriggerFormFlagView {
                    kind_label: "Room",
                    missing_key: room_id.to_string(),
                    place_label: "is not on this World’s map",
                });
                room_id.to_string()
            });

        let groups = details
            .map
            .overworld
            .regions
            .iter()
            .filter(|region| !region.rooms.is_empty())
            .map(|region| RoomOptionGroupView {
                region_name: region.name.clone(),
                rooms: region
                    .rooms
                    .iter()
                    .map(|room| SelectOptionView {
                        value: room.id.clone(),
                        label: room.name.clone(),
                        selected: selected_room == Some(room.id.as_str()),
                        description: None,
                    })
                    .collect(),
            })
            .collect();

        let room_options = SafeHtml::new(
            RoomOptionsTemplate {
                any_selected: selected_room.is_none(),
                missing_room,
                groups,
            }
            .render()?,
        );

        let form_action = match trigger {
            Some(t) => format!("/worlds/{}/triggers/{}", details.world.key, t.key),
            None => format!("/worlds/{}/triggers", details.world.key),
        };

        Ok(Self {
            is_edit,
            world_name: details.world.name.clone(),
            form_action,
            key: trigger.map(|t| t.key.clone()).unwrap_or_default(),
            name: trigger
                .and_then(|t| t.narration.as_ref())
                .map(|narration| narration.name.clone())
                .unwrap_or_default(),
            narration_prompt: trigger
                .and_then(|t| t.narration.as_ref())
                .map(|narration| narration.narration_prompt.clone())
                .unwrap_or_default(),
            no_characters_option: !is_edit && characters.is_empty(),
            character_options: select_options_html(char_opts),
            operator_options: select_options_html(operator_opts),
            threshold,
            room_options,
            repeat: trigger.is_some_and(|t| t.repeat),
            flags,
        })
    }
}
