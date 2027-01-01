package render

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func worldHref(screen WorldScreen, key ident.WorldKey) string {
	return "#" + WorldAddress{Screen: screen, World: key}.String()
}

type worldCrumbs struct {
	ListHref string
	PageHref string
	Name     string
}

func crumbs(pageHref, name string) worldCrumbs {
	return worldCrumbs{ListHref: worldHref(ScreenWorlds, ""), PageHref: pageHref, Name: name}
}

type worldListData struct {
	Address        string
	QuickSetupHref string
	Worlds         []worldRow
	Personas       []personaRow
}

type worldRow struct {
	Key, Href, Name, Description, Games string
}

type personaRow struct {
	Key, Name, Description      string
	Thumb                       views.TreeThumb
	EditURL, CopyURL, DeleteURL string
	DeleteConfirm               string
}

func (r *Renderer) WorldList(v worldeditor.List) (string, error) {
	data := worldListData{
		Address:        WorldAddress{Screen: ScreenWorlds}.String(),
		QuickSetupHref: worldHref(ScreenQuickSetup, ""),
	}
	for _, w := range v.Worlds {
		data.Worlds = append(data.Worlds, worldRow{
			Key: string(w.Key), Href: worldHref(ScreenWorld, w.Key), Name: w.Name,
			Description: w.Description, Games: counted(w.Games, "Game", "Games"),
		})
	}
	for _, p := range v.FreePersonas {
		base := "/personas/" + url.PathEscape(p.Key)
		data.Personas = append(data.Personas, personaRow{
			Key: p.Key, Name: p.Name, Description: p.Description, Thumb: thumbOf(p),
			EditURL: "/fragment" + base + "/edit", CopyURL: "/fragment" + base + "/copy", DeleteURL: base + "/delete",
			DeleteConfirm: "Delete Persona " + strconv.Quote(p.Name) + "? This cannot be undone.",
		})
	}
	return r.run("world-list", data)
}

type worldPageData struct {
	Address     string
	Crumbs      worldCrumbs
	Key         string
	Name        string
	Description string
	Counts      string

	NewGameURL, ExportURL, DeleteURL, EditHref string

	Characters, Personas []person
	Scenarios            []fold

	SpoilerNote, SpoilerButton, SpoilerValue string
	Spoilers                                 *spoilerData
}

type person struct {
	worldeditor.Card
	Thumb views.TreeThumb
}

// fold is a named text that opens on a click.
type fold struct {
	ID, Name, Note, Text string
	Events               []fold
}

type spoilerData struct {
	LaterCharacters []person
	StoryFrame      string
	Objectives      []fold
	EventsTitle     string
	Events          []fold
	Regions         []regionData
	Lore            []fold
}

type regionData struct {
	Name  string
	Rooms []fold
}

func (r *Renderer) WorldPage(v worldeditor.Page) (string, error) {
	key := url.PathEscape(string(v.Key))
	data := worldPageData{
		Address:     WorldAddress{Screen: ScreenWorld, World: v.Key}.String(),
		Crumbs:      crumbs("", v.Name),
		Key:         string(v.Key),
		Name:        v.Name,
		Description: v.Description,
		Counts:      pageCounts(v),
		NewGameURL:  "/fragment/games/new?world=" + url.QueryEscape(string(v.Key)),
		ExportURL:   "/worlds/" + key + "/export",
		DeleteURL:   "/worlds/" + key + "/delete",
		EditHref:    worldHref(ScreenEdit, v.Key),
		Characters:  people(v.Characters),
		Personas:    people(v.Personas),
		Scenarios:   folds("world-scenario-", v.Scenarios),
	}
	if v.Spoilers == nil {
		data.SpoilerNote, data.SpoilerButton, data.SpoilerValue = hiddenNote(v.Hidden), "Show spoilers", "1"
		return r.run("world-page", data)
	}
	data.SpoilerNote, data.SpoilerButton = "Everything in this World is shown, with secrets and the whole story.", "Hide spoilers"
	s := v.Spoilers
	shown := &spoilerData{
		LaterCharacters: people(s.LaterCharacters),
		StoryFrame:      s.StoryFrame,
		EventsTitle:     "Events and Nudges",
		Events:          eventFolds(s.Events),
		Lore:            folds("world-lore-", s.Lore),
	}
	if len(s.Objectives) > 0 {
		shown.EventsTitle = "Other Events and Nudges"
	}
	for _, o := range s.Objectives {
		shown.Objectives = append(shown.Objectives, fold{
			ID: "world-objective-" + o.Key, Name: o.Name, Text: o.Direction, Events: eventFolds(o.Events),
		})
	}
	for _, region := range s.Regions {
		one := regionData{Rooms: folds("world-room-", region.Rooms)}
		if len(s.Regions) > 1 {
			one.Name = region.Name
		}
		shown.Regions = append(shown.Regions, one)
	}
	data.Spoilers = shown
	return r.run("world-page", data)
}

func pageCounts(v worldeditor.Page) string {
	parts := []string{counted(v.RoomCount, "Room", "Rooms"), counted(v.CharacterCount, "Character", "Characters")}
	if v.ObjectiveCount > 0 {
		parts = append(parts, counted(v.ObjectiveCount, "Objective", "Objectives"))
	}
	if v.EventCount > 0 {
		parts = append(parts, counted(v.EventCount, "Event", "Events"))
	}
	parts = append(parts, counted(v.Games, "Game", "Games"))
	return strings.Join(parts, " · ")
}

func hiddenNote(h worldeditor.Hidden) string {
	var parts []string
	if h.Characters > 0 {
		parts = append(parts, counted(h.Characters, "Character", "Characters")+" from later in the story")
	}
	if h.Scenarios > 0 {
		parts = append(parts, counted(h.Scenarios, "starting scenario", "starting scenarios")+" from later in the story")
	}
	parts = append(parts, "personalities and secrets")
	for _, part := range []struct {
		has  bool
		name string
	}{{h.StoryFrame, "Story frame"}, {h.Objectives, "Objectives"}, {h.Events, "Events and Nudges"}, {h.Lore, "Lore entries"}} {
		if part.has {
			parts = append(parts, part.name)
		}
	}
	parts = append(parts, "Rooms")
	return "Hidden here: " + strings.Join(parts, ", ") + "."
}

func counted(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

func thumbOf(c worldeditor.Card) views.TreeThumb {
	return views.TreeThumb{Src: views.PreviewURLFor(c.Image), Initials: views.Initials(c.Name)}
}

func people(cards []worldeditor.Card) []person {
	out := make([]person, len(cards))
	for i, c := range cards {
		out[i] = person{Card: c, Thumb: thumbOf(c)}
	}
	return out
}

func folds(idPrefix string, passages []worldeditor.Passage) []fold {
	out := make([]fold, len(passages))
	for i, p := range passages {
		out[i] = fold{ID: idPrefix + p.Key, Name: p.Name, Text: p.Text}
	}
	return out
}

func eventFolds(events []worldeditor.PageEvent) []fold {
	out := make([]fold, len(events))
	for i, e := range events {
		out[i] = fold{ID: "world-event-" + e.Key, Name: e.Name, Note: e.Kind + " · " + e.When, Text: e.Text}
	}
	return out
}

func (r *Renderer) QuickSetup() (string, error) {
	return r.run("quick-setup", quickSetupData{
		Address: WorldAddress{Screen: ScreenQuickSetup}.String(),
		Crumbs:  crumbs("", "Create New World"),
	})
}

type quickSetupData struct {
	Address string
	Crumbs  worldCrumbs
}

type worldEditData struct {
	Address string
	Crumbs  worldCrumbs
	Panel   worldsPanelData
}

// WorldEdit is today's tree, preview and story editor of one World, under its breadcrumb.
func (r *Renderer) WorldEdit(address WorldAddress, v views.WorldsPanel) (string, error) {
	name := ""
	if len(v.Worlds) > 0 {
		name = v.Worlds[0].Name
	} else if v.Story != nil {
		name = v.Story.WorldName
	}
	data := worldEditData{
		Address: address.String(),
		Crumbs:  crumbs(worldHref(ScreenWorld, address.World), name),
		Panel:   worldsPanelData{WorldsPanel: v},
	}
	if v.Story != nil {
		data.Panel.Story = buildStoryEditorData(v.Story)
	}
	return r.run("world-edit", data)
}
