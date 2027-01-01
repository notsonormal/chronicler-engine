package server

import (
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const roomImageUploadField = "room_image_upload"

func (s *server) undoWorld(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	edited, restored, err := s.Worlds.Undo(r.Context(), worldKey)
	if err != nil {
		s.writeHTTPError(w, r.Method, undoWorldWords, "", err, true)
		return
	}
	writeNote(w, worldeditor.UndoneNote(edited, restored))
}

func (s *server) redoWorld(w http.ResponseWriter, r *http.Request) {
	worldKey := ident.WorldKey(r.PathValue("world_key"))
	before, after, err := s.Worlds.Redo(r.Context(), worldKey)
	if err != nil {
		s.writeHTTPError(w, r.Method, redoWorldWords, "", err, true)
		return
	}
	writeNote(w, worldeditor.RedoneNote(before, after))
}

// saveWorldSettings saves the fields that the form has. Each field of the page saves on its own.
func (s *server) saveWorldSettings(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, saveWorldWords) {
		return
	}
	key := ident.WorldKey(r.PathValue("world_key"))
	edit, err := parseSettingsForm(r.PostForm)
	var changes world.AlsoChanged
	if err == nil {
		changes, err = s.Worlds.EditSettings(r.Context(), key, edit, nil)
	}
	if err != nil {
		s.writeSettingsError(w, r, key, saveWorldWords, err)
		return
	}
	s.writeStoryNote(w, r, key, func(now world.World) string { return worldeditor.EditedNote(now, changes) })
}

// saveRoomImage saves the slot of the Default Room Image: an uploaded file, or else the picture
// that is chosen, which is none after "Remove".
// readRoomImage reads the form of the slot of one image of a Room: an uploaded file, or else the
// path of the chosen picture, which is "" after "Remove". ok is false when it has answered with a
// refusal.
func (s *server) readRoomImage(
	w http.ResponseWriter, r *http.Request, field string, words httpkit.Words,
) (path string, upload *catalogue.PortraitUpload, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, catalogue.CardFormBodyLimitBytes)
	if err := r.ParseMultipartForm(catalogue.CardFormBodyLimitBytes); err != nil {
		s.writeCardFormError(w, words, "", err)
		return "", nil, false
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	file, _, err := r.FormFile(roomImageUploadField)
	switch {
	case errors.Is(err, http.ErrMissingFile):
		return r.PostForm.Get(field), nil, true
	case err != nil:
		s.writeCardFormError(w, words, "", err)
		return "", nil, false
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		s.writeCardFormError(w, words, "", err)
		return "", nil, false
	}
	return "", &catalogue.PortraitUpload{Data: data}, true
}

// saveRoomImage saves the Default Room Image of a World.
func (s *server) saveRoomImage(w http.ResponseWriter, r *http.Request) {
	key := ident.WorldKey(r.PathValue("world_key"))
	path, upload, ok := s.readRoomImage(w, r, "default_room_image", saveWorldWords)
	if !ok {
		return
	}
	var edit world.SettingsEdit
	if upload == nil {
		edit.DefaultRoomImage = &path
	}
	if _, err := s.Worlds.EditSettings(r.Context(), key, edit, upload); err != nil {
		s.writeSettingsError(w, r, key, saveWorldWords, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// saveImageOfRoom saves the image of one Room.
func (s *server) saveImageOfRoom(w http.ResponseWriter, r *http.Request) {
	path, upload, ok := s.readRoomImage(w, r, "image_path", saveRoomWords)
	if !ok {
		return
	}
	if err := s.Worlds.SetRoomImage(r.Context(), worldKeyOf(r), ident.RoomID(r.PathValue("key")), path, upload); err != nil {
		s.writeHTTPError(w, r.Method, saveRoomWords, "", err, true)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// writeSettingsError names the World in the refusal of an edit of a field that is its own.
func (s *server) writeSettingsError(w http.ResponseWriter, r *http.Request, key ident.WorldKey, words httpkit.Words, err error) {
	stored, _ := s.worldForNote(r, key)
	s.writeHTTPError(w, r.Method, words, stored.Name, err, true)
}

func parseSettingsForm(form url.Values) (world.SettingsEdit, error) {
	var edit world.SettingsEdit
	if form.Has("name") {
		edit.Name = new(form.Get("name"))
	}
	if form.Has("description") {
		edit.Description = new(form.Get("description"))
	}
	if form.Has("story_frame") {
		edit.StoryFrame = new(form.Get("story_frame"))
	}
	if form.Has("writing_style") {
		edit.WritingStyle = new(form.Get("writing_style"))
	}
	if form.Has("narrator_mode") {
		mode, err := story.ParseNarratorMode(form.Get("narrator_mode"))
		if err != nil {
			return edit, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
		}
		edit.NarratorMode = &mode
	}
	if form.Has("narrative_perspective") {
		perspective, err := story.ParsePerspective(form.Get("narrative_perspective"))
		if err != nil {
			return edit, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
		}
		edit.Perspective = &perspective
	}
	if form.Has("narrative_tense") {
		tense, err := story.ParseTense(form.Get("narrative_tense"))
		if err != nil {
			return edit, errtext.Wrap(errtext.ErrInvalidInput, err.Error())
		}
		edit.Tense = &tense
	}
	if form.Has("system_preset") {
		edit.SystemPreset = new(ident.PresetID(strings.TrimSpace(form.Get("system_preset"))))
	}
	// The checkbox follows a hidden field that says "false", so the last value counts.
	if values := form["options_always_on"]; len(values) > 0 {
		edit.OptionsAlwaysOn = new(formBool(values[len(values)-1]))
	}
	return edit, nil
}

// writeNote answers an edit with the sentence that the head of the editor shows.
func writeNote(w http.ResponseWriter, note string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, html.EscapeString(note))
}
