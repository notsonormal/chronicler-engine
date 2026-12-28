package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// convertObjectiveCheck moves the preset and call records into the tables that migration 10
// makes, and lists the Objective check among the stored Agents.
func convertObjectiveCheck(ctx context.Context, tx *sql.Tx, _ ports.Shipped, log *slog.Logger) error {
	if err := movePresets(ctx, tx); err != nil {
		return fmt.Errorf("move the presets: %w", err)
	}
	if err := moveCalls(ctx, tx); err != nil {
		return fmt.Errorf("move the LLM messages: %w", err)
	}
	return listObjectiveCheckAgent(ctx, tx, log)
}

func movePresets(ctx context.Context, tx *sql.Tx) error {
	const cols = "id,name,kind,role,instructions,writing_style,output_format,allowed_modes,option_count,response_length,parameters"
	if _, err := tx.ExecContext(ctx, "INSERT INTO presets("+cols+") SELECT "+cols+" FROM presets_before"); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DROP TABLE presets_before")
	return err
}

// moveCalls keeps the ids, and the counter of the ids: it can be above the newest stored id
// when records were pruned.
func moveCalls(ctx context.Context, tx *sql.Tx) error {
	const cols = "id,game_id,role,kind,connection_name,provider,model,called_at,raw_request,raw_response,parsed_text,error_text,unprompted_entries"
	var lastID sql.NullInt64
	err := tx.QueryRowContext(ctx, "SELECT seq FROM sqlite_sequence WHERE name='llm_messages_before'").Scan(&lastID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// The records hold whole requests. Deleting each batch once it is copied lets the next one use
	// its pages, so that the database file does not grow to twice its size.
	const batch = " WHERE id IN (SELECT id FROM llm_messages_before ORDER BY id LIMIT 100)"
	for {
		if _, err := tx.ExecContext(ctx, "INSERT INTO llm_messages("+cols+") SELECT "+cols+" FROM llm_messages_before"+batch); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM llm_messages_before"+batch)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			break
		}
	}
	// The DROP would delete what was not copied.
	if left, err := exists(ctx, tx, "SELECT 1 FROM llm_messages_before"); err != nil {
		return err
	} else if left {
		return errors.New("LLM messages are left to move")
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE llm_messages_before"); err != nil {
		return err
	}
	if !lastID.Valid {
		return nil
	}
	// sqlite_sequence has no unique index, so the counter of the new table is replaced whole.
	if _, err := tx.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name='llm_messages'"); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO sqlite_sequence(name,seq) VALUES('llm_messages',?)", lastID.Int64)
	return err
}

// listObjectiveCheckAgent adds the Objective check, switched on, to the stored list of Agents:
// an Agent that is not in the list counts as switched off. An empty list stays empty.
func listObjectiveCheckAgent(ctx context.Context, tx *sql.Tx, log *slog.Logger) error {
	var raw string
	err := tx.QueryRowContext(ctx, "SELECT agents FROM settings WHERE id=1").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var agents []storedAgent
	if err := decodeJSON(raw, &agents); err != nil {
		log.WarnContext(ctx, "the stored list of Agents cannot be read and stays as it is", "error", err)
		return nil
	}
	if len(agents) == 0 {
		return nil
	}
	for _, a := range agents {
		if a.AgentType == objectiveCheckAgent.AgentType {
			return nil
		}
	}
	updated, err := encodeJSON(append(agents, objectiveCheckAgent))
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE settings SET agents=? WHERE id=1", updated)
	return err
}

var objectiveCheckAgent = storedAgent{Name: "objective_check", AgentType: "objective_check", Enabled: true}
