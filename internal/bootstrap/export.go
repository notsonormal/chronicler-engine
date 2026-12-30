package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/export"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type ExportConfig struct {
	// Ordered shipped data overlaid under stored user edits.
	DataDirs []string
	// Existing SQLite file, opened strictly read-only.
	DBPath string
	// Positive numeric Game ID or "active". Ignored when List is true.
	Game string
	List bool
}

type GameList struct {
	ActiveGameID *ident.GameID  `json:"active_game_id"`
	GameIDs      []ident.GameID `json:"game_ids"`
}

func openReadOnlyStore(ctx context.Context, dataDirs []string, dbPath string) (ports.Store, error) {
	shipped, err := datafiles.LoadShippedDirs(dataDirs)
	if err != nil {
		return nil, err
	}
	st, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{
		Shipped: shipped,
		Clock:   systemClock{}.Now,
	}, sqlite.SkipAPIKeys())
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	return st, nil
}

func Export(ctx context.Context, cfg ExportConfig) ([]byte, error) {
	if cfg.DBPath == "" {
		return nil, fmt.Errorf("%w: database path is required", errtext.ErrInvalidInput)
	}
	if cfg.List && cfg.Game != "" {
		return nil, fmt.Errorf("%w: cannot combine list mode with a game selector", errtext.ErrInvalidInput)
	}
	if !cfg.List && cfg.Game == "" {
		return nil, fmt.Errorf("%w: game selector is required", errtext.ErrInvalidInput)
	}
	var parsedID ident.GameID
	if !cfg.List && cfg.Game != "active" {
		var err error
		parsedID, err = parseGameID(cfg.Game)
		if err != nil {
			return nil, err
		}
	}
	if _, err := os.Stat(cfg.DBPath); err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	st, err := openReadOnlyStore(ctx, cfg.DataDirs, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = st.Close() }()

	if cfg.List {
		active, ok, err := st.ActiveGame(ctx)
		if err != nil {
			return nil, err
		}
		ids, err := st.ListAllGameIDs(ctx)
		if err != nil {
			return nil, err
		}
		list := GameList{GameIDs: ids}
		if ok {
			list.ActiveGameID = &active
		}
		return encodeExportJSON(list)
	}

	target := parsedID
	if cfg.Game == "active" {
		id, ok, err := st.ActiveGame(ctx)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errors.New("no active game in database")
		}
		target = id
	}
	rec, err := st.GameRecords(ctx, target)
	if err != nil {
		return nil, err
	}
	exp, err := export.Build(rec, systemClock{}.Now())
	if err != nil {
		return nil, err
	}
	return encodeExportJSON(exp)
}

func parseGameID(raw string) (ident.GameID, error) {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%w: game ID %q (expected a positive integer or \"active\")", errtext.ErrInvalidInput, raw)
	}
	return ident.GameID(n), nil
}

func encodeExportJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
