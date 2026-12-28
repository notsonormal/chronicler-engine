package harper

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

type syncLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestCheckerLogsRestartAndFinalFailureWithoutPlayerText(t *testing.T) {
	t.Parallel()
	const storySentinel = "PRIVATE_PLAYER_STORY_SENTINEL_XYZ"

	var buf syncLogBuffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	missing := New(Config{BinaryPath: filepath.Join(t.TempDir(), "missing-harper-ls"), Log: log})
	defer func() { _ = missing.Close() }()
	if _, err := missing.Check(context.Background(), storySentinel, settings.TextCheckSpell, nil); err == nil {
		t.Fatal("expected missing binary error")
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	crashing := New(Config{
		BinaryPath:   exe,
		InitTimeout:  5 * time.Second,
		CheckTimeout: 5 * time.Second,
		Log:          log,
		extraEnv:     []string{"GO_TEST_FAKE_LSP=1"},
	})
	defer func() { _ = crashing.Close() }()
	if _, err := crashing.Check(context.Background(), "ALWAYS_CRASH "+storySentinel, settings.TextCheckSpell, nil); err == nil {
		t.Fatal("expected error after double crash")
	}

	out := buf.String()
	for _, want := range []string{
		`level=ERROR msg="harper-ls check failed" restarts=0`,
		`level=WARN msg="harper-ls check failed; restarting helper" restarts=1`,
		`level=ERROR msg="harper-ls check failed" restarts=1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, storySentinel) {
		t.Fatalf("player text leaked in harper logs:\n%s", out)
	}
}
