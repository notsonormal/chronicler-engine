package sqlite

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// A convertFunc fills what a migration adds when SQL alone cannot: it may read the shipped data. It
// runs in the transaction of its migration, after the SQL. A stored value that it cannot read
// stays as it is and is logged, so that the program still starts.
type convertFunc func(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, log *slog.Logger) error

// conversions holds the convertFunc of each migration that needs one, by version. Each works on
// the schema of its own version, so it uses plain SQL and no query of this package.
func conversions() map[int]convertFunc {
	return map[int]convertFunc{
		6:  markAuthoredSwipes,
		7:  fillWorldStoryFrameAndWritingStyle,
		8:  convertObjectives,
		9:  convertNarrationCount,
		10: convertObjectiveCheck,
	}
}

// markAuthoredSwipes marks the first Swipes of each opening as the author's, one for each Scenario
// that the World has now. A World without Scenarios starts with one Swipe.
func markAuthoredSwipes(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, _ *slog.Logger) error {
	scenarios := make(map[string]int, len(shipped.Worlds))
	for _, w := range shipped.Worlds {
		scenarios[string(w.Key)] = len(w.Scenarios)
	}
	// A stored World replaces the shipped one.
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

// fillWorldStoryFrameAndWritingStyle gives stored Worlds the two sentences that built-in
// presets held before migration 7, so existing Games keep the direction they had.
func fillWorldStoryFrameAndWritingStyle(ctx context.Context, tx *sql.Tx, _ ports.Shipped, _ *slog.Logger) error {
	_, err := tx.ExecContext(ctx, "UPDATE worlds SET story_frame = ?, writing_style = ?",
		"Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality.",
		"Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor.")
	return err
}
