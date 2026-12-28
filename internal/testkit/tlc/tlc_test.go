package tlc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/testkit/gate"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

// TestBatchRefusesABrokenLog is the proof that a design cannot pass by accident: a log that the
// model allows passes, and the same log with one line taken out is refused and named.
func TestBatchRefusesABrokenLog(t *testing.T) {
	t.Parallel()
	gate.TLC(t)
	root, err := tlc.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	good, err := os.ReadFile(filepath.Join(root, "models", "d1", "logs", "two-games.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	dropped := false
	for _, line := range strings.Split(strings.TrimSpace(string(good)), "\n") {
		if !dropped && strings.Contains(line, `"step":"Typing"`) {
			dropped = true // the page sent an Action with no text in its box
			continue
		}
		kept = append(kept, line)
	}
	broken := []byte(strings.Join(kept, "\n") + "\n")

	var batch tlc.Batch
	batch.Add("allowed", good)
	batch.Add("broken", broken)
	refused, err := batch.Check("selftest")
	if err != nil {
		t.Fatal(err)
	}
	if len(refused) != 1 || refused[0].Name != "broken" {
		t.Fatalf("want only the broken log refused, got %+v", refused)
	}
	t.Logf("refused: %s", refused[0])
}
