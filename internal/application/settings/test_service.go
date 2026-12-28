package settings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	// TestSystemPrompt is the fixed system prompt sent by Connection tests.
	TestSystemPrompt = "You are a connectivity probe. Answer with one short word."
	// TestUserPrompt is the fixed user prompt sent by Connection tests.
	TestUserPrompt = "Reply with one short word to confirm you are reachable."
	// TestMaxTokens caps Connection test output while allowing reachability checks on reasoning models.
	TestMaxTokens = 8
)

// TestResult reports a passing Connection test.
type TestResult struct {
	ElapsedMs   int64
	BackendName string
	ModelName   string
}

// TestService probes Connections directly through the model adapter without recording
// LLM messages or mutating Game state and Role health.
type TestService struct {
	settings *Service
	models   calls.Models
	env      calls.Env
}

// NewTestService constructs a Connection TestService.
func NewTestService(settingsSvc *Service, models calls.Models, env calls.Env) *TestService {
	if env == nil {
		env = func(string) string { return "" }
	}
	return &TestService{
		settings: settingsSvc,
		models:   models,
		env:      env,
	}
}

// TestSaved looks up a saved Connection by id and tests it without recording a call.
func (ts *TestService) TestSaved(ctx context.Context, id ident.ConnectionID) (TestResult, error) {
	cfg, err := ts.settings.Get(ctx)
	if err != nil {
		return TestResult{}, err
	}
	conn, ok := cfg.Connection(id)
	if !ok {
		return TestResult{}, fmt.Errorf("%w: Connection not found", errtext.ErrNotFound)
	}
	return ts.TestConnection(ctx, conn)
}

// TestInput validates unsaved Connection form input and tests it without saving anything.
func (ts *TestService) TestInput(ctx context.Context, input ConnectionInput) (TestResult, error) {
	conn, err := input.ToConnection("")
	if err != nil {
		return TestResult{}, err
	}
	return ts.TestConnection(ctx, conn)
}

// TestConnection checks key availability before calling the model adapter and reports
// latency, provider label, and model name.
func (ts *TestService) TestConnection(ctx context.Context, conn settings.Connection) (TestResult, error) {
	if err := calls.CheckKey(conn, ts.env); err != nil {
		return TestResult{}, err
	}
	model, err := ts.models(conn)
	if err != nil {
		return TestResult{}, err
	}
	timeout := time.Duration(conn.ResolveCallTimeoutSecs()) * time.Second
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	started := time.Now()
	reply, err := model.Complete(callCtx, ports.ModelRequest{
		Connection: conn,
		APIKey:     calls.APIKey(conn, ts.env),
		Messages: []ports.Message{
			{Role: ports.RoleSystem, Text: TestSystemPrompt},
			{Role: ports.RoleUser, Text: TestUserPrompt},
		},
		MaxTokens: TestMaxTokens,
		Purpose:   "connection_test",
	})
	elapsed := time.Since(started)
	if err != nil {
		// Reasoning models can spend TestMaxTokens before emitting content, which still proves reachability.
		var modelErr *ports.ModelError
		if errors.As(err, &modelErr) && modelErr.Kind == ports.ErrBudgetSpent {
			return TestResult{
				ElapsedMs:   elapsed.Milliseconds(),
				BackendName: conn.ProviderLabel(),
				ModelName:   conn.Model,
			}, nil
		}
		var missing *ports.MissingKeyError
		if errors.As(err, &modelErr) || errors.As(err, &missing) {
			return TestResult{}, err
		}
		if callCtx.Err() != nil && ctx.Err() == nil {
			return TestResult{}, &ports.ModelError{
				Kind:        ports.ErrTimeout,
				TimeoutSecs: conn.ResolveCallTimeoutSecs(),
				ElapsedSecs: int(elapsed.Seconds()),
			}
		}
		return TestResult{}, &ports.ModelError{
			Kind:   ports.ErrNetwork,
			URL:    conn.BaseURLOrDefault() + "/chat/completions",
			Detail: err.Error(),
		}
	}
	backend := reply.Backend
	if backend == "" {
		backend = conn.ProviderLabel()
	}
	modelName := reply.Model
	if modelName == "" {
		modelName = conn.Model
	}
	return TestResult{
		ElapsedMs:   elapsed.Milliseconds(),
		BackendName: backend,
		ModelName:   modelName,
	}, nil
}
