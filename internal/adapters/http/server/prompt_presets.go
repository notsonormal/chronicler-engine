package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *server) newPresetForm(w http.ResponseWriter, r *http.Request) {
	kind, err := preset.ParseType(r.URL.Query().Get("type"))
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), true)
		return
	}
	html, err := s.Renderer.PromptPresetAddForm(views.BuildPromptPresetAddForm(kind))
	writeDialog(w, html, err)
}

func (s *server) editPresetForm(w http.ResponseWriter, r *http.Request) {
	id := ident.PresetID(strings.TrimSpace(r.PathValue("id")))
	p, err := s.Presets.Editable(r.Context(), id)
	if err != nil {
		s.writePresetError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.PromptPresetEditForm(views.BuildPromptPresetEditForm(p))
	writeDialog(w, html, err)
}

func (s *server) viewPresetForm(w http.ResponseWriter, r *http.Request) {
	id := ident.PresetID(strings.TrimSpace(r.PathValue("id")))
	p, err := s.Presets.Get(r.Context(), id)
	if err != nil {
		s.writePresetError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.PromptPresetViewForm(views.BuildPromptPresetViewForm(p))
	writeDialog(w, html, err)
}

func (s *server) createPreset(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, savePresetWords) {
		return
	}
	form := r.PostForm
	if !form.Has("preset_type") {
		s.Ledger.WriteRejected(http.StatusUnprocessableEntity)
		httpkit.Fragment(w, http.StatusUnprocessableEntity, `The preset was not saved: missing field "preset_type".`)
		return
	}
	rawType := form.Get("preset_type")
	if _, err := preset.ParseType(rawType); err != nil {
		s.writePresetError(w, r.Method, savePresetWords, "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), false)
		return
	}
	rawLen := form.Get("response_length")
	if _, err := preset.ParseResponseLength(rawLen); err != nil {
		s.writePresetError(w, r.Method, savePresetWords, "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), false)
		return
	}
	sm := speakerMarkupFromForm(form)
	in := presets.CreateInput{
		Name:           form.Get("name"),
		Type:           rawType,
		Role:           form.Get("role"),
		Instructions:   form.Get("instructions"),
		WritingStyle:   form.Get("writing_style"),
		OutputFormat:   form.Get("output_format"),
		AllowedModes:   allowedModesFromForm(form),
		ResponseLength: rawLen,
		SpeakerMarkup:  sm != nil && *sm,
	}
	if _, err := s.Presets.Create(r.Context(), in); err != nil {
		s.writePresetError(w, r.Method, savePresetWords, in.Name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) updatePreset(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, savePresetWords) {
		return
	}
	id := ident.PresetID(strings.TrimSpace(r.PathValue("id")))
	form := r.PostForm
	in := presets.UpdateInput{
		Name:           form.Get("name"),
		Role:           form.Get("role"),
		Instructions:   form.Get("instructions"),
		WritingStyle:   form.Get("writing_style"),
		OutputFormat:   form.Get("output_format"),
		AllowedModes:   allowedModesFromForm(form),
		ResponseLength: form.Get("response_length"),
		SpeakerMarkup:  speakerMarkupFromForm(form),
	}
	if _, err := s.Presets.Update(r.Context(), id, in); err != nil {
		s.writePresetError(w, r.Method, savePresetWords, in.Name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) setPresetModeDefault(w http.ResponseWriter, r *http.Request) {
	id := ident.PresetID(strings.TrimSpace(r.PathValue("id")))
	p, err := s.Presets.Get(r.Context(), id)
	if err != nil {
		s.writePresetError(w, r.Method, modeDefaultPresetWords, "", err, false)
		return
	}
	rawMode := strings.TrimSpace(r.URL.Query().Get("mode"))
	if rawMode == "" {
		s.writePresetError(w, r.Method, modeDefaultPresetWords, p.Name, errtext.Wrap(errtext.ErrInvalidInput, "Narrator mode is required"), false)
		return
	}
	mode, err := story.ParseNarratorMode(rawMode)
	if err != nil {
		s.writePresetError(w, r.Method, modeDefaultPresetWords, p.Name, errtext.Wrap(errtext.ErrInvalidInput, err.Error()), false)
		return
	}
	if err := s.Settings.SetModeDefault(r.Context(), mode, id); err != nil {
		s.writePresetError(w, r.Method, modeDefaultPresetWords, p.Name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) deletePreset(w http.ResponseWriter, r *http.Request) {
	id := ident.PresetID(strings.TrimSpace(r.PathValue("id")))
	if err := s.Presets.Delete(r.Context(), id); err != nil {
		var item string
		if p, gerr := s.Presets.Get(r.Context(), id); gerr == nil {
			item = p.Name
		}
		s.writePresetError(w, r.Method, deletePresetWords, item, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) duplicatePreset(w http.ResponseWriter, r *http.Request) {
	id := ident.PresetID(strings.TrimSpace(r.PathValue("id")))
	p, err := s.Presets.Get(r.Context(), id)
	if err != nil {
		s.writePresetError(w, r.Method, duplicatePresetWords, "", err, false)
		return
	}
	if _, err := s.Presets.Duplicate(r.Context(), id); err != nil {
		s.writePresetError(w, r.Method, duplicatePresetWords, p.Name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Returns nil when Speaker Markup fields are omitted so Update preserves stored state.
// When the form presence marker or checkbox is sent, an unchecked box yields &false.
func speakerMarkupFromForm(form url.Values) *bool {
	if !form.Has("speaker_markup_present") && !form.Has("speaker_markup") {
		return nil
	}
	v := formBool(form.Get("speaker_markup"))
	return &v
}

// Returns nil when Allowed Modes fields are omitted from the request so Create can default
// to both modes and Update can preserve stored modes. When the form presence marker or any mode
// field is sent, clearing both returns a non-nil empty slice so validation refuses it.
func allowedModesFromForm(form url.Values) []world.NarratorMode {
	if !form.Has("allowed_modes_present") && !form.Has("allowed_mode_novel") && !form.Has("allowed_mode_if") {
		return nil
	}
	modes := make([]world.NarratorMode, 0, 2)
	if formBool(form.Get("allowed_mode_novel")) {
		modes = append(modes, world.ModeNovel)
	}
	if formBool(form.Get("allowed_mode_if")) {
		modes = append(modes, world.ModeInteractiveFiction)
	}
	return modes
}

func (s *server) writePresetError(w http.ResponseWriter, method string, words httpkit.Words, item string, err error, notFoundAs404 bool) {
	if errors.Is(err, errtext.ErrNotFound) {
		err = fmt.Errorf("%w: Preset not found", errtext.ErrNotFound)
	}
	s.writeHTTPError(w, method, words, item, err, notFoundAs404)
}
