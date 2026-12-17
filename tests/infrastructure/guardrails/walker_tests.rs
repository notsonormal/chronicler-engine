use crate::walkers::{
    check_banned_name_rows, check_call_site_rows, check_each_job_step_reaches_one_role,
    check_job_passes_ids_not_records, check_writer_holds_the_guard_once, BannedName, BannedNameRow,
    CallSiteRow,
};
use crate::{parsed, sweep, ParsedFile, Scope, SourceFile, SweepCheck, SweepRule, WRITER_FILE};

/// Synthetic rule number outside real design rules; cases mirroring a landed rule keep its number.
const FIXTURE_RULE: u8 = 99;

const FIXTURE_REASON: &str = "The fixture reason of the row.";

pub struct WalkerCase<Row> {
    pub row: Row,
    pub files: &'static [(&'static str, &'static str)],
    pub names: &'static [&'static str],
}

fn files_of(fixtures: &[(&str, &str)]) -> Vec<ParsedFile> {
    fixtures
        .iter()
        .map(|(path, content)| parsed(path, content))
        .collect()
}

fn run_cases<Row>(
    label: &str,
    cases: &[WalkerCase<Row>],
    walker: fn(&[&ParsedFile], &[Row]) -> Vec<crate::Violation>,
) {
    for case in cases {
        let files = files_of(case.files);
        let violations = walker(&crate::refs(&files), std::slice::from_ref(&case.row));
        assert_eq!(
            violations.len(),
            case.names.len(),
            "{label} fixture over {} files: {violations:?}",
            case.files.len()
        );
        for name in case.names {
            let flagged: Vec<&crate::Violation> = violations
                .iter()
                .filter(|violation| violation.message.contains(name))
                .collect();
            assert_eq!(
                flagged.len(),
                1,
                "{label} fixture must flag `{name}` once: {violations:?}"
            );
        }
    }
}

pub const BANNED_NAME_CASES: &[WalkerCase<BannedNameRow>] = &[
    WalkerCase {
        row: BannedNameRow {
            rule: 1,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::StaticItem, BannedName::NamePrefix("Atomic")],
        },
        files: &[
            (
                "adapters/driven/storage/core.rs",
                "static GAME_ID: u64 = 0;\n",
            ),
            (
                "adapters/driven/storage/core.rs",
                "pub struct Storage {\n    id: AtomicU64,\n}\n",
            ),
        ],
        names: &["static item `GAME_ID`", "type `AtomicU64`"],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::StaticItem],
        },
        files: &[(
            "adapters/driven/storage/core.rs",
            "static GAME_ID: u64 = 0;\n",
        )],
        names: &["static item `GAME_ID`"],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::NamePrefix("Atomic")],
        },
        files: &[(
            "adapters/driven/storage/core.rs",
            "pub struct Holder {\n    id: AtomicU64,\n}\n",
        )],
        names: &["type `AtomicU64`"],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::NamePrefix("Atomic")],
        },
        files: &[(
            "adapters/driven/storage/core.rs",
            "use std::sync::atomic::AtomicBool;\n",
        )],
        names: &["import `AtomicBool`"],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::NamePrefix("Atomic")],
        },
        files: &[(
            "adapters/driven/storage/core.rs",
            "fn make() -> bool {\n    AtomicBool::new(false).load(SeqCst)\n}\n",
        )],
        names: &["path `AtomicBool`"],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::StaticItem],
        },
        files: &[(
            "adapters/driven/storage/core.rs",
            "pub fn get(game: GameId) -> GameId {\n    game\n}\n",
        )],
        names: &[],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "adapters/driven/storage/",
            banned: &[BannedName::NamePrefix("Atomic")],
        },
        files: &[(
            "adapters/driven/storage/core.rs",
            "pub struct Holder {\n    id: GameId,\n}\n",
        )],
        names: &[],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: 6,
            reason: FIXTURE_REASON,
            scope: "application/generation/gate/",
            banned: &[
                BannedName::NamePrefix("Narrator"),
                BannedName::NameContains("Agent"),
            ],
        },
        files: &[
            (
                "application/generation/gate/game_writer.rs",
                "fn run(narrator: &Narrator) {\n    narrator.narrate(&request);\n}\n",
            ),
            (
                "application/generation/gate/game_writer.rs",
                "use crate::application::agents::runner::AgentRunner;\n",
            ),
            (
                "application/generation/gate/game_writer.rs",
                "fn analyse(hook: Box<dyn AfterNarrationAgent>) {\n    hook.run();\n}\n",
            ),
            (
                "application/generation/gate/game_writer.rs",
                "fn offer(hook: &EndOfJobAgent) {\n    hook.run();\n}\n",
            ),
            (
                "application/generation/gate/game_writer.rs",
                "fn write(&self, text: String) {\n    let kind = MessageKind::Narration;\n}\n",
            ),
        ],
        names: &[
            "type `Narrator`",
            "import `AgentRunner`",
            "trait bound `AfterNarrationAgent`",
            "type `EndOfJobAgent`",
        ],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/generation/",
            banned: &[BannedName::NameContains("Agent")],
        },
        files: &[(
            "application/generation/gate/game_writer.rs",
            "fn draft(&self) -> Draft {\n    let draft = Draft::new();\n    draft\n}\n",
        )],
        names: &[],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/generation/",
            banned: &[BannedName::NamePrefix("AfterNarrationAgent")],
        },
        files: &[(
            "application/generation/gate/game_writer.rs",
            "fn analyse(hook: Box<dyn AfterNarrationAgent>) {\n    hook.run();\n}\n",
        )],
        names: &["trait bound `AfterNarrationAgent`"],
    },
    WalkerCase {
        row: BannedNameRow {
            rule: 22,
            reason: FIXTURE_REASON,
            scope: "domain/model/state/",
            banned: &[BannedName::NamePrefix("CharacterCard")],
        },
        files: &[
            (
                "domain/model/state/scene_state.rs",
                "use crate::domain::model::character::CharacterCard;\npub struct SceneState {\n    pub characters_present: Vec<CharacterCard>,\n}\n",
            ),
            (
                "domain/model/state/swipe_state.rs",
                "pub struct SwipeState {\n    pub characters_present: Vec<String>,\n}\n",
            ),
        ],
        names: &["import `CharacterCard`", "type `CharacterCard`"],
    },
];

pub const CALL_SITE_CASES: &[WalkerCase<CallSiteRow>] = &[
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "",
            callees: &["ActiveGame::get", "ActiveGame::set"],
            allowed: &["application/games/catalogue.rs"],
        },
        files: &[
            (
                "application/games/catalogue.rs",
                "fn move_it(&self, game: GameId) {\n    self.active_game.set(game);\n}\n",
            ),
            (
                "application/pipeline/job.rs",
                "fn read(&self) -> Option<GameId> {\n    self.active_game.get()\n}\n",
            ),
            (
                "application/pipeline/job.rs",
                "fn move_it(&self, game: GameId) {\n    self.active_game.set(game);\n}\n",
            ),
        ],
        names: &["call to `ActiveGame::get`", "call to `ActiveGame::set`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["ActiveGame::get"],
            allowed: &["application/games/catalogue.rs"],
        },
        files: &[(
            "application/pipeline/job.rs",
            "fn run() {\n    let state = ActiveGame::get(&app);\n}\n",
        )],
        names: &["call to `ActiveGame::get`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["ActiveGame::get"],
            allowed: &["application/games/catalogue.rs"],
        },
        files: &[(
            "application/games/catalogue.rs",
            "fn run() {\n    let state = ActiveGame::get(&app);\n}\n",
        )],
        names: &[],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["ActiveGame::get"],
            allowed: &["application/games/"],
        },
        files: &[(
            "application/games/view.rs",
            "fn run() {\n    let state = ActiveGame::get(&app);\n}\n",
        )],
        names: &[],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["ActiveGame::get"],
            allowed: &[],
        },
        files: &[(
            "application/pipeline/job.rs",
            "fn run(active_game: &ActiveGame) {\n    let id = active_game.get();\n}\n",
        )],
        names: &["call to `ActiveGame::get`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["Narrator::narrate"],
            allowed: &[],
        },
        files: &[(
            "application/pipeline/job.rs",
            "fn run(state: &State) {\n    state.narrator.narrate(&request);\n}\n",
        )],
        names: &["call to `Narrator::narrate`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["ActiveGame::get"],
            allowed: &[],
        },
        files: &[(
            "application/pipeline/job.rs",
            "fn run(job: &Job) {\n    let id = job.get();\n}\n",
        )],
        names: &[],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["hold"],
            allowed: &[],
        },
        files: &[(
            "application/generation/gate/game_writer.rs",
            "fn run() {\n    self.entries.hold(game);\n}\n",
        )],
        names: &["call to `hold`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: FIXTURE_RULE,
            reason: FIXTURE_REASON,
            scope: "application/",
            callees: &["hold"],
            allowed: &[],
        },
        files: &[("adapters/driving/http/action.rs", "pub fn run() {}\n")],
        names: &["matches no file under `application/`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: 3,
            reason: FIXTURE_REASON,
            scope: "",
            callees: &["TxToken::new"],
            allowed: &["application/generation/gate/registry.rs", "test_support/"],
        },
        files: &[
            (
                "application/generation/gate/registry.rs",
                "fn save(&self) {\n    let token = TxToken::new();\n}\n",
            ),
            (
                "src/adapters/driven/storage/transaction.rs",
                "fn open(&self) {\n    let token = TxToken::new();\n}\n",
            ),
            (
                "test_support/fixtures.rs",
                "pub fn tx_token() -> TxToken {\n    TxToken::new()\n}\n",
            ),
        ],
        names: &["call to `TxToken::new`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: 13,
            reason: FIXTURE_REASON,
            scope: "",
            callees: &[
                "Narrator::narrate",
                "AgentRunner::after_narration",
                "AgentRunner::end_of_job",
            ],
            allowed: &[
                "application/pipeline/job.rs",
                "application/narration/narrator_tests.rs",
            ],
        },
        files: &[
            (
                "application/pipeline/job.rs",
                "fn narrate_step(&self) {\n    self.narrator.narrate(role);\n    self.agent_runner.after_narration(&input);\n    self.agent_runner.end_of_job(&input);\n}\n",
            ),
            (
                "application/generation/gate/game_writer.rs",
                "fn rogue(&self) {\n    self.narrator.narrate(role);\n}\n",
            ),
            (
                "application/games/catalogue.rs",
                "fn rogue(&self) {\n    self.agent_runner.end_of_job(&input);\n    AgentRunner::after_narration(&runner, &input);\n}\n",
            ),
        ],
        names: &[
            "call to `Narrator::narrate`",
            "call to `AgentRunner::end_of_job`",
            "call to `AgentRunner::after_narration`",
        ],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: 19,
            reason: FIXTURE_REASON,
            scope: "adapters/driving/http/",
            callees: &["GameViewQuery::status"],
            allowed: &[],
        },
        files: &[(
            "adapters/driving/http/layout/handlers/endpoints.rs",
            "fn render(&self) {\n    self.game_view_query.status(id);\n}\n",
        )],
        names: &["call to `GameViewQuery::status`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: 20,
            reason: FIXTURE_REASON,
            scope: "adapters/driving/http/",
            callees: &["GameViewQuery::busy_snapshot"],
            allowed: &["adapters/driving/http/screen/handlers/screen.rs"],
        },
        files: &[
            (
                "adapters/driving/http/screen/handlers/screen.rs",
                "fn ok(&self) {\n    self.game_view_query.busy_snapshot();\n}\n",
            ),
            (
                "adapters/driving/http/screen/handlers/parts.rs",
                "fn bad(&self) {\n    self.game_view_query.busy_snapshot();\n}\n",
            ),
        ],
        names: &["call to `GameViewQuery::busy_snapshot`"],
    },
    WalkerCase {
        row: CallSiteRow {
            rule: 21,
            reason: FIXTURE_REASON,
            scope: "adapters/driving/http/",
            callees: &["GameViewQuery::busy"],
            allowed: &[
                "adapters/driving/http/debug/handlers/debug.rs",
                "adapters/driving/http/games/handlers/games.rs",
            ],
        },
        files: &[
            (
                "adapters/driving/http/debug/handlers/debug.rs",
                "fn ok(&self) {\n    self.game_view_query.busy(id);\n}\n",
            ),
            (
                "adapters/driving/http/app_state.rs",
                "fn bad(&self) {\n    self.game_view_query.busy(id);\n}\n",
            ),
        ],
        names: &["call to `GameViewQuery::busy`"],
    },
];

#[test]
fn banned_name_walker_detects_every_fixture() {
    run_cases("banned-name", BANNED_NAME_CASES, |files, rows| {
        check_banned_name_rows(files, rows)
    });
}

#[test]
fn call_site_walker_detects_every_fixture() {
    run_cases("call-site", CALL_SITE_CASES, |files, rows| {
        check_call_site_rows(files, rows)
    });
}

#[test]
fn check_job_passes_ids_not_records_catches_a_record_field_and_parameter() {
    let job = parsed(
        "application/pipeline/job.rs",
        "pub struct Job {\n    writer: JobWriter,\n    game: GameId,\n    tail: Tail,\n}\n\
         impl Job {\n    fn save_text(&self, order: &GenerationOrder, text: String, state: &SwipeState) {}\n    \
         fn narrate(&self, order: &GenerationOrder, input: Option<&str>) {}\n}\n",
    );
    let found: Vec<(usize, String)> = check_job_passes_ids_not_records(&job)
        .into_iter()
        .map(|violation| (violation.line, violation.message))
        .collect();
    assert_eq!(found.len(), 2, "{found:?}");
    assert_eq!(found[0].0, 4);
    assert!(found[0].1.starts_with("field type `Tail`"), "{found:?}");
    assert_eq!(found[1].0, 7);
    assert!(
        found[1].1.starts_with("parameter type `SwipeState`"),
        "{found:?}"
    );
}

/// The fixtures name model Role calls from rule 13's callees: `narrator.narrate` and
/// `story_memory_writer.run`.
fn job_with(body: &str) -> ParsedFile {
    parsed(
        "application/pipeline/job.rs",
        &format!("impl Job {{\n{body}}}\n"),
    )
}

fn flagged_lines(violations: &[crate::Violation]) -> Vec<usize> {
    violations.iter().map(|violation| violation.line).collect()
}

#[test]
fn check_each_job_step_reaches_one_role_catches_two_roles_in_one_function() {
    let job = job_with(
        "    fn narrate(&self) {\n        self.story_memory_writer.run();\n        \
         self.narrator.narrate();\n    }\n",
    );
    let violations = check_each_job_step_reaches_one_role(&job);
    assert_eq!(flagged_lines(&violations), vec![2], "{violations:?}");
    assert!(
        violations[0]
            .message
            .contains("function `narrate` reaches 2 model Role calls"),
        "{violations:?}"
    );
}

#[test]
fn check_each_job_step_reaches_one_role_follows_the_functions_of_the_file() {
    let job = job_with(
        "    fn narrate(&self) {\n        self.write_entries();\n        \
         self.narrator.narrate();\n    }\n    fn write_entries(&self) {\n        \
         self.run_writer_calls();\n    }\n    fn run_writer_calls(&self) {\n        \
         self.story_memory_writer.run();\n    }\n",
    );
    let violations = check_each_job_step_reaches_one_role(&job);
    assert_eq!(
        flagged_lines(&violations),
        vec![2],
        "only `narrate` reaches both: {violations:?}"
    );
}

#[test]
fn check_each_job_step_reaches_one_role_gives_a_run_step_closure_its_own_limit() {
    let ordering = job_with(
        "    fn generate(&self) {\n        \
         self.run_step(|| self.write_story_memory());\n        \
         self.run_step(|| self.narrate());\n    }\n    \
         fn write_story_memory(&self) {\n        self.story_memory_writer.run();\n    }\n    \
         fn narrate(&self) {\n        self.narrator.narrate();\n    }\n",
    );
    assert!(check_each_job_step_reaches_one_role(&ordering).is_empty());

    let two_in_one_step = job_with(
        "    fn generate(&self) {\n        self.run_step(|| {\n            \
         self.story_memory_writer.run();\n            self.narrator.narrate();\n        });\n    }\n",
    );
    let violations = check_each_job_step_reaches_one_role(&two_in_one_step);
    assert_eq!(
        flagged_lines(&violations),
        vec![3],
        "the report names the closure: {violations:?}"
    );
}

#[test]
fn check_each_job_step_reaches_one_role_counts_a_helper_once_and_ignores_a_closure_parameter() {
    let job = job_with(
        "    fn again(&self) {\n        self.narrator.narrate();\n        self.again();\n    }\n    \
         fn either(&self, flag: bool) {\n        if flag {\n            self.write();\n        } else {\n            \
         self.write();\n        }\n    }\n    fn write(&self) {\n        self.narrator.narrate();\n    }\n    \
         fn run_step(&self, write: impl FnOnce()) {\n        self.narrator.narrate();\n        write();\n    }\n",
    );
    assert!(check_each_job_step_reaches_one_role(&job).is_empty());
}

#[test]
fn check_writer_holds_the_guard_once_catches_a_second_hold() {
    for (body, calls) in [
        ("    self.hold(|entries| write(entries));\n", 1),
        (
            "    self.hold(|entries| check(entries));\n    self.hold(|entries| write(entries));\n",
            2,
        ),
        ("    hold(game);\n    hold(game);\n", 2),
        (
            "    with(|entries| {\n        hold(entries);\n        hold(entries);\n    });\n",
            2,
        ),
    ] {
        let gate = parsed(
            "application/generation/gate/game_writer.rs",
            &format!("fn save(&self) {{\n{body}}}\n\nfn other() {{}}\n"),
        );
        let violations = check_writer_holds_the_guard_once(&gate);
        assert_eq!(violations.len(), usize::from(calls > 1), "{violations:?}");
        if calls > 1 {
            assert!(
                violations[0]
                    .message
                    .contains(&format!("calls `hold` {calls} times"))
            );
        }
    }
}

#[test]
fn the_writer_scope_reaches_a_nested_file_of_the_gate_folder() {
    let twice = "fn save(&self) {\n    self.hold(|a| check(a));\n    self.hold(|a| write(a));\n}\n";
    let source = |path: &str, content: &str| SourceFile {
        path: path.to_string(),
        content: content.to_string(),
    };
    let rule = SweepRule {
        name: "design rule 18: the writer holds the guard once",
        scope: Scope {
            under: &[WRITER_FILE],
            ..Scope::TREE
        },
        check: SweepCheck::Tree(check_writer_holds_the_guard_once),
    };

    let found = sweep(
        vec![
            source(
                "application/generation/gate/game_writer.rs",
                "fn one() {}\n",
            ),
            source("application/generation/gate/game_writer/accept.rs", twice),
            source("application/pipeline/job.rs", twice),
        ],
        &[rule],
    );

    assert_eq!(found.len(), 1, "{found:?}");
    let flagged: Vec<&str> = found[0].1.iter().map(|v| v.file.as_str()).collect();
    assert_eq!(
        flagged,
        ["application/generation/gate/game_writer/accept.rs"],
        "{found:?}"
    );
}

#[test]
fn a_dead_path_names_the_rule_and_the_scope() {
    let row = BannedNameRow {
        rule: FIXTURE_RULE,
        reason: FIXTURE_REASON,
        scope: "nowhere/",
        banned: &[BannedName::StaticItem],
    };
    let files = files_of(&[("application/x.rs", "")]);
    let violations = check_banned_name_rows(&crate::refs(&files), &[row]);
    assert_eq!(violations.len(), 1);
    assert!(
        violations[0].message.contains("rule 99")
            && violations[0].message.contains("nowhere/")
            && violations[0].message.contains("guards nothing"),
        "{:?}",
        violations[0].message
    );
}

#[test]
fn a_violation_names_the_rule_its_item_and_the_reason_of_its_row() {
    let row = BannedNameRow {
        rule: FIXTURE_RULE,
        reason: FIXTURE_REASON,
        scope: "adapters/driven/storage/",
        banned: &[BannedName::StaticItem],
    };
    let files = files_of(&[(
        "adapters/driven/storage/core.rs",
        "static GAME_ID: u64 = 0;\n",
    )]);
    let violations = check_banned_name_rows(&crate::refs(&files), &[row]);
    assert_eq!(violations.len(), 1);
    let message = &violations[0].message;
    assert!(message.contains("design rule 99"), "{message}");
    assert!(message.contains("static item `GAME_ID`"), "{message}");
    assert_eq!(
        message,
        "banned name violation of design rule 99: static item `GAME_ID`, in \
         `adapters/driven/storage/core.rs`. The fixture reason of the row."
    );
}
