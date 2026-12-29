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

	missingDB := filepath.Join(t.TempDir(), "missing.db")
	var out, errBuf bytes.Buffer
	if code := runExport([]string{"--db", missingDB, "--game", "1", "--data", "../../data"}, &out, &errBuf); code == 0 {
		t.Fatal("expected missing DB export to fail")
	}
	if _, err := os.Stat(missingDB); !os.IsNotExist(err) {
		t.Fatalf("missing DB file was created: err=%v", err)
	}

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

	listOut := runExportOK(t, "--db", dbPath, "--data", dataDir, "--list-games")
	var list bootstrap.GameList
	if err := json.Unmarshal([]byte(listOut), &list); err != nil {
		t.Fatalf("unmarshal list: %v\n%s", err, listOut)
	}
	if list.ActiveGameID == nil || *list.ActiveGameID != gameID || len(list.GameIDs) != 1 {
		t.Fatalf("unexpected GameList: %+v (want active %d)", list, gameID)
	}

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

func TestExportCLIUsesExtraDataDirs(t *testing.T) {
	t.Parallel()
	privateDir := t.TempDir()
	writeTestDataFile(t, privateDir, "worlds/obsidian_keep/world.json", `{
  "id": "obsidian_keep",
  "name": "Obsidian Keep",
  "description": "A basalt fortress.",
  "default_room_image": "",
  "map_file": "map.json",
  "characters_dir": "obsidian_keep",
  "scenarios": [
    {
      "id": "gate",
      "name": "At the Gate",
      "description": "Iron hinges.",
      "starting_room_id": "courtyard",
      "text": "{{user}} steps inside.",
      "characters": ["castellan"]
    }
  ]
}`)
	writeTestDataFile(t, privateDir, "worlds/obsidian_keep/map.json", `{
  "overworld": {
    "id": "obsidian_keep",
    "name": "Obsidian Keep",
    "regions": [
      {
        "id": "outer",
        "name": "Outer Ward",
        "rooms": [
          {
            "id": "courtyard",
            "name": "Courtyard",
            "description": "Wet flagstones.",
            "image_path": "",
            "exits": {},
            "items": []
          }
        ]
      }
    ]
  }
}`)
	writeTestDataFile(t, privateDir, "characters/obsidian_keep/castellan.json", `{
  "id": "castellan",
  "name": "Castellan Vane",
  "description": "Keeps the keys.",
  "personality": "Stern",
  "scenario": "",
  "secrets": "",
  "example_dialogue": "",
  "inventory": [],
  "relationships": []
}`)
	writeTestDataFile(t, privateDir, "personas/obsidian_keep/warden.json", `{
  "name": "Warden Mire",
  "description": "Sworn to the gate.",
  "personality": "Steady",
  "scenario": "",
  "secrets": "",
  "example_dialogue": "",
  "inventory": []
}`)

	dbPath := filepath.Join(t.TempDir(), "private.db")
	dataDir := "../../data"
	app, err := bootstrap.Build(t.Context(), bootstrap.Config{
		DataDirs: []string{dataDir, privateDir},
		DBPath:   dbPath,
		World:    "obsidian_keep",
		Persona:  "warden",
	})
	if err != nil {
		t.Fatalf("bootstrap.Build: %v", err)
	}
	if err := app.Close(); err != nil {
		t.Fatalf("app.Close: %v", err)
	}

	var out, errBuf bytes.Buffer
	env := func(key string) (string, bool) {
		if key == "CHRONICLER_EXTRA_DATA_DIRS" {
			return privateDir, true
		}
		return "", false
	}
	code := runExportWithEnv([]string{"--db", dbPath, "--data", dataDir, "--game", "active"}, env, &out, &errBuf)
	if code != 0 {
		t.Fatalf("runExportWithEnv exited %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), `"obsidian_keep"`) {
		t.Fatalf("export JSON missing obsidian_keep:\n%s", out.String())
	}
}

func writeTestDataFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
