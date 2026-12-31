package server

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func (s *server) newConnectionForm(w http.ResponseWriter, r *http.Request) {
	form, err := s.Reader.ConnectionForm(r.Context(), nil)
	var html string
	if err == nil {
		html, err = s.Renderer.ConnectionForm(form)
	}
	writeDialog(w, html, err)
}

func (s *server) editConnectionForm(w http.ResponseWriter, r *http.Request) {
	id := ident.ConnectionID(strings.TrimSpace(r.PathValue("id")))
	form, err := s.Reader.ConnectionForm(r.Context(), &id)
	if err != nil {
		s.writeSettingsError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.ConnectionForm(form)
	writeDialog(w, html, err)
}

func (s *server) addConnection(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, addConnWords) {
		return
	}
	input := connectionInputFromForm(r.PostForm)
	if _, err := s.Settings.AddConnection(r.Context(), input); err != nil {
		s.writeSettingsError(w, r.Method, addConnWords, input.Name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) editConnection(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, editConnWords) {
		return
	}
	id := ident.ConnectionID(strings.TrimSpace(r.PathValue("id")))
	input := connectionInputFromForm(r.PostForm)
	if _, err := s.Settings.UpdateConnection(r.Context(), id, input); err != nil {
		s.writeSettingsError(w, r.Method, editConnWords, input.Name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) testFormConnection(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, testConnWords) {
		return
	}
	input := connectionInputFromForm(r.PostForm)
	res, err := s.ConnTest.TestInput(r.Context(), input)
	result := connectionTestResult(res, err, "connection-test-form-popover")
	html, rerr := s.Renderer.ConnectionTestResult(result)
	if rerr != nil {
		s.Ledger.WriteRejected(http.StatusInternalServerError)
		httpkit.Fragment(w, http.StatusInternalServerError, testConnWords.Sentence(), rerr.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

func (s *server) testSavedConnection(w http.ResponseWriter, r *http.Request) {
	id := ident.ConnectionID(strings.TrimSpace(r.PathValue("id")))
	name, res, err := s.ConnTest.TestSaved(r.Context(), id)
	dlg := render.ConnectionTestDialog{
		ConnectionName: cmp.Or(name, string(id)),
		Result:         connectionTestResult(res, err, "connection-test-"+string(id)+"-popover"),
	}
	html, rerr := s.Renderer.ConnectionTestDialog(dlg)
	if rerr != nil {
		s.Ledger.WriteRejected(http.StatusInternalServerError)
		httpkit.Fragment(w, http.StatusInternalServerError, testConnWords.Sentence(), rerr.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

func (s *server) deleteConnection(w http.ResponseWriter, r *http.Request) {
	id := ident.ConnectionID(strings.TrimSpace(r.PathValue("id")))
	if err := s.Settings.DeleteConnection(r.Context(), id); err != nil {
		item := ""
		if cfg, gerr := s.Settings.Get(r.Context()); gerr == nil {
			if conn, ok := cfg.Connection(id); ok {
				item = conn.Name
			}
		}
		s.writeSettingsError(w, r.Method, deleteConnWords, item, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) setNarrator(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, setNarratorWords) {
		return
	}
	id := ident.ConnectionID(strings.TrimSpace(r.PostForm.Get("connection_id")))
	if err := s.Settings.SetNarrator(r.Context(), id); err != nil {
		s.writeSettingsError(w, r.Method, setNarratorWords, "", err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) setQuantifier(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, setQuantifierWords) {
		return
	}
	id := ident.ConnectionID(strings.TrimSpace(r.PostForm.Get("connection_id")))
	if err := s.Settings.SetQuantifier(r.Context(), id); err != nil {
		s.writeSettingsError(w, r.Method, setQuantifierWords, "", err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Refuse a form missing connection_id so an incomplete submit cannot clear the player's choice.
func (s *server) setObjectiveCheck(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, setObjectiveCheckWords) {
		return
	}
	if !r.PostForm.Has("connection_id") {
		err := fmt.Errorf("%w: connection_id is missing", errtext.ErrInvalidInput)
		s.writeSettingsError(w, r.Method, setObjectiveCheckWords, "", err, false)
		return
	}
	id := ident.ConnectionID(strings.TrimSpace(r.PostForm.Get("connection_id")))
	if err := s.Settings.SetObjectiveCheck(r.Context(), id); err != nil {
		s.writeSettingsError(w, r.Method, setObjectiveCheckWords, "", err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) saveTextCheck(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, textCheckWords) {
		return
	}
	raw := r.PostForm.Get("check_mode")
	if err := s.Settings.SetTextCheckMode(r.Context(), raw); err != nil {
		s.writeSettingsError(w, r.Method, textCheckWords, "", err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) enablePromptStorageForm(w http.ResponseWriter, r *http.Request) {
	if s.Settings.ForceStopStoringPrompts() {
		err := fmt.Errorf("%w: Prompt storage is forced off by the server config", errtext.ErrInvalidInput)
		s.writeSettingsError(w, r.Method, formWords, "", err, false)
		return
	}
	html, err := s.Renderer.PromptStorageEnableDialog()
	writeDialog(w, html, err)
}

func (s *server) purgePromptStorageForm(w http.ResponseWriter, _ *http.Request) {
	html, err := s.Renderer.PromptStoragePurgeDialog()
	writeDialog(w, html, err)
}

func (s *server) savePromptStorage(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, promptStorageWords) {
		return
	}
	if !r.PostForm.Has("stop_storing_prompts") {
		err := fmt.Errorf("%w: stop_storing_prompts is required", errtext.ErrInvalidInput)
		s.writeSettingsError(w, r.Method, promptStorageWords, "", err, false)
		return
	}
	stop, err := parseStrictBool(r.PostForm.Get("stop_storing_prompts"))
	if err != nil {
		s.writeSettingsError(w, r.Method, promptStorageWords, "", err, false)
		return
	}
	purge := false
	if rawPurge := strings.TrimSpace(r.PostForm.Get("purge")); rawPurge != "" {
		purge, err = parseStrictBool(rawPurge)
		if err != nil {
			s.writeSettingsError(w, r.Method, promptStorageWords, "", err, false)
			return
		}
	}
	if _, err := s.Settings.SetPromptStorage(r.Context(), stop, purge); err != nil {
		s.writeSettingsError(w, r.Method, promptStorageWords, "", err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) purgeStoredPrompts(w http.ResponseWriter, r *http.Request) {
	if _, err := s.Settings.PurgeStoredPrompts(r.Context()); err != nil {
		s.writeSettingsError(w, r.Method, purgePromptsWords, "", err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func parseStrictBool(raw string) (bool, error) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%w: %q must be true or false", errtext.ErrInvalidInput, raw)
	}
}

func connectionTestResult(res appsettings.TestResult, err error, popoverID string) render.ConnectionTestResult {
	if err != nil {
		return render.ConnectionTestResult{
			Error:     stripSentinel(err),
			PopoverID: popoverID,
		}
	}
	return render.ConnectionTestResult{
		BackendName: res.BackendName,
		ModelName:   res.ModelName,
		ElapsedMs:   res.ElapsedMs,
		PopoverID:   popoverID,
	}
}

func connectionInputFromForm(form url.Values) appsettings.ConnectionInput {
	return appsettings.ConnectionInput{
		ConnectionID:      strings.TrimSpace(form.Get("conn_id")),
		Name:              form.Get("conn_name"),
		Provider:          form.Get("conn_provider"),
		Model:             form.Get("conn_model"),
		APIKey:            form.Get("conn_api_key"),
		ClearAPIKey:       formBool(form.Get("clear_api_key")),
		BaseURL:           form.Get("conn_base_url"),
		MaxContextTokens:  form.Get("conn_max_context_tokens"),
		MaxHistoryTokens:  form.Get("conn_max_history_tokens"),
		MaxOutputTokens:   form.Get("conn_max_output_tokens"),
		CallTimeoutSecs:   form.Get("conn_call_timeout_secs"),
		ReasoningEffort:   form.Get("conn_reasoning_effort"),
		SingleUserMessage: formBool(form.Get("single_user_message")),
		ProviderOrder:     form.Get("conn_provider_order"),
		PinProviderOrder:  formBool(form.Get("pin_provider_order")),
		StructuredAnswers: formBool(form.Get("structured_answers")),
	}
}

func formBool(raw string) bool {
	v := strings.TrimSpace(strings.ToLower(raw))
	return v == "true" || v == "on" || v == "1"
}

type httpErrorMapping struct {
	err    error
	status int
	reason string
}

var sentinelErrorMappings = []httpErrorMapping{
	{err: errtext.ErrStorageLimit, status: http.StatusRequestEntityTooLarge, reason: "storage-limit"},
	{err: games.ErrGameFileTooLarge, status: http.StatusRequestEntityTooLarge, reason: "file-too-large"},
	{err: catalogue.ErrWorldFileTooLarge, status: http.StatusRequestEntityTooLarge, reason: "file-too-large"},
	{err: errtext.ErrNotFound, status: http.StatusBadRequest, reason: "not-found"},
	{err: errtext.ErrInvalidInput, status: http.StatusBadRequest, reason: "invalid-input"},
	{err: errtext.ErrDuplicateName, status: http.StatusBadRequest, reason: "duplicate-name"},
	{err: errtext.ErrKeyReserved, status: http.StatusBadRequest, reason: "key-reserved"},
	{err: errtext.ErrInUse, status: http.StatusBadRequest, reason: "in-use"},
	{err: errtext.ErrReadOnly, status: http.StatusBadRequest, reason: "read-only"},
	{err: errtext.ErrPresetModeNotAllowed, status: http.StatusBadRequest, reason: "preset-mode-not-allowed"},
}

func wordsPrefix(words httpkit.Words, item string) string {
	item = strings.TrimSpace(item)
	noun := words.Noun
	if item != "" {
		noun += ` "` + item + `"`
	}
	what := "the " + noun + " " + words.Predicate
	return strings.ToUpper(what[:1]) + what[1:]
}

func classifyError(err error, notFoundAs404 bool) (status int, reason, msg string, matched bool) {
	for _, m := range sentinelErrorMappings {
		if errors.Is(err, m.err) {
			status = m.status
			if errors.Is(m.err, errtext.ErrNotFound) && notFoundAs404 {
				status = http.StatusNotFound
			}
			return status, m.reason, stripSentinel(err), true
		}
	}
	var gameInvalid *games.InvalidError
	if errors.As(err, &gameInvalid) {
		return http.StatusBadRequest, "invalid", err.Error(), true
	}
	return http.StatusInternalServerError, "", "", false
}

func (s *server) writeSettingsError(w http.ResponseWriter, method string, words httpkit.Words, item string, err error, notFoundAs404 bool) {
	prefix := wordsPrefix(words, item)
	status, reason, msg, matched := classifyError(err, notFoundAs404)
	var line1, line2 string
	if matched {
		if rl := httpkit.RequestLogFor(w); rl != nil && status != http.StatusNotFound {
			rl.Reason = reason
		}
		line1 = prefix + ": " + ensurePeriod(msg)
	} else {
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Err = err.Error()
		}
		line1 = prefix + "."
		line2 = err.Error()
	}

	if method == http.MethodPost {
		s.Ledger.WriteRejected(status)
	}
	if line2 != "" {
		httpkit.Fragment(w, status, line1, line2)
		return
	}
	httpkit.Fragment(w, status, line1)
}

func stripSentinel(err error) string {
	msg := err.Error()
	for _, m := range sentinelErrorMappings {
		prefix := m.err.Error() + ": "
		if trimmed, ok := strings.CutPrefix(msg, prefix); ok {
			return trimmed
		}
	}
	return msg
}

func ensurePeriod(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasSuffix(s, ".") {
		return s
	}
	return s + "."
}
