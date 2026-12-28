package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *server) newWorldForm(w http.ResponseWriter, _ *http.Request) {
	form, err := views.BuildWorldForm(nil)
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.WorldForm(form)
	writeDialog(w, html, err)
}

func (s *server) editWorldForm(w http.ResponseWriter, r *http.Request) {
	key := ident.WorldKey(r.PathValue("key"))
	existing, err := s.Worlds.Get(r.Context(), key)
	if err != nil {
		s.writeSettingsError(w, r.Method, formWords, "", err, true)
		return
	}
	form, err := views.BuildWorldForm(&existing)
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.WorldForm(form)
	writeDialog(w, html, err)
}

func (s *server) createWorld(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, createWorldWords) {
		return
	}
	name := r.PostForm.Get("name")
	meta, err := parseWorldMetaForm(r.PostForm, ident.WorldKey(r.PostForm.Get("key")))
	if err != nil {
		s.writeSettingsError(w, r.Method, createWorldWords, name, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), false)
		return
	}
	if err := s.Worlds.Create(r.Context(), meta); err != nil {
		s.writeSettingsError(w, r.Method, createWorldWords, name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) updateWorld(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, saveWorldWords) {
		return
	}
	key := ident.WorldKey(r.PathValue("key"))
	name := r.PostForm.Get("name")
	if _, err := s.Worlds.Get(r.Context(), key); err != nil {
		s.writeSettingsError(w, r.Method, saveWorldWords, name, err, false)
		return
	}
	meta, err := parseWorldMetaForm(r.PostForm, key)
	if err != nil {
		s.writeSettingsError(w, r.Method, saveWorldWords, name, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), false)
		return
	}
	if err := s.Worlds.Update(r.Context(), key, meta); err != nil {
		s.writeSettingsError(w, r.Method, saveWorldWords, name, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) deleteWorld(w http.ResponseWriter, r *http.Request) {
	key := ident.WorldKey(r.PathValue("key"))
	if err := s.Worlds.Delete(r.Context(), key); err != nil {
		var item string
		if !errors.Is(err, errtext.ErrNotFound) {
			if existing, gerr := s.Worlds.Get(r.Context(), key); gerr == nil {
				item = existing.Name
			}
		}
		s.writeSettingsError(w, r.Method, deleteWorldWords, item, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func parseWorldMetaForm(form url.Values, key ident.WorldKey) (world.WorldMeta, error) {
	m, err := world.ParseMapJSON(form.Get("map_json"))
	if err != nil {
		return world.WorldMeta{}, err
	}
	scenarios, err := world.ParseScenariosJSON(form.Get("scenarios_json"))
	if err != nil {
		return world.WorldMeta{}, err
	}
	mode, perspective, tense, err := parseWorldModePerspectiveTense(form)
	if err != nil {
		return world.WorldMeta{}, err
	}
	roomImage := form.Get("default_room_image")
	if strings.TrimSpace(roomImage) == "" {
		roomImage = ""
	}
	return world.WorldMeta{
		Key:              key,
		Name:             form.Get("name"),
		Description:      form.Get("description"),
		GlobalRules:      world.CleanGlobalRules(form.Get("global_rules")),
		StoryFrame:       form.Get("story_frame"),
		WritingStyle:     form.Get("writing_style"),
		DefaultRoomImage: roomImage,
		Scenarios:        scenarios,
		NarratorMode:     mode,
		Perspective:      perspective,
		Tense:            tense,
		OptionsAlwaysOn:  formBool(form.Get("options_always_on")),
		Map:              m,
	}, nil
}

func parseWorldModePerspectiveTense(form url.Values) (world.NarratorMode, world.Perspective, world.Tense, error) {
	const requiredMsg = "Narrator Mode, Perspective and Tense are required"
	if !form.Has("narrator_mode") || !form.Has("narrative_perspective") || !form.Has("narrative_tense") {
		return "", "", "", errtext.New(requiredMsg)
	}
	mode, err := story.ParseNarratorMode(form.Get("narrator_mode"))
	if err != nil {
		return "", "", "", err
	}
	perspective, err := story.ParsePerspective(form.Get("narrative_perspective"))
	if err != nil {
		return "", "", "", err
	}
	tense, err := story.ParseTense(form.Get("narrative_tense"))
	if err != nil {
		return "", "", "", err
	}
	return mode, perspective, tense, nil
}
