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
fail_gofmt = sys.argv[3] == "1"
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

changed_env = os.environ.get("GATE_TEST_CHANGED_FILES", "")
if changed_env:
    gate._changed_files = lambda rev: json.loads(changed_env)

args = [] if mode == "everyday" else mode.split()
sys.argv = ["scripts/gate.py", *args]
out, err = io.StringIO(), io.StringIO()
with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
    code = gate.main()
print(json.dumps({"code": code, "events": events, "out": out.getvalue(), "err": err.getvalue()}))
`

func runGate(t *testing.T, repoRoot, mode string, failGofmt bool) gateRunResult {
	t.Helper()
	return runGateWithEnv(t, repoRoot, mode, failGofmt, nil)
}

func runGateWithEnv(t *testing.T, repoRoot, mode string, failGofmt bool, extraEnv []string) gateRunResult {
	t.Helper()
	flag := "0"
	if failGofmt {
		flag = "1"
	}
	cmd := exec.Command("python3", "-c", gateHarness, repoRoot, mode, flag)
	cmd.Dir = repoRoot
	cmd.Env = append(cleanEnv(os.Environ()), extraEnv...)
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

func runGateChanged(t *testing.T, repoRoot string, changed []string) gateRunResult {
	t.Helper()
	raw, err := json.Marshal(changed)
	if err != nil {
		t.Fatal(err)
	}
	return runGateWithEnv(t, repoRoot, "--merge --changed-since HEAD", false, []string{"GATE_TEST_CHANGED_FILES=" + string(raw)})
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
		res := runGate(t, repo.Root, "everyday", false)
		if res.Code != 0 {
			t.Fatalf("everyday gate exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, everydaySteps) {
			t.Fatalf("everyday steps:\n got %v\nwant %v", got, everydaySteps)
		}
		if startswithEvent(res.Events, "slot_") {
			t.Fatalf("the everyday gate took the slot: %v", res.Events)
		}
		if !strings.Contains(res.Out, "left out") || !strings.Contains(res.Out, "--merge") {
			t.Fatalf("everyday output does not name what it left out and --merge: %q", res.Out)
		}
	})

	t.Run("the merge gate", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--merge", false)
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
	})

	t.Run("the release gate", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--release", false)
		if res.Code != 0 {
			t.Fatalf("release gate exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, releaseSteps) {
			t.Fatalf("release steps:\n got %v\nwant %v", got, releaseSteps)
		}
		if eventIndex(res.Events, "slot_enter:release gate") < eventIndex(res.Events, "step:gofmt") {
			t.Fatalf("the release gate took the slot before gofmt: %v", res.Events)
		}
	})

	t.Run("a failing gofmt ends the merge gate before the slot", func(t *testing.T) {
		t.Parallel()
		res := runGate(t, repo.Root, "--merge", true)
		if res.Code != 1 {
			t.Fatalf("merge gate with a failing gofmt exited %d", res.Code)
		}
		if got := stepNames(res.Events); !slices.Equal(got, []string{"public check (tracked files)", "gofmt"}) {
			t.Fatalf("steps after a failing gofmt: %v", got)
		}
		if startswithEvent(res.Events, "slot_") {
			t.Fatalf("the merge gate took the slot after gofmt failed: %v", res.Events)
		}
	})
}

func TestTheMergeGateSkipsStepsUnaffectedByChangedFiles(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	docsSteps := []string{
		"public check (tracked files)", "gofmt", "trim the Go build cache",
		"guardrails", "diagram staleness check",
	}
	fullSteps := []string{
		"public check (tracked files)", "gofmt", "trim the Go build cache", "golangci-lint",
		"guardrails", "go test -race", "rapid property suites", "diagram staleness check",
		"trace validation", "browser test types", "browser tests",
	}
	dataSteps := []string{
		"public check (tracked files)", "gofmt", "trim the Go build cache",
		"guardrails", "go test -race", "rapid property suites", "diagram staleness check",
		"trace validation", "browser test types", "browser tests",
	}

	t.Run("docs and skills only", func(t *testing.T) {
		t.Parallel()
		res := runGateChanged(t, repo.Root, []string{"README.md", "docs/specs/screen.md", ".agents/skills/verify-models/SKILL.md"})
		if res.Code != 0 {
			t.Fatalf("docs tier exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, docsSteps) {
			t.Fatalf("docs tier steps:\n got %v\nwant %v", got, docsSteps)
		}
	})

	t.Run("a Go file", func(t *testing.T) {
		t.Parallel()
		res := runGateChanged(t, repo.Root, []string{"internal/app/app.go"})
		if res.Code != 0 {
			t.Fatalf("Go tier exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, fullSteps) {
			t.Fatalf("Go tier steps:\n got %v\nwant %v", got, fullSteps)
		}
	})

	t.Run("data only", func(t *testing.T) {
		t.Parallel()
		res := runGateChanged(t, repo.Root, []string{"data/input.txt"})
		if res.Code != 0 {
			t.Fatalf("data tier exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, dataSteps) {
			t.Fatalf("data tier steps:\n got %v\nwant %v", got, dataSteps)
		}
	})

	t.Run("a lint input that is not a Go file", func(t *testing.T) {
		t.Parallel()
		res := runGateChanged(t, repo.Root, []string{"mise.toml"})
		if res.Code != 0 {
			t.Fatalf("mise.toml tier exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, fullSteps) {
			t.Fatalf("mise.toml tier steps:\n got %v\nwant %v", got, fullSteps)
		}
	})

	t.Run("the gate script itself", func(t *testing.T) {
		t.Parallel()
		res := runGateChanged(t, repo.Root, []string{"scripts/gate.py"})
		if res.Code != 0 {
			t.Fatalf("gate script tier exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, fullSteps) {
			t.Fatalf("gate script tier steps:\n got %v\nwant %v", got, fullSteps)
		}
	})

	t.Run("an empty change list runs the full gate", func(t *testing.T) {
		t.Parallel()
		res := runGateChanged(t, repo.Root, []string{})
		if res.Code != 0 {
			t.Fatalf("empty change list exit %d: %s%s", res.Code, res.Out, res.Err)
		}
		if got := stepNames(res.Events); !slices.Equal(got, fullSteps) {
			t.Fatalf("empty change list steps:\n got %v\nwant %v", got, fullSteps)
		}
	})
}

func TestChangedFilesUsesBothSidesOfRenamesAndRefusesDirtyCheckout(t *testing.T) {
	t.Parallel()
	source, _ := repoFiles(t)
	repoDir := t.TempDir()
	for _, rel := range []string{
		"scripts/gate.py",
		"scripts/gate_reuse.py",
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
	gitOutput(t, repoDir, "init", "-q", "-b", "main")
	gitOutput(t, repoDir, "config", "user.name", "Test")
	gitOutput(t, repoDir, "config", "user.email", "test@localhost")
	writeCheckoutFile(t, repoDir, "internal/a/x.go", "package a\n")
	writeCheckoutFile(t, repoDir, "internal/é.go", "package internal\n")
	writeCheckoutFile(t, repoDir, "internal/keep.go", "package internal\n")
	gitOutput(t, repoDir, "add", "-A")
	gitOutput(t, repoDir, "commit", "-q", "-m", "base")
	base := gitOutput(t, repoDir, "rev-parse", "HEAD")
	if err := os.MkdirAll(filepath.Join(repoDir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitOutput(t, repoDir, "mv", "internal/a/x.go", "docs/x.md")
	writeCheckoutFile(t, repoDir, "internal/é.go", "package internal\n// changed\n")
	gitOutput(t, repoDir, "add", "-A")
	gitOutput(t, repoDir, "commit", "-q", "-m", "rename")

	type result struct {
		Code  int      `json:"code"`
		Paths []string `json:"paths"`
		Err   string   `json:"err"`
	}
	run := func() result {
		cmd := exec.Command("python3", "-c", changedFilesHarness, repoDir, base)
		cmd.Dir = repoDir
		cmd.Env = append(cleanEnv(os.Environ()), "PYTHONDONTWRITEBYTECODE=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("run changed files harness: %v\n%s", err, out)
		}
		var got result
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatalf("decode changed files result %q: %v", out, err)
		}
		return got
	}

	clean := run()
	if clean.Code != 0 {
		t.Fatalf("clean checkout exited %d: %s", clean.Code, clean.Err)
	}
	for _, path := range []string{"internal/a/x.go", "docs/x.md", "internal/é.go"} {
		if !slices.Contains(clean.Paths, path) {
			t.Errorf("changed paths %v do not include %q", clean.Paths, path)
		}
	}

	writeCheckoutFile(t, repoDir, "internal/keep.go", "package internal\n// dirty\n")
	dirty := run()
	if dirty.Code != 2 || !strings.Contains(dirty.Err, "--changed-since needs a committed checkout") {
		t.Fatalf("dirty checkout exited %d with %q", dirty.Code, dirty.Err)
	}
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
paths = json.loads(sys.argv[2])
print(json.dumps({step: {path: bool(re.compile(reuse.NOT_READ[step]).match(path)) for path in paths}
                  for step in ("browser", "race", "rapid", "traces")}))
`

const unaffectedHarness = `import importlib.util, json, sys
spec = importlib.util.spec_from_file_location("gate_reuse_under_test", sys.argv[1])
reuse = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reuse)
cases = json.loads(sys.argv[2])
print(json.dumps([[reuse.unaffected(step, paths) for step in ("browser", "race", "rapid", "traces")] for paths in cases]))
`

const changedFilesHarness = `import contextlib, importlib.util, io, json, os, pathlib, sys
root, rev = sys.argv[1], sys.argv[2]
spec = importlib.util.spec_from_file_location("gate_under_test", os.path.join(root, "scripts", "gate.py"))
gate = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gate)
gate.ROOT = pathlib.Path(root)
err = io.StringIO()
code = 0
paths = []
with contextlib.redirect_stderr(err):
    try:
        paths = gate._changed_files(rev)
    except SystemExit as e:
        code = e.code
print(json.dumps({"code": code, "paths": paths, "err": err.getvalue()}))
`

func TestReuseUnaffectedUsesEachStepsExclusions(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	cases := [][]string{
		{},
		{"README.md", "docs/specs/screen.md", ".agents/skills/verify-models/SKILL.md"},
		{"internal/app/app.go"},
		{"data/input.txt"},
		{"scripts/gate.py"},
		{"mise.toml"},
	}
	rawCases, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-c", unaffectedHarness, filepath.Join(repo.Root, "scripts", "gate_reuse.py"), string(rawCases))
	cmd.Dir = repo.Root
	cmd.Env = cleanEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run unaffected harness: %v\n%s", err, out)
	}
	var got [][]bool
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode unaffected results %q: %v", out, err)
	}
	want := [][]bool{
		{false, false, false, false},
		{true, true, true, true},
		{false, false, false, false},
		{false, false, false, false},
		{false, false, false, false},
		{false, false, false, false},
	}
	if !slices.EqualFunc(got, want, slices.Equal[[]bool]) {
		t.Fatalf("unaffected results:\n got %v\nwant %v", got, want)
	}
}

func TestReuseKeyExclusionsMatchEachStep(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	allSteps := map[string]bool{"browser": true, "race": true, "rapid": true, "traces": true}
	none := map[string]bool{}
	expectedIgnored := map[string]map[string]bool{
		"scripts/hooks/pre-push":         allSteps,
		"CODING_STANDARDS.md":            allSteps,
		".agents/skills/vision/SKILL.md": allSteps,
		"docs/specs/screen.md":           allSteps,
		".golangci.yml":                  allSteps,
		"scripts/changed.py":             allSteps,
		"scripts/clean_images.go":        allSteps,
		"scripts/gate_slot.py":           allSteps,
		"scripts/gen_diagrams.py":        allSteps,
		"scripts/public_check.py":        allSteps,
		"scripts/release.py":             allSteps,
		"scripts/tla_verify.py":          allSteps,
		"scripts/trim_go_cache.py":       allSteps,
		"tests/browser/layout.spec.ts":   {"race": true, "rapid": true, "traces": true},
		"scripts/browser_slot.py":        {"race": true, "rapid": true, "traces": true},
		"scripts/slot.py":                {"race": true, "rapid": true, "traces": true},
		"scripts/small_images.go":        {"race": true, "rapid": true, "traces": true},
		"scripts/gated_tests.go":         {"browser": true, "race": true},
		"scripts/tlc_check.py":           {"browser": true, "race": true, "rapid": true},
		"scripts/trace_to_tla.py":        {"browser": true, "race": true, "rapid": true},
		"scripts/gate.py":                none,
		"scripts/gate_reuse.py":          none,
		"scripts/lib.py":                 none,
		"go.mod":                         none,
	}
	var paths []string
	for p := range expectedIgnored {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	pathsJSON, err := json.Marshal(paths)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-c", reuseExclusionHarness, filepath.Join(repo.Root, "scripts", "gate_reuse.py"), string(pathsJSON))
	cmd.Dir = repo.Root
	cmd.Env = cleanEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("load gate_reuse: %v\n%s", err, out)
	}
	var matches map[string]map[string]bool
	if err := json.Unmarshal(out, &matches); err != nil {
		t.Fatalf("reuse exclusions %q: %v", out, err)
	}
	for _, path := range paths {
		for _, step := range []string{"browser", "race", "rapid", "traces"} {
			got := matches[step][path]
			want := expectedIgnored[path][step]
			if got != want {
				t.Errorf("%s exclusion for %s = %v, want %v", step, path, got, want)
			}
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
	writeCheckoutFile(t, repoDir, "scripts/public_check.py", "#!/usr/bin/env python3\n")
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
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Writes: map[string]string{"CODING_STANDARDS.md": "# Rules\nkeep clean\nupdated\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Writes: map[string]string{"CODING_STANDARDS.md": "# Rules\nFORBIDDEN\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Writes: map[string]string{"CODING_STANDARDS.md": "# Rules\nkeep clean\nupdated\n", "docs/specs/screen.md": "# Screen\nupdated\n", "scripts/public_check.py": "#!/usr/bin/env python3\n# updated\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Writes: map[string]string{"data/input.txt": "OK2\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Writes: map[string]string{"internal/app/app.go": "package app\n\nfunc Value() string { return \"v2\" }\n"}, Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog()}},
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog(), "CHRONICLER_GATE_REUSE": "0"}},
		{Env: map[string]string{"GATE_REUSE_TEST_LOG": nextLog(), "CHRONICLER_GATE_REUSE": "0", "FORCE_APP_TEST_FAIL": "1"}},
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

	if resDocs.Code != 0 || resDocs.Key != res1.Key || !resDocs.PassExists {
		t.Fatalf("docs/ and public_check.py edit should keep key and skip race: %+v (prev %s)", resDocs, res1.Key)
	}
	assertGoTestCmds(t, resDocs.Cmds, false)
	if !strings.Contains(resDocs.Log, "guardrails\n") || strings.Contains(resDocs.Log, "app:") {
		t.Fatalf("docs/ and public_check.py edit log = %q, want guardrails only", resDocs.Log)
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

const stepReuseKeyHarness = `import importlib.util, json, os, sys

root, steps_json = sys.argv[1], sys.argv[2]
spec = importlib.util.spec_from_file_location("gate_reuse_under_test", os.path.join(root, "scripts", "gate_reuse.py"))
reuse = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reuse)

reuse.system = lambda: {"stub": True}
reuse.go_toolchains = lambda: [{"GOVERSION": "stub"}]
reuse.java_inputs = lambda: {"java": "stub", "tlc": "stub"}

steps = json.loads(steps_json)
out = []
for entry in steps:
    for rel, text in entry.get("writes", {}).items():
        path = os.path.join(root, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w") as wf:
            wf.write(text)
    out.append({step: reuse.key_of(step, [step]) for step in ("race", "rapid", "traces")})
print(json.dumps(out))
`

func TestStepReuseKeysIgnoreDocsAndUnreadScripts(t *testing.T) {
	t.Parallel()
	source, _ := repoFiles(t)
	repoDir := t.TempDir()

	for _, rel := range []string{
		"scripts/gate.py",
		"scripts/gate_reuse.py",
		"scripts/lib.py",
		"scripts/gated_tests.go",
		"scripts/tlc_check.py",
		"scripts/trace_to_tla.py",
		"scripts/public_check.py",
	} {
		raw, err := os.ReadFile(filepath.Join(source.Root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		writeCheckoutFile(t, repoDir, rel, string(raw))
	}
	writeCheckoutFile(t, repoDir, "go.mod", "module example.com/reuse\n\ngo 1.27.5\n")
	writeCheckoutFile(t, repoDir, "docs/specs/screen.md", "# Screen\n")
	writeCheckoutFile(t, repoDir, "data/input.txt", "ok\n")
	writeCheckoutFile(t, repoDir, "internal/app/app.go", "package app\n\nfunc V() int { return 1 }\n")

	mutations := []map[string]map[string]string{
		{},
		{"writes": {"scripts/public_check.py": "#!/usr/bin/env python3\n# v2\n", "docs/specs/screen.md": "# Screen\nv2\n"}},
		{"writes": {"scripts/gated_tests.go": "// v2\npackage main\n"}},
		{"writes": {"scripts/tlc_check.py": "#!/usr/bin/env python3\n# v2\n"}},
		{"writes": {"scripts/gate.py": "#!/usr/bin/env python3\n# v2\n"}},
		{"writes": {"internal/app/app.go": "package app\n\nfunc V() int { return 2 }\n"}},
		{"writes": {"data/input.txt": "ok2\n"}},
	}
	mutationsJSON, err := json.Marshal(mutations)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-c", stepReuseKeyHarness, repoDir, string(mutationsJSON))
	cmd.Dir = repoDir
	cmd.Env = cleanEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run stepReuseKeyHarness: %v\n%s", err, out)
	}
	var keys []map[string]string
	if err := json.Unmarshal(out, &keys); err != nil {
		t.Fatalf("decode keys %q: %v", out, err)
	}
	base, afterDocsAndPublic, afterGatedTests, afterTLCCheck, afterGatePy, afterGo, afterData :=
		keys[0], keys[1], keys[2], keys[3], keys[4], keys[5], keys[6]

	for _, step := range []string{"race", "rapid", "traces"} {
		if afterDocsAndPublic[step] != base[step] {
			t.Errorf("%s key changed after editing public_check.py and docs/specs/screen.md", step)
		}
	}
	if afterGatedTests["race"] != afterDocsAndPublic["race"] {
		t.Errorf("race key changed after editing scripts/gated_tests.go")
	}
	for _, step := range []string{"rapid", "traces"} {
		if afterGatedTests[step] == afterDocsAndPublic[step] {
			t.Errorf("%s key did not change after editing scripts/gated_tests.go", step)
		}
	}
	for _, step := range []string{"race", "rapid"} {
		if afterTLCCheck[step] != afterGatedTests[step] {
			t.Errorf("%s key changed after editing scripts/tlc_check.py", step)
		}
	}
	if afterTLCCheck["traces"] == afterGatedTests["traces"] {
		t.Errorf("traces key did not change after editing scripts/tlc_check.py")
	}
	for _, step := range []string{"race", "rapid", "traces"} {
		if afterGatePy[step] == afterTLCCheck[step] {
			t.Errorf("%s key did not change after editing scripts/gate.py", step)
		}
		if afterGo[step] == afterGatePy[step] {
			t.Errorf("%s key did not change after editing a Go file", step)
		}
		if afterData[step] == afterGo[step] {
			t.Errorf("%s key did not change after editing data/", step)
		}
	}
}
