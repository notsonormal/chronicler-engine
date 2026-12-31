package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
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

func TestPurgeLLMPromptsRestoresSecureDeleteOffOnWriterConn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "purge.sqlite")
	st, err := OpenSQLite(ctx, dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite", err)
	t.Cleanup(func() { _ = st.Close() })

	_, err = st.RecordCall(ctx, story.LLMMessage{
		Role:        "narrator",
		Kind:        story.CallNarration,
		Provider:    "Mock",
		Model:       "m",
		RawRequest:  []byte(`{"prompt":"secret"}`),
		RawResponse: []byte(`{"reply":"secret"}`),
		ParsedText:  "secret",
	})
	storetest.WantOK(t, "RecordCall", err)

	n, err := st.PurgeLLMPrompts(ctx, nil)
	storetest.WantOK(t, "PurgeLLMPrompts", err)
	if n != 1 {
		t.Fatalf("purged = %d, want 1", n)
	}

	sqStore, ok := st.(*store)
	if !ok {
		t.Fatalf("unexpected store type %T", st)
	}
	var secureDelete int
	storetest.WantOK(t, "PRAGMA secure_delete", sqStore.w.QueryRowContext(ctx, "PRAGMA secure_delete").Scan(&secureDelete))
	if secureDelete != 0 {
		t.Fatalf("writer pool PRAGMA secure_delete = %d, want 0", secureDelete)
	}
}
