package guardrails_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestTheProductCodeFollowsItsRules(t *testing.T) {
	t.Parallel()
	repo, _ := repoFiles(t)
	problems, err := guardrails.ProductProblems(repo.Root, guardrails.KeptUnused)
	if err != nil {
		t.Fatal(err)
	}
	fail(t, problems)
}

func TestUnusedCodeFindsWhatOnlyATestUses(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.27\n",
		"cmd/app/main.go": "package main\n\nimport (\n\t\"example.com/m/internal/a\"\n\t\"example.com/m/internal/b\"\n)\n\nfunc main() { _ = b.U{}; a.Run(a.New()) }\n",
		"internal/a/a.go": `package a

import (
	"errors"
	"html/template"
	"io"
)

type T struct{ n int }

func New() *T { return &T{} }

func (t *T) Called()                    {}
func (t *T) OnlyInATest()               {}
func (t *T) ByInterface()               {}
func (t *T) ByUnusedInterface()         {}
func (t *T) InTemplate() int            { return t.n }
func (t *T) Read(p []byte) (int, error) { return len(p), nil }
func (t T) Clone() T                    { return t }

type fault struct{ cause error }

func (f fault) Error() string { return f.cause.Error() }
func (f fault) Unwrap() error { return f.cause }

type runner interface {
	ByInterface()
	ByUnusedInterface()
}

type cloner[X any] interface{ Clone() X }

func each[X cloner[X]](in []X) (out []X) {
	for _, x := range in {
		out = append(out, x.Clone())
	}
	return out
}

func Run(t *T) {
	t.Called()
	var r runner = t
	r.ByInterface()
	_, _ = io.ReadAll(t)
	_ = each([]T{*t})
	_ = template.New("x").Execute(io.Discard, t)
	_ = errors.Is(fault{io.EOF}, io.EOF)
}

func Recursive(n int) int { return Recursive(n - 1) }

func Ping(n int) int { return Pong(n) }
func Pong(n int) int { return Ping(n) }

type Node struct{ Next *Node }

type Alone struct{}

func (Alone) Method() Alone { return Alone{} }

var Nobody = 1

const Free = 2
`,
		"internal/a/a.html":           "{{.InTemplate}}",
		"internal/b/b.go":             "package b\n\ntype U struct{}\n\nfunc (U) InTemplate() {}\n",
		"internal/a/a_test.go":        "package a\n\nimport \"testing\"\n\nfunc TestT(t *testing.T) { New().OnlyInATest() }\n",
		"internal/extra/extra.go":     "package extra\n\nfunc Lonely() {}\n",
		"internal/testkit/testkit.go": "package testkit\n\nimport \"example.com/m/internal/extra\"\n\nfunc Helper() { extra.Lonely() }\n",
	})
	unused, err := guardrails.UnusedCode(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"internal/a.Alone", "internal/a.Nobody", "internal/a.Node", "internal/a.Ping", "internal/a.Pong", "internal/a.Recursive",
		"internal/a.T.ByUnusedInterface", "internal/a.T.OnlyInATest", "internal/b.U.InTemplate", "internal/extra.Lonely",
	}
	if got := slices.Sorted(maps.Keys(unused)); !slices.Equal(got, want) {
		t.Fatalf("unused = %q\nwant     %q", got, want)
	}
	if at := unused["internal/extra.Lonely"]; at != "internal/extra/extra.go:3" {
		t.Errorf("place = %q", at)
	}

	kept := map[string]string{"internal/a.Nobody": "why", "internal/a.New": "stale"}
	problems := guardrails.CheckUnused(map[string]string{"internal/a.Nobody": "a.go:1", "internal/a.Recursive": "a.go:2"}, kept)
	if len(problems) != 2 {
		t.Errorf("problems = %q, want the unkept function and the stale entry", problems)
	}
}

func TestWhatOnlyAnEntryWithNoPageYetReachesNeedsNoEntry(t *testing.T) {
	t.Parallel()
	module := func(main string) string {
		return writeModule(t, map[string]string{
			"go.mod":          "module example.com/m\n\ngo 1.27\n",
			"cmd/app/main.go": main,
			"internal/a/a.go": `package a

type Draft struct{}

func (Draft) Orphan() {}

func Add(Draft) { check() }

func check() {}

func Used() {}
`,
		})
	}
	problems := func(main string, kept map[string]string) []string {
		t.Helper()
		got, err := guardrails.UnusedProblems(module(main), kept)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	names := func(problems []string, want ...string) {
		t.Helper()
		if len(problems) != len(want) {
			t.Fatalf("problems = %q, want %q", problems, want)
		}
		for _, name := range want {
			if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, name) }) {
				t.Errorf("problems = %q, want one for %s", problems, name)
			}
		}
	}
	waiting := "package main\n\nimport \"example.com/m/internal/a\"\n\nfunc main() { a.Used() }\n"
	kept := map[string]string{"internal/a.Add": guardrails.NoPageYet}

	names(problems(waiting, kept), "internal/a.Draft.Orphan:")
	names(problems(waiting, map[string]string{"internal/a.Add": "another reason"}), "internal/a.Draft:", "internal/a.check:")
	called := "package main\n\nimport \"example.com/m/internal/a\"\n\nfunc main() { a.Used(); a.Add(a.Draft{}) }\n"
	names(problems(called, kept), "KeptUnused names internal/a.Add,", "internal/a.Draft.Orphan:")
}
