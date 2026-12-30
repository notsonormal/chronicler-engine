package server

import (
	"html"
	"io"
	"net/http"
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *server) newObjectiveForm(w http.ResponseWriter, r *http.Request) {
	stored, err := s.Worlds.Get(r.Context(), ident.WorldKey(r.PathValue("world_key")))
	if err != nil {
		s.writeSettingsError(w, r.Method, formWords, "", err, true)
		return
	}
	reference := ident.ObjectiveKey(r.URL.Query().Get("objective"))
	html, err := s.Renderer.ObjectiveForm(views.BuildNewObjectiveForm(stored, reference))
	writeDialog(w, html, err)
}

func (s *server) createObjective(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, createObjectiveWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	name := r.PostForm.Get("name")
	spot, err := parseObjectiveSpot(r.PostForm)
	if err != nil {
		s.writeSettingsError(w, r.Method, createObjectiveWords, name, err, true)
		return
	}
	key, changes, err := s.Objectives.Add(r.Context(), worldKey, name, spot)
	if err != nil {
		s.writeSettingsError(w, r.Method, createObjectiveWords, name, err, true)
		return
	}
	selection := views.WorldsSelection{Kind: views.SelectObjective, WorldKey: worldKey, Objective: key}
	w.Header().Set(worldSelectionHeader, selection.Encode())
	s.writeStoryNote(w, r, worldKey, func(now world.World) string { return views.AddedNote(now, key, changes) })
}

func (s *server) updateObjective(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, saveObjectiveWords) {
		return
	}
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.ObjectiveKey(r.PathValue("objective_key"))
	changes, err := s.Objectives.Update(r.Context(), worldKey, key, parseObjectiveEdit(r.PostForm))
	if err != nil {
		s.writeObjectiveError(w, r, saveObjectiveWords, worldKey, key, err)
		return
	}
	s.writeStoryNote(w, r, worldKey, func(now world.World) string { return views.EditedNote(now, changes) })
}

func (s *server) deleteObjective(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	key := ident.ObjectiveKey(r.PathValue("objective_key"))
	gone, _ := s.storedObjective(r, worldKey, key)
	changes, err := s.Objectives.Delete(r.Context(), worldKey, key)
	if err != nil {
		s.writeObjectiveError(w, r, deleteObjectiveWords, worldKey, key, err)
		return
	}
	s.writeStoryNote(w, r, worldKey, func(now world.World) string { return views.DeletedNote(now, gone, changes) })
}

func (s *server) undoWorld(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	edited, restored, err := s.Worlds.Undo(r.Context(), worldKey)
	if err != nil {
		s.writeSettingsError(w, r.Method, undoWorldWords, "", err, true)
		return
	}
	s.writeStoryNote(w, r, worldKey, func(world.World) string { return views.UndoneNote(edited, restored) })
}

// writeStoryNote answers a saved edit with one line for the person, or with nothing.
func (s *server) writeStoryNote(w http.ResponseWriter, r *http.Request, worldKey ident.WorldKey, note func(world.World) string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if now, err := s.Worlds.Get(r.Context(), worldKey); err == nil {
		_, _ = io.WriteString(w, html.EscapeString(note(now)))
	}
}

func (s *server) writeObjectiveError(w http.ResponseWriter, r *http.Request, words httpkit.Words, worldKey ident.WorldKey, key ident.ObjectiveKey, err error) {
	name := ""
	if stored, ok := s.storedObjective(r, worldKey, key); ok {
		name = stored.DisplayName()
	}
	s.writeSettingsError(w, r.Method, words, name, err, true)
}

func (s *server) storedObjective(r *http.Request, worldKey ident.WorldKey, key ident.ObjectiveKey) (world.Objective, bool) {
	stored, err := s.Worlds.Get(r.Context(), worldKey)
	if err != nil {
		return world.Objective{}, false
	}
	return stored.Objective(key)
}

func parseObjectiveSpot(form url.Values) (world.ObjectiveSpot, error) {
	reference := ident.ObjectiveKey(form.Get("objective"))
	switch where := form.Get("where"); {
	case where == views.SpotStart:
		return world.ObjectiveSpot{}, nil
	case where == views.SpotAfter && reference != "":
		return world.ObjectiveSpot{After: reference}, nil
	case where == views.SpotBeside && reference != "":
		return world.ObjectiveSpot{Beside: reference}, nil
	default:
		return world.ObjectiveSpot{}, errtext.Wrap(errtext.ErrInvalidInput, "Choose where in the story the Objective goes.")
	}
}

// Each field of the editor saves on its own, so a form without a field leaves it as it is. The
// two lists name themselves in "list", because an empty list posts no value. The value in "add" goes
// to the end of the list.
func parseObjectiveEdit(form url.Values) world.ObjectiveEdit {
	var edit world.ObjectiveEdit
	if form.Has("name") {
		edit.Name = new(form.Get("name"))
	}
	if form.Has("direction") {
		edit.Direction = new(form.Get("direction"))
	}
	if form.Has("done_when") {
		edit.DoneWhen = new(form.Get("done_when"))
	}
	if form.Has("done_by") {
		edit.DoneBy = new(ident.TriggerKey(form.Get("done_by")))
	}
	if form.Has("place") {
		edit.Place = new(form.Get("place"))
	}
	switch form.Get("list") {
	case "needs":
		edit.Needs = new(keysIn[ident.ObjectiveKey](append(form["needs"], form.Get("add"))))
	case "material":
		edit.Material = new(keysIn[ident.LoreKey](append(form["material"], form.Get("add"))))
	}
	return edit
}

func keysIn[K ~string](values []string) []K {
	keys := []K{}
	for _, value := range values {
		if value != "" {
			keys = append(keys, K(value))
		}
	}
	return keys
}
