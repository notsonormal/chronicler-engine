package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// ledgerStore serves model-call records and GameRecords.
type ledgerStore struct {
	db  *database
	cat *catalogStore
}

// newLedgerStore builds a ledgerStore.
func newLedgerStore(db *database, cat *catalogStore) *ledgerStore {
	return &ledgerStore{db: db, cat: cat}
}

const (
	llmCols       = "id,game_id,role,kind,connection_name,provider,model,called_at,duration_ms,raw_request,raw_response,parsed_text,error_text,unprompted_entries"
	llmInsertCols = "game_id,role,kind,connection_name,provider,model,called_at,duration_ms,raw_request,raw_response,parsed_text,error_text,unprompted_entries"
)

func scanLLM(sc rowScanner) (story.LLMMessage, error) {
	var m story.LLMMessage
	var gid sql.NullInt64
	var at string
	var unp sql.NullString
	if err := sc.Scan(&m.ID, &gid, &m.Role, &m.Kind, &m.ConnectionName, &m.Provider, &m.Model, &at,
		&m.DurationMS, &m.RawRequest, &m.RawResponse, &m.ParsedText, &m.Error, &unp); err != nil {
		return m, err
	}
	if err := m.Validate(); err != nil {
		return m, fmt.Errorf("llm message %d: %w", m.ID, err)
	}
	t, err := parseTime(at)
	if err != nil {
		return m, err
	}
	m.At = t
	if gid.Valid {
		g := ident.GameID(gid.Int64)
		m.GameID = &g
	}
	if unp.Valid {
		if err := decodeJSON(unp.String, &m.UnpromptedEntries); err != nil {
			return m, err
		}
	}
	return m, nil
}

// loadCalls reads LLM rows with an optional WHERE clause and a full ORDER/LIMIT suffix.
func loadCalls(ctx context.Context, q queryer, where string, args []any, suffix string) ([]story.LLMMessage, error) {
	out := []story.LLMMessage{}
	err := eachRow(ctx, q, "SELECT "+llmCols+" FROM llm_messages "+where+" "+suffix, args, func(r *sql.Rows) error {
		m, err := scanLLM(r)
		if err != nil {
			return err
		}
		out = append(out, m)
		return nil
	})
	return out, err
}

func blob(b []byte) any {
	if b == nil {
		return nil
	}
	return b
}

// RecordCall stores one model call; it never touches Game.Failure.
func (l *ledgerStore) RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error) {
	if err := msg.Validate(); err != nil {
		return 0, bad("%v", err)
	}
	var unp any
	if msg.UnpromptedEntries != nil {
		enc, err := encodeJSON(msg.UnpromptedEntries)
		if err != nil {
			return 0, err
		}
		unp = enc
	}
	var id int64
	err := l.db.write(ctx, func(q queryer) (bool, error) {
		var gid any
		if msg.GameID != nil {
			ok, err := exists(ctx, q, "SELECT 1 FROM games WHERE id=?", *msg.GameID)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, fmt.Errorf("%w: game %d", errtext.ErrNotFound, *msg.GameID)
			}
			gid = int64(*msg.GameID)
		}
		at := msg.At.UTC()
		if msg.At.IsZero() {
			at = l.db.now()
		}
		res, err := q.ExecContext(ctx, "INSERT INTO llm_messages("+llmInsertCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)",
			gid, msg.Role, msg.Kind, msg.ConnectionName, msg.Provider, msg.Model, formatTime(at),
			msg.DurationMS, blob(msg.RawRequest), blob(msg.RawResponse), msg.ParsedText, msg.Error, unp)
		if err != nil {
			return false, err
		}
		id, err = res.LastInsertId()
		return err == nil, err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// LLMMessage returns one recorded model call by ID, or ErrNotFound if absent.
func (l *ledgerStore) LLMMessage(ctx context.Context, id int64) (story.LLMMessage, error) {
	return view(ctx, l.db, func(q queryer) (story.LLMMessage, error) {
		m, err := scanLLM(q.QueryRowContext(ctx, "SELECT "+llmCols+" FROM llm_messages WHERE id=?", id))
		if errors.Is(err, sql.ErrNoRows) {
			return story.LLMMessage{}, fmt.Errorf("%w: llm message %d", errtext.ErrNotFound, id)
		}
		return m, err
	})
}

// ListLLMMessages returns rows newest first, optionally for one Game.
func (l *ledgerStore) ListLLMMessages(ctx context.Context, gameFilter *ident.GameID, limit int) ([]story.LLMMessage, error) {
	if limit <= 0 {
		limit = ports.DefaultLLMMessagesLimit
	}
	return view(ctx, l.db, func(q queryer) ([]story.LLMMessage, error) {
		if gameFilter == nil {
			return loadCalls(ctx, q, "", []any{limit}, "ORDER BY id DESC LIMIT ?")
		}
		return loadCalls(ctx, q, "WHERE game_id=?", []any{*gameFilter, limit}, "ORDER BY id DESC LIMIT ?")
	})
}

// ListAllLLMMessages returns every row ascending by ID.
func (l *ledgerStore) ListAllLLMMessages(ctx context.Context) ([]story.LLMMessage, error) {
	return view(ctx, l.db, func(q queryer) ([]story.LLMMessage, error) {
		return loadCalls(ctx, q, "", nil, "ORDER BY id ASC")
	})
}

// NewestPerRole returns the newest row of each Role that has any row, across all Games.
func (l *ledgerStore) NewestPerRole(ctx context.Context) (map[failure.Role]story.LLMMessage, error) {
	return view(ctx, l.db, func(q queryer) (map[failure.Role]story.LLMMessage, error) {
		rows, err := loadCalls(ctx, q, "WHERE id IN (SELECT MAX(id) FROM llm_messages GROUP BY role)", nil, "ORDER BY id")
		out := make(map[failure.Role]story.LLMMessage, len(rows))
		for _, m := range rows {
			out[m.Role] = m
		}
		return out, err
	})
}

// PruneLLMMessages keeps the newest keepPerGame rows per Game (and per NULL group), but never the
// single newest row of any Role.
func (l *ledgerStore) PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error) {
	if keepPerGame < 0 {
		return 0, fmt.Errorf("%w: keepPerGame %d", errtext.ErrInvalidInput, keepPerGame)
	}
	var deleted int
	err := l.db.write(ctx, func(q queryer) (bool, error) {
		res, err := q.ExecContext(ctx, `DELETE FROM llm_messages
WHERE id NOT IN (SELECT MAX(id) FROM llm_messages GROUP BY role)
  AND id IN (SELECT id FROM (SELECT id, ROW_NUMBER() OVER (PARTITION BY game_id ORDER BY id DESC) AS rn FROM llm_messages) WHERE rn > ?)`, keepPerGame)
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		deleted = int(n)
		return n > 0, err
	})
	if err != nil {
		return 0, err
	}
	return deleted, nil
}
