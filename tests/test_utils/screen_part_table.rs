/// `section` is the `data-tab` of the part's section; the header and the failure
/// banner are outside every section, so their `section` is empty. A `closed` part is
/// `hidden` in the shell until a control opens it.
pub struct Part {
    pub selector: &'static str,
    pub name: &'static str,
    pub section: &'static str,
    pub closed: bool,
}

impl Part {
    pub fn starts_visible(&self) -> bool {
        !self.closed && (self.section.is_empty() || self.section == "game")
    }
}

pub const PARTS: [Part; 16] = [
    Part {
        selector: "#header",
        name: "header",
        section: "",
        closed: false,
    },
    Part {
        selector: "#failure-banner-degraded",
        name: "failure-banner",
        section: "",
        closed: false,
    },
    Part {
        selector: "#story-log",
        name: "story-log",
        section: "game",
        closed: false,
    },
    Part {
        selector: ".visual-sidebar",
        name: "visual-sidebar",
        section: "game",
        closed: false,
    },
    Part {
        selector: ".rewrite-part",
        name: "rewrite-panel",
        section: "game",
        closed: true,
    },
    Part {
        selector: "#options-dock",
        name: "options-dock",
        section: "game",
        closed: false,
    },
    Part {
        selector: "#more-actions-control",
        name: "more-actions-control",
        section: "game",
        closed: false,
    },
    Part {
        selector: "#autoplay-start-control",
        name: "autoplay-start-control",
        section: "game",
        closed: false,
    },
    Part {
        selector: "#send-control",
        name: "send-control",
        section: "game",
        closed: false,
    },
    Part {
        selector: "#autoplay-controls",
        name: "autoplay-controls",
        section: "game",
        closed: false,
    },
    Part {
        selector: "#status-display",
        name: "status-display",
        section: "game",
        closed: false,
    },
    Part {
        selector: ".settings-panel",
        name: "settings",
        section: "settings",
        closed: false,
    },
    Part {
        selector: ".prompt-presets-panel",
        name: "prompt-presets",
        section: "prompt-presets",
        closed: false,
    },
    Part {
        selector: ".worlds-panel",
        name: "worlds",
        section: "worlds",
        closed: false,
    },
    Part {
        selector: ".games-panel",
        name: "games",
        section: "games",
        closed: false,
    },
    Part {
        selector: ".llm-messages-panel",
        name: "llm-messages",
        section: "llm-messages",
        closed: false,
    },
];
