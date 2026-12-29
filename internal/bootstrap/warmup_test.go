package bootstrap_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

// serveSignal keeps the log and closes `serving` at the line that says the engine listens.
type serveSignal struct {
	mu      sync.Mutex
	text    strings.Builder
	once    sync.Once
	serving chan struct{}
}

func (s *serveSignal) logged() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.String()
}

func (s *serveSignal) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.text.Write(p)
	if strings.Contains(string(p), "msg=serving") {
		s.once.Do(func() { close(s.serving) })
	}
	return len(p), nil
}

// setStoredTextCheckMode rewrites the temporary data folder's settings.json with a Text Check mode.
func setStoredTextCheckMode(t *testing.T, dir, mode string) {
	t.Helper()
	path := filepath.Join(dir, "settings.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	s["text_check"] = map[string]any{"mode": mode, "ignored_words": []string{}}
	raw, err = json.MarshalIndent(s, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// warmUpConfig is a config whose text checker writes the marker file when it starts.
func warmUpConfig(t *testing.T, mode string) (cfg bootstrap.Config, marker string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake helper is a shell script")
	}
	dir := t.TempDir()
	marker = filepath.Join(dir, "started")
	cfg = config(t)
	cfg.Addr = "127.0.0.1:0"
	mockDir := mockData(t)
	cfg.DataDirs = []string{mockDir}
	cfg.TextCheckerBin = filepath.Join(dir, "harper-ls")
	if err := os.WriteFile(cfg.TextCheckerBin, []byte("#!/bin/sh\ntouch "+marker+"\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	setStoredTextCheckMode(t, mockDir, mode)
	return cfg, marker
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestWithTextCheckOnTheHelperStartsBeforeTheEngineListens(t *testing.T) {
	t.Parallel()
	cfg, marker := warmUpConfig(t, "spell")
	startEngine(t, cfg)
	if !exists(marker) {
		t.Error("the helper did not start before the engine listened with Text Check on")
	}
}

func TestWithTextCheckOffTheHelperDoesNotStart(t *testing.T) {
	t.Parallel()
	cfg, marker := warmUpConfig(t, "disabled")
	startEngine(t, cfg)
	if exists(marker) {
		t.Error("the helper started with Text Check off")
	}
}

func TestWarmUpWarnsAndServesWhenTheSettingsCannotBeRead(t *testing.T) {
	t.Parallel()
	cfg, marker := warmUpConfig(t, "spell")
	ctx := context.Background()
	app, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM settings"); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	logged := startEngine(t, cfg)
	if !strings.Contains(logged, "could not read settings for the text check warm-up") {
		t.Errorf("the log lacks the warm-up warning:\n%s", logged)
	}
	if exists(marker) {
		t.Error("the helper started although the settings read failed")
	}
}
