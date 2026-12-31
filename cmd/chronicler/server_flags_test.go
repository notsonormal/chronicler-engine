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

func TestParseServerFlagsWithoutConfigMatchesDefaults(t *testing.T) {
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

func TestParseServerFlagsConfigFileAndFlagOverrides(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "server.json")
	raw, err := json.Marshal(map[string]any{
		"address":          "127.0.0.1:4100",
		"storage_mode":     "sqlite",
		"database":         "./db/inst.sqlite",
		"data_dirs":        []string{"./data-a", "data-b/"},
		"starting_world":   "the_pk_girl",
		"starting_persona": "jake_calloway",
		"store_prompts":    false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	noEnv := func(string) (string, bool) { return "", false }
	var errBuf bytes.Buffer

	fromFile, _, err := parseServerFlags([]string{"-config", cfgPath}, noEnv, &errBuf)
	if err != nil {
		t.Fatalf("parseServerFlags(-config): %v", err)
	}
	if fromFile.Addr != "127.0.0.1:4100" {
		t.Errorf("Addr = %q", fromFile.Addr)
	}
	if fromFile.DBPath != filepath.Join("db", "inst.sqlite") {
		t.Errorf("DBPath = %q, want %q", fromFile.DBPath, filepath.Join("db", "inst.sqlite"))
	}
	if !slices.Equal(fromFile.DataDirs, []string{"data-a", "data-b"}) {
		t.Errorf("DataDirs = %v, want [data-a data-b]", fromFile.DataDirs)
	}
	if fromFile.World != "the_pk_girl" || fromFile.Persona != "jake_calloway" {
		t.Errorf("World/Persona = (%q, %q)", fromFile.World, fromFile.Persona)
	}
	if fromFile.StorePrompts == nil || *fromFile.StorePrompts {
		t.Errorf("StorePrompts = %v, want false", fromFile.StorePrompts)
	}

	overridden, _, err := parseServerFlags([]string{
		"-config", cfgPath,
		"-addr", "127.0.0.1:5000",
		"-storage-mode", "browser",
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
	if overridden.StorageMode != bootstrap.StorageBrowser {
		t.Errorf("overridden StorageMode = %q, want %q", overridden.StorageMode, bootstrap.StorageBrowser)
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
		t.Errorf("StorePrompts should remain false from server config, got %v", overridden.StorePrompts)
	}
}

func TestParseServerFlagsRejectsInvalidConfig(t *testing.T) {
	t.Parallel()
	noEnv := func(string) (string, bool) { return "", false }
	var errBuf bytes.Buffer
	missing := filepath.Join(t.TempDir(), "nope.json")

	if _, _, err := parseServerFlags([]string{"-config", missing}, noEnv, &errBuf); err == nil {
		t.Fatal("expected error for missing server config")
	}
	if !strings.Contains(errBuf.String(), missing) {
		t.Errorf("stderr %q does not name %q", errBuf.String(), missing)
	}
}

func TestParseServerFlagsExtraDataDirs(t *testing.T) {
	t.Parallel()
	sep := string(os.PathListSeparator)
	dir := t.TempDir()
	extraA := filepath.Join(dir, "extra-a")
	extraB := filepath.Join(dir, "extra-b")
	cfgPath := filepath.Join(dir, "server.json")
	raw, err := json.Marshal(map[string]any{
		"data_dirs": []string{"data", extraA},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	absDefaultData, err := filepath.Abs("data")
	if err != nil {
		t.Fatal(err)
	}

	envWith := func(extra string) func(string) (string, bool) {
		return func(key string) (string, bool) {
			if key == "CHRONICLER_EXTRA_DATA_DIRS" {
				return extra, true
			}
			return "", false
		}
	}

	var errBuf bytes.Buffer

	single, _, err := parseServerFlags(nil, envWith(extraA), &errBuf)
	if err != nil {
		t.Fatalf("single extra dir: %v", err)
	}
	if !slices.Equal(single.DataDirs, []string{"data", extraA}) {
		t.Errorf("single DataDirs = %v, want [data %s]", single.DataDirs, extraA)
	}

	multiRaw := strings.Join([]string{
		"  ",
		absDefaultData,
		" " + extraA + string(filepath.Separator) + " ",
		"",
		extraB,
		extraA,
	}, sep)
	multi, _, err := parseServerFlags(nil, envWith(multiRaw), &errBuf)
	if err != nil {
		t.Fatalf("multi extra dirs: %v", err)
	}
	if !slices.Equal(multi.DataDirs, []string{"data", extraA, extraB}) {
		t.Errorf("multi DataDirs = %v, want [data %s %s]", multi.DataDirs, extraA, extraB)
	}

	fromCfg, _, err := parseServerFlags([]string{"-config", cfgPath}, envWith(extraA+sep+extraB), &errBuf)
	if err != nil {
		t.Fatalf("config + extra dirs: %v", err)
	}
	if !slices.Equal(fromCfg.DataDirs, []string{"data", extraA, extraB}) {
		t.Errorf("config + extra DataDirs = %v, want [data %s %s]", fromCfg.DataDirs, extraA, extraB)
	}

	overrideBase := filepath.Join(dir, "custom-data")
	fromData, _, err := parseServerFlags(
		[]string{"-config", cfgPath, "-data", overrideBase},
		envWith(overrideBase+string(filepath.Separator)+sep+extraB),
		&errBuf,
	)
	if err != nil {
		t.Fatalf("-data + extra dirs: %v", err)
	}
	if !slices.Equal(fromData.DataDirs, []string{overrideBase, extraB}) {
		t.Errorf("-data + extra DataDirs = %v, want [%s %s]", fromData.DataDirs, overrideBase, extraB)
	}
}

func TestParseServerFlagsIgnoresTestDemoOverrideInNormalBuild(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "demo.json")
	raw, err := json.Marshal(map[string]any{
		"demo": map[string]any{
			"enabled": true,
			"connection": map[string]any{
				"id":       "demo",
				"name":     "Demo",
				"provider": "openrouter",
				"model":    "deepseek/deepseek-v4.1-flash",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	envWithOverride := func(key string) (string, bool) {
		switch key {
		case "CHRONICLER_TEST_DEMO_BASE_URL", "CHRONICLER_TEST_DEMO_VISITOR_BASE_URL":
			return "http://127.0.0.1:9999", true
		default:
			return "", false
		}
	}
	var errBuf bytes.Buffer
	cfg, _, err := parseServerFlags([]string{"-config", cfgPath}, envWithOverride, &errBuf)
	if err != nil {
		t.Fatalf("parseServerFlags: %v", err)
	}
	if cfg.Demo.BaseURLOverride != "" || cfg.Demo.HTTPClient != nil {
		t.Fatalf("normal build applied test override: BaseURLOverride=%q HTTPClient=%v", cfg.Demo.BaseURLOverride, cfg.Demo.HTTPClient)
	}
}
