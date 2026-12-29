package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func TestRunExportFlags(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantSub  string
	}{
		{name: "missing_db", args: []string{"--game", "1"}, wantCode: 2, wantSub: "--db is required"},
		{name: "missing_game", args: []string{"--db", "x.db"}, wantCode: 2, wantSub: "--game (or --list-games) is required"},
		{name: "both_list_and_game", args: []string{"--db", "x.db", "--list-games", "--game", "1"}, wantCode: 2, wantSub: "cannot be used together"},
		{name: "unexpected_positional", args: []string{"--db", "x.db", "--game", "1", "extra"}, wantCode: 2, wantSub: "unexpected arguments"},
		{name: "help", args: []string{"--help"}, wantCode: 0, wantSub: "usage: chronicler export"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := runExport(tc.args, &out, &errBuf)
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d; stderr=%s", code, tc.wantCode, errBuf.String())
			}
			if !strings.Contains(errBuf.String(), tc.wantSub) {
				t.Fatalf("stderr = %q, want substring %q", errBuf.String(), tc.wantSub)
			}
		})
	}
}

// runExportOK runs the export command in this process and fails the test unless it exits 0.
func runExportOK(t *testing.T, args ...string) (stdout string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	if code := runExport(args, &out, &errBuf); code != 0 {
		t.Fatalf("export %v exited %d: %s", args, code, errBuf.String())
	}
	return out.String()
}

// TestExportCLI runs the command through runExport, the function that main calls, so the test
// does not build a second binary.
func TestExportCLI(t *testing.T) {
	t.Parallel()

	// Missing DB fails non-zero and does not create the file.
	missingDB := filepath.Join(t.TempDir(), "missing.db")
	var out, errBuf bytes.Buffer
	if code := runExport([]string{"--db", missingDB, "--game", "1", "--data", "../../data"}, &out, &errBuf); code == 0 {
		t.Fatal("expected missing DB export to fail")
	}
	if _, err := os.Stat(missingDB); !os.IsNotExist(err) {
		t.Fatalf("missing DB file was created: err=%v", err)
	}

	// Initialize a real DB through bootstrap.Build (same path as server boot).
	dbPath := filepath.Join(t.TempDir(), "cli.db")
	dataDir := "../../data"
	app, err := bootstrap.Build(t.Context(), bootstrap.Config{
		DataDirs: []string{dataDir},
		DBPath:   dbPath,
		World:    "death_flag",
		Persona:  "leon_blackwood",
	})
	if err != nil {
		t.Fatalf("bootstrap.Build: %v", err)
	}
	gameID := app.Game
	if err := app.Close(); err != nil {
		t.Fatalf("app.Close: %v", err)
	}

	// --list-games returns the active Game.
	listOut := runExportOK(t, "--db", dbPath, "--data", dataDir, "--list-games")
	var list bootstrap.GameList
	if err := json.Unmarshal([]byte(listOut), &list); err != nil {
		t.Fatalf("unmarshal list: %v\n%s", err, listOut)
	}
	if list.ActiveGameID == nil || *list.ActiveGameID != gameID || len(list.GameIDs) != 1 {
		t.Fatalf("unexpected GameList: %+v (want active %d)", list, gameID)
	}

	// --out writes valid GameExport JSON and leaves stdout empty.
	outPath := filepath.Join(t.TempDir(), "out.json")
	if stdout := runExportOK(t, "--db", dbPath, "--data", dataDir, "--game", "active", "--out", outPath); stdout != "" {
		t.Fatalf("expected empty stdout with --out, got %q", stdout)
	}
	fileBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read --out file: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(fileBytes, &decoded); err != nil {
		t.Fatalf("unmarshal out.json: %v", err)
	}
	if decoded["schema_version"] != float64(2) {
		t.Fatalf("schema_version = %v, want 2", decoded["schema_version"])
	}

	// Unknown game ID fails non-zero and does not create --out.
	badOut := filepath.Join(t.TempDir(), "bad.json")
	out.Reset()
	errBuf.Reset()
	if code := runExport([]string{"--db", dbPath, "--data", dataDir, "--game", "999", "--out", badOut}, &out, &errBuf); code == 0 {
		t.Fatal("expected unknown game export to fail")
	}
	if _, err := os.Stat(badOut); !os.IsNotExist(err) {
		t.Fatalf("failed export created %s", badOut)
	}
}
