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
