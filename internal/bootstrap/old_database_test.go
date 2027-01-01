package bootstrap_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

const (
	migratedStoryFrame   = "Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality."
	migratedWritingStyle = "Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor."
)

func activeObjectives(game int) string {
	return fmt.Sprintf(`FROM messages m JOIN swipes s ON s.message_id=m.id AND s.idx=m.active_swipe_index,
		json_each(s.state, '$.objectives') o WHERE m.id=(SELECT MAX(id) FROM messages WHERE game_id=%d)`, game)
}

func objectiveCounts(game int) string {
	return "SELECT group_concat(state || '=' || n, ',') FROM (SELECT json_extract(o.value, '$.state') state, COUNT(*) n " +
		activeObjectives(game) + " GROUP BY 1 ORDER BY 1)"
}

func activeNarrationCount(game int) string {
	return fmt.Sprintf(`SELECT json_extract(s.state, '$.narration_count') FROM messages m
		JOIN swipes s ON s.message_id=m.id AND s.idx=m.active_swipe_index
		WHERE m.id=(SELECT MAX(id) FROM messages WHERE game_id=%d)`, game)
}

func currentObjectives(game int) string {
	return `SELECT group_concat(o.key || ' narrations=' || coalesce(json_extract(o.value, '$.narrations'), 0) ||
		' started_at=' || json_extract(o.value, '$.started_at'), ',') ` +
		activeObjectives(game) + " AND json_extract(o.value, '$.state')='current'"
}

// [docs/specs/games.md] SCENARIO: 59
func TestAnOlderDatabaseOpensWithItsGamesAndPlays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	raw, err := os.ReadFile(filepath.Join("testdata", "old_version_5.sql"))
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(t.TempDir(), "old.db")
	load, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := load.ExecContext(ctx, string(raw)); err != nil {
		_ = load.Close()
		t.Fatalf("load the SQL dump: %v", err)
	}
	var version int
	if err := load.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 5 {
		t.Fatalf("dump schema version = %d, want 5", version)
	}
	kept := []string{
		"SELECT * FROM presets ORDER BY id",
		"SELECT id, game_id, role, kind, connection_name, provider, model, called_at, raw_request, raw_response, parsed_text, error_text, unprompted_entries FROM llm_messages WHERE id<=20 ORDER BY id",
		"SELECT world_key, name, description, default_room_image, default_scenario_id, narrator_mode, perspective, tense, options_always_on, map_json, triggers, lorebook FROM worlds ORDER BY world_key",
	}
	before := make([][]string, len(kept))
	for i, query := range kept {
		before[i] = dumpRows(ctx, t, load, query)
	}
	if err := load.Close(); err != nil {
		t.Fatal(err)
	}

	sig := newStepSignal()
	app, err := bootstrap.Build(ctx, bootstrap.Config{
		DataDirs: []string{"../../data"}, DBPath: dbPath, World: "redmist_estate", Persona: "rider", Observer: sig,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := app.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	}()
	if app.Game != 5 {
		t.Fatalf("booted Game = %d, want the stored initial Game 5", app.Game)
	}

	facts := []struct{ query, want string }{
		{"SELECT group_concat(id || ':' || display_name || ':' || world_key, '|') FROM (SELECT * FROM games ORDER BY id)", "1:Cafe Run:the_pk_girl|2:Last Objective Run:the_pk_girl|3:Edited Copy Run:the_pk_girl_edited|4:Player World Run:riders_rest|5:Redmist Retry Run:redmist_estate"},
		{"SELECT group_concat(DISTINCT allow_room_change) FROM games", "0"},
		{"SELECT group_concat(game_id || ':' || active_swipe_index, '|') FROM (SELECT game_id, active_swipe_index FROM messages WHERE kind='opening_narration' ORDER BY game_id)", "1:3|2:2|3:0|4:0|5:1"},
		{"SELECT text FROM swipes WHERE message_id=(SELECT id FROM messages WHERE game_id=1 AND kind='opening_narration') AND idx=3", "The opening again, briefly."},
		{"SELECT instr(text, 'Early morning. Yes, things are not right.') FROM swipes WHERE message_id=(SELECT id FROM messages WHERE game_id=2 AND kind='opening_narration') AND idx=2", "1"},
		{"SELECT instr(text, 'The tires of your motorcycle roll to a halt on pavement.') FROM swipes WHERE message_id=(SELECT id FROM messages WHERE game_id=3 AND kind='opening_narration') AND idx=0", "1"},
		{"SELECT text FROM swipes WHERE message_id=(SELECT id FROM messages WHERE game_id=5 AND kind='opening_narration') AND idx=1", "The opening retold."},
		{"SELECT COUNT(*) FROM messages m JOIN swipes s ON s.message_id=m.id AND s.idx=m.active_swipe_index WHERE m.game_id=1 AND m.kind='event_narration' AND s.event_trigger_key='card_in_the_crowd'", "1"},
		{"SELECT group_concat(world_key || ':' || json_array_length(scenarios), '|') FROM (SELECT * FROM worlds ORDER BY world_key)", "redmist_estate:1|riders_rest:0|the_pk_girl_edited:2"},
		{"SELECT story_frame || '|' || writing_style FROM worlds WHERE world_key='the_pk_girl_edited'", migratedStoryFrame + "|" + migratedWritingStyle},
		{"SELECT story_frame || '|' || writing_style FROM worlds WHERE world_key='riders_rest'", migratedStoryFrame + "|" + migratedWritingStyle},
		{"SELECT COUNT(*) FROM games g JOIN presets p ON p.id=g.preset_system AND p.kind='System' JOIN mode_defaults md ON md.mode='interactive_fiction' AND md.system_preset=g.preset_system WHERE p.name='Old Custom System'", "5"},
		{"SELECT COUNT(*) FROM games g JOIN presets p ON p.id=g.preset_quantifier AND p.kind='Quantifier' JOIN mode_defaults md ON md.mode='interactive_fiction' AND md.quantifier_preset=g.preset_quantifier WHERE p.name='Old Custom Quantifier'", "5"},
		{"SELECT text_check_mode FROM settings", "spell"},
		{"SELECT COUNT(*) FROM games WHERE preset_objective_check='objective_check_default'", "5"},
		{"SELECT group_concat(objective_check_preset, '|') FROM mode_defaults", "objective_check_default|objective_check_default"},
		{"SELECT slot_objective_check FROM settings", ""},
		{"SELECT json_extract(a.value, '$.enabled') FROM settings s, json_each(s.agents) a WHERE json_extract(a.value, '$.name')='objective_check'", "1"},
		{"SELECT c.provider FROM settings s JOIN connections c ON c.id=s.slot_narration WHERE c.id=s.slot_quantifier", "Mock"},
		{"SELECT COUNT(*) FROM llm_messages", "20"},
		{"SELECT COUNT(*) FROM llm_messages WHERE duration_ms=0", "20"},
		{"SELECT group_concat(n, '|') FROM (SELECT m.game_id || ':' || COUNT(DISTINCT m.id) || '/' || COUNT(*) n FROM messages m JOIN swipes s ON s.message_id=m.id GROUP BY m.game_id ORDER BY m.game_id)", "1:6/9|2:11/13|3:1/2|4:1/1|5:1/2"},
		{"SELECT group_concat(room, '|') FROM (SELECT json_extract(s.state, '$.current_room_id') room FROM messages m JOIN swipes s ON s.message_id=m.id AND s.idx=m.active_swipe_index WHERE m.id IN (SELECT MAX(id) FROM messages GROUP BY game_id) ORDER BY m.game_id)", "center_plaza|ethans_den|mall_front|start|front_gates"},
		{"SELECT group_concat(a, '|') FROM (SELECT group_concat(s.authored, '' ORDER BY s.idx) a FROM messages m JOIN swipes s ON s.message_id=m.id WHERE m.kind='opening_narration' GROUP BY m.id ORDER BY m.game_id)", "1110|111|11|1|10"},
		{"SELECT COUNT(*) FROM messages m JOIN swipes s ON s.message_id=m.id WHERE m.kind<>'opening_narration' AND s.authored<>0", "0"},
		{activeNarrationCount(1), "3"},
		{activeNarrationCount(2), "5"},
		{activeNarrationCount(3), "0"},
		{activeNarrationCount(4), "0"},
		{activeNarrationCount(5), "1"},
		{objectiveCounts(1), "current=1,done=11,waiting=9"},
		{currentObjectives(1), "the_plaza narrations=0 started_at=3"},
		{objectiveCounts(2), "done=21"},
		{objectiveCounts(3), "current=1,waiting=17"},
		{currentObjectives(3), "an_evening_at_the_mall narrations=0 started_at=0"},
		{objectiveCounts(4), "<nil>"},
		{objectiveCounts(5), "<nil>"},
		{"SELECT json_extract(state, '$.objectives.the_roof.state') || ' ' || json_extract(state, '$.objectives.the_switch.state') FROM swipes WHERE message_id=16", "current done"},
		{"SELECT COUNT(*) FROM swipes WHERE json_type(state, '$.objective_progress') IS NOT NULL", "0"},
		{"SELECT json_extract(objectives, '$[0].needs') || json_extract(objectives, '$[1].needs') FROM worlds WHERE world_key='the_pk_girl_edited'", `[]["an_evening_at_the_mall"]`},
		{"SELECT group_concat(json_extract(s.value, '$.objectives'), '') FROM worlds w, json_each(w.scenarios) s WHERE w.world_key='the_pk_girl_edited'", `["an_evening_at_the_mall"]["ethan_and_rosa"]`},
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range facts {
		var got any
		if err := db.QueryRow(fact.query).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(got) != fact.want {
			t.Errorf("%s = %v, want %s", fact.query, got, fact.want)
		}
	}
	for i, query := range kept {
		if after := dumpRows(ctx, t, db, query); len(before[i]) == 0 || !slices.Equal(after, before[i]) {
			t.Errorf("%s changed:\nbefore %q\nafter  %q", query, before[i], after)
		}
	}
	worldCols := tableColumns(ctx, t, db, "worlds")
	if slices.Contains(worldCols, "global_rules") {
		t.Fatalf("worlds table still has global_rules column after migration: %v", worldCols)
	}
	if !slices.Contains(worldCols, "story_frame") || !slices.Contains(worldCols, "writing_style") {
		t.Fatalf("migrated worlds columns missing expected fields: %v", worldCols)
	}
	gameCols := tableColumns(ctx, t, db, "games")
	if !slices.Contains(gameCols, "allow_room_change") {
		t.Fatalf("migrated games columns missing allow_room_change: %v", gameCols)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	games := map[int]string{1: "Cafe Run", 2: "Last Objective Run", 3: "Edited Copy Run", 4: "Player World Run", 5: "Redmist Retry Run"}
	srv := httptest.NewServer(app.Handler)
	defer srv.Close()
	code, body := request(t, "GET", srv.URL+"/screen?parts=settings", nil)
	if code != http.StatusOK || !strings.Contains(body, `id="role-row-objective_check"`) ||
		!strings.Contains(body, `<option value="" selected>Same as Quantifier</option>`) {
		t.Errorf("the settings page does not show the Objective check Role: %d %s", code, body)
	}
	for id, name := range games {
		code, body = request(t, "POST", fmt.Sprintf("%s/games/%d/switch", srv.URL, id), nil)
		if code != http.StatusOK {
			t.Fatalf("switch to Game %d: %d %s", id, code, body)
		}
		code, body = request(t, "GET", srv.URL+"/screen?parts=header,story-log,visual-sidebar,failure-banner,status-display", nil)
		if code != http.StatusOK {
			t.Fatalf("screen of Game %d: %d %s", id, code, body)
		}
		if !strings.Contains(body, `<span class="game-name">`+name+`</span>`) || !strings.Contains(body, `id="visual-sidebar"`) {
			t.Errorf("screen of Game %d lacks its name %q or its sidebar", id, name)
		}
		if !strings.Contains(body, `data-status="idle"`) || strings.Contains(body, "failure-banner-role") {
			t.Errorf("screen of Game %d is not idle without a failure", id)
		}
		if !strings.Contains(body, `class="room-name"`) || strings.Contains(body, `room-btn`) || strings.Contains(body, "Change Room") {
			t.Errorf("screen of old Game %d does not show the Room name as plain text: %s", id, body)
		}
		command := fmt.Sprintf("Look around in Game %d.", id)
		code, body = request(t, "POST", srv.URL+"/action", url.Values{"command": {command}})
		if code != http.StatusOK {
			t.Fatalf("Action in Game %d: %d %s", id, code, body)
		}
		waitIdle(ctx, t, app, sig, ident.GameID(id))
		code, body = request(t, "GET", srv.URL+"/screen?parts=story-log,status-display,failure-banner", nil)
		if code != http.StatusOK {
			t.Fatalf("screen after Action in Game %d: %d %s", id, code, body)
		}
		if !strings.Contains(body, "[MockNarration] "+command) ||
			!strings.Contains(body, `data-status="idle"`) || strings.Contains(body, "failure-banner-role") {
			t.Errorf("Game %d failed after its Action", id)
		}
	}
}

func dumpRows(ctx context.Context, t *testing.T, db *sql.DB, query string) []string {
	t.Helper()
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		values, refs := make([]any, len(columns)), make([]any, len(columns))
		for i := range values {
			refs[i] = &values[i]
		}
		if err := rows.Scan(refs...); err != nil {
			t.Fatal(err)
		}
		var row strings.Builder
		for i, column := range columns {
			fmt.Fprintf(&row, "%s=%#v;", column, values[i])
		}
		out = append(out, row.String())
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func tableColumns(ctx context.Context, t *testing.T, db *sql.DB, table string) []string {
	t.Helper()
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	for rows.Next() {
		var cid, notnull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		cols = append(cols, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return cols
}
