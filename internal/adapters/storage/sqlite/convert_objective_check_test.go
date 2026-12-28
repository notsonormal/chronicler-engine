package sqlite_test

import (
	"bytes"
	"database/sql"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// ageSchema sets an older version on a database that the program of today made. Below version 11
// it also takes away the columns that later migrations add, so that those migrations can run again.
func ageSchema(t *testing.T, raw *sql.DB, version int) {
	t.Helper()
	if version < 11 {
		execAll(t, raw, "ALTER TABLE llm_messages DROP COLUMN duration_ms")
	}
	if version < 10 {
		execAll(t, raw,
			"ALTER TABLE settings DROP COLUMN slot_objective_check",
			"ALTER TABLE mode_defaults DROP COLUMN objective_check_preset",
			"ALTER TABLE games DROP COLUMN preset_objective_check")
	}
	execAll(t, raw, fmt.Sprintf("PRAGMA user_version = %d", version))
}

func execAll(t *testing.T, raw *sql.DB, statements ...string) {
	t.Helper()
	for _, statement := range statements {
		_, err := raw.ExecContext(t.Context(), statement)
		memstore.WantOK(t, statement, err)
	}
}

// lines returns each row of the query as one line of SQL literals, so that a value and its
// storage type both show.
func lines(t *testing.T, raw *sql.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := raw.QueryContext(t.Context(), query, args...)
	memstore.WantOK(t, query, err)
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	memstore.WantOK(t, "columns", err)
	var out []string
	for rows.Next() {
		values := make([]any, len(cols))
		into := make([]any, len(cols))
		for i := range values {
			into[i] = &values[i]
		}
		memstore.WantOK(t, "scan", rows.Scan(into...))
		parts := make([]string, len(cols))
		for i, v := range values {
			parts[i] = fmt.Sprintf("%s=%T:%q", cols[i], v, fmt.Sprint(v))
		}
		out = append(out, strings.Join(parts, " "))
	}
	memstore.WantOK(t, "rows", rows.Err())
	return out
}

// tableShape is every row and column of a table that migration 10 makes again, with its columns,
// foreign keys, indexes and triggers.
func tableShape(t *testing.T, raw *sql.DB, table string) []string {
	t.Helper()
	out := lines(t, raw, "SELECT * FROM "+table+" ORDER BY id")
	out = append(out, lines(t, raw, "SELECT * FROM pragma_table_info(?)", table)...)
	out = append(out, lines(t, raw, "SELECT * FROM pragma_foreign_key_list(?)", table)...)
	return append(out, lines(t, raw, `SELECT type, name, sql FROM sqlite_master
		WHERE tbl_name = ? AND type IN ('index','trigger') ORDER BY name`, table)...)
}

// llmTableShape returns the pre-v11 rows, foreign keys, and indexes of llm_messages so
// migration 10's table rebuild can be verified independently of migration 11's added column.
func llmTableShape(t *testing.T, raw *sql.DB) []string {
	t.Helper()
	const cols = "id,game_id,role,kind,connection_name,provider,model,called_at,raw_request,raw_response,parsed_text,error_text,unprompted_entries"
	out := lines(t, raw, "SELECT "+cols+" FROM llm_messages ORDER BY id")
	out = append(out, lines(t, raw, "SELECT * FROM pragma_foreign_key_list(?)", "llm_messages")...)
	return append(out, lines(t, raw, `SELECT type, name, sql FROM sqlite_master
		WHERE tbl_name = ? AND type IN ('index','trigger') ORDER BY name`, "llm_messages")...)
}

// agedSettings describes the settings row and the presets of one older database.
type agedSettings struct {
	agents  string
	presets []string
}

// openVersionNine makes a database with the schema of the version before the Objective check.
func openVersionNine(t *testing.T, aged agedSettings) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	memstore.WantOK(t, "open raw", err)
	raw.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = raw.Close() })
	for _, m := range sqlite.Migrations() {
		if m.Version < 10 {
			execAll(t, raw, m.SQL)
		}
	}
	_, err = raw.ExecContext(t.Context(), `INSERT INTO settings(id,slot_narration,slot_quantifier,slot_impersonate,
		slot_options,text_check_mode,ignored_words,agents) VALUES(1,'c','c','','','disabled','[]',?)`, aged.agents)
	memstore.WantOK(t, "settings", err)
	execAll(t, raw, `INSERT INTO connections VALUES('c',0,'c','c','mock','m','','',0,0,0,0,0,'','[]',0)`)
	_, err = raw.ExecContext(t.Context(), `INSERT INTO mode_defaults VALUES('novel','sys-default','quant-default','imp-default','my-options')`)
	memstore.WantOK(t, "mode default", err)
	_, err = raw.ExecContext(t.Context(), `INSERT INTO games(id,world_key,persona_key,name,display_name,created_at,updated_at,
		narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_impersonate,preset_options,options_always_on,authors_note)
		VALUES(3,'alpha','hero-alpha','g','g','2026-01-02T03:04:05.000000000Z','2026-01-02T03:04:05.000000000Z','novel','third','past',
		'sys-default','quant-default','imp-default','my-options',0,'')`)
	memstore.WantOK(t, "game", err)
	execAll(t, raw, aged.presets...)
	execAll(t, raw, "PRAGMA user_version = 9")
	return raw, path
}

func openConverted(t *testing.T, path string) (ports.Store, string) {
	t.Helper()
	var logged bytes.Buffer
	st, err := sqlite.OpenSQLite(t.Context(), path, ports.Options{
		Shipped: memstore.DefaultShipped(), Log: slog.New(slog.NewTextHandler(&logged, nil)),
	})
	memstore.WantOK(t, "open the older database", err)
	t.Cleanup(func() { _ = st.Close() })
	return st, logged.String()
}

// Migration 10 makes the tables of presets and LLM messages again. Every row and column stays, so
// do the ids, and the next id is above every id the database ever gave out.
func TestOpeningAnOlderDatabaseKeepsEveryPresetAndLLMMessage(t *testing.T) {
	t.Parallel()
	insert := `INSERT INTO llm_messages(id,game_id,role,kind,connection_name,provider,model,called_at,raw_request,
		raw_response,parsed_text,error_text,unprompted_entries) VALUES`
	raw, path := openVersionNine(t, agedSettings{agents: `[{"name":"quantifier","agent_type":"quantifier","enabled":false}]`, presets: []string{
		`INSERT INTO presets VALUES('my-system','Mine','System','r','i','w','o','["novel"]',NULL,'long','{"temperature":0.5,"custom":{"top_k":20}}')`,
		`INSERT INTO presets VALUES('my-quantifier','Q','Quantifier','','','','','["novel","interactive_fiction"]',NULL,'','{}')`,
		`INSERT INTO presets VALUES('my-impersonate','I','Impersonate','r','','','','[]',NULL,'','{}')`,
		`INSERT INTO presets VALUES('my-options','O','Options','','i','','','["novel"]',5,'','{}')`,
		insert + `(2,NULL,'narrator','narration','n','mock','m','2026-01-01T00:00:00Z',NULL,NULL,'','',NULL),
			(3,3,'quantifier','quantifier','n','mock','m','t',X'7B7D',X'FF00FE','p','e','["a"]'),
			(5,3,'options','options','n','mock','m','t','text body',X'','p','',NULL),
			(8,3,'trigger','event','n','mock','m','t',NULL,NULL,'p','',NULL),
			(9,3,'memory','story_memory','n','mock','m','t',NULL,NULL,'p','',NULL),
			(10,3,'narrator','impersonate','n','mock','m','t',NULL,NULL,'p','',NULL),
			(12,3,'memory','rewrite','n','mock','m','t',NULL,NULL,'p','',NULL),
			(500,3,'narrator','narration','n','mock','m','t',NULL,NULL,'p','',NULL)`,
		// More messages than one batch of the conversion holds, with gaps in their ids.
		`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM n WHERE i < 249)
			INSERT INTO llm_messages(id,game_id,role,kind,connection_name,provider,model,called_at,parsed_text,error_text)
			SELECT 13 + i + i/10, 3, 'narrator', 'narration', 'n', 'mock', 'm', 't', 'p' || i, '' FROM n`,
		"DELETE FROM llm_messages WHERE id = 500",
	}})
	presets, calls := tableShape(t, raw, "presets"), llmTableShape(t, raw)

	st, _ := openConverted(t, path)

	if after := tableShape(t, raw, "presets"); !slices.Equal(presets, after) {
		t.Errorf("presets changed:\nbefore %s\nafter  %s", strings.Join(presets, "\n"), strings.Join(after, "\n"))
	}
	if after := llmTableShape(t, raw); !slices.Equal(calls, after) {
		t.Errorf("llm_messages changed:\nbefore %s\nafter  %s", strings.Join(calls, "\n"), strings.Join(after, "\n"))
	}
	if nonZero := lines(t, raw, "SELECT id FROM llm_messages WHERE duration_ms <> 0"); len(nonZero) != 0 {
		t.Errorf("migrated llm_messages with non-zero duration_ms: %v", nonZero)
	}
	if got := lines(t, raw, "PRAGMA foreign_key_check"); len(got) != 0 {
		t.Errorf("broken foreign keys: %v", got)
	}
	if got := lines(t, raw, "SELECT name FROM sqlite_master WHERE name LIKE '%_before'"); len(got) != 0 {
		t.Errorf("the old tables are left: %v", got)
	}

	fresh := filepath.Join(t.TempDir(), "new.db")
	newStore, err := sqlite.OpenSQLite(t.Context(), fresh, ports.Options{Shipped: memstore.DefaultShipped()})
	memstore.WantOK(t, "open a new database", err)
	memstore.WantOK(t, "close the new database", newStore.Close())
	rawFresh, err := sql.Open("sqlite", fresh)
	memstore.WantOK(t, "open raw", err)
	defer func() { _ = rawFresh.Close() }()
	const schema = "SELECT type, name, tbl_name, sql FROM sqlite_master ORDER BY type, name"
	if converted, made := lines(t, raw, schema), lines(t, rawFresh, schema); !slices.Equal(converted, made) {
		t.Errorf("schema of the converted database differs from a new one:\n%v\n%v", converted, made)
	}

	next, err := st.RecordCall(t.Context(), story.LLMMessage{Role: failure.ObjectiveCheck, Kind: story.CallObjectiveCheck})
	memstore.WantOK(t, "record an Objective check call", err)
	if next <= 500 {
		t.Errorf("next id = %d, want above 500, the highest the database gave out", next)
	}
	memstore.WantOK(t, "save an Objective check preset", st.SavePreset(t.Context(), preset.Preset{
		ID: "my-check", Name: "Check", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeNovel},
	}))
}

// The player of an older database has not chosen an Objective check: the Mode defaults and the
// Games get the built-in preset, also beside presets of the player, the slot stays empty, and the
// Agent is listed and switched on.
func TestOpeningAnOlderDatabaseSwitchesTheObjectiveCheckOn(t *testing.T) {
	t.Parallel()
	quantifier := settings.Agent{Name: "quantifier", AgentType: "quantifier", Enabled: false}
	check := settings.Agent{Name: "objective_check", AgentType: "objective_check", Enabled: true}
	for name, tc := range map[string]struct {
		agents string
		want   []settings.Agent
	}{
		"a list without it": {`[{"name":"quantifier","agent_type":"quantifier","enabled":false}]`, []settings.Agent{quantifier, check}},
		"a list with it": {`[{"name":"mine","agent_type":"objective_check","enabled":false}]`,
			[]settings.Agent{{Name: "mine", AgentType: "objective_check"}}},
		"an empty list":   {`[]`, []settings.Agent{}},
		"a stored null":   {`null`, []settings.Agent{}},
		"not a list":      {`{"a":1}`, nil},
		"a list of texts": {`["quantifier"]`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			raw, path := openVersionNine(t, agedSettings{agents: tc.agents, presets: []string{
				`INSERT INTO presets VALUES('my-options','O','Options','','i','','','["novel"]',5,'','{}')`,
			}})
			st, logged := openConverted(t, path)

			if tc.want == nil {
				got := lines(t, raw, "SELECT agents FROM settings")
				if want := lines(t, raw, "SELECT ? AS agents", tc.agents); !slices.Equal(got, want) {
					t.Errorf("agents = %v, want the unreadable value %v", got, want)
				}
				if !strings.Contains(logged, "the stored list of Agents cannot be read") {
					t.Errorf("log = %q", logged)
				}
				return
			}
			s, err := st.Settings(t.Context())
			memstore.WantOK(t, "Settings", err)
			if !slices.Equal(s.Agents, tc.want) {
				t.Errorf("agents = %+v, want %+v", s.Agents, tc.want)
			}
			if s.Slots.ObjectiveCheck != "" {
				t.Errorf("slot = %q, want empty", s.Slots.ObjectiveCheck)
			}
			if got := s.ModeDefaults[world.ModeNovel]; got.ObjectiveCheck != "objective_check_default" || got.Options != "my-options" {
				t.Errorf("Mode defaults = %+v", got)
			}
			g, err := st.Game(t.Context(), 3)
			memstore.WantOK(t, "Game", err)
			if got := g.Settings.Presets; got.ObjectiveCheck != "objective_check_default" || got.Options != "my-options" {
				t.Errorf("Game presets = %+v", got)
			}
		})
	}
}

// A write that fails is not an unreadable value: the open fails, and the database stays as it was.
// So does a delete that removes nothing: the old LLM messages are not dropped before all have moved.
func TestAFailedWriteOfTheObjectiveCheckConversionLeavesTheOldVersion(t *testing.T) {
	t.Parallel()
	const options = `INSERT INTO presets VALUES('my-options','O','Options','','i','','','["novel"]',5,'','{}')`
	const call = `INSERT INTO llm_messages(id,role,kind,connection_name,provider,model,called_at,parsed_text,error_text)
		VALUES(1,'narrator','narration','n','mock','m','t','p','')`
	const full, fullText = "ABORT, 'the disk is full'", "the disk is full"
	for name, c := range map[string]struct {
		rows  []string
		write string // the write that fails
		raise string
		want  string
	}{
		"the Agent list":   {write: "UPDATE ON settings", raise: full, want: fullText},
		"the LLM messages": {rows: []string{call}, write: "DELETE ON llm_messages", raise: full, want: fullText},
		"a message that stays": {
			rows: []string{call}, write: "DELETE ON llm_messages", raise: "IGNORE", want: "LLM messages are left to move",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			raw, path := openVersionNine(t, agedSettings{
				agents:  `[{"name":"quantifier","agent_type":"quantifier","enabled":true}]`,
				presets: append([]string{options}, c.rows...),
			})
			execAll(t, raw, "CREATE TRIGGER no_write BEFORE "+c.write+" BEGIN SELECT RAISE("+c.raise+"); END")
			const schema = "SELECT type, name, sql FROM sqlite_master ORDER BY type, name"
			before := lines(t, raw, schema)

			_, err := sqlite.OpenSQLite(t.Context(), path, ports.Options{Shipped: memstore.DefaultShipped()})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("open = %v, want an error with %q", err, c.want)
			}
			if got := lines(t, raw, "PRAGMA user_version"); !strings.HasSuffix(got[0], `"9"`) {
				t.Errorf("version after a failed conversion = %v, want 9", got)
			}
			if after := lines(t, raw, schema); !slices.Equal(before, after) {
				t.Errorf("the schema changed:\n%v\n%v", before, after)
			}
		})
	}
}
