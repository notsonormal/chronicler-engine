package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

const (
	TestSystemPrompt = "You are a connectivity probe. Answer with one short word."
	TestUserPrompt   = "Reply with one short word to confirm you are reachable."
	TestMaxTokens    = 8
	// Room for a reasoning model to reach its answer, because only the answer shows that the schema held.
	TestStructuredMaxTokens = 2048
)

var errSchemaIgnored = errtext.New("The provider answered, but it did not follow the JSON schema. Turn off Structured answers for this Connection.")

// The prompt asks for a plain word, so a JSON answer can only come from the schema.
var testAnswerSchema = &ports.AnswerSchema{Name: "connection_test", Schema: json.RawMessage(
	`{"type":"object","properties":{"word":{"type":"string"}},"required":["word"],"additionalProperties":false}`,
)}

func followsTestSchema(answer string) bool {
	var parsed struct {
		Word *string `json:"word"`
	}
	return json.Unmarshal([]byte(answer), &parsed) == nil && parsed.Word != nil
}

type TestResult struct {
	ElapsedMs   int64
	BackendName string
	ModelName   string
}

type TestService struct {
	settings *Service
	models   calls.Models
	env      calls.Env
}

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

// TestSaved gives the name of the Connection as well, also when the test fails. The name is empty
// when the Connection could not be read.
func (ts *TestService) TestSaved(ctx context.Context, id ident.ConnectionID) (name string, res TestResult, err error) {
	cfg, err := ts.settings.Get(ctx)
	if err != nil {
		return "", TestResult{}, err
	}
	conn, ok := cfg.Connection(id)
	if !ok {
		return "", TestResult{}, fmt.Errorf("%w: Connection not found", errtext.ErrNotFound)
	}
	res, err = ts.TestConnection(ctx, conn)
	return conn.Name, res, err
}

func (ts *TestService) TestInput(ctx context.Context, input ConnectionInput) (TestResult, error) {
	conn, err := input.ToConnection("")
	if err != nil {
		return TestResult{}, err
	}
	if conn.APIKey == "" && !input.ClearAPIKey && input.ConnectionID != "" {
		cfg, err := ts.settings.Get(ctx)
		if err != nil {
			return TestResult{}, err
		}
		if saved, ok := cfg.Connection(ident.ConnectionID(input.ConnectionID)); ok &&
			conn.Provider == saved.Provider &&
			strings.TrimSpace(conn.BaseURL) == strings.TrimSpace(saved.BaseURL) {
			conn.APIKey = saved.APIKey
		}
	}
	return ts.TestConnection(ctx, conn)
}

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

	maxTokens := TestMaxTokens
	if conn.StructuredAnswers {
		maxTokens = min(TestStructuredMaxTokens, conn.ResolveMaxOutputTokens())
	}
	started := time.Now()
	reply, err := model.Complete(callCtx, ports.ModelRequest{
		Connection: conn,
		APIKey:     calls.APIKey(conn, ts.env),
		Messages: []ports.Message{
			{Role: ports.RoleSystem, Text: TestSystemPrompt},
			{Role: ports.RoleUser, Text: TestUserPrompt},
		},
		MaxTokens: maxTokens,
		Schema:    testAnswerSchema,
		Purpose:   "connection_test",
	})
	elapsed := time.Since(started)
	if err != nil {
		// Reasoning models can spend TestMaxTokens before emitting content, which still proves reachability.
		var modelErr *ports.ModelError
		if errors.As(err, &modelErr) && modelErr.Kind == ports.ErrBudgetSpent && !conn.StructuredAnswers {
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
	if conn.StructuredAnswers && reply.StoppedAtLimit {
		return TestResult{}, &ports.ModelError{Kind: ports.ErrTooLong}
	}
	if conn.StructuredAnswers && !followsTestSchema(reply.Text) {
		return TestResult{}, errSchemaIgnored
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
