package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// convertNarrationCount fills narration_count in every stored Swipe state. The count before a
// Message comes along the active Swipes of the Messages before it; each Swipe of a Message then
// adds one for itself when the counting rule says it narrates. A state that cannot be read stays
// as it is, with one log line for its Game.
func convertNarrationCount(ctx context.Context, tx *sql.Tx, _ ports.Shipped, log *slog.Logger) error {
	swipes, err := readNarrationCountSwipes(ctx, tx)
	if err != nil {
		return err
	}
	return writeNarrationCounts(ctx, tx, swipes, log)
}

type countSwipe struct {
	game, message int64
	world         string
	kind          story.MessageKind
	index         int
	active        bool
	authored      bool
	state         string
}

// readNarrationCountSwipes reads every Swipe of every Game in the order of its Messages.
func readNarrationCountSwipes(ctx context.Context, tx *sql.Tx) ([]countSwipe, error) {
	var swipes []countSwipe
	err := eachRow(ctx, tx, `SELECT g.id, g.world_key, m.id, m.kind, m.active_swipe_index, s.idx, s.authored, s.state
		FROM swipes s JOIN messages m ON m.id = s.message_id JOIN games g ON g.id = m.game_id
		ORDER BY g.id, m.id, s.idx`, nil, func(r *sql.Rows) error {
		var sw countSwipe
		var active int
		if err := r.Scan(&sw.game, &sw.world, &sw.message, &sw.kind, &active, &sw.index, &sw.authored, &sw.state); err != nil {
			return err
		}
		sw.active = sw.index == active
		swipes = append(swipes, sw)
		return nil
	})
	return swipes, err
}

// writeNarrationCounts writes the count of each Swipe. A Swipe whose state cannot be read is left
// unchanged, and a failed write ends the conversion.
func writeNarrationCounts(ctx context.Context, tx *sql.Tx, swipes []countSwipe, log *slog.Logger) error {
	var game, message, unreadable int64
	// before counts up to the current Message, after includes its active Swipe.
	var before, after int
	for _, sw := range swipes {
		if sw.game != game {
			before, after = 0, 0
		} else if sw.message != message {
			before = after
		}
		game, message = sw.game, sw.message

		count := before
		if story.CountsAsNarration(sw.kind, sw.authored) {
			count++
		}
		if sw.active {
			after = count
		}
		state, err := withNarrationCount(sw.state, count)
		if err != nil {
			if unreadable != game {
				log.Warn("the Narration count of a Game cannot be converted and stays as it is",
					"game", game, "world", sw.world, "error", err)
				unreadable = game
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE swipes SET state = ? WHERE message_id = ? AND idx = ?",
			state, sw.message, sw.index); err != nil {
			return err
		}
	}
	return nil
}

func withNarrationCount(raw string, count int) (string, error) {
	var state jsonObject
	if err := decodeJSON(raw, &state); err != nil {
		return "", err
	}
	if state == nil {
		return "", errors.New("the state is null")
	}
	var err error
	if state["narration_count"], err = json.Marshal(count); err != nil {
		return "", err
	}
	return encodeJSON(state)
}
