package guardrails_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, source := range files {
		file := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestSingleWriterFindsCallsOutsideAllowedPlaces(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod":                         "module example.com/m\n\ngo 1.27\n",
		"internal/domain/ident/ident.go": "package ident\n\ntype GameID int\n",
		"internal/application/ports/ports.go": `package ports

import (
	"context"

	"example.com/m/internal/domain/ident"
)

type GameTx interface{ Touch() }

type Store interface {
	Update(ctx context.Context, id ident.GameID, fn func(GameTx) error) error
	SetInitialGame(ctx context.Context, id ident.GameID) error
	Read(ctx context.Context, id ident.GameID) (int, error)
}
`,
		"internal/application/jobspec/ports.go": `package jobspec

import (
	"context"

	"example.com/m/internal/domain/ident"
)

type Tx interface{ Touch() }

type Store interface {
	Update(ctx context.Context, id ident.GameID, fn func(Tx) error) error
	SetInitial(ctx context.Context, id ident.GameID) error
	Game(ctx context.Context, id ident.GameID) (int, error)
}
`,
		"internal/application/jobsteps/store.go": `package jobsteps

import (
	"context"

	"example.com/m/internal/application/ports"
)

func Save(s ports.Store) error {
	return s.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}
`,
		"internal/application/jobs/run.go": `package jobs

import (
	"context"

	"example.com/m/internal/application/jobspec"
)

func Save(s jobspec.Store) error {
	return s.Update(context.Background(), 0, func(jobspec.Tx) error { return nil })
}
`,
		"internal/application/catalogue/catalogue.go": `package catalogue

import (
	"context"

	"example.com/m/internal/application/jobspec"
	"example.com/m/internal/application/ports"
	"example.com/m/internal/domain/ident"
)

func Bad(s ports.Store) error {
	return s.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

type small interface {
	Update(ctx context.Context, id ident.GameID, fn func(ports.GameTx) error) error
}

func Hidden(s small) error {
	return s.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

func Anonymous(s interface {
	Update(context.Context, ident.GameID, func(ports.GameTx) error) error
}) error {
	return s.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

type wide interface {
	ports.Store
	Extra()
}

func Wider(s wide) error {
	return s.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

type embedStore struct{ ports.Store }

func Embedded(e embedStore) error {
	return e.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

type embedSmall struct{ small }

func EmbeddedSmall(e embedSmall) error {
	return e.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

type mixed interface {
	Update(ctx context.Context, id ident.GameID, fn func(ports.GameTx) error) error
	Extra()
}

func Mixed(s mixed) error {
	return s.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}

type otherShape interface{ Update(id ident.GameID) error }

func OtherShape(s otherShape) error { return s.Update(0) }

func Value(s ports.Store) func(context.Context, ident.GameID, func(ports.GameTx) error) error {
	return s.Update
}

func BadJobspec(s jobspec.Store) error {
	return s.Update(context.Background(), 0, func(jobspec.Tx) error { return nil })
}

type pinger struct{}

func (pinger) Refresh(ctx context.Context, id ident.GameID) error { return nil }

func RefreshCall(p pinger) error {
	return p.Refresh(context.Background(), 0)
}

type odd struct{}

func (odd) Update(ctx context.Context, id ident.GameID, fn func(ports.GameTx) error) error { return nil }

func OddCall(o odd) error {
	return o.Update(context.Background(), 0, func(ports.GameTx) error { return nil })
}
`,
	})
	rules := []guardrails.StoreRule{
		{Name: "ports.Store", Pkg: "internal/application/ports", Type: "Store", Writes: []string{"Update", "SetInitialGame"}, Other: []string{"Read"}},
		{Name: "jobspec.Store", Pkg: "internal/application/jobspec", Type: "Store", Writes: []string{"Update", "SetInitial"}, Other: []string{"Game"}},
	}
	places := []guardrails.WritePlace{
		{Store: "ports.Store", File: "internal/application/jobsteps/store.go", Methods: []string{"Update"}},
		{Store: "jobspec.Store", File: "internal/application/jobs/", Methods: []string{"Update"}},
	}
	problems, err := guardrails.CheckSingleWriter(root, rules, places)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 9 {
		t.Fatalf("problems = %d, want 9:\n%s", len(problems), strings.Join(problems, "\n"))
	}
	for _, want := range []string{"Bad calls", "Hidden calls", "Anonymous calls", "Wider calls", "Embedded calls", "EmbeddedSmall calls", "Mixed calls", "Value calls", "BadJobspec calls"} {
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, want) }) {
			t.Errorf("no problem names %q:\n%s", want, strings.Join(problems, "\n"))
		}
	}
	for _, problem := range problems {
		if !strings.Contains(problem, "catalogue.go") {
			t.Errorf("problem not in catalogue.go: %s", problem)
		}
		if !strings.Contains(problem, "single writer") || !strings.Contains(problem, "saved Game") {
			t.Errorf("problem does not name the principle: %s", problem)
		}
	}
	if slices.ContainsFunc(problems, func(p string) bool {
		return strings.Contains(p, "Refresh") || strings.Contains(p, "OddCall") || strings.Contains(p, "OtherShape") || strings.Contains(p, "odd.Update")
	}) {
		t.Errorf("an unrelated method was reported:\n%s", strings.Join(problems, "\n"))
	}
	for _, allowed := range []string{"jobsteps/store.go", "jobs/run.go"} {
		if slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, allowed) }) {
			t.Errorf("allowed call in %s was reported:\n%s", allowed, strings.Join(problems, "\n"))
		}
	}
}

func TestSingleWriterFailsOnBadMarksAndAllowedPlaces(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"internal/application/ports/ports.go": `package ports

import "context"

type GameTx interface{ Touch() }

type Store interface {
	Update(ctx context.Context, id int, fn func(GameTx) error) error
	Read(ctx context.Context, id int) (int, error)
}

type ExtraStore interface {
	Update(ctx context.Context, id int, fn func(GameTx) error) error
	Read(ctx context.Context, id int) (int, error)
	Write(ctx context.Context, id int) error
}

type TwoWritesStore interface {
	Update(ctx context.Context, id int, fn func(GameTx) error) error
	SetInitialGame(ctx context.Context, id int) error
	Read(ctx context.Context, id int) (int, error)
}

type GoneStore interface {
	Update(ctx context.Context, id int, fn func(GameTx) error) error
	Read(ctx context.Context, id int) (int, error)
}
`,
		"internal/application/jobsteps/store.go": `package jobsteps

import (
	"context"

	"example.com/m/internal/application/ports"
)

func Save(s ports.Store) error {
	return s.Update(context.Background(), 1, func(ports.GameTx) error { return nil })
}
`,
	})
	rules := []guardrails.StoreRule{
		{Name: "ports.Store", Pkg: "internal/application/ports", Type: "Store", Writes: []string{"Update"}, Other: []string{"Read"}},
		{Name: "ports.ExtraStore", Pkg: "internal/application/ports", Type: "ExtraStore", Writes: []string{"Update"}, Other: []string{"Read"}},
		{Name: "ports.TwoWritesStore", Pkg: "internal/application/ports", Type: "TwoWritesStore", Writes: []string{"Update", "SetInitialGame"}, Other: []string{"Read"}},
		{Name: "ports.GoneStore", Pkg: "internal/application/ports", Type: "GoneStore", Writes: []string{"Update"}, Other: []string{"Read", "Gone"}},
		{Name: "ports.MissingStore", Pkg: "internal/application/missing", Type: "Store", Writes: []string{"Update"}},
	}
	places := []guardrails.WritePlace{
		{Store: "ports.Store", File: "internal/application/jobsteps/store.go", Methods: []string{"Update"}},
		{Store: "ports.TwoWritesStore", File: "internal/application/games/games.go", Function: "Boot", Methods: []string{"SetInitialGame"}},
	}
	problems, err := guardrails.CheckSingleWriter(root, rules, places)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 4 {
		t.Fatalf("problems = %d, want 4:\n%s", len(problems), strings.Join(problems, "\n"))
	}
	for _, want := range []string{
		"ports.ExtraStore.Write is not marked as a Game write or as something else",
		"the single-writer check marks ports.GoneStore.Gone, which the interface does not have",
		"the allowed place ports.TwoWritesStore in internal/application/games/games.go Boot names SetInitialGame, but no call matches: remove the stale entry",
		"the single-writer check cannot find the interface ports.MissingStore (internal/application/missing.Store)",
	} {
		if !slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, want) }) {
			t.Errorf("no problem contains %q:\n%s", want, strings.Join(problems, "\n"))
		}
	}
}
