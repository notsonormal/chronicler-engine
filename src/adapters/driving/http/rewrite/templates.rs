//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

use crate::adapters::driving::http::rewrite::word_changes::{DraftChanges, WordChange, WordRun};
use crate::application::games::view_query::RewritePanel;
use crate::domain::model::rewrite::{ChatRequest, Draft};

pub struct DraftArrows {
    pub previous: Option<u64>,
    /// `None` on the last Draft sends `POST /rewrite/new-draft`.
    pub next: Option<u64>,
    pub counter: String,
}

impl DraftArrows {
    fn of(request: &ChatRequest) -> Option<Self> {
        let shown = request.shown?;
        let id_at = |index: usize| request.drafts.get(index).map(|draft| draft.id);
        Some(Self {
            previous: shown.checked_sub(1).and_then(id_at),
            next: id_at(shown + 1),
            counter: format!("{} / {}", shown + 1, request.drafts.len()),
        })
    }
}

pub struct DraftView {
    pub draft: Draft,
    /// Diffed against the shown Draft of the nearest earlier request, or the Message's
    /// own text.
    pub changes: Vec<WordRun>,
}

pub struct RequestView {
    pub text: String,
    pub draft: Option<DraftView>,
    pub arrows: Option<DraftArrows>,
    pub writing: bool,
    pub no_draft: bool,
    /// Only the last request can be asked for another Draft.
    pub try_again: bool,
}

pub struct RewritePanelView {
    pub message: u64,
    pub current_text: String,
    pub requests: Vec<RequestView>,
    pub busy: bool,
}

impl RewritePanelView {
    pub fn new(message: u64, panel: RewritePanel) -> Self {
        let last = panel.chat.requests.len().saturating_sub(1);
        let mut revised = panel.current_text.as_str();
        let requests = panel
            .chat
            .requests
            .iter()
            .enumerate()
            .map(|(index, request)| {
                let is_last = index == last;
                let writing = is_last && panel.writing;
                let no_draft = request.drafts.is_empty() && !writing;
                let draft = request.shown_draft().map(|draft| {
                    let changes = DraftChanges::between(revised, &draft.text);
                    revised = &draft.text;
                    DraftView {
                        draft: draft.clone(),
                        changes,
                    }
                });
                RequestView {
                    text: request.text.clone(),
                    draft,
                    arrows: is_last.then(|| DraftArrows::of(request)).flatten(),
                    writing,
                    no_draft,
                    try_again: no_draft && is_last,
                }
            })
            .collect();
        Self {
            message,
            current_text: panel.current_text,
            requests,
            busy: panel.busy,
        }
    }
}

/// The request field lives in the page, beside the part, because a load of the part
/// would erase what the player types.
#[derive(Template)]
#[template(
    source = r##"{% macro disabled(on) %}{% if on %} disabled{% endif %}{% endmacro %}{% match view %}{% when Some(view) %}<div class="rewrite-body" data-message="{{ view.message }}" data-busy="{{ view.busy }}"><div class="rewrite-current">{{ view.current_text }}</div><ol class="rewrite-chat">{% for request in view.requests %}<li class="rewrite-turn"><div class="rewrite-request">{{ request.text }}</div>{% if let Some(shown) = request.draft %}<div class="rewrite-draft{% if shown.draft.used %} rewrite-used{% endif %}" data-draft="{{ shown.draft.id }}"><div class="rewrite-draft-text">{{ shown.draft.text }}</div><div class="rewrite-changes">{% for run in shown.changes %}{% match run.change %}{% when WordChange::Cut %}<del>{{ run.words }}</del>{% when WordChange::Added %}<ins>{{ run.words }}</ins>{% when WordChange::Kept %}{{ run.words }}{% endmatch %}{{ run.space_after }}{% endfor %}</div><div class="rewrite-draft-controls"><button type="button" class="rewrite-diff-toggle" aria-pressed="false" data-keep="aria-pressed">Show changes</button>{% if let Some(arrows) = request.arrows %}<span class="rewrite-arrows">{% if let Some(previous) = arrows.previous %}<button type="button" class="rewrite-draft-arrow rewrite-draft-prev" hx-post="/rewrite/show" hx-vals='{"message": {{ view.message }}, "draft": {{ previous }}}' hx-swap="none" title="Previous Draft" aria-label="Previous Draft"{{ disabled(view.busy) }}>‹</button>{% endif %}<span class="rewrite-draft-counter">{{ arrows.counter }}</span>{% if let Some(next) = arrows.next %}<button type="button" class="rewrite-draft-arrow rewrite-draft-next" hx-post="/rewrite/show" hx-vals='{"message": {{ view.message }}, "draft": {{ next }}}' hx-swap="none" title="Next Draft" aria-label="Next Draft"{{ disabled(view.busy) }}>›</button>{% else %}<button type="button" class="rewrite-draft-arrow rewrite-draft-new" hx-post="/rewrite/new-draft" hx-vals='{"message": {{ view.message }}}' hx-swap="none" title="Another Draft" aria-label="Another Draft"{{ disabled(view.busy) }}>›</button>{% endif %}</span>{% endif %}{% if shown.draft.used %}<span class="rewrite-used-label">Used</span>{% else %}<button type="button" class="rewrite-use" hx-post="/rewrite/use" hx-vals='{"message": {{ view.message }}, "draft": {{ shown.draft.id }}}' hx-swap="none"{{ disabled(view.busy) }}>Use this</button>{% endif %}</div></div>{% endif %}{% if request.writing %}<div class="rewrite-pending" role="status">Writing a Draft…</div>{% endif %}{% if request.no_draft %}<div class="rewrite-failed">No Draft was written.{% if request.try_again %} <button type="button" class="rewrite-try-again" hx-post="/rewrite/new-draft" hx-vals='{"message": {{ view.message }}}' hx-swap="none"{{ disabled(view.busy) }}>Try again</button>{% endif %}</div>{% endif %}</li>{% endfor %}</ol></div>{% when None %}<div class="rewrite-gone">This Message is no longer in the story.</div>{% endmatch %}"##,
    ext = "html"
)]
pub struct RewritePanelTemplate {
    pub view: Option<RewritePanelView>,
}
