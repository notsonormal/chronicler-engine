package guardrails_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func cleanEnv(env []string, extra ...string) []string {
	var out []string
	for _, item := range env {
		name, _, _ := strings.Cut(item, "=")
		if strings.HasPrefix(name, "GIT_") || name == "CHRONICLER_GATE_REUSE" || name == "CHRONICLER_GATE_REUSE_DIR" || name == "PYTHONDONTWRITEBYTECODE" {
			continue
		}
		out = append(out, item)
	}
	return append(out, extra...)
}

func repoEnv(environ []string, cache string) []string {
	return cleanEnv(environ, "CHRONICLER_GATE_REUSE_DIR="+cache, "PYTHONDONTWRITEBYTECODE=1")
}

func gitOutputEnv(t *testing.T, dir string, environ []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = cleanEnv(environ)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return gitOutputEnv(t, dir, os.Environ(), args...)
}

type hookRepo struct {
	t       *testing.T
	dir     string
	remote  string
	cache   string
	environ []string
}

func newHookRepo(t *testing.T) *hookRepo {
	t.Helper()
	return newHookRepoWithEnv(t, os.Environ())
}

func newHookRepoWithEnv(t *testing.T, environ []string) *hookRepo {
	t.Helper()
	base := t.TempDir()
	r := &hookRepo{
		t:       t,
		dir:     filepath.Join(base, "repo"),
		remote:  filepath.Join(base, "remote.git"),
		cache:   filepath.Join(base, "cache"),
		environ: append([]string{}, environ...),
	}
	source, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"scripts/hooks/pre-push", "scripts/gate_tree_pass.py", "scripts/gate_reuse.py"} {
		data, err := os.ReadFile(filepath.Join(source.Root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o644)
		if rel == "scripts/hooks/pre-push" {
			mode = 0o755
		}
		dst := filepath.Join(r.dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, mode); err != nil {
			t.Fatal(err)
		}
	}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.name", "Test")
	r.git("config", "user.email", "test@localhost")
	r.git("config", "core.hooksPath", "scripts/hooks")
	r.git("init", "-q", "--bare", r.remote)
	r.git("remote", "add", "origin", r.remote)
	if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "base")
	return r
}

func (r *hookRepo) gitAt(dir string, args ...string) string {
	r.t.Helper()
	return gitOutputEnv(r.t, dir, r.environ, args...)
}

func (r *hookRepo) git(args ...string) string {
	r.t.Helper()
	return r.gitAt(r.dir, args...)
}

type recordResult struct {
	Note   string `json:"note"`
	Result string `json:"result"`
}

const recordScript = `import json, os, subprocess, sys
sys.path.insert(0, sys.argv[1])
import gate_tree_pass
checkout, action = sys.argv[2], sys.argv[3]
run = gate_tree_pass.GateRun(checkout)
note = run.starting_note()
if action == "make_dirty":
    with open(os.path.join(checkout, "base.txt"), "w") as file:
        file.write("changed\n")
elif action == "revert_after_dirty_start":
    subprocess.run(["git", "-C", checkout, "checkout", "--", "base.txt"], check=True)
elif action == "head_moved":
    subprocess.run(["git", "-C", checkout, "commit", "-q", "--allow-empty", "-m", "moved"], check=True)
elif action == "edit_restore":
    path = os.path.join(checkout, "base.txt")
    with open(path, "w") as file:
        file.write("edited\n")
    with open(path, "w") as file:
        file.write("base\n")
elif action == "checkout_and_back":
    subprocess.run(["git", "-C", checkout, "checkout", "-q", "-b", "other"], check=True)
    with open(os.path.join(checkout, "base.txt"), "w") as file:
        file.write("other\n")
    subprocess.run(["git", "-C", checkout, "commit", "-qam", "other"], check=True)
    subprocess.run(["git", "-C", checkout, "checkout", "-q", "main"], check=True)
    subprocess.run(["git", "-C", checkout, "branch", "-qD", "other"], check=True)
tree, message = run.finish(1)
print(json.dumps({"note": note or "", "result": tree if tree else message}))
`

func (r *hookRepo) recordPassAt(dir, action string) recordResult {
	r.t.Helper()
	cmd := exec.Command("python3", "-c", recordScript, filepath.Join(dir, "scripts"), dir, action)
	cmd.Dir = dir
	cmd.Env = repoEnv(r.environ, r.cache)
	out, err := cmd.Output()
	if err != nil {
		detail := ""
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			detail = string(exit.Stderr)
		}
		r.t.Fatalf("record pass: %v\n%s%s", err, out, detail)
	}
	var res recordResult
	if err := json.Unmarshal(out, &res); err != nil {
		r.t.Fatalf("record pass output %q: %v", out, err)
	}
	return res
}

func (r *hookRepo) recordPass(action string) recordResult {
	r.t.Helper()
	return r.recordPassAt(r.dir, action)
}

func (r *hookRepo) pushAt(dir string, args ...string) (bool, string) {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"push", "origin"}, args...)...)
	cmd.Dir = dir
	cmd.Env = repoEnv(r.environ, r.cache)
	out, err := cmd.CombinedOutput()
	return err == nil, string(out)
}

func (r *hookRepo) push(args ...string) (bool, string) {
	r.t.Helper()
	return r.pushAt(r.dir, args...)
}

func (r *hookRepo) runHookAt(dir, stdin string) (bool, string) {
	r.t.Helper()
	cmd := exec.Command(filepath.Join(dir, "scripts", "hooks", "pre-push"), "origin", r.remote)
	cmd.Dir = dir
	cmd.Env = repoEnv(r.environ, r.cache)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	return err == nil, string(out)
}

func (r *hookRepo) tree() string {
	r.t.Helper()
	return r.git("rev-parse", "HEAD^{tree}")
}

func (r *hookRepo) recordedTrees() []string {
	r.t.Helper()
	entries, err := os.ReadDir(filepath.Join(r.cache, "trees"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		r.t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestThePrePushHookChecksThePushedTree(t *testing.T) {
	t.Parallel()

	t.Run("a passed tree", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		res := r.recordPass("none")
		if res.Note != "" {
			t.Fatalf("starting note on a clean checkout: %q", res.Note)
		}
		if res.Result != r.tree() {
			t.Fatalf("recorded %q, want tree %q", res.Result, r.tree())
		}
		if ok, out := r.push("main"); !ok {
			t.Fatalf("push failed: %s", out)
		}
	})

	t.Run("a tree with no pass", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		tree := r.tree()
		ok, out := r.push("main")
		if ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
		if !strings.Contains(out, tree) || !strings.Contains(out, "scripts/gate.py --merge") {
			t.Fatalf("refusal does not name the tree and the merge gate: %s", out)
		}
	})

	t.Run("a changed checkout", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		res := r.recordPass("make_dirty")
		if !strings.Contains(res.Result, "recorded nothing: the checkout has changes") {
			t.Fatalf("record on a changed checkout: %q", res.Result)
		}
		if trees := r.recordedTrees(); len(trees) > 0 {
			t.Fatalf("a changed checkout recorded %d pass(es): %v", len(trees), trees)
		}
		if ok, out := r.push("main"); ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
	})

	t.Run("a checkout dirty at the start and clean at the end", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("dirty\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		res := r.recordPass("revert_after_dirty_start")
		if !strings.Contains(res.Note, "will record nothing") || !strings.Contains(res.Note, "checkout has changes") {
			t.Fatalf("starting note does not warn: %q", res.Note)
		}
		if !strings.Contains(res.Result, "recorded nothing: the checkout had changes") {
			t.Fatalf("record on a dirty start: %q", res.Result)
		}
		if trees := r.recordedTrees(); len(trees) > 0 {
			t.Fatalf("a dirty start recorded %d pass(es): %v", len(trees), trees)
		}
		if ok, out := r.push("main"); ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
	})

	t.Run("HEAD moved", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		res := r.recordPass("head_moved")
		if !strings.Contains(res.Result, "HEAD changed") {
			t.Fatalf("record after HEAD moved: %q", res.Result)
		}
		if trees := r.recordedTrees(); len(trees) > 0 {
			t.Fatalf("a moved HEAD recorded %d pass(es): %v", len(trees), trees)
		}
		if ok, out := r.push("main"); ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
	})

	t.Run("a file edited and restored during the run", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		res := r.recordPass("edit_restore")
		if !strings.Contains(res.Result, "a file changed while the gate ran") {
			t.Fatalf("record after an edit and restore: %q", res.Result)
		}
		if trees := r.recordedTrees(); len(trees) > 0 {
			t.Fatalf("an edit and restore recorded %d pass(es): %v", len(trees), trees)
		}
		if ok, out := r.push("main"); ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
	})

	t.Run("a checkout switched to another commit and back", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		res := r.recordPass("checkout_and_back")
		if !strings.Contains(res.Result, "recorded nothing") {
			t.Fatalf("record after switching commits: %q", res.Result)
		}
		if trees := r.recordedTrees(); len(trees) > 0 {
			t.Fatalf("switching commits recorded %d pass(es): %v", len(trees), trees)
		}
		if ok, out := r.push("main"); ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
	})

	t.Run("a branch other than main", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		r.git("checkout", "-q", "-b", "other")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git("commit", "-q", "-am", "other")
		if ok, out := r.push("other"); !ok {
			t.Fatalf("push of another branch failed: %s", out)
		}
	})

	t.Run("a deleted branch", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		r.git("checkout", "-q", "-b", "other")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git("commit", "-q", "-am", "other")
		if ok, out := r.push("other"); !ok {
			t.Fatalf("push of another branch failed: %s", out)
		}
		if ok, out := r.push("--delete", "other"); !ok {
			t.Fatalf("deletion of another branch failed: %s", out)
		}
	})

	t.Run("a deleted main", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		r.recordPass("none")
		if ok, out := r.push("main"); !ok {
			t.Fatalf("push of main failed: %s", out)
		}
		ok, out := r.push("--delete", "main")
		if ok {
			t.Fatalf("deletion of main succeeded: %s", out)
		}
		if !strings.Contains(out, "push refused: deleting main is not allowed") {
			t.Fatalf("deletion of main was not refused by the hook: %s", out)
		}
	})

	t.Run("a broken hook call", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		ok, out := r.runHookAt(r.dir, "bad line\n")
		if ok {
			t.Fatalf("hook accepted malformed input: %s", out)
		}
		if !strings.Contains(out, "push refused") {
			t.Fatalf("hook failure does not refuse the push: %s", out)
		}
	})

	t.Run("a push of main from a linked worktree", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		linked := filepath.Join(filepath.Dir(r.dir), "linked")
		r.git("worktree", "add", "-q", "-b", "linked", linked)
		if err := os.WriteFile(filepath.Join(linked, "base.txt"), []byte("linked\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.gitAt(linked, "commit", "-q", "-am", "linked")
		tree := r.gitAt(linked, "rev-parse", "HEAD^{tree}")
		ok, out := r.pushAt(linked, "HEAD:main")
		if ok {
			t.Fatalf("push from a linked worktree succeeded without a pass: %s", out)
		}
		if !strings.Contains(out, tree) || !strings.Contains(out, "scripts/gate.py --merge") {
			t.Fatalf("refusal does not name the tree and the merge gate: %s", out)
		}
		if got := r.recordPassAt(linked, "none").Result; got != tree {
			t.Fatalf("recorded %q, want tree %q", got, tree)
		}
		if ok, out := r.pushAt(linked, "HEAD:main"); !ok {
			t.Fatalf("push from a linked worktree failed with a pass: %s", out)
		}
	})

	t.Run("a merge commit with the same files", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		if got := r.recordPass("none").Result; got != r.tree() {
			t.Fatalf("recorded %q, want tree %q", got, r.tree())
		}
		baseTree := r.tree()
		r.git("checkout", "-q", "-b", "feature")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("feature\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git("commit", "-q", "-am", "feature")
		r.git("checkout", "-q", "main")
		r.git("merge", "-q", "--no-ff", "-s", "ours", "-m", "merge", "feature")
		if got := r.tree(); got != baseTree {
			t.Fatalf("merge tree %s, want %s", got, baseTree)
		}
		if ok, out := r.push("main"); !ok {
			t.Fatalf("push of a merge commit with a passed tree failed: %s", out)
		}
	})

	t.Run("an inherited GIT_DIR does not touch another repo", func(t *testing.T) {
		t.Parallel()
		victim := t.TempDir()
		gitOutput(t, victim, "init", "-q", "-b", "main")
		gitOutput(t, victim, "config", "user.name", "Victim")
		gitOutput(t, victim, "config", "user.email", "victim@localhost")
		before := gitOutput(t, victim, "config", "--list")
		inherited := append(cleanEnv(os.Environ()), "GIT_DIR="+filepath.Join(victim, ".git"))
		r := newHookRepoWithEnv(t, inherited)
		head := r.git("rev-parse", "HEAD")
		if got := r.recordPass("none").Result; got != r.tree() {
			t.Fatalf("recorded %q, want tree %q", got, r.tree())
		}
		if ok, out := r.push("main"); !ok {
			t.Fatalf("push failed: %s", out)
		}
		line := fmt.Sprintf("refs/heads/main %s refs/heads/main %s\n", head, strings.Repeat("0", 40))
		if ok, out := r.runHookAt(r.dir, line); !ok {
			t.Fatalf("hook call failed with an inherited GIT_DIR: %s", out)
		}
		after := gitOutput(t, victim, "config", "--list")
		if after != before {
			t.Fatalf("victim config changed:\nbefore:\n%s\nafter:\n%s", before, after)
		}
	})
}
