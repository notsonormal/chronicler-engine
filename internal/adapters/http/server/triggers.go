package server

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func triggerName(w world.World, key string) string {
	for _, t := range w.Triggers {
		if string(t.Key) == key {
			return t.DisplayName()
		}
	}
	return ""
}

func (s *server) removeTrigger(ctx context.Context, key ident.WorldKey, part string) (world.AlsoChanged, error) {
	return s.Triggers.Delete(ctx, key, ident.TriggerKey(part))
}

func (s *server) moveTrigger(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, moveEventWords) {
		return
	}
	worldKey := worldKeyOf(r)
	triggerKey := ident.TriggerKey(r.PathValue("key"))
	var dir world.MoveDirection
	switch r.PostForm.Get("direction") {
	case "up":
		dir = world.MoveUp
	case "down":
		dir = world.MoveDown
	default:
		name := s.Triggers.StoredName(r.Context(), worldKey, triggerKey)
		err := errtext.Wrap(errtext.ErrInvalidInput, "Move direction must be 'up' or 'down'.")
		s.writeHTTPError(w, r.Method, moveEventWords, name, err, true)
		return
	}
	if err := s.Triggers.Move(r.Context(), worldKey, triggerKey, dir); err != nil {
		name := s.Triggers.StoredName(r.Context(), worldKey, triggerKey)
		s.writeHTTPError(w, r.Method, moveEventWords, name, err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// newTriggerDialog asks for what a new Event or Nudge cannot be without.
func (s *server) newTriggerDialog(kind world.TriggerKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stored, err := s.Worlds.Get(r.Context(), worldKeyOf(r))
		if err != nil {
			s.writeHTTPError(w, r.Method, formWords, "", err, true)
			return
		}
		html, err := s.Renderer.NewTrigger(stored.Key, kind, r.URL.Query().Get("objective"))
		writeDialog(w, html, err)
	}
}

func (s *server) addEvent(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	return s.addTrigger(ctx, key, world.TriggerEvent, form)
}

func (s *server) addNudge(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	return s.addTrigger(ctx, key, world.TriggerNudge, form)
}

func (s *server) addTrigger(ctx context.Context, key ident.WorldKey, kind world.TriggerKind, form url.Values) (string, error) {
	added, err := s.Triggers.Add(ctx, key, world.NewTrigger{
		Kind: kind, Name: form.Get("name"), Text: form.Get("text"), Objective: ident.ObjectiveKey(form.Get("objective")),
	})
	return string(added), err
}

// saveTrigger saves the fields that one form of the page posts.
func (s *server) saveTrigger(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	trigger := ident.TriggerKey(part)
	if form.Has("kind") {
		return world.AlsoChanged{}, s.Triggers.Switch(ctx, key, trigger, render.TriggerKindOf(form.Get("kind")))
	}
	if form.Has("ends") {
		return s.Triggers.SetEnds(ctx, key, trigger, formBool(form.Get("ends")))
	}
	edit, err := triggerEditOf(form)
	if err != nil {
		return world.AlsoChanged{}, err
	}
	if form.Has("meets") || form.Has("character") {
		if edit.Meeting, err = s.meetingOf(ctx, key, trigger, form); err != nil {
			return world.AlsoChanged{}, err
		}
	}
	return world.AlsoChanged{}, s.Triggers.Edit(ctx, key, trigger, edit)
}

func triggerEditOf(form url.Values) (world.TriggerEdit, error) {
	edit := world.TriggerEdit{
		Name: textOf(form, "name"), Text: textOf(form, "text"), Place: textOf(form, "place"),
		AddLore: ident.LoreKey(form.Get("add_lore")), RemoveLore: ident.LoreKey(form.Get("remove_lore")),
		AddCharacter:    ident.CharacterID(form.Get("add_character")),
		RemoveCharacter: ident.CharacterID(form.Get("remove_character")),
	}
	if form.Has("objective") {
		edit.Objective = new(ident.ObjectiveKey(form.Get("objective")))
	}
	if form.Has("repeat") {
		// The form posts "false" and then, for a ticked box, "true".
		edit.Repeat = new(slices.ContainsFunc(form["repeat"], formBool))
	}
	var err error
	if edit.After, err = countOf(form, "after"); err != nil {
		return edit, err
	}
	edit.Every, err = countOf(form, "every")
	return edit, err
}

// countOf reads a count, where an empty field is 0.
func countOf(form url.Values, name string) (*int, error) {
	if !form.Has(name) {
		return nil, nil
	}
	raw := strings.TrimSpace(form.Get(name))
	if raw == "" {
		return new(0), nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return nil, errtext.Wrap(errtext.ErrInvalidInput, "A count of Narrations is a whole number of at least 0.")
	}
	return &n, nil
}

// meetingOf makes the condition on a Character from the field that the person changed, and keeps
// the other half as it is stored.
func (s *server) meetingOf(
	ctx context.Context, key ident.WorldKey, trigger ident.TriggerKey, form url.Values,
) (*world.MeetingCondition, error) {
	stored, err := s.Worlds.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	meeting := world.MeetingCondition{Operator: world.OperatorGte, Count: 1}
	for _, t := range stored.Triggers {
		if t.Key == trigger && t.Requirement != nil {
			meeting = world.MeetingCondition{Character: t.CharacterID, Operator: t.Requirement.Operator, Count: t.Requirement.Threshold}
		}
	}
	if form.Has("character") {
		if meeting.Character = ident.CharacterID(form.Get("character")); meeting.Character == "" {
			return &world.MeetingCondition{}, nil
		}
	}
	switch form.Get("meets") {
	case worldeditor.MeetsBefore:
		meeting.Operator, meeting.Count = world.OperatorGte, 1
	case worldeditor.MeetsNotYet:
		meeting.Operator, meeting.Count = world.OperatorEq, 0
	}
	return &meeting, nil
}
