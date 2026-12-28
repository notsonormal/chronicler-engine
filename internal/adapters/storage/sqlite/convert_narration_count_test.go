package sqlite_test

import (
	"bytes"
	"database/sql"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// Migration 9 fills narration_count in every Swipe of every Message, not only the active
// Swipes: the count before a Message comes from the active Swipes before it, and each Swipe of
// the Message adds one for itself when its kind counts. The active opening Swipe is the authored
// one even when a newer Retry is the last. An unreadable state stays as it is, with one log line
// for its Game; other Games still open.
func TestOpeningAnOlderDatabaseFillsNarrationCountInEverySwipe(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	shipped := memstore.DefaultShipped()
	dbPath := filepath.Join(t.TempDir(), "old.db")
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	memstore.WantOK(t, "open", err)

	newGame := func(name string) ident.GameID {
		id, err := st.CreateGame(ctx, story.NewGame{
			WorldKey: "beta", PersonaKey: "traveler-free", Name: name, DisplayName: name,
			Settings: memstore.SampleGameSettings(),
		})
		memstore.WantOK(t, "create "+name, err)
		return id
	}
	good := newGame("counts")
	bad := newGame("unreadable")

	badOpening, err := st.Story(ctx, bad)
	memstore.WantOK(t, "read the unreadable opening", err)
	memstore.WantOK(t, "retry the unreadable opening", st.Update(ctx, bad, func(tx ports.GameTx) error {
		_, err := tx.AddSwipe(badOpening[0].ID, story.NewSwipe{
			Text: "The opening retold.", State: memstore.SampleSwipeState("yard"),
		})
		return err
	}))
	opening, err := st.Story(ctx, good)
	memstore.WantOK(t, "read opening", err)
	memstore.WantOK(t, "retry opening", st.Update(ctx, good, func(tx ports.GameTx) error {
		if _, err := tx.AddSwipe(opening[0].ID, story.NewSwipe{
			Text: "The opening retold.", State: memstore.SampleSwipeState("yard"),
		}); err != nil {
			return err
		}
		// Keep the authored opening Swipe active while the newer Retry stays last.
		return tx.SwitchSwipe(opening[0].ID, 0)
	}))
	var narrationID ident.MessageID
	memstore.WantOK(t, "write narration", st.Update(ctx, good, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "One.", State: memstore.SampleSwipeState("yard")},
		})
		if err == nil {
			narrationID = ids[0]
		}
		return err
	}))
	memstore.WantOK(t, "retry narration", st.Update(ctx, good, func(tx ports.GameTx) error {
		_, err := tx.AddSwipe(narrationID, story.NewSwipe{
			Text: "One, retried.", State: memstore.SampleSwipeState("yard"),
		})
		return err
	}))
	memstore.WantOK(t, "write input", st.Update(ctx, good, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageTypedInput,
			Swipe: story.NewSwipe{Text: "I wait.", State: memstore.SampleSwipeState("yard")},
		})
		return err
	}))
	memstore.WantOK(t, "write event", st.Update(ctx, good, func(tx ports.GameTx) error {
		_, err := tx.AddEvent(story.NewMessage{
			Kind:  story.MessageEventNarration,
			Swipe: story.NewSwipe{Text: "An event.", State: memstore.SampleSwipeState("yard")},
		})
		return err
	}))
	memstore.WantOK(t, "close", st.Close())

	raw, err := sql.Open("sqlite", dbPath)
	memstore.WantOK(t, "open raw", err)
	_, err = raw.ExecContext(ctx, `UPDATE swipes SET state = json_remove(state, '$.narration_count')`)
	memstore.WantOK(t, "drop narration_count", err)
	_, err = raw.ExecContext(ctx, `UPDATE swipes SET state = '"halfway"' WHERE message_id =
		(SELECT id FROM messages WHERE game_id = ? AND kind = 'opening_narration') AND idx = 0`, int64(bad))
	memstore.WantOK(t, "corrupt the unreadable Game", err)
	_, err = raw.ExecContext(ctx, `UPDATE swipes SET state = 'null' WHERE message_id =
		(SELECT id FROM messages WHERE game_id = ? AND kind = 'opening_narration') AND idx = 1`, int64(bad))
	memstore.WantOK(t, "null the second unreadable Swipe", err)
	ageSchema(t, raw, 8)
	memstore.WantOK(t, "close raw", raw.Close())

	var logged bytes.Buffer
	reopened, err := sqlite.OpenSQLite(ctx, dbPath,
		ports.Options{Shipped: shipped, Log: slog.New(slog.NewTextHandler(&logged, nil))})
	memstore.WantOK(t, "reopen the older database", err)
	t.Cleanup(func() { _ = reopened.Close() })

	msgs, err := reopened.Story(ctx, good)
	memstore.WantOK(t, "read the converted Game", err)
	want := [][]int{{0, 1}, {1, 1}, {1}, {1}}
	if len(msgs) != len(want) {
		t.Fatalf("got %d Messages, want %d", len(msgs), len(want))
	}
	for i, msg := range msgs {
		if len(msg.Swipes) != len(want[i]) {
			t.Fatalf("Message %d has %d Swipes, want %d", i, len(msg.Swipes), len(want[i]))
		}
		for j, sw := range msg.Swipes {
			if sw.State.NarrationCount != want[i][j] {
				t.Errorf("Message %d Swipe %d narration_count = %d, want %d",
					i, j, sw.State.NarrationCount, want[i][j])
			}
		}
	}

	if _, err := reopened.Story(ctx, bad); err == nil {
		t.Fatal("the Game with an unreadable Swipe state was read")
	}
	log := logged.String()
	wantLog := "the Narration count of a Game cannot be converted and stays as it is\" game=" + bad.String()
	if strings.Count(log, "the Narration count of a Game cannot be converted") != 1 || !strings.Contains(log, wantLog) {
		t.Errorf("logged:\n%s\nwant one line containing %q", log, wantLog)
	}

	check, err := sql.Open("sqlite", dbPath)
	memstore.WantOK(t, "open raw after conversion", err)
	defer func() { _ = check.Close() }()
	rows, err := check.QueryContext(ctx, `SELECT s.state FROM swipes s JOIN messages m ON m.id = s.message_id
		WHERE m.game_id = ? AND m.kind = 'opening_narration' ORDER BY s.idx`, int64(bad))
	memstore.WantOK(t, "read unreadable states", err)
	defer func() { _ = rows.Close() }()
	var states []string
	for rows.Next() {
		var state string
		memstore.WantOK(t, "scan unreadable state", rows.Scan(&state))
		states = append(states, state)
	}
	memstore.WantOK(t, "finish unreadable states", rows.Err())
	wantStates := []string{`"halfway"`, `null`}
	if len(states) != len(wantStates) || states[0] != wantStates[0] || states[1] != wantStates[1] {
		t.Errorf("unreadable Swipe states = %v, want %v", states, wantStates)
	}
}

// A write that fails is not an unreadable value: the database keeps its old version, so that the
// next start converts it again.
func TestAFailedWriteOfTheNarrationCountLeavesTheOldVersion(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	opts := ports.Options{Shipped: memstore.DefaultShipped()}
	dbPath := filepath.Join(t.TempDir(), "old.db")
	st, err := sqlite.OpenSQLite(ctx, dbPath, opts)
	memstore.WantOK(t, "open", err)
	_, err = st.CreateGame(ctx, story.NewGame{
		WorldKey: "beta", PersonaKey: "traveler-free", Name: "game", DisplayName: "game",
		Settings: memstore.SampleGameSettings(),
	})
	memstore.WantOK(t, "create", err)
	memstore.WantOK(t, "close", st.Close())

	raw, err := sql.Open("sqlite", dbPath)
	memstore.WantOK(t, "open raw", err)
	defer func() { _ = raw.Close() }()
	ageSchema(t, raw, 8)
	_, err = raw.ExecContext(ctx, `CREATE TRIGGER no_write BEFORE UPDATE ON swipes
		BEGIN SELECT RAISE(ABORT, 'the disk is full'); END`)
	memstore.WantOK(t, "refuse writes", err)

	if _, err := sqlite.OpenSQLite(ctx, dbPath, opts); err == nil || !strings.Contains(err.Error(), "the disk is full") {
		t.Fatalf("open = %v, want the failed write", err)
	}
	var version int
	memstore.WantOK(t, "read the version", raw.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 8 {
		t.Errorf("version = %d after a failed conversion, want 8", version)
	}
}
