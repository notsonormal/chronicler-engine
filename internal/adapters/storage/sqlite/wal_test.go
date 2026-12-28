package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// A database in memory cannot use WAL mode: SQLite answers "memory".
func TestARefusedWALModeStopsTheOpenNamingTheFolderAndTheAnswer(t *testing.T) {
	t.Parallel()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	err = enableWAL(context.Background(), db, "/srv/chronicler/db")
	if err == nil || !strings.Contains(err.Error(), "/srv/chronicler/db") || !strings.Contains(err.Error(), `"memory"`) {
		t.Fatalf("error = %v, want the folder and the answer", err)
	}
}
