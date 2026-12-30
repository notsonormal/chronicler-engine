package guardrails_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type gateRunResult struct {
	Code   int      `json:"code"`
	Events []string `json:"events"`
	Out    string   `json:"out"`
	Err    string   `json:"err"`
}

const gateHarness = `import contextlib, importlib.util, io, json, os, sys, types

root, mode = sys.argv[1], sys.argv[2]
fail_gofmt, fail_record, dirty_note = sys.argv[3] == "1", sys.argv[4] == "1", sys.argv[5] == "1"
spec = importlib.util.spec_from_file_location("gate_under_test", os.path.join(root, "scripts", "gate.py"))
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)

events = []

def fake_step(name, fn):
    events.append("step:" + name)
    if fail_gofmt and name == "gofmt":
        raise gate._StepFailed

gate._step = fake_step

class FakeSlot:
    def hold(self, label):
        @contextlib.contextmanager
        def held():
            events.append("slot_enter:" + label)
            try:
                yield False
            finally:
                events.append("slot_exit:" + label)
        return held()

gate.gate_slot = types.SimpleNamespace(SLOT=FakeSlot())
gate._ensure_hooks_path = lambda: events.append("hooks_path")
gate._browser_runner = lambda: types.SimpleNamespace(missing_lightpanda=lambda: None)
gate.shutil.which = lambda tool: "/usr/bin/" + tool
gate.setup_env = lambda: None

class FakeRun:
    def __init__(self, checkout):
        if fail_record:
            raise RuntimeError("cannot read checkout state")
        self.note = "this run will record nothing: the checkout has changes" if dirty_note else None
        events.append("record_start")

    def starting_note(self):
        events.append("starting_note")
        return self.note

    def finish(self, seconds):
        events.append("record_finish")
        return ("tree", "recorded the passed tree tree")

gate.gate_tree_pass = types.SimpleNamespace(GateRun=FakeRun)

args = [] if mode == "everyday" else [mode]
sys.argv = ["scripts/gate.py", *args]
out, err = io.StringIO(), io.StringIO()
with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
    code = gate.main()
print(json.dumps({"code": code, "events": events, "out": out.getvalue(), "err": err.getvalue()}))
`

func runGate(t *testing.T, repoRoot, mode string, failGofmt, failRecord, dirtyNote bool) gateRunResult {
	t.Helper()
	flag := func(on bool) string {
		if on {
			return "1"
		}
		return "0"
	}
	cmd := exec.Command("python3", "-c", gateHarness, repoRoot, mode, flag(failGofmt), flag(failRecord), flag(dirtyNote))
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	if err != nil {
		detail := ""
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			detail = string(exit.Stderr)
		}
		t.Fatalf("run gate %s: %v\n%s%s", mode, err, out, detail)
	}
	var result gateRunResult
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("run gate %s: %q: %v", mode, out, err)
	}
	return result
}

func stepNames(events []string) []string {
	var names []string
	for _, event := range events {
		if name, ok := strings.CutPrefix(event, "step:"); ok {
			names = append(names, name)
		}
	}
	return names
}

func eventCount(events []string, want string) int {
	count := 0
	for _, event := range events {
		if event == want {
			count++
		}
	}
	return count
}

func eventIndex(events []string, want string) int {
	for i, event := range events {
		if event == want {
			return i
		}
	}
	return -1
}

func startswithEvent(events []string, prefix string) bool {
	for _, event := range events {
		if strings.HasPrefix(event, prefix) {
			return true
		}
	}
	return false
}

func TestTheGateMainRunsTheExpectedStepsAndSlot(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	everydaySteps := []string{"public check (tracked files)", "gofmt", "golangci-lint", "go test", "diagram staleness check"}
	mergeSteps := []string{
		"public check (tracked files)", "gofmt",
		"trim the Go build cache", "golangci-lint", "go test -race", "rapid property suites",
		"diagram staleness check", "trace validation", "browser test types", "browser tests",
	}
	releaseSteps := []string{
		"public check (tracked files)", "gofmt",
		"trim the Go build cache", "golangci-lint", "build for Windows", "go test -race",
		"rapid property suites", "diagram staleness check", "trace validation", "browser test types",
		"browser tests",
	}

	t.Run("the everyday gate", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "everyday", false, false, false)
		if res.Code != 0 {
			t.Fatalf("everyday gate exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, everydaySteps) {
			t.Fatalf("everyday steps:\n got %v\nwant %v", got, everydaySteps)
		}
		if startswithEvent(res.Events, "slot_") {
			t.Fatalf("the everyday gate took the slot: %v", res.Events)
		}
		if eventCount(res.Events, "record_start") != 0 || eventCount(res.Events, "record_finish") != 0 {
			t.Fatalf("the everyday gate recorded a pass: %v", res.Events)
		}
		if !strings.Contains(res.Out, "left out") || !strings.Contains(res.Out, "--merge") {
			t.Fatalf("everyday output does not name what it left out and --merge: %q", res.Out)
		}
	})

	t.Run("the merge gate", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--merge", false, false, false)
		if res.Code != 0 {
			t.Fatalf("merge gate exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, mergeSteps) {
			t.Fatalf("merge steps:\n got %v\nwant %v", got, mergeSteps)
		}
		gofmt := eventIndex(res.Events, "step:gofmt")
		slotEnter := eventIndex(res.Events, "slot_enter:merge gate")
		if gofmt < 0 || slotEnter < 0 || slotEnter < gofmt {
			t.Fatalf("the merge gate did not take the slot after gofmt: %v", res.Events)
		}
		if slotExit := eventIndex(res.Events, "slot_exit:merge gate"); slotExit < eventIndex(res.Events, "step:browser tests") {
			t.Fatalf("the merge gate exited the slot before the last step: %v", res.Events)
		}
		if eventCount(res.Events, "record_start") != 1 || eventCount(res.Events, "record_finish") != 1 {
			t.Fatalf("the merge gate did not record exactly one pass: %v", res.Events)
		}
		note := eventIndex(res.Events, "starting_note")
		public := eventIndex(res.Events, "step:public check (tracked files)")
		if note < 0 || note > public {
			t.Fatalf("the merge gate did not read the checkout state before the quick checks: %v", res.Events)
		}
	})

	t.Run("the release gate", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--release", false, false, false)
		if res.Code != 0 {
			t.Fatalf("release gate exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, releaseSteps) {
			t.Fatalf("release steps:\n got %v\nwant %v", got, releaseSteps)
		}
		if eventIndex(res.Events, "slot_enter:release gate") < eventIndex(res.Events, "step:gofmt") {
			t.Fatalf("the release gate took the slot before gofmt: %v", res.Events)
		}
		if eventCount(res.Events, "record_start") != 1 || eventCount(res.Events, "record_finish") != 1 {
			t.Fatalf("the release gate did not record exactly one pass: %v", res.Events)
		}
	})

	t.Run("a failing gofmt ends the merge gate before the slot", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--merge", true, false, false)
		if res.Code != 1 {
			t.Fatalf("merge gate with a failing gofmt exited %d", res.Code)
		}
		if got := stepNames(res.Events); !slices.Equal(got, []string{"public check (tracked files)", "gofmt"}) {
			t.Fatalf("steps after a failing gofmt: %v", got)
		}
		if startswithEvent(res.Events, "slot_") {
			t.Fatalf("the merge gate took the slot after gofmt failed: %v", res.Events)
		}
		if eventCount(res.Events, "record_finish") != 0 {
			t.Fatalf("a failed merge gate recorded a pass: %v", res.Events)
		}
	})

	t.Run("a dirty checkout is announced at the start", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--merge", false, false, true)
		if !strings.Contains(res.Out, "this run will record nothing: the checkout has changes") {
			t.Fatalf("the starting warning was not printed: %q", res.Out)
		}
		if eventIndex(res.Events, "starting_note") > eventIndex(res.Events, "step:public check (tracked files)") {
			t.Fatalf("the starting warning came after the quick checks: %v", res.Events)
		}
	})

	t.Run("an unreadable checkout state is printed", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--merge", false, true, false)
		if res.Code != 0 {
			t.Fatalf("merge gate exited %d: %s%s", res.Code, res.Out, res.Err)
		}
		if !strings.Contains(res.Out, "cannot read checkout state") {
			t.Fatalf("the checkout state error was not printed: %q", res.Out)
		}
		if eventCount(res.Events, "record_finish") != 0 {
			t.Fatalf("a gate with unreadable state recorded a pass: %v", res.Events)
		}
	})
}

func TestTheLintStepAllowsParallelRunners(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	raw, err := os.ReadFile(filepath.Join(repo.Root, "scripts", "gate.py"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pythonFunction(string(raw), "_lint"), "--allow-parallel-runners") {
		t.Fatal("the lint step does not pass --allow-parallel-runners")
	}
}

func TestThePrePushHookIsExecutableInGit(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	cmd := exec.Command("git", "ls-files", "-s", "--", "scripts/hooks/pre-push")
	cmd.Dir = repo.Root
	cmd.Env = cleanEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git ls-files -s: %v\n%s", err, out)
	}
	fields := strings.Fields(string(out))
	if len(fields) < 4 || fields[0] != "100755" {
		t.Fatalf("scripts/hooks/pre-push tracked mode is %q, want 100755", strings.TrimSpace(string(out)))
	}
}

const reuseExclusionHarness = `import importlib.util, json, re, sys
spec = importlib.util.spec_from_file_location("gate_reuse_under_test", sys.argv[1])
reuse = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reuse)
paths = ["scripts/hooks/pre-push", "scripts/gate_tree_pass.py", "go.mod"]
print(json.dumps({step: [bool(re.compile(reuse.NOT_READ[step]).match(path)) for path in paths]
                  for step in ("browser", "rapid", "traces")}))
`

func TestEveryReuseKeyIgnoresTheHookAndTreePass(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	cmd := exec.Command("python3", "-c", reuseExclusionHarness, filepath.Join(repo.Root, "scripts", "gate_reuse.py"))
	cmd.Dir = repo.Root
	cmd.Env = cleanEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("load gate_reuse: %v\n%s", err, out)
	}
	var matches map[string][]bool
	if err := json.Unmarshal(out, &matches); err != nil {
		t.Fatalf("reuse exclusions %q: %v", out, err)
	}
	for _, step := range []string{"browser", "rapid", "traces"} {
		got := matches[step]
		if len(got) != 3 || !got[0] || !got[1] || got[2] {
			t.Fatalf("%s exclusions for hooks, tree pass and a source file: %v", step, got)
		}
	}
}
