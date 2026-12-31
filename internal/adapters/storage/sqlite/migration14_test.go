package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestMigration14MovesEachChatToTheActiveSwipeOfItsMessage(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "old.db")
	shipped := storetest.DefaultShipped()
	st, err := sqlite.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	storetest.WantOK(t, "open", err)
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "old chats", DisplayName: "Old chats", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)

	var openingID, secondID ident.MessageID
	storetest.WantOK(t, "prepare two Messages with two Swipes each", st.Update(ctx, gid, func(tx ports.GameTx) error {
		msgs, e := tx.Story()
		if e != nil {
			return e
		}
		openingID = msgs[0].ID
		if _, e := tx.AddSwipe(openingID, story.NewSwipe{Text: "Second opening swipe.", State: storetest.SampleSwipeState("yard")}); e != nil {
			return e
		}
		if e := tx.SwitchSwipe(openingID, 1); e != nil {
			return e
		}
		ids, e := tx.SaveText(story.NewMessage{Kind: story.MessageNarration, Swipe: story.NewSwipe{Text: "Second message, first swipe.", State: storetest.SampleSwipeState("yard")}})
		if e != nil {
			return e
		}
		secondID = ids[0]
		if _, e := tx.AddSwipe(secondID, story.NewSwipe{Text: "Second message, second swipe.", State: storetest.SampleSwipeState("yard")}); e != nil {
			return e
		}
		return tx.SwitchSwipe(secondID, 0)
	}))
	storetest.WantOK(t, "close", st.Close())

	raw, err := sql.Open("sqlite", path)
	storetest.WantOK(t, "open raw", err)
	raw.SetMaxOpenConns(1)
	ageSchema(t, raw, 13)
	execAll(t, raw,
		"INSERT INTO rewrite_chats(message_id) VALUES("+itoa(int(openingID))+"), ("+itoa(int(secondID))+")",
		`INSERT INTO rewrite_requests(id,message_id,seq,text,shown_draft) VALUES
			(40,`+itoa(int(openingID))+`,0,'opening request',1),
			(42,`+itoa(int(openingID))+`,1,'opening later request',0),
			(41,`+itoa(int(secondID))+`,0,'second request',0)`,
		`INSERT INTO rewrite_drafts(id,request_id,seq,text,used,created_at) VALUES
			(51,40,0,'opening draft one',1,'2026-02-03T04:05:06.000000000Z'),
			(52,40,1,'opening draft two',0,'2026-02-03T04:05:07.000000000Z'),
			(54,42,0,'opening later draft',0,'2026-02-03T04:05:08.000000000Z'),
			(53,41,0,'second draft',0,'2026-02-03T04:05:09.000000000Z')`)
	storetest.WantOK(t, "close raw", raw.Close())

	st, err = sqlite.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	storetest.WantOK(t, "reopen and migrate", err)
	t.Cleanup(func() { _ = st.Close() })

	chats, err := st.RewriteChats(ctx, gid)
	storetest.WantOK(t, "RewriteChats", err)
	openChat, ok := chats[openingID]
	if !ok || len(openChat.Requests) != 2 {
		t.Fatalf("opening chat = %+v, ok=%v; all=%+v", openChat, ok, chats)
	}
	req := openChat.Requests[0]
	if req.ID != 40 || req.Text != "opening request" || req.ShownDraft != 1 || len(req.Drafts) != 2 {
		t.Fatalf("opening request = %+v", req)
	}
	if d := req.Drafts[0]; d.ID != 51 || d.Text != "opening draft one" || !d.Used || d.CreatedAt.IsZero() {
		t.Fatalf("opening draft one = %+v", d)
	}
	if d := req.Drafts[1]; d.ID != 52 || d.Text != "opening draft two" || d.Used {
		t.Fatalf("opening draft two = %+v", d)
	}
	later := openChat.Requests[1]
	if later.ID != 42 || later.Text != "opening later request" || later.ShownDraft != 0 || len(later.Drafts) != 1 {
		t.Fatalf("opening later request = %+v", later)
	}
	if d := later.Drafts[0]; d.ID != 54 || d.Text != "opening later draft" || d.Used || d.CreatedAt.IsZero() {
		t.Fatalf("opening later draft = %+v", d)
	}
	secondChat, ok := chats[secondID]
	if !ok || len(secondChat.Requests) != 1 {
		t.Fatalf("second chat = %+v, ok=%v", secondChat, ok)
	}
	if req := secondChat.Requests[0]; req.ID != 41 || req.Text != "second request" || len(req.Drafts) != 1 || req.Drafts[0].ID != 53 {
		t.Fatalf("second request = %+v", req)
	}

	storetest.WantOK(t, "Switch second to its second Swipe", st.Update(ctx, gid, func(tx ports.GameTx) error {
		return tx.SwitchSwipe(secondID, 1)
	}))
	chats, err = st.RewriteChats(ctx, gid)
	storetest.WantOK(t, "RewriteChats after switching second", err)
	if _, ok := chats[secondID]; ok {
		t.Fatalf("chat shown on an inactive Swipe: %+v", chats)
	}
	if c, ok := chats[openingID]; !ok || len(c.Requests) != 2 || c.Requests[0].ID != 40 || c.Requests[1].ID != 42 {
		t.Fatalf("opening chat after switching second = %+v", chats[openingID])
	}
	storetest.WantOK(t, "Switch second back", st.Update(ctx, gid, func(tx ports.GameTx) error {
		return tx.SwitchSwipe(secondID, 0)
	}))
	if err := st.Close(); err != nil {
		t.Fatalf("close migrated store: %v", err)
	}

	raw, err = sql.Open("sqlite", path)
	storetest.WantOK(t, "open migrated raw", err)
	defer func() { _ = raw.Close() }()
	raw.SetMaxOpenConns(1)
	var version int
	storetest.WantOK(t, "read version", raw.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if want := len(sqlite.Migrations()); version != want {
		t.Fatalf("user_version = %d, want %d", version, want)
	}
	if got := lines(t, raw, "SELECT name FROM sqlite_master WHERE name='rewrite_chats'"); len(got) != 0 {
		t.Fatalf("old rewrite_chats table remains: %v", got)
	}
	type requestRow struct {
		id, messageID, swipeIdx, seq, shown int64
		text                                string
	}
	rows, err := raw.QueryContext(ctx, "SELECT id, message_id, swipe_idx, seq, text, shown_draft FROM rewrite_requests ORDER BY message_id, swipe_idx, seq")
	storetest.WantOK(t, "read requests", err)
	defer func() { _ = rows.Close() }()
	var gotRequests []requestRow
	for rows.Next() {
		var r requestRow
		storetest.WantOK(t, "scan request", rows.Scan(&r.id, &r.messageID, &r.swipeIdx, &r.seq, &r.text, &r.shown))
		gotRequests = append(gotRequests, r)
	}
	storetest.WantOK(t, "rows", rows.Err())
	if want := []requestRow{
		{40, int64(openingID), 1, 0, 1, "opening request"},
		{42, int64(openingID), 1, 1, 0, "opening later request"},
		{41, int64(secondID), 0, 0, 0, "second request"},
	}; !slices.Equal(gotRequests, want) {
		t.Fatalf("migrated requests = %+v, want %+v", gotRequests, want)
	}
	if got := lines(t, raw, "SELECT id, request_id, seq, text, used, created_at FROM rewrite_drafts ORDER BY id"); len(got) != 4 {
		t.Fatalf("migrated drafts = %v", got)
	}
	var fk string
	storetest.WantOK(t, "requests foreign key", raw.QueryRowContext(ctx,
		`SELECT group_concat("table" || '.' || "from" || '->' || "to", ',') FROM (
			SELECT "table", "from", "to" FROM pragma_foreign_key_list('rewrite_requests') ORDER BY "from" DESC)`).Scan(&fk))
	if fk != "swipes.swipe_idx->idx,swipes.message_id->message_id" {
		t.Fatalf("rewrite_requests foreign keys = %q", fk)
	}
	storetest.WantOK(t, "drafts foreign key", raw.QueryRowContext(ctx,
		`SELECT "table" || '.' || "from" || '->' || "to" FROM pragma_foreign_key_list('rewrite_drafts')`).Scan(&fk))
	if fk != "rewrite_requests.request_id->id" {
		t.Fatalf("rewrite_drafts foreign key = %q", fk)
	}
	execAll(t, raw, "PRAGMA foreign_keys = ON", "DELETE FROM messages WHERE id = "+itoa(int(secondID)))
	if got := lines(t, raw, "SELECT id FROM rewrite_requests ORDER BY id"); len(got) != 2 {
		t.Fatalf("requests after deleting its Message = %v", got)
	}
	if got := lines(t, raw, "SELECT id FROM rewrite_drafts ORDER BY id"); len(got) != 3 {
		t.Fatalf("drafts after deleting its Message = %v", got)
	}
}

func TestMigration14FailureKeepsVersion13AndRows(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "failed.db")
	shipped := storetest.DefaultShipped()
	st, err := sqlite.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	storetest.WantOK(t, "open", err)
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "failed migration", DisplayName: "Failed migration", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame", err)
	before, err := st.Story(ctx, gid)
	storetest.WantOK(t, "Story", err)
	msgID := before[0].ID
	storetest.WantOK(t, "close", st.Close())

	raw, err := sql.Open("sqlite", path)
	storetest.WantOK(t, "open raw", err)
	raw.SetMaxOpenConns(1)
	ageSchema(t, raw, 13)
	execAll(t, raw,
		"INSERT INTO rewrite_chats(message_id) VALUES("+itoa(int(msgID))+")",
		"INSERT INTO rewrite_requests(id,message_id,seq,text,shown_draft) VALUES(40,"+itoa(int(msgID))+",0,'keep request',0)",
		"INSERT INTO rewrite_drafts(id,request_id,seq,text,used,created_at) VALUES(51,40,0,'keep draft',1,'2026-02-03T04:05:06.000000000Z')",
		// The new foreign key to swipes refuses this active Swipe index while migration 14 inserts requests.
		"UPDATE messages SET active_swipe_index = 99 WHERE id = "+itoa(int(msgID)))
	shape := func(table, order string) []string {
		out := lines(t, raw, "SELECT * FROM "+table+" ORDER BY "+order)
		out = append(out, lines(t, raw, "SELECT * FROM pragma_table_info(?)", table)...)
		return append(out, lines(t, raw, "SELECT * FROM pragma_foreign_key_list(?)", table)...)
	}
	orders := map[string]string{"rewrite_chats": "message_id", "rewrite_requests": "id", "rewrite_drafts": "id"}
	beforeShape := map[string][]string{}
	for table, order := range orders {
		beforeShape[table] = shape(table, order)
	}
	beforeMsg := lines(t, raw, "SELECT id, active_swipe_index FROM messages ORDER BY id")
	storetest.WantOK(t, "close raw", raw.Close())

	st, err = sqlite.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	if err == nil {
		_ = st.Close()
		t.Fatal("OpenSQLite succeeded, want migration 14 to fail")
	}
	t.Logf("migration 14 failed as expected: %v", err)

	raw, err = sql.Open("sqlite", path)
	storetest.WantOK(t, "reopen raw", err)
	defer func() { _ = raw.Close() }()
	raw.SetMaxOpenConns(1)
	var version int
	storetest.WantOK(t, "read version", raw.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 13 {
		t.Fatalf("user_version = %d, want 13", version)
	}
	if got := lines(t, raw, "SELECT name FROM sqlite_master WHERE name IN ('rewrite_requests_before_per_swipe','rewrite_drafts_before_per_swipe')"); len(got) != 0 {
		t.Fatalf("migration 14 left renamed tables behind: %v", got)
	}
	for table, order := range orders {
		if got := shape(table, order); !slices.Equal(got, beforeShape[table]) {
			t.Fatalf("%s changed after failed migration 14:\n got: %v\nwant: %v", table, got, beforeShape[table])
		}
	}
	if got := lines(t, raw, "SELECT id, active_swipe_index FROM messages ORDER BY id"); !slices.Equal(got, beforeMsg) {
		t.Fatalf("messages changed after failed migration 14 = %v, want %v", got, beforeMsg)
	}
}
