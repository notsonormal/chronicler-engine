package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestInitialGameGuardrailRejectsNonInitialReads(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module github.com/notsonormal/chronicler-engine\n\ngo 1.27\n",
		"internal/application/ports/store.go": `package ports

import "context"

type Store interface {
	InitialGame(ctx context.Context) (int64, bool, error)
}

func ResolveInitialGame(ctx context.Context, s Store) (int64, bool) {
	id, ok, _ := s.InitialGame(ctx)
	return id, ok
}
`,
		"internal/adapters/storage/sqlite/store.go": `package sqlite

import "context"

type Store struct{}

func (*Store) InitialGame(ctx context.Context) (int64, bool, error) {
	return 1, true, nil
}
`,
		"internal/adapters/http/httpkit/httpkit.go": `package httpkit

import "context"

type GameLookup interface {
	Initial(ctx context.Context) (int64, bool)
}
`,
		"internal/application/games/games.go": `package games

import (
	"context"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

type Service struct{ store ports.Store }

func (s *Service) Initial(ctx context.Context) (int64, bool) {
	return ports.ResolveInitialGame(ctx, s.store)
}

func (s *Service) BadDirect(ctx context.Context) (int64, bool) {
	id, ok, _ := s.store.InitialGame(ctx)
	return id, ok
}

func (s *Service) BadMethodValue(ctx context.Context) (int64, bool) {
	fn := s.store.InitialGame
	id, ok, _ := fn(ctx)
	return id, ok
}

func (s *Service) BadHelperValue(ctx context.Context) (int64, bool) {
	fn := ports.ResolveInitialGame
	return fn(ctx, s.store)
}
`,
		"internal/adapters/http/server/bad.go": `package server

import (
	"context"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
)

func ReadConcreteGameSvc(ctx context.Context, svc *games.Service) (int64, bool) {
	return svc.Initial(ctx)
}

func ReadConcreteSQLite(ctx context.Context, st *sqlite.Store) (int64, bool) {
	id, ok, _ := st.InitialGame(ctx)
	return id, ok
}

func ReadMethodExpr(ctx context.Context, st *sqlite.Store) (int64, bool) {
	id, ok, _ := (*sqlite.Store).InitialGame(st, ctx)
	return id, ok
}

func ReadIfaceValue(ctx context.Context, gl httpkit.GameLookup) (int64, bool) {
	fn := gl.Initial
	return fn(ctx)
}

func RawSQL() string { return "SELECT game_id FROM active_game WHERE id=1" }
`,
		"cmd/app/main.go": `package main

import (
	"context"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
)

func main() {
	var svc games.Service
	var st sqlite.Store
	_, _ = server.ReadConcreteGameSvc(context.Background(), &svc)
	_, _ = server.ReadConcreteSQLite(context.Background(), &st)
	_, _ = server.ReadMethodExpr(context.Background(), &st)
	_, _ = server.ReadIfaceValue(context.Background(), &svc)
	_ = server.RawSQL()
}
`,
	})
	rules := []guardrails.InitialGameReadRule{
		{Name: "ports.Store.InitialGame", Pkg: "internal/application/ports", Type: "Store", Method: "InitialGame"},
		{Name: "ports.ResolveInitialGame", Pkg: "internal/application/ports", Method: "ResolveInitialGame"},
		{Name: "httpkit.GameLookup.Initial", Pkg: "internal/adapters/http/httpkit", Type: "GameLookup", Method: "Initial"},
	}
	places := []guardrails.InitialGameReadPlace{
		{Target: "ports.Store.InitialGame", File: "internal/application/ports/store.go", Function: "ResolveInitialGame"},
		{Target: "ports.ResolveInitialGame", File: "internal/application/games/games.go", Function: "Initial"},
	}
	problems, err := guardrails.CheckInitialGame(root, rules, places)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{
		"internal/application/games/games.go:15 (BadDirect): forbidden read of stored initial Game via ports.Store.InitialGame",
		"internal/application/games/games.go:20 (BadMethodValue): forbidden read of stored initial Game via ports.Store.InitialGame",
		"internal/application/games/games.go:26 (BadHelperValue): forbidden read of stored initial Game via ports.ResolveInitialGame",
		"internal/adapters/http/server/bad.go:11 (ReadConcreteGameSvc): forbidden read of stored initial Game via httpkit.GameLookup.Initial",
		"internal/adapters/http/server/bad.go:15 (ReadConcreteSQLite): forbidden read of stored initial Game via ports.Store.InitialGame",
		"internal/adapters/http/server/bad.go:20 (ReadMethodExpr): forbidden read of stored initial Game via ports.Store.InitialGame",
		"internal/adapters/http/server/bad.go:25 (ReadIfaceValue): forbidden read of stored initial Game via httpkit.GameLookup.Initial",
		"internal/adapters/http/server/bad.go:29 (RawSQL): forbidden reference to SQL table active_game",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing problem %q in:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "(Initial)") || strings.Contains(joined, "(InitialGame)") {
		t.Errorf("allowlisted functions should pass, got:\n%s", joined)
	}
}

func TestInitialGameGuardrailReportsStalePlace(t *testing.T) {
	t.Parallel()
	root := writeModule(t, map[string]string{
		"go.mod": "module github.com/notsonormal/chronicler-engine\n\ngo 1.27\n",
		"internal/application/ports/store.go": `package ports

import "context"

type Store interface {
	InitialGame(ctx context.Context) (int64, bool, error)
}
`,
	})
	rules := []guardrails.InitialGameReadRule{
		{Name: "ports.Store.InitialGame", Pkg: "internal/application/ports", Type: "Store", Method: "InitialGame"},
	}
	places := []guardrails.InitialGameReadPlace{
		{Target: "ports.Store.InitialGame", File: "internal/application/games/games.go", Function: "Boot"},
	}
	problems, err := guardrails.CheckInitialGame(root, rules, places)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "matches nothing: remove the stale entry") {
		t.Fatalf("got problems = %v, want 1 stale place problem", problems)
	}
}
