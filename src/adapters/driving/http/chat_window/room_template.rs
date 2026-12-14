//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::application::games::view_query::{RoomPicker, RoomPickerItem};
use crate::domain::model::state::movement::{ROOM_DESCRIPTION_MAX_CHARS, ROOM_NAME_MAX_CHARS};

pub const NEW_ROOM_OPTION_VALUE: &str = "__new__";
const EMPTY_DESCRIPTION_PREVIEW: &str = "No description.";

pub struct RoomOptionView {
    pub id: String,
    pub name: String,
    pub description: String,
    pub selected: bool,
}

impl RoomOptionView {
    fn from_item(item: RoomPickerItem, current_room_id: &str) -> Self {
        let selected = item.id == current_room_id;
        Self {
            id: item.id,
            name: item.name,
            description: item.description,
            selected,
        }
    }
}

// jscpd:ignore-start standard modal form footer matches other edit-dialog templates
#[derive(Template)]
#[template(
    source = r##"<div class="room-dialog-form" data-dialog-form>
    <h2 id="edit-dialog-title">Change Room</h2>
    <form hx-post="/message/{{ message_id }}/room" hx-swap="none" data-room-form data-new-room-value="{{ new_room_value }}" data-empty-description="{{ empty_description }}">
        <div class="form-group">
            <label for="room-select">Room</label>
            <select id="room-select" name="room_id" aria-describedby="room-select-description">
                {% if !map_rooms.is_empty() %}
                <optgroup label="World Rooms">
                    {% for room in map_rooms %}
                    <option value="{{ room.id }}" data-description="{{ room.description }}"{% if room.selected %} selected{% endif %}>{{ room.name }}</option>
                    {% endfor %}
                </optgroup>
                {% endif %}
                {% if !added_rooms.is_empty() %}
                <optgroup label="Added Rooms">
                    {% for room in added_rooms %}
                    <option value="{{ room.id }}" data-description="{{ room.description }}"{% if room.selected %} selected{% endif %}>{{ room.name }}</option>
                    {% endfor %}
                </optgroup>
                {% endif %}
                <option value="{{ new_room_value }}">Create a new Room…</option>
            </select>
            <p class="room-description" id="room-select-description">{{ selected_description }}</p>
        </div>
        <div class="room-new-fields" id="room-new-fields" hidden>
            <div class="form-group">
                <label for="room-new-name">Room name</label>
                <input type="text" id="room-new-name" name="name" maxlength="{{ name_max_chars }}" placeholder="e.g. Downtown Café">
            </div>
            <div class="form-group">
                <label for="room-new-description">Description (optional)</label>
                <textarea id="room-new-description" name="description" rows="3" maxlength="{{ description_max_chars }}" placeholder="Describe the place for the narrator…"></textarea>
            </div>
        </div>
        <div class="inline-error-slot" data-error-slot="room" hidden></div>
        <div class="form-actions">
            <button type="submit" class="btn-primary">Save</button>
            <button type="button" class="btn-cyan" data-close-dialog>Cancel</button>
        </div>
    </form>
</div>"##,
    ext = "html"
)]
// jscpd:ignore-end
pub struct RoomDialogTemplate {
    pub message_id: u64,
    pub map_rooms: Vec<RoomOptionView>,
    pub added_rooms: Vec<RoomOptionView>,
    pub selected_description: String,
    pub new_room_value: &'static str,
    pub empty_description: &'static str,
    pub name_max_chars: usize,
    pub description_max_chars: usize,
}

impl RoomDialogTemplate {
    pub fn from_picker(picker: RoomPicker) -> Self {
        let map_rooms: Vec<RoomOptionView> = picker
            .map_rooms
            .into_iter()
            .map(|item| RoomOptionView::from_item(item, &picker.current_room_id))
            .collect();
        let added_rooms: Vec<RoomOptionView> = picker
            .added_rooms
            .into_iter()
            .map(|item| RoomOptionView::from_item(item, &picker.current_room_id))
            .collect();
        let selected_description = map_rooms
            .iter()
            .chain(added_rooms.iter())
            .find(|room| room.selected)
            .map(|room| room.description.trim())
            .filter(|description| !description.is_empty())
            .unwrap_or(EMPTY_DESCRIPTION_PREVIEW)
            .to_string();
        Self {
            message_id: picker.message_id,
            map_rooms,
            added_rooms,
            selected_description,
            new_room_value: NEW_ROOM_OPTION_VALUE,
            empty_description: EMPTY_DESCRIPTION_PREVIEW,
            name_max_chars: ROOM_NAME_MAX_CHARS,
            description_max_chars: ROOM_DESCRIPTION_MAX_CHARS,
        }
    }
}
