package guardrails_test

import (
	"encoding/json"
	"errors"
	"fmt"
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
		"trim the Go build cache", "golangci-lint", "guardrails", "go test -race", "rapid property suites",
		"diagram staleness check", "trace validation", "browser test types", "browser tests",
	}
	releaseSteps := []string{
		"public check (tracked files)", "gofmt",
		"trim the Go build cache", "golangci-lint", "build for Windows", "guardrails", "go test -race",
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
paths = [
    "scripts/hooks/pre-push",
    "scripts/gate_tree_pass.py",
    "CODING_STANDARDS.md",
    ".agents/skills/vision/SKILL.md",
    "tests/browser/layout.spec.ts",
    "docs/specs/screen.md",
    "go.mod",
]
print(json.dumps({step: [bool(re.compile(reuse.NOT_READ[step]).match(path)) for path in paths]
                  for step in ("browser", "race", "rapid", "traces")}))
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
	for _, step := range []string{"browser", "race", "rapid", "traces"} {
		got := matches[step]
		wantBrowserIgnored := step != "browser"
		wantDocsIgnored := step != "race"
		if len(got) != 7 || !got[0] || !got[1] || !got[2] || !got[3] || got[4] != wantBrowserIgnored || got[5] != wantDocsIgnored || got[6] {
			t.Fatalf("%s exclusions for hooks, tree pass, root markdown, skills, browser tests, docs, and go.mod: %v", step, got)
		}
	}
}

const raceReuseSuiteHarness = `import contextlib, importlib.util, io, json, os, sys, types

root, actions_path, result_path = sys.argv[1], sys.argv[2], sys.argv[3]
spec = importlib.util.spec_from_file_location("gate_under_test", os.path.join(root, "scripts", "gate.py"))
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
gate.setup_env()
os.chdir(root)

gate.trim_go_cache = types.SimpleNamespace(main=lambda: None)
gate._lint = lambda: None
gate.rapid_suites = lambda flags: None
gate.traces = lambda flags: None
gate._browser_types = lambda: None

# Call host-probe helpers once for real so the suite runs fast without re-walking /usr/share/fonts.
host_system = gate.gate_reuse.system()
host_go = gate.gate_reuse.go_toolchains()
gate.gate_reuse.system = lambda: host_system
gate.gate_reuse.go_toolchains = lambda: host_go

orig_reuse = gate.gate_reuse.run_with_reuse
def race_only_reuse(step, cmd, fn):
    if step == "race":
        return orig_reuse(step, cmd, fn)
gate.gate_reuse.run_with_reuse = race_only_reuse

recorded_cmds = []
orig_run_cmd = gate._run_cmd
def run_go_only(cmd, **kw):
    if cmd[:2] == ["go", "list"]:
        return orig_run_cmd(cmd, **kw)
    if cmd[:2] == ["go", "test"]:
        recorded_cmds.append(list(cmd))
        log_path = os.environ.get("GATE_REUSE_TEST_LOG", "")
        if "./internal/guardrails" in cmd:
            if log_path:
                with open(log_path, "a") as lf:
                    lf.write("guardrails\n")
            with open(os.path.join(root, "CODING_STANDARDS.md")) as sf:
                if "FORBIDDEN" in sf.read():
                    raise gate._StepFailed
            return ""
        if log_path:
            with open(os.path.join(root, "internal", "app", "app.go")) as af:
                val = "v2" if '"v2"' in af.read() else "ok"
            with open(log_path, "a") as lf:
                lf.write(f"app:{val}\n")
        if os.environ.get("FORCE_APP_TEST_FAIL") == "1":
            raise gate._StepFailed
        with open(os.path.join(root, "data", "input.txt")) as df:
            if "FAIL" in df.read():
                raise gate._StepFailed
        return ""
    if any("gen_diagrams.py" in str(arg) for arg in cmd):
        return ""
    return orig_run_cmd(cmd, **kw)
gate._run_cmd = run_go_only

with open(actions_path) as f:
    actions = json.load(f)

results = []
for action in actions:
    for rel, text in action.get("writes", {}).items():
        path = os.path.join(root, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w") as wf:
            wf.write(text)
    saved_env = {}
    env_updates = action.get("env", {})
    for k, v in env_updates.items():
        saved_env[k] = os.environ.get(k)
        os.environ[k] = v
    recorded_cmds.clear()
    out, err = io.StringIO(), io.StringIO()
    code = 0
    try:
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            try:
                gate._steps(["-vet=off"], True, False)
            except gate._StepFailed:
                code = 1
    finally:
        for k, prev in saved_env.items():
            if prev is None:
                os.environ.pop(k, None)
            else:
                os.environ[k] = prev
    key = gate.gate_reuse.key_of("race", ["go_test_race"])
    pass_file = gate.gate_reuse.passes_of("race") / key
    log_path = env_updates.get("GATE_REUSE_TEST_LOG", "")
    log_text = open(log_path).read() if log_path and os.path.exists(log_path) else ""
    results.append({
        "code": code,
        "key": key,
        "pass_exists": pass_file.is_file(),
        "cmds": list(recorded_cmds),
        "log": log_text,
        "out": out.getvalue(),
        "err": err.getvalue(),
    })

with open(result_path, "w") as f:
    json.dump(results, f)
`

type raceReuseAction struct {
	Writes map[string]string `json:"writes,omitempty"`
	Env    map[string]string `json:"env,omitempty"`
}

type raceReuseResult struct {
	Code       int        `json:"code"`
	Key        string     `json:"key"`
	PassExists bool       `json:"pass_exists"`
	Cmds       [][]string `json:"cmds"`
	Log        string     `json:"log"`
	Out        string     `json:"out"`
	Err        string     `json:"err"`
}

func assertGoTestCmds(t *testing.T, cmds [][]string, wantRace bool) {
	t.Helper()
	wantCount := 1
	if wantRace {
		wantCount = 2
	}
	if len(cmds) != wantCount {
		t.Fatalf("go test invocations = %d (%v), want %d", len(cmds), cmds, wantCount)
	}
	for _, cmd := range cmds {
		if !slices.Contains(cmd, "-race") {
			t.Fatalf("go test missing -race: %v", cmd)
		}
		if slices.Contains(cmd, "-p") {
			t.Fatalf("go test unexpectedly passes -p: %v", cmd)
		}
	}
	guardCmd := cmds[0]
	if !slices.Contains(guardCmd, "./internal/guardrails") || slices.Contains(guardCmd, "example.com/reuse/internal/app") {
		t.Fatalf("guardrails command = %v", guardCmd)
	}
	if wantRace {
		raceCmd := cmds[1]
		if !slices.Contains(raceCmd, "example.com/reuse/internal/app") ||
			slices.Contains(raceCmd, "./internal/guardrails") ||
			slices.Contains(raceCmd, "example.com/reuse/internal/guardrails") {
			t.Fatalf("race command = %v", raceCmd)
		}
	}
}

func writeCheckoutFile(t *testing.T, root, rel, content string) {
	t.Helper()
	dst := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runRaceReuseSuite(t *testing.T, repoRoot, cacheDir, workDir string, actions []raceReuseAction) []raceReuseResult {
	t.Helper()
	actionsPath := filepath.Join(workDir, "actions.json")
	resultPath := filepath.Join(workDir, "results.json")
	rawActions, err := json.Marshal(actions)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(actionsPath, rawActions, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-c", raceReuseSuiteHarness, repoRoot, actionsPath, resultPath)
	cmd.Dir = repoRoot
	cmd.Env = repoEnv(os.Environ(), cacheDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run race reuse suite: %v\n%s", err, out)
	}
	rawResult, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatalf("read race reuse results: %v\n%s", err, out)
	}
	var results []raceReuseResult
	if err := json.Unmarshal(rawResult, &results); err != nil {
		t.Fatalf("decode race reuse results %q: %v", rawResult, err)
	}
	return results
}

func TestGateRaceReuseSkipsOnlyWhenInputsMatch(t *testing.T) {
	t.Parallel()
	source, _ := repoFiles(t)
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	cacheDir := filepath.Join(base, "cache")
	logDir := filepath.Join(base, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, rel := range []string{
		"scripts/gate.py",
		"scripts/gate_reuse.py",
		"scripts/gate_tree_pass.py",
		"scripts/gate_slot.py",
		"scripts/slot.py",
		"scripts/trim_go_cache.py",
		"scripts/lib.py",
	} {
		raw, err := os.ReadFile(filepath.Join(source.Root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		writeCheckoutFile(t, repoDir, rel, string(raw))
	}

	writeCheckoutFile(t, repoDir, "go.mod", "module example.com/reuse\n\ngo 1.27.5\n")
	writeCheckoutFile(t, repoDir, "CODING_STANDARDS.md", "# Rules\nkeep clean\n")
	writeCheckoutFile(t, repoDir, "docs/specs/screen.md", "# Screen\n")
	writeCheckoutFile(t, repoDir, "data/input.txt", "OK\n")
	writeCheckoutFile(t, repoDir, "internal/guardrails/guard_test.go", `package guardrails_test

import (
	"os"
	"strings"
	"testing"
)

func TestStandards(t *testing.T) {
	t.Parallel()
	if log := os.Getenv("GATE_REUSE_TEST_LOG"); log != "" {
		f, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString("guardrails\n")
		_ = f.Close()
	}
	raw, err := os.ReadFile("../../CODING_STANDARDS.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "FORBIDDEN") {
		t.Fatal("CODING_STANDARDS.md contains FORBIDDEN")
	}
}
`)
	writeCheckoutFile(t, repoDir, "internal/app/app.go", "package app\n\nfunc Value() string { return \"ok\" }\n")
	writeCheckoutFile(t, repoDir, "internal/app/app_test.go", `package app_test

import (
	"os"
	"strings"
	"testing"

	"example.com/reuse/internal/app"
)

func TestApp(t *testing.T) {
	t.Parallel()
	if log := os.Getenv("GATE_REUSE_TEST_LOG"); log != "" {
		f, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString("app:" + app.Value() + "\n")
		_ = f.Close()
	}
	if os.Getenv("FORCE_APP_TEST_FAIL") == "1" {
		t.Fatal("forced app failure")
	}
	raw, err := os.ReadFile("../../data/input.txt")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "FAIL") {
		t.Fatal("data/input.txt contains FAIL")
	}
}
`)
	gitOutput(t, repoDir, "init", "-q", "-b", "main")
	gitOutput(t, repoDir, "config", "user.name", "Test")
	gitOutput(t, repoDir, "config", "user.email", "test@localhost")
	gitOutput(t, repoDir, "add", "-A")
	gitOutput(t, repoDir, "commit", "-q", "-m", "initial")

	stepNum := 0
	nextLog := func() string {
		stepNum++
		return fmt.Sprintf("%s/step-%d.log", logDir, stepNum)
	}
	actions := []raceReuseAction{
		// 0: Cold run: both guardrails and app run, pass stored.
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 1: Unchanged run: guardrails runs, race step is skipped.
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 2: Changing CODING_STANDARDS.md keeps the race key identical and still runs guardrails.
		{Writes: map[string]string{"CODING_STANDARDS.md": "# Rules\nkeep clean\nupdated\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 3: A guardrail-breaking edit to CODING_STANDARDS.md fails even when race is cached.
		{Writes: map[string]string{"CODING_STANDARDS.md": "# Rules\nFORBIDDEN\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 4: Changing docs/ changes the race key (non-guardrail packages read docs/) so race runs.
		{Writes: map[string]string{"CODING_STANDARDS.md": "# Rules\nkeep clean\nupdated\n", "docs/specs/screen.md": "# Screen\nupdated\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 5: Changing data/ input changes the race key and runs race.
		{Writes: map[string]string{"data/input.txt": "OK2\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 6: Changing a Go file changes the race key and runs race.
		{Writes: map[string]string{"internal/app/app.go": "package app\n\nfunc Value() string { return \"v2\" }\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		// 7: CHRONICLER_GATE_REUSE=0 forces race to run even when a stored pass exists.
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog(), "CHRONICLER_GATE_REUSE": "0"}},
		// 8: A failing race run forgets an existing pass for that key.
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog(), "CHRONICLER_GATE_REUSE": "0", "FORCE_APP_TEST_FAIL": "1"}},
		// 9: A failing race run with new inputs does not store a pass.
		{Writes: map[string]string{"data/input.txt": "FAIL\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
	}
	results := runRaceReuseSuite(t, repoDir, cacheDir, logDir, actions)
	if len(results) != len(actions) {
		t.Fatalf("got %d results, want %d", len(results), len(actions))
	}

	res1, res2, res3, resBrokenDoc := results[0], results[1], results[2], results[3]
	resDocs, resData, resGo, resForced := results[4], results[5], results[6], results[7]
	resForget, resFail := results[8], results[9]

	if res1.Code != 0 || !res1.PassExists {
		t.Fatalf("initial run failed or stored no pass: %+v\n%s%s", res1, res1.Out, res1.Err)
	}
	assertGoTestCmds(t, res1.Cmds, true)
	if !strings.Contains(res1.Log, "guardrails\n") || !strings.Contains(res1.Log, "app:ok\n") {
		t.Fatalf("initial run log = %q, want both guardrails and app:ok", res1.Log)
	}

	if res2.Code != 0 || res2.Key != res1.Key || !res2.PassExists {
		t.Fatalf("repeat run: %+v (want key %s)", res2, res1.Key)
	}
	assertGoTestCmds(t, res2.Cmds, false)
	if !strings.Contains(res2.Log, "guardrails\n") || strings.Contains(res2.Log, "app:") {
		t.Fatalf("repeat run log = %q, want guardrails only", res2.Log)
	}
	if !strings.Contains(res2.Err, "skipped, the same inputs passed") {
		t.Fatalf("repeat run stderr missing reuse message: %q", res2.Err)
	}

	if res3.Code != 0 || res3.Key != res1.Key {
		t.Fatalf("doc edit run: %+v (want key %s)", res3, res1.Key)
	}
	assertGoTestCmds(t, res3.Cmds, false)
	if !strings.Contains(res3.Log, "guardrails\n") || strings.Contains(res3.Log, "app:") {
		t.Fatalf("doc edit log = %q, want guardrails only", res3.Log)
	}

	if resBrokenDoc.Code == 0 {
		t.Fatalf("broken doc edit passed unexpectedly: %+v", resBrokenDoc)
	}
	assertGoTestCmds(t, resBrokenDoc.Cmds, false)
	if !strings.Contains(resBrokenDoc.Log, "guardrails\n") {
		t.Fatalf("guardrails did not run on broken doc: %q", resBrokenDoc.Log)
	}

	if resDocs.Code != 0 || resDocs.Key == res1.Key || !resDocs.PassExists {
		t.Fatalf("docs/ edit should change key and run race: %+v (prev %s)", resDocs, res1.Key)
	}
	assertGoTestCmds(t, resDocs.Cmds, true)
	if !strings.Contains(resDocs.Log, "app:ok\n") {
		t.Fatalf("docs/ edit did not run race tests: %q", resDocs.Log)
	}

	if resData.Code != 0 || resData.Key == resDocs.Key || !resData.PassExists {
		t.Fatalf("data/ edit should change key and run race: %+v (prev %s)", resData, resDocs.Key)
	}
	assertGoTestCmds(t, resData.Cmds, true)
	if !strings.Contains(resData.Log, "app:ok\n") {
		t.Fatalf("data/ edit did not run race tests: %q", resData.Log)
	}

	if resGo.Code != 0 || resGo.Key == resData.Key || !resGo.PassExists {
		t.Fatalf("Go edit should change key and run race: %+v (prev %s)", resGo, resData.Key)
	}
	assertGoTestCmds(t, resGo.Cmds, true)
	if !strings.Contains(resGo.Log, "app:v2\n") {
		t.Fatalf("Go edit did not run race tests: %q", resGo.Log)
	}

	if resForced.Code != 0 || resForced.Key != resGo.Key || !resForced.PassExists {
		t.Fatalf("forced run: %+v (want key %s)", resForced, resGo.Key)
	}
	assertGoTestCmds(t, resForced.Cmds, true)
	if !strings.Contains(resForced.Log, "app:v2\n") {
		t.Fatalf("CHRONICLER_GATE_REUSE=0 did not force race to run: %q", resForced.Log)
	}
	if !strings.Contains(resForced.Err, "CHRONICLER_GATE_REUSE=0") {
		t.Fatalf("CHRONICLER_GATE_REUSE=0 stderr = %q", resForced.Err)
	}

	if resForget.Code == 0 {
		t.Fatalf("forced failing race run passed unexpectedly")
	}
	assertGoTestCmds(t, resForget.Cmds, true)
	if resForget.Key != resGo.Key || resForget.PassExists {
		t.Fatalf("failing race run did not forget stored pass for %s: %+v", resGo.Key, resForget)
	}

	if resFail.Code == 0 {
		t.Fatalf("failing data/input.txt run passed unexpectedly")
	}
	assertGoTestCmds(t, resFail.Cmds, true)
	if resFail.PassExists {
		t.Fatalf("failing race run stored a pass for %s", resFail.Key)
	}
}
