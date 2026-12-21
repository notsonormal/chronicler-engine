//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::application::generation::gate::Busy;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_message::{LlmMessage, LlmMessagesFilter};
use crate::domain::model::story_window::StoryWindow;
use crate::application::ports::text_checker::CheckResult;
use crate::adapters::driving::http::view_models::{
    LlmMessageRecordView, LlmMessageRowView, OptionsDockViewModel, PendingInputView,
    PreviewIssueView, SafeHtml, SelectOptionView, StoryRowView, VisualSidebarViewModel,
};
use crate::adapters::driving::http::utils::view_models::{markdown_to_html, ImagesShown};

// Edit comes last so Delete and Retrigger, which only the last entry shows, cannot move
// it when a new entry arrives.
#[derive(Template)]
#[template(
    source = r##"{% macro disabled(on) %}{% if on %} disabled{% endif %}{% endmacro %}{% if world_description.is_some() %}<details class="world-description" id="world-description-{{ game_id }}" open data-keep="open"><summary>About this World</summary><div class="world-description-text">{{ world_description.as_ref().unwrap() }}</div></details>{% endif %}{% for entry in entries %}<div class="log-entry {{ entry.log_type }}{% if entry.room_header.is_some() %} location{% endif %}" id="entry-{{ entry.id }}" data-id="{{ entry.id }}" data-raw-text="{{ entry.raw_text | escape }}"><div class="message-header"><div class="message-info">{% if entry.room_header.is_some() %}{% if entry.event_header.is_some() %}<span class="location-header">{{ entry.room_header.as_ref().unwrap() }}</span><span class="header-end"><span class="event-header"><span class="visually-hidden">Event: </span>{{ entry.event_header.as_ref().unwrap() }}</span><span class="location-timestamp">- {{ entry.timestamp }}</span></span>{% else %}<span class="header-end"><span class="location-header">{{ entry.room_header.as_ref().unwrap() }}</span><span class="location-timestamp">- {{ entry.timestamp }}</span></span>{% endif %}{% elif entry.event_header.is_some() %}<span class="header-end"><span class="event-header"><span class="visually-hidden">Event: </span>{{ entry.event_header.as_ref().unwrap() }}</span><span class="event-timestamp">- {{ entry.timestamp }}</span></span>{% else %}<span class="timestamp">{{ entry.timestamp }}</span>{% endif %}</div><div class="message-actions">{% if let Some(controls) = entry.controls %}{% if controls.can_delete %}<button class="action-btn delete-btn" hx-post="/history/delete" hx-vals='{"message": {{ entry.id }}}' hx-swap="none" hx-confirm="Delete this message?" hx-on::after-request="onMessageDeleted(event)" title="Delete" aria-label="Delete"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg></button>{% endif %}{% if controls.can_retrigger %}<button class="action-btn retrigger-btn" hx-post="/retrigger" hx-vals='{"message": {{ entry.id }}}' hx-swap="none" hx-on::before-request="updateToThinking()" hx-on::after-request="endPendingAfterRequest(event)" title="Retrigger Event" aria-label="Retrigger Event"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-zap"/></svg></button>{% endif %}{% endif %}<button class="action-btn edit-btn" id="edit-entry-{{ entry.id }}" onclick="showEditForm({{ entry.id }})" title="Edit" aria-label="Edit"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-pencil"/></svg></button><div class="edit-actions"><button class="save-btn" hx-post="/history/{{ entry.id }}" hx-include="#edit-textarea" hx-swap="none" hx-sync="this:drop" hx-on::after-request="onEditSaved(event)" title="Save" aria-label="Save"><svg class="icon" aria-hidden="true"><use href="#i-check"/></svg></button><button class="cancel-btn" onclick="cancelEdit()" title="Cancel" aria-label="Cancel"><svg class="icon" aria-hidden="true"><use href="#i-x"/></svg></button><div class="inline-error-slot" data-error-slot="edit-{{ entry.id }}" hidden></div></div></div></div><span class="text">{{ entry.text }}</span>{% if let Some(controls) = entry.controls %}{% if controls.shows_control_row %}<div class="swipe-controls">{% if controls.shows_swipe_arrows %}<button class="action-btn swipe-btn" {% if controls.previous_swipe.is_none() || is_busy %}disabled{% else %}hx-post="/message/{{ entry.id }}/swipe/{{ controls.previous_swipe.unwrap() }}" hx-swap="none" hx-on::after-request="onSwipeSwitched(event)"{% endif %} title="Previous swipe" aria-label="Previous swipe"><svg class="icon" aria-hidden="true"><use href="#i-chevron-left"/></svg></button><span class="swipe-counter">{{ entry.active_swipe_index + 1 }} / {{ entry.swipe_count }}</span>{% if controls.next_swipe.is_some() %}<button class="action-btn swipe-btn" hx-post="/message/{{ entry.id }}/swipe/{{ controls.next_swipe.unwrap() }}" hx-swap="none" hx-on::after-request="onSwipeSwitched(event)" title="Next swipe" aria-label="Next swipe"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-chevron-right"/></svg></button>{% elif controls.can_retry %}<button class="action-btn swipe-btn" hx-post="/swipe/new" hx-vals='{"message": {{ entry.id }}}' hx-swap="none" hx-on::before-request="updateToThinking()" hx-on::after-request="endPendingAfterRequest(event)" title="Retry" aria-label="Retry"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-refresh-cw"/></svg></button>{% else %}<button class="action-btn swipe-btn" disabled title="Next swipe" aria-label="Next swipe"><svg class="icon" aria-hidden="true"><use href="#i-chevron-right"/></svg></button>{% endif %}{% endif %}<button type="button" class="action-btn rewrite-btn" onclick="openRewrite({{ entry.id }})" title="Rewrite" aria-label="Rewrite"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-wand-sparkles"/></svg><span class="rewrite-btn-label">Rewrite</span></button>{% if let Some(room_name) = current_room_name %}<button type="button" class="action-btn room-btn" id="room-btn-{{ entry.id }}" hx-get="/fragment/message/{{ entry.id }}/room" hx-target="#edit-dialog-body" hx-swap="innerHTML" title="Change Room: {{ room_name }}" aria-label="Change Room: {{ room_name }}"{{ disabled(is_busy) }}><svg class="icon" aria-hidden="true"><use href="#i-map-pin"/></svg><span class="room-btn-label">{{ room_name }}</span></button>{% endif %}</div>{% endif %}{% endif %}</div>{% endfor %}{% if pending_input.is_some() %}{% let pending = pending_input.as_ref().unwrap() %}<div class="log-entry input" data-pending="input"><div class="message-header"><div class="message-info"><span class="timestamp">{{ pending.timestamp }}</span></div><div class="message-actions"><button class="action-btn edit-btn" title="Edit" aria-label="Edit" disabled><svg class="icon" aria-hidden="true"><use href="#i-pencil"/></svg></button></div></div><span class="text">{{ pending.text }}</span></div>{% endif %}{% if writes_story_memory %}<div class="story-memory-line"><svg class="icon icon-spin" aria-hidden="true"><use href="#i-loader-circle"/></svg> Writing the story memory…</div>{% endif %}"##,
    ext = "html"
)]
pub struct NarrationLogTemplate {
    pub game_id: u64,
    pub world_description: Option<SafeHtml>,
    pub current_room_name: Option<String>,
    pub entries: Vec<StoryRowView>,
    pub is_busy: bool,
    pub writes_story_memory: bool,
    pub pending_input: Option<PendingInputView>,
}

impl NarrationLogTemplate {
    /// The block's id names the Game, so `data-keep="open"` cannot carry a closed
    /// description into a new Game.
    pub fn new(window: &StoryWindow, game_id: GameId, busy: Option<&Busy>) -> Self {
        let mut views: Vec<StoryRowView> = window.entries.iter().map(StoryRowView::from).collect();
        if let Some(last) = views.last_mut() {
            last.controls = window.last_controls.clone();
        }
        Self {
            game_id: game_id.0,
            world_description: window
                .world_description
                .as_deref()
                .map(|description| SafeHtml::new(markdown_to_html(description, ImagesShown::All))),
            current_room_name: window.current_room_name.clone(),
            entries: views,
            is_busy: busy.is_some(),
            writes_story_memory: busy.is_some_and(Busy::writes_story_memory),
            pending_input: busy.and_then(Busy::pending_row).map(PendingInputView::of),
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"<div id="visual-sidebar" class="location-header-bar">{% if vm.room_has_image %}<div class="image-container location-image"><img src="{{ vm.room_src }}" alt="{{ vm.room_alt }}" /></div>{% else %}<div class="image-container no-image"><div class="placeholder">No Room Image</div></div>{% endif %}</div><div class="character-portrait-divider"></div><div class="character-portraits">{% for character in vm.characters %}<div class="image-container character-portrait"><img src="{{ character.image_path }}" alt="{{ character.name }}" /><div class="image-label" aria-hidden="true" title="{{ character.name }}">{{ character.name }}</div></div>{% endfor %}</div>"##,
    ext = "html"
)]
pub struct VisualSidebarTemplate {
    pub vm: VisualSidebarViewModel,
}

impl VisualSidebarTemplate {
    pub fn new(vm: VisualSidebarViewModel) -> Self {
        Self { vm }
    }
}

#[derive(Template)]
#[template(
    source = r##"{% if vm.failure.is_some() %}<div class="options-notice" role="status"><span class="options-notice-line">{{ vm.failure.as_ref().unwrap().reason }}</span><details class="options-notice-details" data-keep="open"><summary>Details</summary><pre>{{ vm.failure.as_ref().unwrap().raw }}</pre></details></div>{% else %}{% if !vm.options.is_empty() %}<div class="options-strip"><div class="options-label"><span>Options — pick one, or type your own</span><form class="options-regen-form" hx-post="/action/check" hx-swap="none" hx-sync="this:drop" hx-on::before-request="updateToThinking()" hx-on::after-request="endPendingAfterRequest(event)"><input type="hidden" name="command" value="/options" /><button type="submit" class="mini-btn" title="New options" aria-label="New options" {% if vm.is_busy %}disabled{% endif %}><svg class="icon" aria-hidden="true"><use href="#i-refresh-cw"/></svg></button></form></div>{% for option in vm.options %}<div class="option-item"><button type="button" class="option-btn" data-raw-text="{{ option.raw_text }}" onclick="useOption(this)" {% if vm.is_busy %}disabled{% endif %}>{{ option.text }}</button><button type="button" class="mini-btn" onclick="editOption(this)" title="Edit before send" aria-label="Edit before send" {% if vm.is_busy %}disabled{% endif %}><svg class="icon" aria-hidden="true"><use href="#i-pencil"/></svg></button></div>{% endfor %}</div>{% endif %}{% endif %}"##,
    ext = "html"
)]
pub struct OptionsDockTemplate {
    pub vm: OptionsDockViewModel,
}

impl OptionsDockTemplate {
    pub fn new(vm: OptionsDockViewModel) -> Self {
        Self { vm }
    }
}

#[derive(Template)]
#[template(
    source = r##"<div class="text-check-preview" role="group" aria-label="Text check suggestions" data-shell-form>
    <div class="preview-header">
        <svg class="icon preview-icon" aria-hidden="true"><use href="#i-spell-check"/></svg>
        <span>Text check suggestions</span>
    </div>
    <p class="preview-note">Suggestions only — nothing changes unless you choose “Send with edits”.</p>
    <div class="preview-original">
        <label>Original</label>
        <span>{{ original }}</span>
    </div>
    <div class="preview-corrected">
        <label>Suggested text (edit freely)</label>
        <textarea name="command" class="preview-edit-textarea" id="corrected-textarea">{{ corrected }}</textarea>
    </div>
    <div class="preview-issues">
        {% for issue in issues %}<span class="issue-tag {{ issue.kind }}">{{ issue.message }}</span>{% endfor %}
    </div>
    {# The corrections are suggestions the player opts into, so Send Original keeps the primary style. #}
    <div class="form-actions">
        <form method="post" hx-post="/action" hx-swap="none" hx-on::before-request="onPreviewBeforeRequest()" hx-on::after-request="onPreviewSendAfterRequest(event)">
            <input type="hidden" name="command" value="{{ original }}" />
            <button type="submit" class="btn-primary btn-original">Send Original</button>
        </form>
        <form method="post" hx-post="/action" hx-swap="none" hx-include="#corrected-textarea" hx-on::before-request="onPreviewBeforeRequest()" hx-on::after-request="onPreviewSendAfterRequest(event)">
            <button type="submit" class="btn-cyan">Send with edits</button>
        </form>
        <button type="button" class="btn-cyan preview-cancel" onclick="closeActionPreview()">Cancel</button>
    </div>
</div>"##,
    ext = "html"
)]
pub struct TextCheckPreviewTemplate {
    pub original: String,
    pub corrected: String,
    pub issues: Vec<PreviewIssueView>,
}

impl TextCheckPreviewTemplate {
    pub fn from_check_result(result: &CheckResult) -> Self {
        Self {
            original: result.original.clone(),
            corrected: result.corrected.clone(),
            issues: PreviewIssueView::from_check_result(result),
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"<div class="llm-messages-toolbar">
    <label class="llm-messages-filter-label" for="llm-messages-game-filter">Game</label>
    <select id="llm-messages-game-filter" class="llm-messages-game-filter" name="llm_game" data-screen-filter>
        {% for option in game_options %}<option value="{{ option.value }}"{% if option.selected %} selected{% endif %}>{{ option.label }}</option>{% endfor %}
    </select>
</div>
<div class="llm-message-list" id="llm-message-list">
{% for msg in messages %}
<div class="llm-message-card" id="llm-msg-{{ msg.id }}">
    <div class="llm-message-header">
        <span class="llm-message-agent">{{ msg.role_name }}</span>
        {% if let Some(call_kind) = msg.call_kind %}<span class="llm-message-kind">{{ call_kind }}</span>{% endif %}
        <span class="llm-message-model">{{ msg.backend_name }} / {{ msg.model_name }}</span>
        <span class="llm-message-time">{{ msg.timestamp }}</span>
        {% if !msg.unprompted_entries.is_empty() %}<span class="llm-message-unprompted">UNPROMPTED: {{ msg.unprompted_entries.len() }}</span>{% endif %}
        {% if msg.error_summary.is_some() %}<span class="llm-message-error">ERROR</span>{% endif %}
        <button type="button" class="btn-cyan llm-message-open" id="llm-msg-open-{{ msg.id }}" hx-get="/fragment/llm-messages/{{ msg.id }}" hx-target="#edit-dialog-body" hx-swap="innerHTML" aria-label="Open the record of {{ msg.role_name }} at {{ msg.timestamp }}">Open</button>
    </div>
    {% if let Some(summary) = msg.error_summary %}
    <div class="llm-message-error-summary">{{ summary }}</div>
    {% endif %}
    {% if !msg.unprompted_entries.is_empty() %}
    <div class="llm-message-unprompted-list">Unprompted: {% for entry in msg.unprompted_entries %}{% if !loop.first %}, {% endif %}<span class="llm-message-unprompted-entry" data-entry-kind="{{ entry.kind }}" data-entry-key="{{ entry.key }}">{{ entry.name }}</span>{% endfor %}</div>
    {% endif %}
</div>
{% endfor %}
{% if messages.is_empty() %}
<div class="llm-message-empty">No LLM messages yet.</div>
{% endif %}
</div>"##,
    ext = "html"
)]
pub struct LlmMessagesTemplate {
    pub game_options: Vec<SelectOptionView>,
    pub messages: Vec<LlmMessageRowView>,
}

impl LlmMessagesTemplate {
    pub fn new(
        messages: &[LlmMessage],
        games: &[(GameId, &str)],
        active_game: Option<GameId>,
        filter: LlmMessagesFilter,
    ) -> Self {
        Self {
            game_options: SelectOptionView::llm_message_games(games, active_game, filter),
            messages: messages.iter().map(LlmMessageRowView::from).collect(),
        }
    }
}

#[derive(Template)]
#[template(
    source = r##"<div class="llm-message-record" data-dialog-form>
    <h2 id="edit-dialog-title">{{ record.role_name }}{% if let Some(call_kind) = record.call_kind %} ({{ call_kind }}){% endif %} · {{ record.timestamp }}</h2>
    <p class="llm-message-record-model">{{ record.backend_name }} / {{ record.model_name }}</p>
    {% if record.error_message.is_some() %}
    <div class="llm-message-failure">
        <span class="llm-message-failure-label">Failure</span>
        <pre class="llm-message-failure-text">{{ record.error_message.as_deref().unwrap_or_default() }}</pre>
    </div>
    {% endif %}
    {% if !record.unprompted_entries.is_empty() %}
    <div class="llm-message-unprompted-detail">
        <span class="llm-message-unprompted">UNPROMPTED: {{ record.unprompted_entries.len() }}</span>
        <ul class="llm-message-unprompted-entries">
            {% for entry in record.unprompted_entries %}
            <li><span class="llm-message-unprompted-kind">{{ entry.kind_label }}</span>: {{ entry.name }} <span class="llm-message-unprompted-key">({{ entry.key }})</span></li>
            {% endfor %}
        </ul>
    </div>
    {% endif %}
    {% if !record.sent_parts.is_empty() || !record.parsed_response.is_empty() %}
    <div class="llm-message-prompts">
        {% for message in record.sent_parts %}
        <details class="llm-message-prompt-details">
            <summary>{{ message.role_label }}</summary>
            <pre class="llm-message-prompt-pre">{{ message.text }}</pre>
        </details>
        {% endfor %}
        {% if !record.parsed_response.is_empty() %}
        <details class="llm-message-prompt-details" open>
            <summary>Response</summary>
            <pre class="llm-message-prompt-pre">{{ record.parsed_response }}</pre>
        </details>
        {% endif %}
    </div>
    {% endif %}
    {% if !record.raw_request_json.is_empty() || !record.raw_response_json.is_empty() %}
    <div class="llm-message-raw">
        {% if !record.raw_request_json.is_empty() %}
        <details>
            <summary>Raw Request JSON</summary>
            <pre>{{ record.raw_request_json }}</pre>
        </details>
        {% endif %}
        {% if !record.raw_response_json.is_empty() %}
        <details>
            <summary>Raw Response JSON</summary>
            <pre>{{ record.raw_response_json }}</pre>
        </details>
        {% endif %}
    </div>
    {% endif %}
    <div class="form-actions">
        <button type="button" class="btn-cyan" data-close-dialog>Close</button>
    </div>
</div>"##,
    ext = "html"
)]
pub struct LlmMessageRecordTemplate {
    pub record: LlmMessageRecordView,
}

impl LlmMessageRecordTemplate {
    pub fn new(message: &LlmMessage) -> Self {
        Self {
            record: LlmMessageRecordView::from(message),
        }
    }
}
