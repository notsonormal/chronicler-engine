use crate::walkers::BannedName::{NameContains, NamePrefix, StaticItem};
use crate::walkers::{BannedNameRow, CallSiteRow};

pub const BANNED_NAME_ROWS: &[BannedNameRow] = &[
    BannedNameRow {
        rule: 1,
        reason: "Every read and write names its Game. The active-Game pointer lives in \
                 `ActiveGame`, so a `static` item or an `Atomic*` type in the storage adapter \
                 would be a second hidden Game id.",
        scope: "adapters/driven/storage/",
        banned: &[StaticItem, NamePrefix("Atomic")],
    },
    BannedNameRow {
        rule: 6,
        reason: "The guard never spans a model call. The files of `gate/` hold the guard for one \
                 check and its writes. A narrator or an Agent named in it would call under it.",
        scope: "application/generation/gate/",
        banned: &[NamePrefix("Narrator"), NameContains("Agent")],
    },
    BannedNameRow {
        rule: 22,
        reason: "The Swipe state stores Character ids, never whole `CharacterCard` structs \
                 that go stale when a Character changes. Readers turn ids into cards through \
                 `WorldBundle::view`.",
        scope: "domain/model/state/",
        banned: &[NamePrefix("CharacterCard")],
    },
];

pub const GENERATION_CALLEES: &[&str] = &[
    "Narrator::narrate",
    "AgentRunner::after_narration",
    "AgentRunner::end_of_job",
    "StoryMemoryWriter::run",
];

pub const GENERATION_CALLERS: &[&str] = &[
    "application/pipeline/job.rs",
    "application/narration/narrator_tests.rs",
];

pub const CALL_SITE_ROWS: &[CallSiteRow] = &[
    CallSiteRow {
        rule: 3,
        reason: "Only `GameWriter` writes game records, and `gate/registry.rs` is the one place \
                 that opens a unit with a `TxToken`. The storage tests get their token from \
                 `test_support`, because their crate cannot call a crate-only constructor.",
        scope: "",
        callees: &["TxToken::new"],
        allowed: &["application/generation/gate/registry.rs", "test_support/"],
    },
    CallSiteRow {
        rule: 13,
        reason: "Only `job.rs` calls the narrator, the Agent runner hooks and the \
                 story memory writer. So no second route to a model call grows beside the Job. \
                 The row sees files, and `job.rs` holds only Job code. A method call is matched \
                 through the receiver's name (`narrator`, `agent_runner`, \
                 `story_memory_writer`). `JobDeps` keeps those names.",
        scope: "",
        callees: GENERATION_CALLEES,
        allowed: GENERATION_CALLERS,
    },
    CallSiteRow {
        rule: 19,
        reason: "HTTP handlers read busy state and the active `Game` once per screen load \
                 at `screen.rs`, never `GameViewQuery::status`.",
        scope: "adapters/driving/http/",
        callees: &["GameViewQuery::status"],
        allowed: &[],
    },
    CallSiteRow {
        rule: 20,
        reason: "One screen load snapshots busy holders and the active `Game` once at `screen.rs` \
                 and passes the `ScreenSnapshot` down to every screen part.",
        scope: "adapters/driving/http/",
        callees: &["GameViewQuery::screen_snapshot"],
        allowed: &["adapters/driving/http/screen/handlers/screen.rs"],
    },
    CallSiteRow {
        rule: 21,
        reason: "Screen parts read busy state from the request's `BusySnapshot`, not \
                 from per-part `GameViewQuery::busy` calls; only direct endpoints \
                 outside screen loading may read a single Game's busy entry.",
        scope: "adapters/driving/http/",
        callees: &["GameViewQuery::busy"],
        allowed: &[
            "adapters/driving/http/debug/handlers/debug.rs",
            "adapters/driving/http/games/handlers/games.rs",
        ],
    },
];

pub const JOB_RECORD_RULE: u8 = 7;

pub const JOB_ROLE_RULE: u8 = 8;

/// A closure it takes is a Step of its own for rule 8.
pub const JOB_STEP_RUNNER: &str = "run_step";

pub const WRITER_HOLD_RULE: u8 = 18;

pub const JOB_FILE: &str = "application/pipeline/job.rs";

pub const WRITER_FILE: &str = "application/generation/gate/";

pub const JOB_RECORD_TYPES: &[&str] = &[
    "Game",
    "Message",
    "SwipeState",
    "Tail",
    "DockRecord",
    "WorldBundle",
    "NarrationLoad",
];
