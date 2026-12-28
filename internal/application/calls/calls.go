// Package calls makes every model call of a Job and records it. A call goes through one place,
// so each Role fails and is shown the same way.
package calls

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const (
	// Tries is the number of attempts that CompleteAndRead makes when the answer cannot be read.
	Tries = 2
	// transientRetries is how many times Recorder.Complete retries a transient failure.
	transientRetries = 3
	maxRetryAfter    = 30 * time.Second
)

// Models gives the model behind a Connection.
type Models func(settings.Connection) (ports.Model, error)

// CallWriter stores one recorded model call. ports.Store implements it directly.
type CallWriter interface {
	RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error)
}

// Recorder makes the calls and writes a row of `llm_messages` for each.
type Recorder struct {
	models Models
	store  CallWriter
	clock  ports.Clock
	env    Env
	log    *slog.Logger
}

func New(models Models, store CallWriter, clock ports.Clock, env Env, log *slog.Logger) *Recorder {
	return &Recorder{models: models, store: store, clock: clock, env: env, log: log}
}

// Call is one call of a Role.
type Call struct {
	Role       failure.Role
	Kind       string // the call kind of the row: narration, quantifier
	Game       ident.GameID
	Job        uint64 // non-zero when called inside a Job
	Connection settings.Connection
	Messages   []ports.Message
	// MaxTokens is the limit of the answer.
	MaxTokens   int
	Temperature *float64
	TopP        *float64
	Custom      map[string]any
	// Annotate runs on accepted answers before the row is written (for example, to record unprompted entries).
	Annotate func(Answer, *story.LLMMessage)
}

// Answer is what a call returned.
type Answer struct {
	Text           string
	StoppedAtLimit bool
	RawResponse    string
}

func (r *Recorder) logger() *slog.Logger {
	if r.log != nil {
		return r.log
	}
	return slog.New(slog.DiscardHandler)
}

func (r *Recorder) logMissingKey(c Call, err error) {
	var missing *ports.MissingKeyError
	envVar := ""
	if errors.As(err, &missing) {
		envVar = missing.EnvVar
	}
	attrs := []any{
		"role", c.Role,
		"kind", c.Kind,
		"provider", c.Connection.ProviderLabel(),
		"connection", c.Connection.Label(),
		"env_var", envVar,
		"game", c.Game,
	}
	if c.Job != 0 {
		attrs = append(attrs, "job", c.Job)
	}
	attrs = append(attrs, "error_line", FailureOf(err).Line)
	r.logger().Warn("provider key missing", attrs...)
}

func (r *Recorder) logCallFailure(c Call, provider, model string, failErr error, durationMS int64) {
	attrs := []any{
		"role", c.Role,
		"kind", c.Kind,
		"provider", provider,
		"model", model,
		"game", c.Game,
	}
	if c.Job != 0 {
		attrs = append(attrs, "job", c.Job)
	}
	attrs = append(attrs, "failure", kindOf(failErr).String())
	var modelErr *ports.ModelError
	if errors.As(failErr, &modelErr) && modelErr.Status != 0 {
		attrs = append(attrs, "status", modelErr.Status)
	}
	attrs = append(attrs, "duration_ms", durationMS, "error_line", FailureOf(failErr).Line)
	r.logger().Error("provider call failed", attrs...)
}

// Complete makes one call, retrying transient failures (HTTP 429, HTTP 503, and empty
// answers) up to three times before failing. The judge reads the answer and may refuse it;
// a refusal is recorded on the row of the call, as an error of the call.
func (r *Recorder) Complete(ctx context.Context, c Call, judge func(Answer) error) (Answer, error) {
	if err := CheckKey(c.Connection, r.env); err != nil {
		r.logMissingKey(c, err)
		return Answer{}, err
	}
	model, err := r.models(c.Connection)
	if err != nil {
		r.logCallFailure(c, c.Connection.ProviderLabel(), c.Connection.Model, err, 0)
		return Answer{}, err
	}
	messages := prompt.RemoveImages(c.Messages)
	timeout := time.Duration(c.Connection.ResolveCallTimeoutSecs()) * time.Second
	started := r.clock.Now()

	var (
		reply         ports.ModelReply
		answer        Answer
		attemptErr    error
		modelErrRaw   bool
		cancelledWait bool
	)
	for attempt := 1; attempt <= 1+transientRetries; attempt++ {
		reply, answer, attemptErr, modelErrRaw = r.completeAttempt(ctx, model, c, messages, timeout, judge)
		if attemptErr == nil || !isTransientFailure(attemptErr) || attempt > transientRetries || ctx.Err() != nil {
			break
		}
		r.logger().Warn("model call failed, trying again", "role", c.Role, "try", attempt, "failure", kindOf(attemptErr).String(), "error_line", FailureOf(attemptErr).Line)
		if !waitRetry(ctx, retryWait(attemptErr, attempt)) {
			cancelledWait = true
			break
		}
	}

	finished := r.clock.Now()
	durationMS := max(0, finished.Sub(started).Milliseconds())
	var gameID *ident.GameID
	if c.Game != 0 {
		id := c.Game
		gameID = &id
	}
	row := story.LLMMessage{
		GameID: gameID, Role: c.Role, Kind: story.CallKind(c.Kind),
		ConnectionName: c.Connection.Label(),
		Provider:       firstNonEmpty(reply.Backend, c.Connection.ProviderLabel()),
		Model:          firstNonEmpty(reply.Model, c.Connection.Model),
		RawRequest:     []byte(reply.RawRequest), RawResponse: []byte(reply.RawResponse),
		At: finished, DurationMS: durationMS,
	}
	if attemptErr == nil {
		row.ParsedText = answer.Text
		if c.Annotate != nil {
			c.Annotate(answer, &row)
		}
		r.record(ctx, c, row)
		return answer, nil
	}
	if cancelledWait {
		attemptErr = ctx.Err()
	} else if !modelErrRaw {
		row.ParsedText = answer.Text
	}
	var modelErr *ports.ModelError
	if errors.As(attemptErr, &modelErr) {
		if modelErr.RawRequest != "" {
			row.RawRequest = []byte(modelErr.RawRequest)
		}
		if modelErr.RawResponse != "" {
			row.RawResponse = []byte(modelErr.RawResponse)
		}
	}
	row.Error = "LLM Error: " + attemptErr.Error()
	r.record(ctx, c, row)
	if ctx.Err() == nil {
		r.logCallFailure(c, row.Provider, row.Model, attemptErr, durationMS)
	}
	return answer, attemptErr
}

func (r *Recorder) completeAttempt(
	ctx context.Context,
	model ports.Model,
	c Call,
	messages []ports.Message,
	timeout time.Duration,
	judge func(Answer) error,
) (ports.ModelReply, Answer, error, bool) {
	attemptStarted := r.clock.Now()
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	reply, err := model.Complete(callCtx, ports.ModelRequest{
		Connection: c.Connection, APIKey: APIKey(c.Connection, r.env), Messages: messages,
		MaxTokens: c.MaxTokens, Temperature: c.Temperature, TopP: c.TopP, Custom: c.Custom,
		GameID: c.Game, Purpose: string(c.Role),
	})
	attemptElapsed := max(0, r.clock.Now().Sub(attemptStarted))
	if err != nil {
		return reply, Answer{}, asModelError(ctx, callCtx, err, c.Connection, attemptElapsed), true
	}
	answer := Answer{Text: reply.Text, StoppedAtLimit: reply.StoppedAtLimit, RawResponse: reply.RawResponse}
	if strings.TrimSpace(answer.Text) == "" {
		return reply, answer, &ports.ModelError{Kind: ports.ErrEmpty, RawResponse: reply.RawResponse}, false
	}
	if judge != nil {
		return reply, answer, judge(answer), false
	}
	return reply, answer, nil, false
}

// CompleteAndRead is Complete with Tries attempts, for a Role whose answer a reader may
// refuse. It stops when ctx ends or when Recorder.Complete already exhausted transient retries.
func CompleteAndRead[T any](ctx context.Context, r *Recorder, c Call, read func(Answer) (T, error)) (T, error) {
	var value T
	var err error
	for try := 1; try <= Tries; try++ {
		if try > 1 {
			if ctx.Err() != nil {
				break
			}
			r.logger().Warn("model call failed, trying again", "role", c.Role, "try", try-1, "failure", kindOf(err).String(), "error_line", FailureOf(err).Line)
		}
		_, err = r.Complete(ctx, c, func(a Answer) error {
			var readErr error
			value, readErr = read(a)
			return readErr
		})
		if err == nil {
			return value, nil
		}
		var missing *ports.MissingKeyError
		if errors.As(err, &missing) || isTransientFailure(err) || ctx.Err() != nil {
			break
		}
	}
	var zero T
	return zero, err
}

func isTransientFailure(err error) bool {
	var model *ports.ModelError
	if !errors.As(err, &model) {
		return false
	}
	switch model.Kind {
	case ports.ErrHTTP:
		return model.Status == 429 || model.Status == 503
	case ports.ErrEmpty:
		return true
	case ports.ErrNetwork, ports.ErrTimeout, ports.ErrBudgetSpent, ports.ErrParse, ports.ErrTooLong:
		return false
	default:
		return false
	}
}

func retryWait(err error, retry int) time.Duration {
	var model *ports.ModelError
	if errors.As(err, &model) && model.RetryAfter > 0 {
		return min(model.RetryAfter, maxRetryAfter)
	}
	return time.Second << retry
}

func waitRetry(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (r *Recorder) record(ctx context.Context, c Call, row story.LLMMessage) {
	// The row is written even when the request is over, so a Stop leaves no gap.
	noCancel := context.WithoutCancel(ctx)
	if _, err := r.store.RecordCall(noCancel, row); err != nil {
		r.logger().Warn("the call could not be recorded", "role", c.Role, "error", err)
		return
	}
}

// asModelError names the failure of a call that did not return a ModelError: the deadline
// of the call is a timeout, anything else did not reach the model.
func asModelError(parent, callCtx context.Context, err error, c settings.Connection, elapsed time.Duration) error {
	var model *ports.ModelError
	var missing *ports.MissingKeyError
	if errors.As(err, &model) || errors.As(err, &missing) {
		return err
	}
	if callCtx.Err() != nil && parent.Err() == nil {
		return &ports.ModelError{Kind: ports.ErrTimeout, TimeoutSecs: c.ResolveCallTimeoutSecs(), ElapsedSecs: int(elapsed.Seconds())}
	}
	return &ports.ModelError{Kind: ports.ErrNetwork, URL: c.BaseURLOrDefault() + "/chat/completions", Detail: err.Error()}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
