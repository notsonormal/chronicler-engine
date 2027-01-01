package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// The schema is folded into one Migration at the newest Version, so a database the current
// engine wrote already has this Version and opens without running it.
func Migrations() []ports.Migration {
	return []ports.Migration{
		{Version: 24, Name: "schema", SQL: schemaSQL},
	}
}

func newestVersion() int {
	newest := 0
	for _, m := range Migrations() {
		if m.Version > newest {
			newest = m.Version
		}
	}
	return newest
}

func applyMigrations(ctx context.Context, db *sql.DB, from int) (int, error) {
	to := from
	for _, m := range Migrations() {
		if m.Version <= from {
			continue
		}
		if err := applyOne(ctx, db, m); err != nil {
			return to, fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
		to = m.Version
	}
	return to, nil
}

func applyOne(ctx context.Context, db *sql.DB, m ports.Migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
		return err
	}
	return tx.Commit()
}
