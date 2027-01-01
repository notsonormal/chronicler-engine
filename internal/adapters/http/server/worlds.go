package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	worldFileUploadField = "world_file"
	// worldAddressHeader says which screen of the Worlds tab the dashboard shows next.
	worldAddressHeader = "X-Chronicler-World-Address"
)

func (s *server) editWorldForm(w http.ResponseWriter, r *http.Request) {
	key := ident.WorldKey(r.PathValue("key"))
	existing, err := s.Worlds.Get(r.Context(), key)
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	form, err := views.BuildWorldForm(existing)
	if err != nil {
		httpkit.Fragment(w, http.StatusInternalServerError, formNotOpened, err.Error())
		return
	}
	html, err := s.Renderer.WorldForm(form)
	writeDialog(w, html, err)
}

func (s *server) updateWorld(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, saveWorldWords) {
		return
	}
	key := ident.WorldKey(r.PathValue("key"))
	name := r.PostForm.Get("name")
	if _, err := s.Worlds.Get(r.Context(), key); err != nil {
		s.writeHTTPError(w, r.Method, saveWorldWords, name, err, false)
		return
	}
	meta, err := parseWorldMetaForm(r.PostForm, key)
	if err != nil {
		s.writeHTTPError(w, r.Method, saveWorldWords, name, fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error()), false)
		return
	}
	if err := s.Worlds.Update(r.Context(), key, meta); err != nil {
		s.writeHTTPError(w, r.Method, saveWorldWords, name, err, false)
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
		s.writeHTTPError(w, r.Method, deleteWorldWords, item, err, false)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *server) exportWorld(w http.ResponseWriter, r *http.Request) {
	key := ident.WorldKey(r.PathValue("key"))
	res, err := s.Worlds.Export(r.Context(), key)
	if err != nil {
		s.writeHTTPError(w, r.Method, exportWorldWords, "", err, true)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, res.Filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(res.Data)
}

func (s *server) importWorldForm(w http.ResponseWriter, _ *http.Request) {
	html, err := s.Renderer.WorldImportForm()
	writeDialog(w, html, err)
}

func (s *server) importWorld(w http.ResponseWriter, r *http.Request) {
	fileData, ok := s.readUploadedZip(w, r, worldFileUploadField, catalogue.MaxWorldFileBytes, importWorldWords,
		"Choose a World file (.zip) to import",
		"The World file could not be read.",
		"The World was not imported: The World file is larger than %d MB.")
	if !ok {
		return
	}
	imported, err := s.Worlds.Import(r.Context(), fileData)
	if err != nil {
		s.writeHTTPError(w, r.Method, importWorldWords, "", err, false)
		return
	}
	w.Header().Set(worldAddressHeader, render.WorldAddress{Screen: render.ScreenWorld, World: imported.Key}.String())
	w.WriteHeader(http.StatusOK)
}

func (s *server) quickSetup(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r, createWorldWords) {
		return
	}
	form := parseQuickSetupForm(r.PostForm)
	key, err := s.Worlds.QuickSetup(r.Context(), form)
	if err != nil {
		var field *world.FieldError
		if errors.As(err, &field) {
			w.Header().Set(errorFieldHeader, quickSetupInputs[field.Field])
		}
		s.writeHTTPError(w, r.Method, createWorldWords, form.Name, err, false)
		return
	}
	w.Header().Set(worldAddressHeader, render.WorldAddress{Screen: render.ScreenEdit, World: key}.String())
	w.WriteHeader(http.StatusOK)
}

// setAddress sends the dashboard to a screen of the Worlds tab.
func setAddress(w http.ResponseWriter, address render.WorldAddress) {
	w.Header().Set(worldAddressHeader, address.String())
}

// openingNew makes the part that a card form sends, and opens it.
func openingNew[T any](
	w http.ResponseWriter,
	worldKey ident.WorldKey,
	kind world.PartKind,
	keyOf func(T) string,
	create func(context.Context, ident.WorldKey, T, catalogue.PortraitUploads) (T, error),
) func(context.Context, T, catalogue.PortraitUploads) (T, error) {
	return func(ctx context.Context, card T, uploads catalogue.PortraitUploads) (T, error) {
		made, err := create(ctx, worldKey, card, uploads)
		if err == nil {
			setAddress(w, render.PartAddress(worldKey, world.PartRef{Kind: kind, Key: keyOf(made)}))
		}
		return made, err
	}
}

// errorFieldHeader names the field of the sent form that a refusal is about.
const errorFieldHeader = "X-Chronicler-Error-Field"

var quickSetupInputs = map[world.QuickSetupField]string{
	world.QuickSetupName: "name", world.QuickSetupRoom: "room",
	world.QuickSetupCharacter: "character", world.QuickSetupPersona: "persona",
}

func parseQuickSetupForm(form url.Values) world.QuickSetup {
	return world.QuickSetup{
		Name:                 form.Get("name"),
		Description:          form.Get("description"),
		Room:                 form.Get("room"),
		RoomDescription:      form.Get("room_description"),
		Character:            form.Get("character"),
		CharacterDescription: form.Get("character_description"),
		Persona:              form.Get("persona"),
		PersonaDescription:   form.Get("persona_description"),
		Opening:              form.Get("opening"),
	}
}

// worldsPart shows the screen that address names, and the list of Worlds when its World is gone.
func (s *server) worldsPart(ctx context.Context, reader *views.Reader, opts screenOptions) (string, error) {
	address := render.ParseWorldAddress(opts.worldAddress)
	switch address.Screen {
	case render.ScreenQuickSetup:
		return s.Renderer.QuickSetup()
	case render.ScreenWorld:
		page, found, err := s.Editor.Page(ctx, address.World, opts.spoilers)
		if err != nil {
			return "", err
		}
		if found {
			return s.Renderer.WorldPage(page)
		}
	case render.ScreenEdit:
		frame, found, err := s.Editor.Edit(ctx, address.World, address.SelectedPart(), opts.worldFind)
		if err != nil {
			return "", err
		}
		if found {
			return s.worldFrame(ctx, frame)
		}
	case render.ScreenStory:
		editor, found, err := reader.StoryEditor(ctx, address.World, ident.ObjectiveKey(address.SelectedPart().Key))
		if err != nil {
			return "", err
		}
		if found {
			undo, redo, err := s.Worlds.Steps(ctx, address.World)
			if err != nil {
				return "", err
			}
			return s.Renderer.WorldStory(editor, undo, redo)
		}
	case render.ScreenWorlds:
	}
	list, err := s.Editor.List(ctx)
	if err != nil {
		return "", err
	}
	return s.Renderer.WorldList(list)
}

// worldFrame draws the editor. Only the World settings need the pictures to pick from.
func (s *server) worldFrame(ctx context.Context, frame worldeditor.Frame) (string, error) {
	var images []views.PickableImage
	if frame.Settings != nil {
		var err error
		if images, err = s.pickableImages(ctx); err != nil {
			return "", err
		}
	}
	return s.Renderer.WorldFrame(frame, images)
}

func (s *server) readUploadedZip(
	w http.ResponseWriter,
	r *http.Request,
	fieldName string,
	maxBytes int,
	words httpkit.Words,
	missingMsg, readErrMsg, tooLargeFmt string,
) ([]byte, bool) {
	maxBody := int64(maxBytes) + 64*1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	mr, err := r.MultipartReader()
	if err != nil {
		s.writeZipUploadReadError(w, err, words, readErrMsg, tooLargeFmt, maxBytes)
		return nil, false
	}
	if r.ContentLength > maxBody {
		// Read the body without keeping it: a browser that is still sending may not show the answer.
		_, _ = io.Copy(io.Discard, r.Body)
		s.writeZipTooLarge(w, tooLargeFmt, maxBytes)
		return nil, false
	}
	var fileData []byte
	var found bool
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.writeZipUploadReadError(w, err, words, readErrMsg, tooLargeFmt, maxBytes)
			return nil, false
		}
		switch part.FormName() {
		case fieldName:
			data, readErr := io.ReadAll(io.LimitReader(part, int64(maxBytes)+1))
			_ = part.Close()
			if readErr != nil {
				s.writeZipUploadReadError(w, readErr, words, readErrMsg, tooLargeFmt, maxBytes)
				return nil, false
			}
			if !isEmptyUnchosenFile(part, data) {
				fileData = data
				found = true
			}
		default:
			_ = part.Close()
		}
	}
	if !found {
		s.writeHTTPError(w, r.Method, words, "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, missingMsg), false)
		return nil, false
	}
	if len(fileData) > maxBytes {
		s.writeZipTooLarge(w, tooLargeFmt, maxBytes)
		return nil, false
	}
	return fileData, true
}

func (s *server) writeZipUploadReadError(w http.ResponseWriter, err error, words httpkit.Words, readErrMsg, tooLargeFmt string, maxBytes int) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		s.writeZipTooLarge(w, tooLargeFmt, maxBytes)
		return
	}
	s.Ledger.WriteRejected(http.StatusBadRequest)
	httpkit.Fragment(w, http.StatusBadRequest, words.Sentence(), readErrMsg)
}

func (s *server) writeZipTooLarge(w http.ResponseWriter, tooLargeFmt string, maxBytes int) {
	s.Ledger.WriteRejected(http.StatusRequestEntityTooLarge)
	httpkit.Fragment(w, http.StatusRequestEntityTooLarge,
		fmt.Sprintf(tooLargeFmt, maxBytes/(1024*1024)),
	)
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
