package tlc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

func TestTheCommittedModelLogs(t *testing.T) {
	t.Parallel()
	gate.TLC(t)
	root := repoRoot(t)
	// Found by files, not by folders: scripts/gate_reuse.py keys the pass of this test on files.
	models := map[string]bool{}
	for _, pattern := range []string{"*/*.tla", "*/*/*.ndjson"} {
		files, err := filepath.Glob(filepath.Join(root, "models", pattern))
		if err != nil || len(files) == 0 {
			t.Fatalf("no file under models/%s: %v", pattern, err)
		}
		for _, file := range files {
			rel, err := filepath.Rel(filepath.Join(root, "models"), file)
			if err != nil {
				t.Fatal(err)
			}
			model, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
			models[model] = true
		}
	}
	for model := range models {
		logs := func(t *testing.T, folder string) []string {
			t.Helper()
			files, err := filepath.Glob(filepath.Join(root, "models", model, folder, "*.ndjson"))
			if err != nil || len(files) == 0 {
				t.Fatalf("no log under models/%s/%s: %v", model, folder, err)
			}
			return files
		}
		t.Run(model, func(t *testing.T) {
			t.Parallel()
			t.Run("allowed", func(t *testing.T) {
				t.Parallel()
				batch := tlc.Batch{Model: model}
				for _, file := range logs(t, "logs") {
					log, err := os.ReadFile(file)
					if err != nil {
						t.Fatal(err)
					}
					batch.Add(filepath.Base(file), log)
				}
				refused, err := batch.Check("committed-" + model)
				if err != nil {
					t.Fatal(err)
				}
				for _, refusal := range refused {
					t.Error(refusal)
				}
			})
			t.Run("refused", func(t *testing.T) {
				t.Parallel()
				for _, file := range logs(t, "refused") {
					t.Run(filepath.Base(file), func(t *testing.T) {
						t.Parallel()
						code, out, err := tlc.Run(root, model, file)
						if err != nil {
							t.Fatal(err)
						}
						if code != 1 {
							t.Errorf("TLC allows this run:\n%s", out)
						}
					})
				}
			})
		})
	}
}

// TLC has no state to check when TraceInit refuses the first line of a log, and reports no error.
// scripts/tlc_check.py must call that a refusal.
func TestALogWithARefusedFirstLineIsRefused(t *testing.T) {
	t.Parallel()
	gate.TLC(t)
	root := repoRoot(t)
	good, err := os.ReadFile(filepath.Join(root, "models", "d1", "logs", "two-games.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(good), "\n")
	file := filepath.Join(t.TempDir(), "no-start.ndjson")
	if err := os.WriteFile(file, []byte(rest), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, err := tlc.Run(root, "d1", file)
	if err != nil {
		t.Fatal(err)
	}
	if code != 1 {
		t.Fatalf("tlc_check.py exited with %d, want 1:\n%s", code, out)
	}
}
