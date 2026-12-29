package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func TestParseServerFlagsWithoutInstanceMatchesDefaults(t *testing.T) {
	t.Parallel()
	noEnv := func(string) (string, bool) { return "", false }
	var errBuf bytes.Buffer

	cfg, _, err := parseServerFlags(nil, noEnv, &errBuf)
	if err != nil {
		t.Fatalf("parseServerFlags: %v", err)
	}
	want := bootstrap.DefaultConfig()
	if cfg.Addr != want.Addr || cfg.DBPath != want.DBPath || !slices.Equal(cfg.DataDirs, want.DataDirs) ||
		cfg.World != want.World || cfg.Persona != want.Persona || cfg.StorageMode != want.StorageMode {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestParseServerFlagsInstanceFileAndFlagOverrides(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	instPath := filepath.Join(dir, "instance.json")
	raw, err := json.Marshal(map[string]any{
		"address":          "127.0.0.1:4100",
		"storage_mode":     "sqlite",
		"database":         "db/inst.sqlite",
		"data_dirs":        []string{"data-a", "data-b"},
		"starting_world":   "the_pk_girl",
		"starting_persona": "jake_calloway",
		"store_prompts":    false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(instPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	noEnv := func(string) (string, bool) { return "", false }
	var errBuf bytes.Buffer

	// Instance file alone provides all values and resolves relative paths against dir.
	fromFile, _, err := parseServerFlags([]string{"-instance", instPath}, noEnv, &errBuf)
	if err != nil {
		t.Fatalf("parseServerFlags(-instance): %v", err)
	}
	if fromFile.Addr != "127.0.0.1:4100" {
		t.Errorf("Addr = %q", fromFile.Addr)
	}
	if fromFile.DBPath != filepath.Join(dir, "db", "inst.sqlite") {
		t.Errorf("DBPath = %q", fromFile.DBPath)
	}
	if !slices.Equal(fromFile.DataDirs, []string{filepath.Join(dir, "data-a"), filepath.Join(dir, "data-b")}) {
		t.Errorf("DataDirs = %v", fromFile.DataDirs)
	}
	if fromFile.World != "the_pk_girl" || fromFile.Persona != "jake_calloway" {
		t.Errorf("World/Persona = (%q, %q)", fromFile.World, fromFile.Persona)
	}
	if fromFile.StorePrompts == nil || *fromFile.StorePrompts {
		t.Errorf("StorePrompts = %v, want false", fromFile.StorePrompts)
	}

	// Explicit flags win over the instance file (including empty -world="").
	overridden, _, err := parseServerFlags([]string{
		"-instance", instPath,
		"-addr", "127.0.0.1:5000",
		"-data", "/override/data",
		"-db", "/override/db.sqlite",
		"-world", "",
		"-persona", "rider",
	}, noEnv, &errBuf)
	if err != nil {
		t.Fatalf("parseServerFlags with overrides: %v", err)
	}
	if overridden.Addr != "127.0.0.1:5000" {
		t.Errorf("overridden Addr = %q", overridden.Addr)
	}
	if !slices.Equal(overridden.DataDirs, []string{"/override/data"}) {
		t.Errorf("overridden DataDirs = %v", overridden.DataDirs)
	}
	if overridden.DBPath != "/override/db.sqlite" {
		t.Errorf("overridden DBPath = %q", overridden.DBPath)
	}
	if overridden.World != "" || overridden.Persona != "rider" {
		t.Errorf("overridden World/Persona = (%q, %q)", overridden.World, overridden.Persona)
	}
	if overridden.StorePrompts == nil || *overridden.StorePrompts {
		t.Errorf("StorePrompts should remain false from instance file, got %v", overridden.StorePrompts)
	}
}

func TestParseServerFlagsRejectsInvalidInstanceFile(t *testing.T) {
	t.Parallel()
	noEnv := func(string) (string, bool) { return "", false }
	var errBuf bytes.Buffer
	missing := filepath.Join(t.TempDir(), "nope.json")

	if _, _, err := parseServerFlags([]string{"-instance", missing}, noEnv, &errBuf); err == nil {
		t.Fatal("expected error for missing instance file")
	}
	if !strings.Contains(errBuf.String(), missing) {
		t.Errorf("stderr %q does not name %q", errBuf.String(), missing)
	}
}
