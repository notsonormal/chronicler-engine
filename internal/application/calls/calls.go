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
	Tries            = 2
	transientRetries = 3
	maxRetryAfter    = 30 * time.Second
)

type Models func(settings.Connection) (ports.Model, error)

type Store interface {
	Settings(ctx context.Context) (settings.Settings, error)
	RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error)
}

type Recorder struct {
	models                  Models
	store                   Store
	clock                   ports.Clock
	env                     Env
	demo                    DemoKey
	log                     *slog.Logger
	forceStopStoringPrompts bool
}

func New(models Models, store Store, clock ports.Clock, env Env, log *slog.Logger) *Recorder {
	return &Recorder{models: models, store: store, clock: clock, env: env, log: log}
}

func (r *Recorder) WithForceStopStoringPrompts(forced bool) *Recorder {
	r.forceStopStoringPrompts = forced
	return r
}

func (r *Recorder) WithDemo(demo DemoKey) *Recorder {
	r.demo = demo
	return r
}

func Record(ctx context.Context, store Store, msg story.LLMMessage, callErr error, forceStop bool) (int64, error) {
	stop := forceStop
	if !stop {
		cfg, err := store.Settings(ctx)
		if err != nil && !errors.Is(err, ports.ErrMissingSettings) {
			return 0, err
		}
		stop = err == nil && cfg.StopStoringPrompts
	}
	if stop {
		msg = RedactMessage(msg, callErr)
	}
	return store.RecordCall(ctx, msg)
}

type Call struct {
	Role        failure.Role
	Kind        string
	Game        ident.GameID
	Job         uint64
	Connection  settings.Connection
	Messages    []ports.Message
	Parts       []prompt.Part
	MaxTokens   int
	Temperature *float64
	TopP        *float64
	Custom      map[string]any
	Schema      *ports.AnswerSchema
	Annotate    func(Answer, *story.LLMMessage)
}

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

func (r *Recorder) logRetry(c Call, try int, err error) {
	r.logger().Warn("model call failed, trying again", "role", c.Role, "try", try, "failure", kindOf(err).String(), "error_line", FailureOf(err).Line)
}

func (r *Recorder) Complete(ctx context.Context, c Call, judge func(Answer) error) (Answer, error) {
	apiKey, err := ResolveKey(c.Connection, r.env, r.demo)
	if err != nil {
		var missing *ports.MissingKeyError
		if errors.As(err, &missing) {
			r.logMissingKey(c, err)
		} else {
			r.logCallFailure(c, c.Connection.ProviderLabel(), c.Connection.Model, err, 0)
		}
		return Answer{}, err
	}
	model, err := r.models(c.Connection)
	if err != nil {
		r.logCallFailure(c, c.Connection.ProviderLabel(), c.Connection.Model, err, 0)
		return Answer{}, err
	}
	messages, cleanParts := prompt.RemoveImagesWithParts(c.Messages, c.Parts)
	timeout := time.Duration(c.Connection.ResolveCallTimeoutSecs()) * time.Second
	started := r.clock.Now()

	var (
		reply         ports.ModelReply
		answer        Answer
		attemptErr    error
		cancelledWait bool
	)
	for attempt := 1; attempt <= 1+transientRetries; attempt++ {
		reply, answer, attemptErr = r.completeAttempt(ctx, model, c, apiKey, messages, timeout, judge)
		if attemptErr == nil || !IsTransientFailure(attemptErr) || IsLockedDemoLimit(r.demo, c.Connection.ID, attemptErr) || attempt > transientRetries || ctx.Err() != nil {
			break
		}
		r.logRetry(c, attempt, attemptErr)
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
		SingleUserMessage: c.Connection.SingleUserMessage,
	}
	if attemptErr == nil {
		row.PromptParts = buildPromptPartSpans(messages, cleanParts, c.Connection.SingleUserMessage, row.RawRequest)
		row.ParsedText = answer.Text
		if c.Annotate != nil {
			c.Annotate(answer, &row)
		}
		r.record(ctx, c, row, nil)
		return answer, nil
	}
	if cancelledWait {
		attemptErr = ctx.Err()
	} else {
		row.ParsedText = answer.Text
	}
	if IsLockedDemoLimit(r.demo, c.Connection.ID, attemptErr) {
		var me *ports.ModelError
		if errors.As(attemptErr, &me) && !me.DemoLimit {
			cp := *me
			cp.DemoLimit = true
			attemptErr = &cp
		}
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
	row.PromptParts = buildPromptPartSpans(messages, cleanParts, c.Connection.SingleUserMessage, row.RawRequest)
	row.Error = "LLM Error: " + attemptErr.Error()
	r.record(ctx, c, row, attemptErr)
	if ctx.Err() == nil {
		r.logCallFailure(c, row.Provider, row.Model, attemptErr, durationMS)
	}
	return answer, attemptErr
}

func (r *Recorder) completeAttempt(
	ctx context.Context,
	model ports.Model,
	c Call,
	apiKey string,
	messages []ports.Message,
	timeout time.Duration,
	judge func(Answer) error,
) (ports.ModelReply, Answer, error) {
	attemptStarted := r.clock.Now()
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	reply, err := model.Complete(callCtx, ports.ModelRequest{
		Connection: c.Connection, APIKey: apiKey, Messages: messages,
		MaxTokens: c.MaxTokens, Temperature: c.Temperature, TopP: c.TopP, Custom: c.Custom, Schema: c.Schema,
		GameID: c.Game, Purpose: string(c.Role),
	})
	attemptElapsed := max(0, r.clock.Now().Sub(attemptStarted))
	if err != nil {
		return reply, Answer{}, asModelError(ctx, callCtx, err, c.Connection, attemptElapsed)
	}
	answer := Answer{Text: reply.Text, StoppedAtLimit: reply.StoppedAtLimit, RawResponse: reply.RawResponse}
	if strings.TrimSpace(answer.Text) == "" {
		return reply, answer, &ports.ModelError{Kind: ports.ErrEmpty, RawResponse: reply.RawResponse}
	}
	if judge != nil {
		return reply, answer, judge(answer)
	}
	return reply, answer, nil
}

func CompleteAndRead[T any](ctx context.Context, r *Recorder, c Call, read func(Answer) (T, error)) (T, error) {
	var value T
	var err error
	for try := 1; try <= Tries; try++ {
		if try > 1 {
			if ctx.Err() != nil {
				break
			}
			r.logRetry(c, try-1, err)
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
		// Transient failures already exhausted Recorder.Complete's inner retries, and locked demo budget limits should fail fast.
		if errors.As(err, &missing) || IsTransientFailure(err) || IsLockedDemoLimit(r.demo, c.Connection.ID, err) || ctx.Err() != nil {
			break
		}
	}
	var zero T
	return zero, err
}

func IsTransientFailure(err error) bool {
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

func (r *Recorder) record(ctx context.Context, c Call, row story.LLMMessage, attemptErr error) {
	noCancel := context.WithoutCancel(ctx)
	if _, err := Record(noCancel, r.store, row, attemptErr, r.forceStopStoringPrompts); err != nil {
		r.logger().Warn("the call could not be recorded", "role", c.Role, "error", err)
		return
	}
}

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

func buildPromptPartSpans(cleanMsgs []ports.Message, cleanParts []prompt.Part, singleUser bool, rawRequest []byte) []story.PromptPartSpan {
	if len(cleanParts) == 0 {
		return nil
	}
	skipEmptySystem := false
	if !singleUser && len(cleanMsgs) > 0 && cleanMsgs[0].Role == ports.RoleSystem && cleanMsgs[0].Text == "" {
		if len(rawRequest) > 0 {
			if sent := SentParts(rawRequest); len(sent) == len(cleanMsgs)-1 {
				skipEmptySystem = true
			}
		} else {
			skipEmptySystem = true
		}
	}
	sentIdx := make([]int, len(cleanMsgs))
	next := 0
	for i := range cleanMsgs {
		if i == 0 && skipEmptySystem {
			sentIdx[i] = -1
			continue
		}
		sentIdx[i] = next
		next++
	}
	spans := make([]story.PromptPartSpan, 0, len(cleanParts))
	for _, p := range cleanParts {
		if p.Message < 0 || p.Message >= len(sentIdx) || sentIdx[p.Message] < 0 {
			continue
		}
		spans = append(spans, story.PromptPartSpan{
			Kind:         string(p.Kind),
			Item:         p.Item,
			Name:         p.Name,
			MessageIndex: sentIdx[p.Message],
			Length:       len(p.Text),
			Tokens:       prompt.EstimateTokens(p.Text),
		})
	}
	return spans
}
