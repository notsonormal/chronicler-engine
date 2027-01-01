package sqlite

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// A convertFunc runs in its migration's transaction after the SQL and may read the shipped data.
// A stored value it cannot read stays as it is and is logged, so the program still starts.
type convertFunc func(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, log *slog.Logger) error

// Each convertFunc works on the schema of its own version, so it uses plain SQL and no query of this package.
func conversions() map[int]convertFunc {
	return map[int]convertFunc{
		6:  markAuthoredSwipes,
		7:  fillWorldStoryFrameAndWritingStyle,
		8:  convertObjectives,
		9:  convertNarrationCount,
		10: convertObjectiveCheck,
		21: convertCardOverlayIDs,
		24: fillWorldSystemPreset,
	}
}

func markAuthoredSwipes(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, _ *slog.Logger) error {
	scenarios := make(map[string]int, len(shipped.Worlds))
	for _, w := range shipped.Worlds {
		scenarios[string(w.Key)] = len(w.Scenarios)
	}
	err := eachRow(ctx, tx, "SELECT world_key, json_array_length(scenarios) FROM worlds", nil, func(r *sql.Rows) error {
		var key string
		var n int
		if err := r.Scan(&key, &n); err != nil {
			return err
		}
		scenarios[key] = n
		return nil
	})
	if err != nil {
		return err
	}
	for key, n := range scenarios {
		if _, err := tx.ExecContext(ctx, `UPDATE swipes SET authored = 1 WHERE idx < ? AND message_id IN
			(SELECT m.id FROM messages m JOIN games g ON g.id = m.game_id
			 WHERE m.kind = 'opening_narration' AND g.world_key = ?)`, max(n, 1), key); err != nil {
			return err
		}
	}
	return nil
}

// Nobody could choose a System preset before version 24, so overwriting a stored edit or its history loses no choice.
func fillWorldSystemPreset(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, _ *slog.Logger) error {
	for _, w := range shipped.Worlds {
		if w.SystemPreset == "" {
			continue
		}
		for _, fill := range []string{
			"UPDATE worlds SET system_preset = ? WHERE world_key = ? AND narrator_mode = ?",
			`UPDATE world_history SET patch = json_set(patch, '$.details.system_preset', ?)
				WHERE world_key = ? AND json_extract(patch, '$.details.narrator_mode') = ?`,
		} {
			if _, err := tx.ExecContext(ctx, fill, string(w.SystemPreset), string(w.Key), string(w.NarratorMode)); err != nil {
				return err
			}
		}
	}
	return nil
}

// The two sentences come from the built-in presets before migration 7, so existing Games keep the direction they had.
func fillWorldStoryFrameAndWritingStyle(ctx context.Context, tx *sql.Tx, _ ports.Shipped, _ *slog.Logger) error {
	_, err := tx.ExecContext(ctx, "UPDATE worlds SET story_frame = ?, writing_style = ?",
		"Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality.",
		"Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor.")
	return err
}
