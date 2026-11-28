//! [DOC: docs/diataxis/reference/storage.md]
//! Storage-layer plumbing utilities (datetime parsing, schema migrations).

use rusqlite::Connection;

use crate::error::{DatabaseContext, EngineError};

pub(crate) fn parse_datetime(
    rfc3339: &str,
    field: &str,
) -> Result<chrono::DateTime<chrono::Utc>, EngineError> {
    chrono::DateTime::parse_from_rfc3339(rfc3339)
        .map_err(|e| EngineError::Parse(format!("Invalid {field}: {e}")))
        .map(|dt| dt.with_timezone(&chrono::Utc))
}

/// One schema step. A database whose `user_version` is below `version` runs it, and
/// the runner then sets `user_version` to `version_after`.
struct MigrationStep {
    version: i32,
    version_after: i32,
    apply: fn(&Connection) -> Result<(), EngineError>,
}

impl MigrationStep {
    const fn at(version: i32, apply: fn(&Connection) -> Result<(), EngineError>) -> Self {
        Self {
            version,
            version_after: version,
            apply,
        }
    }
}

/// A new migration is one step function at the end of this file and one entry at the end
/// of this list, at the next version. Keep the step functions in version order:
/// `scripts/tests/test_trial.py` reads the SQL literals of this file in source order.
const MIGRATION_STEPS: &[MigrationStep] = &[
    MigrationStep::at(9, create_game_story_and_preset_tables),
    // Step 10 has always written user_version 11, so a database that ran it reports 11.
    MigrationStep {
        version: 10,
        version_after: 11,
        apply: create_world_persona_character_and_settings_tables,
    },
    MigrationStep::at(12, backfill_game_world_key),
    MigrationStep::at(13, add_game_persona_and_drop_world_player_key),
    MigrationStep::at(14, drop_world_starting_room),
    MigrationStep::at(15, add_swipe_replay),
    MigrationStep::at(16, add_settings_impersonate_preset),
    MigrationStep::at(17, drop_message_sender),
    MigrationStep::at(18, add_settings_narrative_posture),
    MigrationStep::at(
        19,
        move_posture_to_world_and_game_and_presets_to_mode_registry,
    ),
    MigrationStep::at(
        20,
        add_preset_allowed_modes_and_turn_mode_registry_into_list,
    ),
    MigrationStep::at(21, drop_game_posture_copies),
    MigrationStep::at(22, split_swipe_replay_into_columns),
    MigrationStep::at(23, restore_game_posture_copies),
    MigrationStep::at(24, add_options_autogeneration),
    MigrationStep::at(25, add_game_display_name),
    MigrationStep::at(26, split_swipe_steering_instruction),
    MigrationStep::at(27, add_message_kind_swipe_state_and_game_docks),
    MigrationStep::at(28, rebuild_story_tables_without_snapshots),
    MigrationStep::at(29, drop_swipe_room_report),
    MigrationStep::at(30, erase_games_for_event_record_change),
    MigrationStep::at(31, rename_available_npc_ids_in_presets),
    MigrationStep::at(32, rename_latest_narration_in_presets),
    MigrationStep::at(33, move_response_length_into_system_preset),
    MigrationStep::at(34, add_preset_parameters_and_option_count),
    MigrationStep::at(35, create_memory_entries),
];

// A gap or a repeat in the versions would make a database skip a step or run it twice.
const _: () = {
    let mut index = 0;
    while index < MIGRATION_STEPS.len() {
        let step = &MIGRATION_STEPS[index];
        assert!(
            step.version <= step.version_after,
            "a step must not set user_version below its own version"
        );
        if index > 0 {
            assert!(
                step.version == MIGRATION_STEPS[index - 1].version_after + 1,
                "each step must follow the version the step before it sets"
            );
        }
        index += 1;
    }
};

const LATEST_VERSION: i32 = MIGRATION_STEPS[MIGRATION_STEPS.len() - 1].version_after;

pub(crate) fn run_migrations(conn: &Connection) -> Result<(), EngineError> {
    migrate_up_to(conn, LATEST_VERSION)
}

/// Runs the steps after the database's version, up to and including `up_to`. A
/// test stops before a later step that erases the rows an earlier step wrote.
pub(crate) fn migrate_up_to(conn: &Connection, up_to: i32) -> Result<(), EngineError> {
    let version: i32 = conn
        .query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap_or(0);

    // Batched to avoid one fsync per statement under default `synchronous=FULL`;
    // the single commit is still fsynced, so durability is unchanged.
    let tx = conn
        .unchecked_transaction()
        .db_context("Failed to begin migration")?;

    for due_step in MIGRATION_STEPS
        .iter()
        .filter(|due_step| version < due_step.version && due_step.version <= up_to)
    {
        (due_step.apply)(&tx)?;
        tx.pragma_update(None, "user_version", due_step.version_after)
            .db_context("Failed to set user_version")?;
    }

    tx.commit().db_context("Failed to commit migrations")?;

    Ok(())
}

fn exec(conn: &Connection, sql: &str) -> Result<(), EngineError> {
    conn.execute(sql, []).db_context("Migration failed")?;
    Ok(())
}

fn column_exists(conn: &Connection, table: &str, col: &str) -> bool {
    conn.query_row(
        "SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?",
        [table, col],
        |r| r.get::<_, i64>(0),
    )
    .unwrap_or(0)
        > 0
}

fn games_with_unknown_world(conn: &Connection) -> Result<Vec<String>, EngineError> {
    let mut stmt = conn
        .prepare(
            "SELECT name FROM games \
             WHERE world_key NOT IN (SELECT key FROM worlds)",
        )
        .db_context("Migration failed")?;
    let rows = stmt
        .query_map([], |row| row.get::<_, String>(0))
        .db_context("Migration failed")?;
    rows.collect::<Result<Vec<_>, _>>()
        .db_context("Migration failed")
}

fn warn_games_with_unknown_world(
    conn: &Connection,
    step_version: i32,
    outcome: &str,
) -> Result<(), EngineError> {
    for key in games_with_unknown_world(conn)? {
        tracing::warn!(
            "migration v{step_version}: game '{key}' references world_key with no matching world row; {outcome}"
        );
    }
    Ok(())
}

fn create_game_story_and_preset_tables(conn: &Connection) -> Result<(), EngineError> {
    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS games (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                world_name TEXT NOT NULL DEFAULT 'default',
                world_key TEXT NOT NULL DEFAULT 'default',
                name TEXT NOT NULL DEFAULT 'Unnamed',
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL
            )",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS game_state_snapshots (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                game_id INTEGER NOT NULL DEFAULT 1 REFERENCES games(id) ON DELETE CASCADE,
                movement TEXT NOT NULL,
                narrative TEXT NOT NULL,
                scene TEXT NOT NULL,
                npc_encounter_log TEXT NOT NULL,
                created_at TEXT NOT NULL
            )",
    )?;

    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_snapshots_game_latest ON game_state_snapshots(game_id, created_at DESC)",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS messages (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                game_id INTEGER NOT NULL DEFAULT 1 REFERENCES games(id) ON DELETE CASCADE,
                sender TEXT,
                message_type TEXT NOT NULL,
                timestamp TEXT NOT NULL,
                active_swipe_index INTEGER NOT NULL DEFAULT 0,
                is_deleted INTEGER NOT NULL DEFAULT 0
            )",
    )?;

    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_messages_game_id ON messages(game_id, id)",
    )?;

    // `snapshot_id` is deliberately not a FOREIGN KEY: a cascade would delete
    // a swipe whenever its snapshot is deleted.
    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS message_swipes (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
                swipe_index INTEGER NOT NULL,
                text TEXT NOT NULL,
                snapshot_id INTEGER,
                location_header TEXT,
                event_header TEXT,
                UNIQUE(message_id, swipe_index)
            )",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS llm_messages (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                agent_name TEXT NOT NULL,
                backend_name TEXT NOT NULL,
                model_name TEXT NOT NULL,
                system_prompt TEXT NOT NULL,
                user_prompt TEXT NOT NULL,
                raw_request_json TEXT NOT NULL,
                raw_response_json TEXT NOT NULL,
                parsed_response TEXT NOT NULL,
                error_message TEXT,
                created_at TEXT NOT NULL
            )",
    )?;

    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_llm_messages_created_at ON llm_messages(created_at DESC)",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS prompt_presets (
                id TEXT PRIMARY KEY,
                name TEXT NOT NULL,
                preset_type TEXT NOT NULL,
                role TEXT,
                instructions TEXT,
                writing_style TEXT,
                output_format TEXT,
                is_default INTEGER NOT NULL DEFAULT 0,
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL
            )",
    )?;

    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_prompt_presets_type ON prompt_presets(preset_type)",
    )?;

    Ok(())
}

fn create_world_persona_character_and_settings_tables(
    conn: &Connection,
) -> Result<(), EngineError> {
    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS worlds (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                key TEXT NOT NULL UNIQUE,      -- original string ID (e.g. 'redmist_estate')
                name TEXT NOT NULL,
                description TEXT NOT NULL DEFAULT '',
                global_rules TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<String>
                scenarios TEXT NOT NULL DEFAULT '[]',     -- JSON: Vec<StartingScenario>
                default_scenario_id TEXT,
                default_room_image TEXT,
                player_key TEXT NOT NULL DEFAULT '',
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL
            )",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS maps (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                world_id INTEGER NOT NULL REFERENCES worlds(id) ON DELETE CASCADE,
                map_data TEXT NOT NULL,         -- JSON: full serialized MapDef
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL
            )",
    )?;
    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_maps_world ON maps(world_id)",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS personas (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                key TEXT NOT NULL UNIQUE,      -- filename stem (e.g. 'julian')
                name TEXT NOT NULL,
                description TEXT NOT NULL DEFAULT '',
                personality TEXT NOT NULL DEFAULT '',
                scenario TEXT NOT NULL DEFAULT '',
                example_dialogue TEXT NOT NULL DEFAULT '',
                summary TEXT,
                profile_image TEXT,
                headshot_image TEXT,
                inventory TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<String>
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL
            )",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS characters (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                key TEXT NOT NULL,             -- from CharacterCard.id (e.g. 'elena_voss')
                world_id INTEGER NOT NULL REFERENCES worlds(id) ON DELETE CASCADE,
                name TEXT NOT NULL,
                description TEXT NOT NULL DEFAULT '',
                personality TEXT NOT NULL DEFAULT '',
                scenario TEXT NOT NULL DEFAULT '',
                example_dialogue TEXT NOT NULL DEFAULT '',
                summary TEXT,
                profile_image TEXT,
                headshot_image TEXT,
                inventory TEXT NOT NULL DEFAULT '[]',     -- JSON: Vec<String>
                triggers TEXT NOT NULL DEFAULT '[]',      -- JSON: Vec<Trigger>
                relationships TEXT NOT NULL DEFAULT '[]', -- JSON: Vec<Relationship>
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL,
                UNIQUE(key, world_id)
            )",
    )?;
    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_characters_world ON characters(world_id)",
    )?;

    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS settings (
                id INTEGER PRIMARY KEY CHECK (id = 1),  -- singleton row
                connections TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<Connection>
                narration_connection_id TEXT NOT NULL DEFAULT 'openrouter-gpt-4o-mini',
                quantifier_connection_id TEXT NOT NULL DEFAULT 'openrouter-gpt-4o-mini',
                response_length TEXT NOT NULL DEFAULT '',
                text_check TEXT NOT NULL DEFAULT '{}',    -- JSON: TextCheckSettings
                agents TEXT NOT NULL DEFAULT '[]',        -- JSON: Vec<AgentConfig>
                active_system_prompt_preset_id TEXT NOT NULL DEFAULT 'system_default',
                active_quantifier_prompt_preset_id TEXT NOT NULL DEFAULT 'quantifier_default',
                created_at TEXT NOT NULL,
                updated_at TEXT NOT NULL
            )",
    )?;

    Ok(())
}

fn backfill_game_world_key(conn: &Connection) -> Result<(), EngineError> {
    if !column_exists(conn, "games", "world_key") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN world_key TEXT NOT NULL DEFAULT ''",
        )?;
    }
    exec(
        conn,
        "UPDATE games SET world_key = COALESCE(
            (SELECT key FROM worlds WHERE worlds.name = games.world_name),
            'redmist_estate'
        ) WHERE world_key = ''",
    )?;

    Ok(())
}

fn add_game_persona_and_drop_world_player_key(conn: &Connection) -> Result<(), EngineError> {
    exec(
        conn,
        "ALTER TABLE games ADD COLUMN persona_key TEXT NOT NULL DEFAULT ''",
    )?;
    exec(
        conn,
        "ALTER TABLE games ADD COLUMN persona_name TEXT NOT NULL DEFAULT ''",
    )?;
    exec(conn, "ALTER TABLE worlds DROP COLUMN player_key")?;

    Ok(())
}

fn drop_world_starting_room(conn: &Connection) -> Result<(), EngineError> {
    if column_exists(conn, "worlds", "starting_room_id") {
        exec(conn, "ALTER TABLE worlds DROP COLUMN starting_room_id")?;
    }

    Ok(())
}

fn add_swipe_replay(conn: &Connection) -> Result<(), EngineError> {
    if !column_exists(conn, "message_swipes", "replay") {
        exec(conn, "ALTER TABLE message_swipes ADD COLUMN replay TEXT")?;
    }

    Ok(())
}

fn add_settings_impersonate_preset(conn: &Connection) -> Result<(), EngineError> {
    if !column_exists(conn, "settings", "active_impersonate_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN active_impersonate_prompt_preset_id \
                 TEXT NOT NULL DEFAULT 'impersonate_default'",
        )?;
    }

    Ok(())
}

fn drop_message_sender(conn: &Connection) -> Result<(), EngineError> {
    if column_exists(conn, "messages", "sender") {
        exec(conn, "ALTER TABLE messages DROP COLUMN sender")?;
    }

    Ok(())
}

fn add_settings_narrative_posture(conn: &Connection) -> Result<(), EngineError> {
    if !column_exists(conn, "settings", "narrative_perspective") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN narrative_perspective \
                 TEXT NOT NULL DEFAULT 'third'",
        )?;
    }
    if !column_exists(conn, "settings", "narrative_tense") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN narrative_tense \
                 TEXT NOT NULL DEFAULT 'past'",
        )?;
    }

    Ok(())
}

fn move_posture_to_world_and_game_and_presets_to_mode_registry(
    conn: &Connection,
) -> Result<(), EngineError> {
    if !column_exists(conn, "worlds", "narrator_mode") {
        exec(
            conn,
            "ALTER TABLE worlds ADD COLUMN narrator_mode TEXT NOT NULL DEFAULT 'novel'",
        )?;
    }
    if !column_exists(conn, "worlds", "narrative_perspective") {
        exec(
            conn,
            "ALTER TABLE worlds ADD COLUMN narrative_perspective TEXT NOT NULL DEFAULT 'third'",
        )?;
    }
    if !column_exists(conn, "worlds", "narrative_tense") {
        exec(
            conn,
            "ALTER TABLE worlds ADD COLUMN narrative_tense TEXT NOT NULL DEFAULT 'past'",
        )?;
    }

    if !column_exists(conn, "games", "narrator_mode") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN narrator_mode TEXT NOT NULL DEFAULT 'novel'",
        )?;
    }
    if !column_exists(conn, "games", "narrative_perspective") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN narrative_perspective TEXT NOT NULL DEFAULT 'third'",
        )?;
    }
    if !column_exists(conn, "games", "narrative_tense") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN narrative_tense TEXT NOT NULL DEFAULT 'past'",
        )?;
    }
    if !column_exists(conn, "games", "active_system_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN active_system_prompt_preset_id \
                 TEXT NOT NULL DEFAULT 'system_default'",
        )?;
    }
    if !column_exists(conn, "games", "active_quantifier_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN active_quantifier_prompt_preset_id \
                 TEXT NOT NULL DEFAULT 'quantifier_default'",
        )?;
    }
    if !column_exists(conn, "games", "active_impersonate_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN active_impersonate_prompt_preset_id \
                 TEXT NOT NULL DEFAULT 'impersonate_default'",
        )?;
    }

    // COALESCE keeps the migration alive for a game whose world_key has
    // no matching world row: the subquery would otherwise produce NULL and
    // fail the NOT NULL constraint, aborting startup.
    exec(
        conn,
        "UPDATE games SET \
               narrator_mode = COALESCE((SELECT narrator_mode FROM worlds WHERE worlds.key = games.world_key), 'novel'), \
               narrative_perspective = COALESCE((SELECT narrative_perspective FROM worlds WHERE worlds.key = games.world_key), 'third'), \
               narrative_tense = COALESCE((SELECT narrative_tense FROM worlds WHERE worlds.key = games.world_key), 'past')",
    )?;

    warn_games_with_unknown_world(conn, 19, "posture defaulted to novel/third/past")?;

    if !column_exists(conn, "settings", "mode_preset_registry") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN mode_preset_registry TEXT NOT NULL DEFAULT '{}'",
        )?;
        exec(
            conn,
            "UPDATE settings SET mode_preset_registry = '{\"novel\":{\"system_prompt_preset_id\":\"system_default\",\"quantifier_prompt_preset_id\":\"quantifier_default\",\"impersonate_prompt_preset_id\":\"impersonate_default\"},\"interactive_fiction\":{\"system_prompt_preset_id\":\"system_if_default\",\"quantifier_prompt_preset_id\":\"quantifier_default\",\"impersonate_prompt_preset_id\":\"impersonate_default\"}}' \
               WHERE mode_preset_registry = '{}'",
        )?;
        exec(
            conn,
            "UPDATE settings SET mode_preset_registry = json_set(mode_preset_registry, '$.novel.system_prompt_preset_id', active_system_prompt_preset_id) \
               WHERE active_system_prompt_preset_id IS NOT NULL",
        )?;
        exec(
            conn,
            "UPDATE settings SET mode_preset_registry = json_set(mode_preset_registry, '$.novel.quantifier_prompt_preset_id', active_quantifier_prompt_preset_id) \
               WHERE active_quantifier_prompt_preset_id IS NOT NULL",
        )?;
        exec(
            conn,
            "UPDATE settings SET mode_preset_registry = json_set(mode_preset_registry, '$.novel.impersonate_prompt_preset_id', active_impersonate_prompt_preset_id) \
               WHERE active_impersonate_prompt_preset_id IS NOT NULL",
        )?;
        exec(
            conn,
            "UPDATE settings SET mode_preset_registry = json_set(mode_preset_registry, '$.interactive_fiction.quantifier_prompt_preset_id', mode_preset_registry->'$.novel.quantifier_prompt_preset_id')",
        )?;
        exec(
            conn,
            "UPDATE settings SET mode_preset_registry = json_set(mode_preset_registry, '$.interactive_fiction.impersonate_prompt_preset_id', mode_preset_registry->'$.novel.impersonate_prompt_preset_id')",
        )?;
    }

    if column_exists(conn, "settings", "narrative_perspective") {
        exec(
            conn,
            "ALTER TABLE settings DROP COLUMN narrative_perspective",
        )?;
    }
    if column_exists(conn, "settings", "narrative_tense") {
        exec(conn, "ALTER TABLE settings DROP COLUMN narrative_tense")?;
    }
    if column_exists(conn, "settings", "active_system_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE settings DROP COLUMN active_system_prompt_preset_id",
        )?;
    }
    if column_exists(conn, "settings", "active_quantifier_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE settings DROP COLUMN active_quantifier_prompt_preset_id",
        )?;
    }
    if column_exists(conn, "settings", "active_impersonate_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE settings DROP COLUMN active_impersonate_prompt_preset_id",
        )?;
    }

    Ok(())
}

fn add_preset_allowed_modes_and_turn_mode_registry_into_list(
    conn: &Connection,
) -> Result<(), EngineError> {
    if !column_exists(conn, "prompt_presets", "allowed_modes") {
        exec(
            conn,
            "ALTER TABLE prompt_presets ADD COLUMN allowed_modes \
                 TEXT NOT NULL DEFAULT '[\"novel\",\"interactive_fiction\"]'",
        )?;
    }
    exec(
        conn,
        "UPDATE prompt_presets SET allowed_modes = '[\"novel\"]' \
             WHERE id = 'system_default'",
    )?;

    // The RHS is evaluated against the pre-update column value (SQLite
    // semantics). The json_type guard keeps a partially applied block safe
    // to re-run.
    exec(
        conn,
        "UPDATE settings SET mode_preset_registry = json_array( \
               json_object('mode', 'novel', \
                 'system_prompt_preset_id', json_extract(mode_preset_registry, '$.novel.system_prompt_preset_id'), \
                 'quantifier_prompt_preset_id', json_extract(mode_preset_registry, '$.novel.quantifier_prompt_preset_id'), \
                 'impersonate_prompt_preset_id', json_extract(mode_preset_registry, '$.novel.impersonate_prompt_preset_id')), \
               json_object('mode', 'interactive_fiction', \
                 'system_prompt_preset_id', json_extract(mode_preset_registry, '$.interactive_fiction.system_prompt_preset_id'), \
                 'quantifier_prompt_preset_id', json_extract(mode_preset_registry, '$.interactive_fiction.quantifier_prompt_preset_id'), \
                 'impersonate_prompt_preset_id', json_extract(mode_preset_registry, '$.interactive_fiction.impersonate_prompt_preset_id'))) \
             WHERE json_type(mode_preset_registry) = 'object'",
    )?;

    Ok(())
}

fn drop_game_posture_copies(conn: &Connection) -> Result<(), EngineError> {
    // The prompt assembler stamps world posture as the sole owner; nothing
    // reads the per-game copies.
    if column_exists(conn, "games", "narrative_perspective") {
        exec(conn, "ALTER TABLE games DROP COLUMN narrative_perspective")?;
    }
    if column_exists(conn, "games", "narrative_tense") {
        exec(conn, "ALTER TABLE games DROP COLUMN narrative_tense")?;
    }

    Ok(())
}

fn split_swipe_replay_into_columns(conn: &Connection) -> Result<(), EngineError> {
    // A corrupt v15 replay blob degraded the generation to a plain Retry at parse
    // time, so the backfill skips non-JSON values. Producers never set
    // impersonate_direction and guide together; the impersonate direction wins.
    if !column_exists(conn, "message_swipes", "impersonated") {
        exec(
            conn,
            "ALTER TABLE message_swipes ADD COLUMN impersonated INTEGER NOT NULL DEFAULT 0",
        )?;
    }
    if !column_exists(conn, "message_swipes", "steering_instruction") {
        exec(
            conn,
            "ALTER TABLE message_swipes ADD COLUMN steering_instruction TEXT",
        )?;
    }
    if column_exists(conn, "message_swipes", "replay") {
        exec(
            conn,
            "UPDATE message_swipes \
                 SET impersonated = COALESCE(json_extract(replay, '$.impersonate'), 0), \
                     steering_instruction = COALESCE(json_extract(replay, '$.impersonate_direction'), json_extract(replay, '$.guide')) \
                 WHERE replay IS NOT NULL AND json_valid(replay)",
        )?;
        exec(conn, "ALTER TABLE message_swipes DROP COLUMN replay")?;
    }

    Ok(())
}

fn restore_game_posture_copies(conn: &Connection) -> Result<(), EngineError> {
    // Step 21 dropped these columns as write-only. The narration path reads
    // posture from the game again, so the copies are live data.
    // jscpd:ignore-start the same two columns as step 19, which step 21 dropped
    if !column_exists(conn, "games", "narrative_perspective") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN narrative_perspective TEXT NOT NULL DEFAULT 'third'",
        )?;
    }
    if !column_exists(conn, "games", "narrative_tense") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN narrative_tense TEXT NOT NULL DEFAULT 'past'",
        )?;
    }
    // jscpd:ignore-end

    exec(
        conn,
        "UPDATE games SET \
               narrative_perspective = COALESCE((SELECT narrative_perspective FROM worlds WHERE worlds.key = games.world_key), 'third'), \
               narrative_tense = COALESCE((SELECT narrative_tense FROM worlds WHERE worlds.key = games.world_key), 'past')",
    )?;

    warn_games_with_unknown_world(conn, 23, "posture defaulted to third/past")?;

    Ok(())
}

fn add_options_autogeneration(conn: &Connection) -> Result<(), EngineError> {
    // The options preset id is mode-agnostic; games inherit a copy from settings at creation.
    if !column_exists(conn, "worlds", "options_always_on") {
        exec(
            conn,
            "ALTER TABLE worlds ADD COLUMN options_always_on INTEGER NOT NULL DEFAULT 0",
        )?;
    }
    if !column_exists(conn, "games", "options_always_on") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN options_always_on INTEGER NOT NULL DEFAULT 0",
        )?;
    }
    if !column_exists(conn, "games", "active_options_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN active_options_prompt_preset_id \
                 TEXT NOT NULL DEFAULT 'options_default'",
        )?;
    }
    if !column_exists(conn, "settings", "active_options_prompt_preset_id") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN active_options_prompt_preset_id \
                 TEXT NOT NULL DEFAULT 'options_default'",
        )?;
    }

    exec(
        conn,
        "UPDATE games SET \
               options_always_on = COALESCE((SELECT options_always_on FROM worlds WHERE worlds.key = games.world_key), 0)",
    )?;

    warn_games_with_unknown_world(conn, 24, "options_always_on defaulted to off")?;

    Ok(())
}

fn add_game_display_name(conn: &Connection) -> Result<(), EngineError> {
    // The Game display name is separate from the stable generated `name`,
    // so a rename can never disturb the uniqueness scan.
    if !column_exists(conn, "games", "display_name") {
        exec(
            conn,
            "ALTER TABLE games ADD COLUMN display_name TEXT NOT NULL DEFAULT ''",
        )?;
    }
    let legacy_rows: Vec<(i64, String)> = {
        let mut stmt = conn
            .prepare("SELECT id, name FROM games WHERE display_name = ''")
            .db_context("Migration failed")?;
        let rows = stmt
            .query_map([], |row| Ok((row.get(0)?, row.get(1)?)))
            .db_context("Migration failed")?;
        rows.collect::<Result<Vec<_>, _>>()
            .db_context("Migration failed")?
    };
    for (id, name) in legacy_rows {
        let display_name = display_name_as_of_step_25(&name);
        conn.execute(
            "UPDATE games SET display_name = ?1 WHERE id = ?2",
            rusqlite::params![display_name, id],
        )
        .db_context("Migration failed")?;
    }

    Ok(())
}

// jscpd:ignore-start a frozen copy of the domain rule: it must not follow later changes to that rule
/// `Redmist Estate_2026-09-29_1` becomes `Redmist Estate — 29 Sep 2026 (1)`; a name
/// of any other shape stays as it is. This copy is frozen: a step that ran must
/// not change when the domain rule for display names changes.
fn display_name_as_of_step_25(stable_name: &str) -> String {
    let Some((stem, ordinal)) = stable_name.rsplit_once('_') else {
        return stable_name.to_string();
    };
    let Ok(ordinal) = ordinal.parse::<u32>() else {
        return stable_name.to_string();
    };
    let Some((world, date)) = stem.rsplit_once('_') else {
        return stable_name.to_string();
    };
    let Ok(date) = chrono::NaiveDate::parse_from_str(date, "%Y-%m-%d") else {
        return stable_name.to_string();
    };
    format!("{} — {} ({})", world, date.format("%d %b %Y"), ordinal)
}
// jscpd:ignore-end

fn split_swipe_steering_instruction(conn: &Connection) -> Result<(), EngineError> {
    // The `impersonated` flag picks the owner column, so no row ends up with
    // both. The old column is dropped after the UPDATE, so it runs at most once.
    if !column_exists(conn, "message_swipes", "guide_text") {
        exec(
            conn,
            "ALTER TABLE message_swipes ADD COLUMN guide_text TEXT",
        )?;
    }
    if !column_exists(conn, "message_swipes", "impersonate_direction") {
        exec(
            conn,
            "ALTER TABLE message_swipes ADD COLUMN impersonate_direction TEXT",
        )?;
    }
    if column_exists(conn, "message_swipes", "steering_instruction") {
        exec(
            conn,
            "UPDATE message_swipes SET \
                   guide_text = CASE WHEN impersonated = 0 THEN steering_instruction ELSE guide_text END, \
                   impersonate_direction = CASE WHEN impersonated = 1 THEN steering_instruction ELSE impersonate_direction END",
        )?;
        exec(
            conn,
            "ALTER TABLE message_swipes DROP COLUMN steering_instruction",
        )?;
    }

    Ok(())
}

fn add_message_kind_swipe_state_and_game_docks(conn: &Connection) -> Result<(), EngineError> {
    // The new columns backfill nothing. `room_report` renames `location_header`, so the
    // existing rows survive with no reader picking between two columns.
    if !column_exists(conn, "messages", "kind") {
        exec(conn, "ALTER TABLE messages ADD COLUMN kind TEXT")?;
    }
    if !column_exists(conn, "message_swipes", "state") {
        exec(conn, "ALTER TABLE message_swipes ADD COLUMN state TEXT")?;
    }
    if !column_exists(conn, "message_swipes", "maker") {
        exec(conn, "ALTER TABLE message_swipes ADD COLUMN maker TEXT")?;
    }
    if column_exists(conn, "message_swipes", "location_header") {
        exec(
            conn,
            "ALTER TABLE message_swipes RENAME COLUMN location_header TO room_report",
        )?;
    }
    if !column_exists(conn, "games", "failure") {
        exec(conn, "ALTER TABLE games ADD COLUMN failure TEXT")?;
    }

    // The dock is a table of its own, because the config routes write the Game
    // record with no busy check.
    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS game_docks (\n                game_id INTEGER PRIMARY KEY REFERENCES games(id) ON DELETE CASCADE,\n                offered TEXT NOT NULL DEFAULT '[]',\n                notice TEXT\n            )",
    )?;

    Ok(())
}

fn rebuild_story_tables_without_snapshots(conn: &Connection) -> Result<(), EngineError> {
    // The Snapshot tables go, and so do the Games the older code saved: their
    // Messages hold no kind and their Swipes no state and no maker, which the new
    // records require. The two tables are rebuilt empty, because SQLite cannot
    // add `NOT NULL` to a column in place.
    exec(conn, "DELETE FROM game_docks")?;
    exec(conn, "DROP TABLE IF EXISTS message_swipes")?;
    exec(conn, "DROP TABLE IF EXISTS messages")?;
    exec(conn, "DROP TABLE IF EXISTS game_state_snapshots")?;
    exec(conn, "DELETE FROM games")?;

    exec(
        conn,
        "CREATE TABLE messages (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                game_id INTEGER NOT NULL DEFAULT 1 REFERENCES games(id) ON DELETE CASCADE,
                message_type TEXT NOT NULL,
                kind TEXT NOT NULL,
                timestamp TEXT NOT NULL,
                active_swipe_index INTEGER NOT NULL DEFAULT 0
            )",
    )?;
    exec(
        conn,
        "CREATE INDEX IF NOT EXISTS idx_messages_game_id ON messages(game_id, id)",
    )?;
    exec(
        conn,
        "CREATE TABLE message_swipes (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
                swipe_index INTEGER NOT NULL,
                text TEXT NOT NULL,
                room_report TEXT,
                event_header TEXT,
                impersonated INTEGER NOT NULL DEFAULT 0,
                guide_text TEXT,
                impersonate_direction TEXT,
                state TEXT NOT NULL,
                maker TEXT NOT NULL,
                UNIQUE(message_id, swipe_index)
            )",
    )?;

    Ok(())
}

fn drop_swipe_room_report(conn: &Connection) -> Result<(), EngineError> {
    // The story log derives the room it shows from each Swipe's state, so the
    // stored room name has no reader.
    if column_exists(conn, "message_swipes", "room_report") {
        exec(conn, "ALTER TABLE message_swipes DROP COLUMN room_report")?;
    }

    Ok(())
}

fn erase_games_for_event_record_change(conn: &Connection) -> Result<(), EngineError> {
    // The event record of a Swipe state changed from a Trigger reference to the
    // whole event record, so the Games the older code saved cannot be read.
    exec(conn, "DELETE FROM game_docks")?;
    exec(conn, "DELETE FROM message_swipes")?;
    exec(conn, "DELETE FROM messages")?;
    exec(conn, "DELETE FROM games")?;

    Ok(())
}

fn replace_in_preset_texts(conn: &Connection, from: &str, to: &str) -> Result<(), EngineError> {
    for column in ["role", "instructions", "writing_style", "output_format"] {
        exec(
            conn,
            &format!(
                "UPDATE prompt_presets \
                 SET {column} = replace({column}, '{from}', '{to}') \
                 WHERE {column} LIKE '%{from}%'"
            ),
        )?;
    }

    Ok(())
}

fn rename_available_npc_ids_in_presets(conn: &Connection) -> Result<(), EngineError> {
    // The Quantifier prompt holds its id list in `<available_character_ids>`. A
    // stored preset copy that names `<available_npc_ids>` points the model at a
    // list that the prompt does not hold.
    replace_in_preset_texts(conn, "available_npc_ids", "available_character_ids")
}

fn rename_latest_narration_in_presets(conn: &Connection) -> Result<(), EngineError> {
    // The Quantifier prompt holds the newest Message in `<LatestMessage>`. A
    // stored preset copy that names `<LatestNarration>` points the model at a
    // block that the prompt does not hold.
    replace_in_preset_texts(conn, "LatestNarration", "LatestMessage")
}

fn move_response_length_into_system_preset(conn: &Connection) -> Result<(), EngineError> {
    if !column_exists(conn, "settings", "impersonate_connection_id") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN impersonate_connection_id TEXT",
        )?;
    }
    if !column_exists(conn, "settings", "options_connection_id") {
        exec(
            conn,
            "ALTER TABLE settings ADD COLUMN options_connection_id TEXT",
        )?;
    }

    // The words equal what the old render appended, so a stored prompt reads byte for
    // byte the same. A fresh database has no settings row yet: the seed writes the words.
    if column_exists(conn, "settings", "response_length") {
        exec(
            conn,
            "UPDATE prompt_presets \
                 SET output_format = output_format || char(10) || char(10) \
                     || 'Response Length:' || char(10) \
                     || (SELECT response_length FROM settings WHERE id = 1) \
                 WHERE preset_type = 'system' AND output_format IS NOT NULL \
                   AND EXISTS (SELECT 1 FROM settings WHERE id = 1 AND response_length <> '')",
        )?;
        exec(conn, "ALTER TABLE settings DROP COLUMN response_length")?;
    }

    Ok(())
}

fn add_preset_parameters_and_option_count(conn: &Connection) -> Result<(), EngineError> {
    if !column_exists(conn, "prompt_presets", "parameters") {
        exec(
            conn,
            "ALTER TABLE prompt_presets ADD COLUMN parameters TEXT NOT NULL DEFAULT '{}'",
        )?;
    }
    if !column_exists(conn, "prompt_presets", "option_count") {
        exec(
            conn,
            "ALTER TABLE prompt_presets ADD COLUMN option_count INTEGER",
        )?;
    }

    Ok(())
}

fn create_memory_entries(conn: &Connection) -> Result<(), EngineError> {
    // A list that grows cannot live in the Swipe state, which every Swipe copies. The
    // entries hang on the Swipe whose cut wrote them, so a delete of its Message takes them.
    exec(
        conn,
        "CREATE TABLE IF NOT EXISTS memory_entries (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                swipe_id INTEGER NOT NULL REFERENCES message_swipes(id) ON DELETE CASCADE,
                position INTEGER NOT NULL,
                from_message INTEGER NOT NULL,
                to_message INTEGER NOT NULL,
                story_time TEXT NOT NULL,
                place TEXT NOT NULL,
                took_part TEXT NOT NULL,
                others TEXT NOT NULL,
                what_happened TEXT NOT NULL,
                UNIQUE(swipe_id, position)
            )",
    )?;

    Ok(())
}
