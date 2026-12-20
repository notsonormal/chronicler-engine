//! [DOC: docs/diataxis/reference/storage.md]

use std::collections::HashSet;

use rusqlite::Connection;
use serde::Deserialize;

use crate::domain::model::trigger::{Trigger, TriggerLoads, TriggerNarration, TriggerRequirement};
use crate::error::{DatabaseContext, EngineError};

#[derive(Deserialize)]
struct LegacyCharacterTrigger {
    requirement: TriggerRequirement,
    narration: TriggerNarration,
    repeat: bool,
    #[serde(default)]
    room_id: Option<String>,
}

pub(crate) fn migrate_swipe_shape_and_triggers(conn: &Connection) -> Result<(), EngineError> {
    delete_all_games_and_messages(conn)?;

    if super::plumbing::has_column(
        conn,
        "games",
        "persona_name",
        "Migration 49 (inspect schema) failed",
    )? {
        conn.execute_batch("ALTER TABLE games DROP COLUMN persona_name;")
            .db_context("Migration 49 (drop games.persona_name) failed")?;
    }

    if !super::plumbing::has_column(
        conn,
        "worlds",
        "triggers",
        "Migration 49 (inspect schema) failed",
    )? {
        conn.execute_batch("ALTER TABLE worlds ADD COLUMN triggers TEXT NOT NULL DEFAULT '[]';")
            .db_context("Migration 49 (add worlds.triggers) failed")?;
    }

    if super::plumbing::has_column(
        conn,
        "characters",
        "triggers",
        "Migration 49 (inspect schema) failed",
    )? {
        move_character_triggers_to_worlds(conn)?;
        conn.execute_batch("ALTER TABLE characters DROP COLUMN triggers;")
            .db_context("Migration 49 (drop characters.triggers) failed")?;
    }

    Ok(())
}

fn delete_all_games_and_messages(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch(
        "DELETE FROM memory_entries;
         DELETE FROM rewrite_rows;
         DELETE FROM message_swipes;
         DELETE FROM messages;
         DELETE FROM game_docks;
         DELETE FROM llm_messages WHERE game_id IS NOT NULL;
         DELETE FROM games;",
    )
    .db_context("Migration 49 (discard games and messages) failed")
}

fn move_character_triggers_to_worlds(conn: &Connection) -> Result<(), EngineError> {
    let worlds = {
        let mut stmt = conn
            .prepare("SELECT id, triggers FROM worlds ORDER BY id ASC")
            .db_context("Migration 49 (query worlds) failed")?;
        let rows = stmt
            .query_map([], |row| {
                Ok((row.get::<_, i64>(0)?, row.get::<_, String>(1)?))
            })
            .db_context("Migration 49 (read worlds) failed")?;
        rows.collect::<Result<Vec<_>, _>>()
            .db_context("Migration 49 (collect worlds) failed")?
    };

    for (world_id, existing_json) in worlds {
        let mut world_triggers: Vec<Trigger> =
            parse_triggers_json(&existing_json, "worlds.triggers")?;
        let mut used_keys: HashSet<String> = world_triggers
            .iter()
            .map(|trigger| trigger.key.clone())
            .collect();

        let characters = {
            let mut stmt = conn
                .prepare(
                    "SELECT key, triggers FROM characters WHERE world_id = ?1 ORDER BY key ASC",
                )
                .db_context("Migration 49 (query world characters) failed")?;
            let rows = stmt
                .query_map([world_id], |row| {
                    Ok((row.get::<_, String>(0)?, row.get::<_, String>(1)?))
                })
                .db_context("Migration 49 (read world characters) failed")?;
            rows.collect::<Result<Vec<_>, _>>()
                .db_context("Migration 49 (collect world characters) failed")?
        };

        for (character_key, triggers_json) in characters {
            let legacy_triggers: Vec<LegacyCharacterTrigger> =
                parse_triggers_json(&triggers_json, "characters.triggers")?;
            for legacy in legacy_triggers {
                let key = unique_trigger_key(&legacy.narration.name, &mut used_keys);
                world_triggers.push(Trigger {
                    key,
                    character_id: Some(character_key.clone()),
                    requirement: Some(legacy.requirement),
                    narration: Some(legacy.narration),
                    repeat: legacy.repeat,
                    room_id: legacy.room_id,
                    region_id: None,
                    loads: TriggerLoads::default(),
                    objective: None,
                    after: None,
                    nudge: None,
                    every: None,
                });
            }
        }

        let updated_json = serde_json::to_string(&world_triggers).map_err(|e| {
            EngineError::Parse(format!("Migration 49: failed to serialize triggers: {e}"))
        })?;
        conn.execute(
            "UPDATE worlds SET triggers = ?1 WHERE id = ?2",
            rusqlite::params![updated_json, world_id],
        )
        .db_context("Migration 49 (write world triggers) failed")?;
    }

    Ok(())
}

fn parse_triggers_json<T: serde::de::DeserializeOwned>(
    json: &str,
    column: &str,
) -> Result<Vec<T>, EngineError> {
    if json.trim().is_empty() {
        return Ok(Vec::new());
    }
    serde_json::from_str(json).map_err(|e| {
        EngineError::Parse(format!("Migration 49: failed to deserialize {column}: {e}"))
    })
}

fn unique_trigger_key(name: &str, used_keys: &mut HashSet<String>) -> String {
    let base = slugify_trigger_name(name);
    let mut candidate = base.clone();
    let mut suffix = 2u32;
    while used_keys.contains(&candidate) {
        candidate = format!("{base}_{suffix}");
        suffix += 1;
    }
    used_keys.insert(candidate.clone());
    candidate
}

fn slugify_trigger_name(name: &str) -> String {
    let mut slug = String::new();
    let mut last_was_separator = false;
    for ch in name.chars() {
        if ch.is_ascii_alphanumeric() {
            slug.push(ch.to_ascii_lowercase());
            last_was_separator = false;
            continue;
        }
        if ch == '\'' || ch == '\u{2019}' {
            continue;
        }
        if !slug.is_empty() && !last_was_separator {
            slug.push('_');
            last_was_separator = true;
        }
    }
    let trimmed = slug.trim_end_matches('_');
    if trimmed.is_empty() {
        "trigger".to_string()
    } else {
        trimmed.to_string()
    }
}
