package guardrails_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func repoEnv(cache string) []string {
	var out []string
	for _, item := range os.Environ() {
		if strings.HasPrefix(item, "CHRONICLER_GATE_REUSE_DIR=") || strings.HasPrefix(item, "PYTHONDONTWRITEBYTECODE=") {
			continue
		}
		out = append(out, item)
	}
	return append(out, "CHRONICLER_GATE_REUSE_DIR="+cache, "PYTHONDONTWRITEBYTECODE=1")
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

type hookRepo struct {
	t      *testing.T
	dir    string
	remote string
	cache  string
}

func newHookRepo(t *testing.T) *hookRepo {
	t.Helper()
	base := t.TempDir()
	r := &hookRepo{
		t:      t,
		dir:    filepath.Join(base, "repo"),
		remote: filepath.Join(base, "remote.git"),
		cache:  filepath.Join(base, "cache"),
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
	gitOutput(t, r.dir, "init", "-q", "-b", "main")
	gitOutput(t, r.dir, "config", "user.name", "Test")
	gitOutput(t, r.dir, "config", "user.email", "test@localhost")
	gitOutput(t, r.dir, "config", "core.hooksPath", "scripts/hooks")
	gitOutput(t, r.dir, "init", "-q", "--bare", r.remote)
	gitOutput(t, r.dir, "remote", "add", "origin", r.remote)
	if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitOutput(t, r.dir, "add", "-A")
	gitOutput(t, r.dir, "commit", "-q", "-m", "base")
	return r
}

func (r *hookRepo) recordAfterGateAt(dir, head string) string {
	r.t.Helper()
	code := `import sys; sys.path.insert(0, sys.argv[1]); import gate_tree_pass; ` +
		`tree, message = gate_tree_pass.record_after_gate(sys.argv[2], sys.argv[3], False, 1); ` +
		`print(tree if tree else message)`
	cmd := exec.Command("python3", "-c", code, filepath.Join(dir, "scripts"), dir, head)
	cmd.Dir = dir
	cmd.Env = repoEnv(r.cache)
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("record pass: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *hookRepo) recordAfterGate(head string) string {
	r.t.Helper()
	return r.recordAfterGateAt(r.dir, head)
}

func (r *hookRepo) pushAt(dir string, args ...string) (bool, string) {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"push", "origin"}, args...)...)
	cmd.Dir = dir
	cmd.Env = repoEnv(r.cache)
	out, err := cmd.CombinedOutput()
	return err == nil, string(out)
}

func (r *hookRepo) push(args ...string) (bool, string) {
	r.t.Helper()
	return r.pushAt(r.dir, args...)
}

func (r *hookRepo) tree() string {
	r.t.Helper()
	return gitOutput(r.t, r.dir, "rev-parse", "HEAD^{tree}")
}

func TestThePrePushHookChecksThePushedTree(t *testing.T) {
	t.Parallel()

	t.Run("a passed tree", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		head := gitOutput(t, r.dir, "rev-parse", "HEAD")
		if got := r.recordAfterGate(head); got != r.tree() {
			t.Fatalf("recorded %q, want tree %q", got, r.tree())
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
		head := gitOutput(t, r.dir, "rev-parse", "HEAD")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if msg := r.recordAfterGate(head); !strings.Contains(msg, "recorded nothing") {
			t.Fatalf("record on a changed checkout: %q", msg)
		}
		entries, err := os.ReadDir(filepath.Join(r.cache, "trees"))
		if err == nil && len(entries) > 0 {
			t.Fatalf("a changed checkout recorded %d pass(es)", len(entries))
		}
		if ok, out := r.push("main"); ok {
			t.Fatalf("push succeeded without a pass: %s", out)
		}
	})

	t.Run("a branch other than main", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		gitOutput(t, r.dir, "checkout", "-q", "-b", "other")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitOutput(t, r.dir, "commit", "-q", "-am", "other")
		if ok, out := r.push("other"); !ok {
			t.Fatalf("push of another branch failed: %s", out)
		}
	})

	t.Run("a deleted branch", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		gitOutput(t, r.dir, "checkout", "-q", "-b", "other")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitOutput(t, r.dir, "commit", "-q", "-am", "other")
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
		head := gitOutput(t, r.dir, "rev-parse", "HEAD")
		r.recordAfterGate(head)
		if ok, out := r.push("main"); !ok {
			t.Fatalf("push of main failed: %s", out)
		}
		if ok, out := r.push("--delete", "main"); ok {
			t.Fatalf("deletion of main succeeded: %s", out)
		}
	})

	t.Run("a broken hook call", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		cmd := exec.Command(filepath.Join(r.dir, "scripts", "hooks", "pre-push"), "origin", r.remote)
		cmd.Dir = r.dir
		cmd.Env = repoEnv(r.cache)
		cmd.Stdin = strings.NewReader("bad line\n")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("hook accepted malformed input: %s", out)
		}
		if !strings.Contains(string(out), "push refused") {
			t.Fatalf("hook failure does not refuse the push: %s", out)
		}
	})

	t.Run("a push of main from a linked worktree", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		linked := filepath.Join(filepath.Dir(r.dir), "linked")
		gitOutput(t, r.dir, "worktree", "add", "-q", "-b", "linked", linked)
		if err := os.WriteFile(filepath.Join(linked, "base.txt"), []byte("linked\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitOutput(t, linked, "commit", "-q", "-am", "linked")
		head := gitOutput(t, linked, "rev-parse", "HEAD")
		tree := gitOutput(t, linked, "rev-parse", "HEAD^{tree}")
		ok, out := r.pushAt(linked, "HEAD:main")
		if ok {
			t.Fatalf("push from a linked worktree succeeded without a pass: %s", out)
		}
		if !strings.Contains(out, tree) || !strings.Contains(out, "scripts/gate.py --merge") {
			t.Fatalf("refusal does not name the tree and the merge gate: %s", out)
		}
		if got := r.recordAfterGateAt(linked, head); got != tree {
			t.Fatalf("recorded %q, want tree %q", got, tree)
		}
		if ok, out := r.pushAt(linked, "HEAD:main"); !ok {
			t.Fatalf("push from a linked worktree failed with a pass: %s", out)
		}
	})

	t.Run("a merge commit with the same files", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		head := gitOutput(t, r.dir, "rev-parse", "HEAD")
		if got := r.recordAfterGate(head); got != r.tree() {
			t.Fatalf("recorded %q, want tree %q", got, r.tree())
		}
		baseTree := r.tree()
		gitOutput(t, r.dir, "checkout", "-q", "-b", "feature")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("feature\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitOutput(t, r.dir, "commit", "-q", "-am", "feature")
		gitOutput(t, r.dir, "checkout", "-q", "main")
		gitOutput(t, r.dir, "merge", "-q", "--no-ff", "-s", "ours", "-m", "merge", "feature")
		if got := r.tree(); got != baseTree {
			t.Fatalf("merge tree %s, want %s", got, baseTree)
		}
		if ok, out := r.push("main"); !ok {
			t.Fatalf("push of a merge commit with a passed tree failed: %s", out)
		}
	})
}
