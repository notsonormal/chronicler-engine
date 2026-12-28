package tlc_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/testkit/tlc"
)

// counter is the code under test of the toy model: it reports each step to its Observer.
type counter struct {
	value int
	steps observe.Observer
}

func (c *counter) increment() {
	c.value++
	c.steps.Step("Increment", observe.Fields{"value": c.value})
}

// slip is a bug: the counter goes down, and still reports an Increment.
func (c *counter) slip() {
	c.value--
	c.steps.Step("Increment", observe.Fields{"value": c.value})
}

func runLog(t *testing.T, run func(c *counter)) []byte {
	t.Helper()
	var out bytes.Buffer
	log := tlc.NewLog(&out)
	run(&counter{steps: log})
	if err := log.Err(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := tlc.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestTheLogHoldsOneLineOfJSONForEachStep(t *testing.T) {
	t.Parallel()
	got := runLog(t, func(c *counter) {
		c.steps.Step("Reset", nil)
		c.increment()
	})
	want := "{\"step\":\"Reset\",\"fields\":{}}\n{\"step\":\"Increment\",\"fields\":{\"value\":1}}\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestAWriteErrorIsKeptForTheEndOfTheTest(t *testing.T) {
	t.Parallel()
	log := tlc.NewLog(failingWriter{})
	log.Step("Increment", observe.Fields{"value": 1})
	if log.Err() == nil {
		t.Fatal("the write error was lost")
	}
}

// The logs of models/toy are what the observer writes from the code above, so the check of the
// committed logs (models_test.go) checks the observer too.
func TestTheToyLogsAreWhatTheObserverWrites(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	cases := []struct {
		name string
		file string
		run  func(c *counter)
	}{
		{"allowed", "models/toy/logs/allowed.ndjson", func(c *counter) { c.increment(); c.increment(); c.increment() }},
		{"refused", "models/toy/refused/goes-down.ndjson", func(c *counter) { c.increment(); c.increment(); c.slip() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := runLog(t, tc.run)
			committed, err := os.ReadFile(filepath.Join(root, tc.file))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, committed) {
				t.Fatalf("the observer wrote\n%s\nbut %s holds\n%s", got, tc.file, committed)
			}
		})
	}
}
