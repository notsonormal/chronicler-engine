use crate::walkers::BannedName::{NameContains, NamePrefix, StaticItem};
use crate::walkers::{BannedNameRow, CallCountRow, CallSiteRow, TypeCheckPosition, TypeCheckRow};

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

pub const JOB_RECORD_TYPES: &[&str] = &[
    "Game",
    "Message",
    "SwipeState",
    "Tail",
    "DockRecord",
    "WorldBundle",
    "NarrationLoad",
];

pub const TYPE_CHECK_ROWS: &[TypeCheckRow] = &[TypeCheckRow {
    rule: 7,
    reason: "Between steps, pass ids. A record that a step loads can go stale in \
                 another step's hands, so `job.rs` holds no record field and takes no record \
                 parameter.",
    scope: "application/pipeline/job.rs",
    banned_types: JOB_RECORD_TYPES,
    position: TypeCheckPosition::FieldsAndParameters,
}];

pub const CALL_COUNT_ROWS: &[CallCountRow] = &[CallCountRow {
    rule: 18,
    reason: "Each writer takes the guard once, so a check and its writes are one \
                 critical section. A second lock, a weak-ordering atomic in the write path, or \
                 a background Agent save that checks \"this Swipe is still active\" outside \
                 `hold` earns a `loom` model test.",
    scope: "application/generation/gate.rs",
    file: None,
    callee: "hold",
    max_calls: 1,
}];
