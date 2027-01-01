package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

func Migrations() []ports.Migration {
	return []ports.Migration{
		{Version: 1, Name: "catalog", SQL: catalogSQL},
		{Version: 2, Name: "games_and_story", SQL: gamesSQL},
		{Version: 3, Name: "llm_messages", SQL: llmSQL},
		{Version: 4, Name: "swipe_event_repeat", SQL: "ALTER TABLE swipes ADD COLUMN event_repeat INTEGER NOT NULL DEFAULT 0 CHECK (event_repeat IN (0,1));"},
		{Version: 5, Name: "preset_parameters", SQL: "ALTER TABLE presets ADD COLUMN parameters TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(parameters));"},
		{Version: 6, Name: "swipe_authored", SQL: "ALTER TABLE swipes ADD COLUMN authored INTEGER NOT NULL DEFAULT 0 CHECK (authored IN (0,1));"},
		{Version: 7, Name: "world_story_frame_and_writing_style", SQL: "ALTER TABLE worlds ADD COLUMN story_frame TEXT NOT NULL DEFAULT ''; ALTER TABLE worlds ADD COLUMN writing_style TEXT NOT NULL DEFAULT '';"},
		{Version: 8, Name: "objective_states", SQL: "-- The columns stay; the conversion changes the JSON in them."},
		{Version: 9, Name: "narration_count", SQL: "-- The columns stay; the conversion fills narration_count in the stored Swipe states."},
		{Version: 10, Name: "objective_check", SQL: objectiveCheckSQL},
		{Version: 11, Name: "llm_message_duration_ms", SQL: llmDurationSQL},
		{Version: 12, Name: "swipe_start_premise", SQL: "ALTER TABLE swipes ADD COLUMN start_premise TEXT NOT NULL DEFAULT '';"},
		{Version: 13, Name: "drop_world_global_rules", SQL: dropWorldGlobalRulesSQL},
		{Version: 14, Name: "rewrite_chat_per_swipe", SQL: rewriteChatPerSwipeSQL},
		{Version: 15, Name: "game_allow_room_change", SQL: "ALTER TABLE games ADD COLUMN allow_room_change INTEGER NOT NULL DEFAULT 0 CHECK (allow_room_change IN (0,1));"},
		{Version: 16, Name: "stop_storing_prompts", SQL: "ALTER TABLE settings ADD COLUMN stop_storing_prompts INTEGER NOT NULL DEFAULT 0 CHECK (stop_storing_prompts IN (0,1));"},
		{Version: 17, Name: "player_changes_and_card_change_undone", SQL: playerChangesAndUndoneSQL},
		{Version: 18, Name: "history_cuts", SQL: historyCutsSQL},
		{Version: 19, Name: "llm_prompt_parts_and_swipe_links", SQL: promptPartsAndSwipeLinksSQL},
		{Version: 20, Name: "connection_structured_answers", SQL: "ALTER TABLE connections ADD COLUMN structured_answers INTEGER NOT NULL DEFAULT 0 CHECK (structured_answers IN (0,1));"},
		{Version: 21, Name: "card_overlay_typed_ids", SQL: cardOverlayTypedIDsSQL},
		{
			Version: 22,
			Name:    "game_nudges_and_events",
			SQL: `ALTER TABLE games ADD COLUMN nudges TEXT NOT NULL DEFAULT 'normal' CHECK (nudges IN ('off','normal','instant'));
ALTER TABLE games ADD COLUMN events TEXT NOT NULL DEFAULT 'normal' CHECK (events IN ('manual','normal','instant'));`,
		},
		{Version: 23, Name: "world_history", SQL: worldHistorySQL},
		{
			Version: 24,
			Name:    "world_system_preset",
			SQL:     "ALTER TABLE worlds ADD COLUMN system_preset TEXT NOT NULL DEFAULT '';",
		},
	}
}

func applyMigrations(ctx context.Context, db *sql.DB, from int, shipped ports.Shipped, log *slog.Logger) (int, error) {
	to := from
	convert := conversions()
	for _, m := range Migrations() {
		if m.Version <= from {
			continue
		}
		if err := applyOne(ctx, db, m, convert[m.Version], shipped, log); err != nil {
			return to, fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
		to = m.Version
	}
	return to, nil
}

func applyOne(
	ctx context.Context,
	db *sql.DB,
	m ports.Migration,
	convert convertFunc,
	shipped ports.Shipped,
	log *slog.Logger,
) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
		return err
	}
	if convert != nil {
		if err := convert(ctx, tx, shipped, log); err != nil {
			return fmt.Errorf("convert the stored data: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
		return err
	}
	return tx.Commit()
}
