package server

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *server) newTriggerForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	formCtx, err := s.Triggers.NewContext(r.Context(), worldKey)
	s.renderTriggerForm(w, r, formCtx, err)
}

func (s *server) editTriggerForm(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	triggerKey := ident.TriggerKey(r.PathValue("trigger_key"))
	formCtx, err := s.Triggers.EditContext(r.Context(), worldKey, triggerKey)
	s.renderTriggerForm(w, r, formCtx, err)
}

func (s *server) renderTriggerForm(w http.ResponseWriter, r *http.Request, formCtx catalogue.TriggerFormContext, err error) {
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.TriggerForm(views.BuildTriggerForm(formCtx))
	writeDialog(w, html, err)
}

func (s *server) createTrigger(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, createTriggerWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	name := r.PostForm.Get("name")
	tr, err := parseNewTriggerForm(r.PostForm)
	if err != nil {
		s.writeHTTPError(w, r.Method, createTriggerWords, name, err, true)
		return
	}
	if err := s.Triggers.Create(r.Context(), worldKey, tr); err != nil {
		s.writeHTTPError(w, r.Method, createTriggerWords, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) updateTrigger(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, saveTriggerWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	triggerKey := ident.TriggerKey(r.PathValue("trigger_key"))
	name := r.PostForm.Get("name")
	edit, err := parseTriggerEditForm(r.PostForm)
	if err != nil {
		s.writeHTTPError(w, r.Method, saveTriggerWords, name, err, true)
		return
	}
	if err := s.Triggers.Update(r.Context(), worldKey, triggerKey, edit); err != nil {
		s.writeHTTPError(w, r.Method, saveTriggerWords, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) deleteTrigger(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	triggerKey := ident.TriggerKey(r.PathValue("trigger_key"))
	before, _ := s.worldForNote(r, worldKey)
	name := triggerName(before, triggerKey)
	changes, err := s.Triggers.Delete(r.Context(), worldKey, triggerKey)
	if err != nil {
		s.writeHTTPError(w, r.Method, deleteTriggerWords, name, err, true)
		return
	}
	s.writeStoryNote(w, r, worldKey, func(now world.World) string { return worldeditor.DeletedPartNote(now, name, changes) })
}

func triggerName(w world.World, key ident.TriggerKey) string {
	for _, t := range w.Triggers {
		if t.Key == key {
			return t.DisplayName()
		}
	}
	return ""
}

func (s *server) moveTrigger(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, moveTriggerWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	triggerKey := ident.TriggerKey(r.PathValue("trigger_key"))
	var dir world.MoveDirection
	switch r.PostForm.Get("direction") {
	case "up":
		dir = world.MoveUp
	case "down":
		dir = world.MoveDown
	default:
		name := s.Triggers.StoredName(r.Context(), worldKey, triggerKey)
		err := errtext.Wrap(errtext.ErrInvalidInput, "Move direction must be 'up' or 'down'.")
		s.writeHTTPError(w, r.Method, moveTriggerWords, name, err, true)
		return
	}
	if err := s.Triggers.Move(r.Context(), worldKey, triggerKey, dir); err != nil {
		name := s.Triggers.StoredName(r.Context(), worldKey, triggerKey)
		s.writeHTTPError(w, r.Method, moveTriggerWords, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func parseNewTriggerForm(form url.Values) (world.Trigger, error) {
	edit, err := parseTriggerEditForm(form)
	if err != nil {
		return world.Trigger{}, err
	}
	return world.Trigger{
		Key:         ident.TriggerKey(form.Get("key")),
		CharacterID: edit.CharacterID,
		Requirement: &world.TriggerRequirement{
			Operator:  edit.Operator,
			Threshold: edit.Threshold,
		},
		Narration: &world.TriggerNarration{
			Name:      edit.Name,
			Direction: edit.Direction,
		},
		Repeat: edit.Repeat,
		RoomID: edit.RoomID,
	}, nil
}

func parseTriggerEditForm(form url.Values) (catalogue.TriggerEdit, error) {
	rawOp := form.Get("operator")
	if rawOp == "" {
		return catalogue.TriggerEdit{}, errtext.Wrap(errtext.ErrInvalidInput, "Trigger comparison operator is required.")
	}
	op, ok := views.OperatorFromFormValue(rawOp)
	if !ok {
		return catalogue.TriggerEdit{}, errtext.Wrapf(errtext.ErrInvalidInput, "Unknown Trigger comparison operator '%s'.", rawOp)
	}
	rawThreshold := strings.TrimSpace(form.Get("threshold"))
	if rawThreshold == "" {
		return catalogue.TriggerEdit{}, errtext.Wrap(errtext.ErrInvalidInput, "Trigger meeting count is required.")
	}
	threshold, err := strconv.Atoi(rawThreshold)
	if err != nil || threshold < 0 {
		return catalogue.TriggerEdit{}, errtext.Wrap(errtext.ErrInvalidInput, "Trigger meeting count must be a whole number of at least 0.")
	}
	return catalogue.TriggerEdit{
		CharacterID: ident.CharacterID(form.Get("character_id")),
		Operator:    op,
		Threshold:   threshold,
		RoomID:      ident.RoomID(strings.TrimSpace(form.Get("room_id"))),
		Repeat:      formBool(form.Get("repeat")),
		Name:        form.Get("name"),
		Direction:   form.Get("narration_prompt"),
	}, nil
}
