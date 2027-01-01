package server

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file serves the pages with fields of the parts of a World: each form posts the fields that
// it has, and each field saves on its own.

func worldKeyOf(r *http.Request) ident.WorldKey { return ident.WorldKey(r.PathValue("world_key")) }

// newPartForm opens the dialog that asks for the name of a new part.
func (s *server) newPartForm(kind world.PartKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stored, err := s.Worlds.Get(r.Context(), worldKeyOf(r))
		if err != nil {
			s.writeHTTPError(w, r.Method, formWords, "", err, true)
			return
		}
		query := r.URL.Query()
		form := render.NewPartForm{Kind: kind, Screen: render.WorldScreen(query.Get("screen"))}
		from, beside := stored.Map.Room(ident.RoomID(query.Get("from")))
		switch {
		case kind == world.PartScenario:
			form.Rooms = worldeditor.RoomOptions(stored)
		case kind == world.PartRoom && beside:
			form.From, form.Side, form.FromRoomName = string(from.ID), query.Get("side"), from.Name
		case kind == world.PartRoom:
			form.Region = query.Get("region")
			for _, region := range stored.Map.Regions {
				form.Regions = append(form.Regions, worldeditor.Option{Key: string(region.ID), Name: region.Name})
			}
		}
		html, err := s.Renderer.NewPart(stored.Key, form)
		writeDialog(w, html, err)
	}
}

// addPart makes a new part from the dialog, and opens its page.
func (s *server) addPart(
	kind world.PartKind, words httpkit.Words,
	add func(ctx context.Context, key ident.WorldKey, form url.Values) (string, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.parseForm(w, r, words) {
			return
		}
		key := worldKeyOf(r)
		part, err := add(r.Context(), key, r.PostForm)
		if err != nil {
			s.writeHTTPError(w, r.Method, words, r.PostForm.Get("name"), err, true)
			return
		}
		ref := world.PartRef{Kind: kind, Key: part}
		address := render.PartAddress(key, ref)
		if r.PostForm.Get("screen") == string(render.ScreenMap) {
			address = render.MapAddress(key, ref)
		}
		setAddress(w, address)
		w.WriteHeader(http.StatusOK)
	}
}

// editPart saves the posted fields of a part, and answers with what else that changed.
func (s *server) editPart(
	words httpkit.Words, save func(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.parseForm(w, r, words) {
			return
		}
		key := worldKeyOf(r)
		changes, err := save(r.Context(), key, r.PathValue("key"), r.PostForm)
		if err != nil {
			s.writeHTTPError(w, r.Method, words, "", err, true)
			return
		}
		s.writeStoryNote(w, r, key, func(now world.World) string { return worldeditor.EditedNote(now, changes) })
	}
}

// editImages saves the slot of one portrait: an uploaded file, or else the picture that is chosen,
// which is none after "Remove".
func (s *server) editImages(
	words httpkit.Words,
	save func(context.Context, ident.WorldKey, string, world.CardEdit, catalogue.PortraitUploads) (world.AlsoChanged, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sub, ok := s.readCardSubmission(w, r, words)
		if !ok {
			return
		}
		edit := world.CardEdit{ProfileImage: sub.field("profile_image"), HeadshotImage: sub.field("headshot_image")}
		if _, err := save(r.Context(), worldKeyOf(r), r.PathValue("key"), edit, sub.uploads); err != nil {
			s.writeHTTPError(w, r.Method, words, "", err, true)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// deletePart deletes a part, and answers with what else that changed.
func (s *server) deletePart(
	words httpkit.Words,
	name func(world.World, string) string,
	remove func(context.Context, ident.WorldKey, string) (world.AlsoChanged, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, part := worldKeyOf(r), r.PathValue("key")
		before, _ := s.worldForNote(r, key)
		gone := name(before, part)
		changes, err := remove(r.Context(), key, part)
		if err != nil {
			s.writeHTTPError(w, r.Method, words, gone, err, true)
			return
		}
		s.writeStoryNote(w, r, key, func(now world.World) string { return worldeditor.DeletedPartNote(now, gone, changes) })
	}
}

func scenarioName(w world.World, key string) string {
	for _, s := range w.Scenarios {
		if string(s.ID) == key {
			return s.Name
		}
	}
	return ""
}

func loreName(w world.World, key string) string {
	if e, ok := w.Lorebook.Entry(ident.LoreKey(key)); ok {
		return e.DisplayName()
	}
	return ""
}

// textOf gives the posted value of a field, and nil for a field that the form does not have.
func textOf(form url.Values, name string) *string {
	if !form.Has(name) {
		return nil
	}
	return new(form.Get(name))
}

func modeOf(form url.Values) *world.LoadingMode {
	if !form.Has("mode") {
		return nil
	}
	return new(world.LoadingMode(form.Get("mode")))
}

func (s *server) saveScenario(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	edit := world.ScenarioEdit{
		Name: textOf(form, "name"), Description: textOf(form, "description"),
		Text: textOf(form, "text"), Premise: textOf(form, "start_premise"),
		AddCharacter: ident.CharacterID(form.Get("add_character")), RemoveCharacter: ident.CharacterID(form.Get("remove_character")),
		AddObjective: ident.ObjectiveKey(form.Get("add_objective")), RemoveObjective: ident.ObjectiveKey(form.Get("remove_objective")),
		AddFired: ident.TriggerKey(form.Get("add_fired")), RemoveFired: ident.TriggerKey(form.Get("remove_fired")),
	}
	if form.Has("starting_room_id") {
		edit.StartingRoom = new(ident.RoomID(form.Get("starting_room_id")))
	}
	return s.Worlds.EditScenario(ctx, key, ident.ScenarioID(part), edit)
}

func (s *server) saveLoreEntry(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	return s.Worlds.EditLoreEntry(ctx, key, ident.LoreKey(part), world.LoreEdit{
		Name: textOf(form, "name"), Text: textOf(form, "text"), Mode: modeOf(form),
		AddKey: form.Get("add_key"), RemoveKey: form.Get("remove_key"),
	})
}

func cardEditOf(form url.Values) (world.CardEdit, error) {
	edit := world.CardEdit{
		Name: textOf(form, "name"), Description: textOf(form, "description"), Personality: textOf(form, "personality"),
		Scenario: textOf(form, "scenario"), ExampleDialogue: textOf(form, "example_dialogue"), Secrets: textOf(form, "secrets"),
		AddItem: form.Get("add_item"),
	}
	if form.Has("item_at") {
		at, err := placeOf(form, "item_at")
		if err != nil {
			return edit, err
		}
		edit.SetItem = &world.ItemEdit{At: at, Text: form.Get("item_text")}
	}
	if form.Has("remove_item") {
		at, err := placeOf(form, "remove_item")
		if err != nil {
			return edit, err
		}
		edit.RemoveItem = &at
	}
	return edit, nil
}

// placeOf reads the place of an item in its list.
func placeOf(form url.Values, name string) (int, error) {
	at, err := strconv.Atoi(form.Get(name))
	if err != nil {
		return 0, errtext.Wrap(errtext.ErrInvalidInput, "Name the item by its place in the list")
	}
	return at, nil
}

func (s *server) savePersona(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	edit, err := cardEditOf(form)
	if err != nil {
		return world.AlsoChanged{}, err
	}
	return s.Personas.Edit(ctx, key, ident.PersonaKey(part), edit, catalogue.PortraitUploads{})
}

func (s *server) saveCharacter(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	card, err := cardEditOf(form)
	if err != nil {
		return world.AlsoChanged{}, err
	}
	edit := world.CharacterEdit{
		CardEdit: card, Mode: modeOf(form),
		AddKey: form.Get("add_key"), RemoveKey: form.Get("remove_key"),
	}
	if form.Has("remove_partner") {
		partner, err := partnerOf(form.Get("remove_partner"))
		if err != nil {
			return world.AlsoChanged{}, err
		}
		edit.RemoveRelationship = &partner
	}
	if form.Has("partner") {
		partner, err := partnerOf(form.Get("partner"))
		if err != nil {
			return world.AlsoChanged{}, err
		}
		partner.Static = form.Get("relationship")
		edit.SetRelationship = &partner
	}
	return s.Characters.Edit(ctx, key, ident.CharacterID(part), edit, catalogue.PortraitUploads{})
}

// partnerOf reads the partner of a Relationship from the value of a form.
func partnerOf(value string) (world.Relationship, error) {
	if value == worldeditor.PersonaPartner {
		return world.Relationship{WithPersona: true}, nil
	}
	if id, ok := strings.CutPrefix(value, worldeditor.CharacterPartner); ok && id != "" {
		return world.Relationship{With: ident.CharacterID(id)}, nil
	}
	return world.Relationship{}, errtext.Wrap(errtext.ErrInvalidInput, "Choose a Character for each relationship")
}

func (s *server) addRoom(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	name := form.Get("name")
	if from := form.Get("from"); from != "" {
		id, err := s.Worlds.AddRoomBeside(ctx, key, ident.RoomID(from), form.Get("side"), name)
		return string(id), err
	}
	id, err := s.Worlds.AddRoom(ctx, key, ident.RegionID(form.Get("region")), name)
	return string(id), err
}

func (s *server) addRegion(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	id, err := s.Worlds.AddRegion(ctx, key, form.Get("name"))
	return string(id), err
}

// exitField and directionField start the name of a field for one side, and for one other Region.
const (
	exitField      = "exit_"
	directionField = "direction_"
)

// boolOf reads a checkbox, whose form sends "false" before it, so the last value counts.
func boolOf(form url.Values, name string) *bool {
	values := form[name]
	if len(values) == 0 {
		return nil
	}
	return new(values[len(values)-1] == "true")
}

func (s *server) saveRoom(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	edit := world.RoomEdit{
		Name: textOf(form, "name"), Description: textOf(form, "description"), Navigation: textOf(form, "navigation"),
		Hidden: boolOf(form, "hidden"),
	}
	if form.Has("region") {
		edit.Region = new(ident.RegionID(form.Get("region")))
	}
	for _, side := range worldeditor.Sides {
		if !form.Has(exitField + side) {
			continue
		}
		if to := form.Get(exitField + side); to != "" {
			edit.SetExit = world.RoomExit{Side: side, To: ident.RoomID(to)}
		} else {
			edit.RemoveExit = side
		}
	}
	return s.Worlds.EditRoom(ctx, key, ident.RoomID(part), edit)
}

func (s *server) saveRegion(ctx context.Context, key ident.WorldKey, part string, form url.Values) (world.AlsoChanged, error) {
	edit := world.RegionEdit{Name: textOf(form, "name"), Hidden: boolOf(form, "hidden")}
	if form.Has("travel_room") {
		edit.TravelRoom = new(ident.RoomID(form.Get("travel_room")))
	}
	for name := range form {
		other, found := strings.CutPrefix(name, directionField)
		if !found {
			continue
		}
		if side := form.Get(name); side != "" {
			edit.SetDirection = world.TravelDirection{To: ident.RegionID(other), Side: side}
		} else {
			edit.RemoveDirection = ident.RegionID(other)
		}
	}
	return s.Worlds.EditRegion(ctx, key, ident.RegionID(part), edit)
}

func (s *server) removeRoom(ctx context.Context, key ident.WorldKey, part string) (world.AlsoChanged, error) {
	return s.Worlds.DeleteRoom(ctx, key, ident.RoomID(part))
}

func (s *server) removeRegion(ctx context.Context, key ident.WorldKey, part string) (world.AlsoChanged, error) {
	return s.Worlds.DeleteRegion(ctx, key, ident.RegionID(part))
}

func roomName(w world.World, key string) string {
	room, _ := w.Map.Room(ident.RoomID(key))
	return room.Name
}

func regionName(w world.World, key string) string {
	for _, region := range w.Map.Regions {
		if string(region.ID) == key {
			return region.Name
		}
	}
	return ""
}

func (s *server) versionList(w http.ResponseWriter, r *http.Request) {
	list, err := s.Editor.Versions(r.Context(), worldKeyOf(r))
	if err != nil {
		s.writeHTTPError(w, r.Method, formWords, "", err, true)
		return
	}
	html, err := s.Renderer.Versions(list)
	writeDialog(w, html, err)
}

func (s *server) restoreVersion(w http.ResponseWriter, r *http.Request) {
	key := worldKeyOf(r)
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		err = errtext.Wrap(errtext.ErrInvalidInput, "A version has a number.")
	} else {
		err = s.Worlds.Restore(r.Context(), key, number)
	}
	if err != nil {
		s.writeHTTPError(w, r.Method, restoreWords, "", err, true)
		return
	}
	setAddress(w, render.PartAddress(key, world.PartRef{Kind: world.PartSettings}))
	writeNote(w, "Version "+strconv.Itoa(number)+" is restored.")
}

func (s *server) addScenario(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	id, err := s.Worlds.AddScenario(ctx, key, form.Get("name"), ident.RoomID(form.Get("room")))
	return string(id), err
}

func (s *server) addLoreEntry(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	id, err := s.Worlds.AddLoreEntry(ctx, key, form.Get("name"))
	return string(id), err
}

func (s *server) addCharacter(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	id, err := s.Characters.Add(ctx, key, form.Get("name"))
	return string(id), err
}

func (s *server) addPersona(ctx context.Context, key ident.WorldKey, form url.Values) (string, error) {
	id, err := s.Personas.Add(ctx, key, form.Get("name"))
	return string(id), err
}

func (s *server) removeScenario(ctx context.Context, key ident.WorldKey, part string) (world.AlsoChanged, error) {
	return s.Worlds.DeleteScenario(ctx, key, ident.ScenarioID(part))
}

func (s *server) removeLoreEntry(ctx context.Context, key ident.WorldKey, part string) (world.AlsoChanged, error) {
	return s.Worlds.DeleteLoreEntry(ctx, key, ident.LoreKey(part))
}

func (s *server) saveCharacterImages(
	ctx context.Context, key ident.WorldKey, part string, edit world.CardEdit, uploads catalogue.PortraitUploads,
) (world.AlsoChanged, error) {
	return s.Characters.Edit(ctx, key, ident.CharacterID(part), world.CharacterEdit{CardEdit: edit}, uploads)
}

func (s *server) savePersonaImages(
	ctx context.Context, key ident.WorldKey, part string, edit world.CardEdit, uploads catalogue.PortraitUploads,
) (world.AlsoChanged, error) {
	return s.Personas.Edit(ctx, key, ident.PersonaKey(part), edit, uploads)
}
