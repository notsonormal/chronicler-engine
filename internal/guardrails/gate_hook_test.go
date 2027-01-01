package guardrails_test

import (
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
	environ []string
}

func newHookRepo(t *testing.T) *hookRepo {
	t.Helper()
	base := t.TempDir()
	r := &hookRepo{
		t:       t,
		dir:     filepath.Join(base, "repo"),
		remote:  filepath.Join(base, "remote.git"),
		environ: append([]string{}, os.Environ()...),
	}
	source, err := guardrails.FindRepo()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(source.Root, "scripts", "hooks", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(r.dir, "scripts", "hooks", "pre-push")
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, 0o755); err != nil {
		t.Fatal(err)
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

func (r *hookRepo) gitAt(dir string, args ...string) {
	r.t.Helper()
	gitOutputEnv(r.t, dir, r.environ, args...)
}

func (r *hookRepo) git(args ...string) {
	r.t.Helper()
	r.gitAt(r.dir, args...)
}

func (r *hookRepo) pushAt(dir string, args ...string) (bool, string) {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"push", "origin"}, args...)...)
	cmd.Dir = dir
	cmd.Env = cleanEnv(r.environ)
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
	cmd.Env = cleanEnv(r.environ)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	return err == nil, string(out)
}

func TestThePrePushHookRefusesMainAndAllowsBranches(t *testing.T) {
	t.Parallel()

	t.Run("a direct push to main", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		ok, out := r.push("main")
		if ok {
			t.Fatalf("push of main succeeded: %s", out)
		}
		if !strings.Contains(out, "push refused: main takes changes through a pull request") {
			t.Fatalf("refusal does not name the pull request rule: %s", out)
		}
	})

	t.Run("a deleted main", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		zero := strings.Repeat("0", 40)
		line := "refs/heads/main " + zero + " refs/heads/main " + zero + "\n"
		ok, out := r.runHookAt(r.dir, line)
		if ok {
			t.Fatalf("deletion of main succeeded: %s", out)
		}
		if !strings.Contains(out, "push refused: deleting main is not allowed") {
			t.Fatalf("deletion of main was not refused by the hook: %s", out)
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
		if ok, out := r.push("--delete", "other"); !ok {
			t.Fatalf("deletion of another branch failed: %s", out)
		}
	})

	t.Run("a push of a branch and main together", func(t *testing.T) {
		t.Parallel()
		r := newHookRepo(t)
		r.git("checkout", "-q", "-b", "other")
		if err := os.WriteFile(filepath.Join(r.dir, "base.txt"), []byte("other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git("commit", "-q", "-am", "other")
		ok, out := r.push("other", "main")
		if ok {
			t.Fatalf("push that names main succeeded: %s", out)
		}
		if !strings.Contains(out, "push refused") {
			t.Fatalf("push failure was not refused by the hook: %s", out)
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
		ok, out := r.pushAt(linked, "HEAD:main")
		if ok {
			t.Fatalf("push from a linked worktree succeeded: %s", out)
		}
		if !strings.Contains(out, "push refused: main takes changes through a pull request") {
			t.Fatalf("refusal from a linked worktree: %s", out)
		}
	})

}
