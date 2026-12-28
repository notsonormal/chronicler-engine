// Package tlc records what an Observer is told, and lets TLC check the record against a model.
package tlc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/observe"
)

// Batch runs TLC on multiple logs in one JVM when every log begins with `Start`, because
// `Trace.tla` resets its model at each `Start` line.
type Batch struct {
	// Model is the folder of models/ that the logs are checked against: "d1" when empty.
	Model string

	mu    sync.Mutex
	names []string
	logs  [][]byte
}

func (b *Batch) Add(name string, log []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.names = append(b.names, name)
	log = bytes.Clone(log)
	if len(log) > 0 && log[len(log)-1] != '\n' {
		log = append(log, '\n') // the next log of the batch must not join its last line
	}
	b.logs = append(b.logs, log)
}

func (b *Batch) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.logs)
}

type Refusal struct {
	Name string
	// Line is the number of the first step that the model does not allow, counted from 1 in the
	// log of the test. Zero when it is not known.
	Line int
	Step string
	File string
}

func (r Refusal) String() string {
	return fmt.Sprintf("TLC refused the log of %s at step %d (%s): see %s", r.Name, r.Line, r.Step, r.File)
}

func RepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory")
		}
		dir = parent
	}
}

func (b *Batch) Check(tag string) ([]Refusal, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.logs) == 0 {
		return nil, nil
	}
	model := b.Model
	if model == "" {
		model = "d1"
	}
	root, err := RepoRoot()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", fmt.Sprintf("chronicler-tlc-%s-*", sanitize(tag)))
	if err != nil {
		return nil, err
	}
	keepDir := false
	defer func() {
		if !keepDir {
			_ = os.RemoveAll(dir)
		}
	}()
	write := func(name string, log []byte) (string, error) {
		file := filepath.Join(dir, fmt.Sprintf("%s-%d-%s.ndjson", sanitize(tag), os.Getpid(), sanitize(name)))
		return file, os.WriteFile(file, log, 0o600)
	}
	oneRun := !slices.ContainsFunc(b.logs, func(log []byte) bool { return !startsARun(log) })
	batchOutput := ""
	if oneRun {
		all, err := write("batch", bytes.Join(b.logs, nil))
		if err != nil {
			return nil, err
		}
		code, out, err := Run(root, model, all)
		if err == nil && code == 0 {
			return nil, nil
		}
		batchOutput = out // a log that cannot be read fails again below, under its own name
	}
	var refused []Refusal
	for i, log := range b.logs {
		file, err := write(b.names[i], log)
		if err != nil {
			return nil, err
		}
		code, _, err := Run(root, model, file)
		if err != nil {
			keepDir = true
			return nil, fmt.Errorf("the log of %s: %w", b.names[i], err)
		}
		if code != 0 {
			line, step := failingStep(root, model, file, log)
			refused = append(refused, Refusal{Name: b.names[i], Line: line, Step: step, File: file})
		}
	}
	if len(refused) == 0 && oneRun {
		return nil, fmt.Errorf("TLC refused the batch but accepts each log alone: %s", firstLines(batchOutput, 5))
	}
	keepDir = len(refused) > 0
	return refused, nil
}

func startsARun(log []byte) bool {
	var first struct {
		Step string `json:"step"`
	}
	return json.NewDecoder(bytes.NewReader(log)).Decode(&first) == nil && first.Step == observe.ActStart
}

func Run(root, model, logPath string) (int, string, error) {
	cmd := exec.Command(filepath.Join(root, "scripts", "tlc_check.py"), model, logPath)
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if err == nil {
		return 0, out.String(), nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return 1, out.String(), nil
	}
	return 2, out.String(), fmt.Errorf("TLC could not run on %s: %w\n%s", logPath, err, firstLines(out.String(), 20))
}

func CheckLog(model, tag string, log []byte) error {
	root, err := RepoRoot()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", fmt.Sprintf("chronicler-tlc-%s-*", sanitize(tag)))
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, tag+".ndjson")
	if err := os.WriteFile(file, log, 0o600); err != nil {
		return err
	}
	code, out, err := Run(root, model, file)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("TLC refused the %s log %s:\n%s", model, tag, out)
	}
	return nil
}

var posRE = regexp.MustCompile(`(?m)^/\\ pos = (\d+)`)

// TLC's last counterexample state holds `pos`, the count of accepted steps; the next step failed.
func failingStep(root, model, file string, log []byte) (int, string) {
	name := model + "-" + strings.TrimSuffix(filepath.Base(file), ".ndjson")
	out, err := os.ReadFile(filepath.Join(root, "tmp", "tlc", name, "tlc.out"))
	if err != nil {
		return 0, ""
	}
	pos := 0 // TLC shows no state when it refuses the first line
	if m := posRE.FindAllStringSubmatch(string(out), -1); len(m) > 0 {
		pos, _ = strconv.Atoi(m[len(m)-1][1])
	}
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if pos < len(lines) {
		return pos + 1, lines[pos]
	}
	return 0, ""
}

func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, s)
}

func firstLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}
