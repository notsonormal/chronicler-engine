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
        reason: "The guard never spans a model call. `gate.rs` holds the guard for one \
                 check and its writes. A narrator or an Agent named in it would call under it.",
        scope: "application/generation/gate.rs",
        banned: &[NamePrefix("Narrator"), NameContains("Agent")],
    },
];

pub const GENERATION_CALLEES: &[&str] = &[
    "Narrator::narrate",
    "AgentRunner::after_narration",
    "AgentRunner::end_of_job",
    "StoryMemoryWriter::run",
];

// `narrator_tests.rs` tests the `Narrator` through its own entry point.
pub const GENERATION_CALLERS: &[&str] = &[
    "application/pipeline/job.rs",
    "application/narration/narrator_tests.rs",
];

pub const CALL_SITE_ROWS: &[CallSiteRow] = &[
    CallSiteRow {
        rule: 3,
        reason: "Only `GameWriter` writes game records, and `gate.rs` is the one place \
                 that opens a unit with a `TxToken`. The storage tests get their token from \
                 `test_support`, because their crate cannot call a crate-only constructor.",
        scope: "",
        callees: &["TxToken::new"],
        allowed: &["application/generation/gate.rs", "test_support/"],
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
];

/// The design-rule number of `check_job_passes_ids_not_records`.
pub const JOB_RECORD_RULE: u8 = 7;

/// The design-rule number of `check_writer_holds_the_guard_once`.
pub const WRITER_HOLD_RULE: u8 = 18;

/// The scope of design rule 7, relative to `src/`.
pub const JOB_FILE: &str = "application/pipeline/job.rs";

/// The scope of design rule 18, relative to `src/`.
pub const WRITER_FILE: &str = "application/generation/gate.rs";

/// A Job step loads these by id, so `job.rs` holds none of them.
pub const JOB_RECORD_TYPES: &[&str] = &[
    "Game",
    "Message",
    "SwipeState",
    "Tail",
    "DockRecord",
    "WorldBundle",
    "NarrationLoad",
];
