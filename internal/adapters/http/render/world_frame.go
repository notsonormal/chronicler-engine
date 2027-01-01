package render

import (
	"net/url"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// frameHead is what every screen of the editor has above it.
type frameHead struct {
	Key  string
	Name string
	// ListHref leads to the Worlds and PageHref to the page of this World.
	ListHref, PageHref string

	Screens []screenTab
	UndoURL string
	RedoURL string
	CanUndo bool
	CanRedo bool
}

type screenTab struct {
	Label   string
	Href    string
	Current bool
}

func newFrameHead(key ident.WorldKey, name string, screen WorldScreen, undo, redo bool) frameHead {
	base := "/worlds/" + url.PathEscape(string(key))
	return frameHead{
		Key: string(key), Name: name, ListHref: worldHref(ScreenWorlds, ""), PageHref: worldHref(ScreenWorld, key),
		Screens: []screenTab{
			{Label: "Edit", Href: worldHref(ScreenEdit, key), Current: screen == ScreenEdit},
			{Label: "Edit story", Href: worldHref(ScreenStory, key), Current: screen == ScreenStory},
		},
		UndoURL: base + "/undo", RedoURL: base + "/redo", CanUndo: undo, CanRedo: redo,
	}
}

type frameData struct {
	Address string
	Head    frameHead

	SettingsHref    string
	SettingsCurrent bool
	Find            string
	Hits            []hitGroup
	Groups          []navGroup

	Settings *settingsData
	Part     *partData
	Links    []linkGroup
}

type navGroup struct {
	Node    string
	Title   string
	Count   int
	Open    bool
	Items   []navItem
	Actions []partAction
}

type navItem struct {
	ID       string
	Href     string
	Name     string
	Tag      string
	Current  bool
	Thumb    *views.TreeThumb
	Flagged  bool
	Children []navItem
}

type hitGroup struct {
	Title string
	Hits  []hit
}

type hit struct {
	Href, Name           string
	Before, Match, After string
}

type linkGroup struct {
	Title string
	Links []link
}

type link struct {
	Href, Name, Note string
}

type settingsData struct {
	Key             string
	SaveURL         string
	ImageURL        string
	Name            string
	Description     string
	StoryFrame      string
	WritingStyle    string
	RoomImage       views.CardPortraitTab
	NarratorModes   []views.ChoiceOption
	Perspectives    []views.ChoiceOption
	Tenses          []views.ChoiceOption
	OptionsAlwaysOn bool
}

type partData struct {
	worldeditor.PartPage
	Actions []partAction
	// Note says what this page cannot do yet.
	Note string
}

// partAction is a button or a link of a part. Dialog opens a dialog, Post sends a change after
// Confirm, Move sends a direction, and Href goes to another screen.
type partAction struct {
	ID      string
	Label   string
	Class   string
	Dialog  string
	Post    string
	Confirm string
	Move    string
	Off     bool
	Href    string
}

// openGroups is the number of parts below which every group of the list is open.
const openGroups = 40

// WorldFrame draws the editor of one World. images are the pictures that the Default Room Image can
// be picked from.
func (r *Renderer) WorldFrame(v worldeditor.Frame, images []views.PickableImage) (string, error) {
	data := frameData{
		Address:         PartAddress(v.Key, v.Current).String(),
		Head:            newFrameHead(v.Key, v.Name, ScreenEdit, v.CanUndo, v.CanRedo),
		SettingsHref:    worldHref(ScreenEdit, v.Key),
		SettingsCurrent: v.Current.Kind == world.PartSettings,
		Find:            v.Find,
	}
	href := func(ref world.PartRef) string { return "#" + PartAddress(v.Key, ref).String() }

	total := 0
	for _, g := range v.Groups {
		total += g.Count
	}
	for _, g := range v.Groups {
		group := navGroup{
			Node: string(v.Key) + ":" + strconv.Itoa(int(g.Kind)), Title: g.Title, Count: g.Count,
			Items: navItems(g.Items, v.Current, href), Actions: groupActions(v.Key, g.Kind),
		}
		group.Open = total < openGroups || holdsCurrent(g.Items, v.Current) ||
			v.Current.Kind == world.PartSettings && g.Kind == world.PartScenario
		data.Groups = append(data.Groups, group)
	}
	for _, g := range v.Hits {
		group := hitGroup{Title: g.Title}
		for _, h := range g.Hits {
			group.Hits = append(group.Hits, hit{Href: href(h.Ref), Name: h.Name, Before: h.Before, Match: h.Match, After: h.After})
		}
		data.Hits = append(data.Hits, group)
	}
	for _, g := range v.Links {
		group := linkGroup{Title: g.Title}
		for _, l := range g.Links {
			group.Links = append(group.Links, link{Href: href(l.Ref), Name: l.Name, Note: l.Note})
		}
		data.Links = append(data.Links, group)
	}
	if s := v.Settings; s != nil {
		base := "/worlds/" + url.PathEscape(string(v.Key)) + "/settings"
		data.Settings = &settingsData{
			Key: string(v.Key), SaveURL: base, ImageURL: base + "/room-image",
			Name: s.Name, Description: s.Description, StoryFrame: s.StoryFrame, WritingStyle: s.WritingStyle,
			RoomImage:       views.RoomImageSlot(s.DefaultRoomImage, images),
			NarratorModes:   choiceOptions(story.NarratorModes, s.NarratorMode, story.NarratorModeLabel),
			Perspectives:    choiceOptions(story.Perspectives, s.Perspective, story.PerspectiveLabel),
			Tenses:          choiceOptions(story.Tenses, s.Tense, story.TenseLabel),
			OptionsAlwaysOn: s.OptionsAlwaysOn,
		}
	}
	if v.Part != nil {
		data.Part = partView(v.Key, *v.Part)
	}
	return r.run("worlds", worldsData{Frame: &data})
}

func choiceOptions[T ~string](values []T, selected T, label func(T) string) []views.ChoiceOption {
	out := make([]views.ChoiceOption, len(values))
	for i, value := range values {
		out[i] = views.ChoiceOption{Value: string(value), Label: label(value), Selected: value == selected}
	}
	return out
}

func holdsCurrent(items []worldeditor.Item, current world.PartRef) bool {
	for _, item := range items {
		if item.Ref == current || holdsCurrent(item.Children, current) {
			return true
		}
	}
	return false
}

func navItems(items []worldeditor.Item, current world.PartRef, href func(world.PartRef) string) []navItem {
	out := make([]navItem, len(items))
	for i, item := range items {
		out[i] = navItem{
			ID: "world-part-" + partWords[item.Ref.Kind] + "-" + item.Ref.Key, Href: href(item.Ref), Name: item.Name, Tag: item.Tag,
			Current: item.Ref == current, Flagged: item.Flagged, Children: navItems(item.Children, current, href),
		}
		if item.Pictured {
			out[i].Thumb = &views.TreeThumb{Src: views.PreviewURLFor(item.Image), Initials: views.Initials(item.Name)}
		}
	}
	return out
}

func dialog(id, label, path string) partAction {
	return partAction{ID: id, Label: label, Class: "btn-cyan", Dialog: path}
}

// groupActions are the buttons that add a part of a group, or edit what has no page of its own yet.
func groupActions(key ident.WorldKey, kind world.PartKind) []partAction {
	escaped := url.PathEscape(string(key))
	fragment := "/fragment/worlds/" + escaped
	k := string(key)
	switch kind {
	case world.PartScenario:
		return []partAction{dialog("world-scenarios-edit-open-"+k, "Edit Scenarios JSON", "/worlds/"+escaped+"/edit")}
	case world.PartObjective:
		return []partAction{dialog("objective-new-open-"+k, "New Objective", fragment+"/objectives/new")}
	case world.PartTrigger:
		return []partAction{dialog("trigger-new-open-"+k, "New Trigger", fragment+"/triggers/new")}
	case world.PartRegion:
		return []partAction{dialog("world-map-edit-open-"+k, "Edit Map JSON", "/worlds/"+escaped+"/edit")}
	case world.PartCharacter:
		return []partAction{dialog("character-new-open-"+k, "New Character", fragment+"/characters/new")}
	case world.PartPersona:
		return []partAction{dialog("world-persona-new-open-"+k, "New World Persona", fragment+"/personas/new")}
	case world.PartSettings, world.PartRoom, world.PartLoreEntry:
	}
	return nil
}

func partView(key ident.WorldKey, page worldeditor.PartPage) *partData {
	data := &partData{PartPage: page}
	data.ProfileImage = views.PreviewURLFor(page.ProfileImage)
	data.HeadshotImage = views.PreviewURLFor(page.HeadshotImage)
	wk, pk := url.PathEscape(string(key)), url.PathEscape(page.Ref.Key)
	id := string(key) + "-" + page.Ref.Key
	fragment := "/fragment/worlds/" + wk
	remove := func(buttonID, label, path, confirm string) partAction {
		return partAction{ID: buttonID, Label: label, Class: "btn-danger", Post: path, Confirm: confirm}
	}
	switch page.Ref.Kind {
	case world.PartScenario:
		data.Actions = []partAction{dialog("world-scenario-edit-open-"+id, "Edit Scenarios JSON", "/worlds/"+wk+"/edit")}
	case world.PartObjective:
		data.Actions = []partAction{{
			ID: "world-story-open-" + id, Label: "Edit story", Class: "btn-primary",
			Href: "#" + StoryAddress(key, ident.ObjectiveKey(page.Ref.Key)).String(),
		}}
	case world.PartTrigger:
		base := "/worlds/" + wk + "/triggers/" + pk
		data.Actions = []partAction{
			dialog("trigger-edit-open-"+id, "Edit", fragment+"/triggers/"+pk+"/edit"),
			{ID: "trigger-up-" + id, Label: "Move up", Class: "btn-cyan", Post: base + "/move", Move: "up", Off: !page.CanMoveUp},
			{ID: "trigger-down-" + id, Label: "Move down", Class: "btn-cyan", Post: base + "/move", Move: "down", Off: !page.CanMoveDown},
			remove("trigger-delete-"+id, "Delete", base+"/delete", `Delete Trigger "`+page.Name+
				`"? Games keep the story it already told. Its fired marks are ignored from now on.`),
		}
	case world.PartRegion, world.PartRoom:
		data.Actions = []partAction{dialog("world-map-edit-open-"+id, "Edit Map JSON", "/worlds/"+wk+"/edit")}
	case world.PartCharacter:
		base := fragment + "/characters/" + pk
		data.Actions = []partAction{
			dialog("character-edit-open-"+id, "Edit", base+"/edit"),
			dialog("character-copy-open-"+id, "Copy…", base+"/copy"),
			{ID: "character-delete-open-" + id, Label: "Delete", Class: "btn-danger", Dialog: base + "/delete"},
		}
	case world.PartPersona:
		base := fragment + "/personas/" + pk
		data.Actions = []partAction{
			dialog("world-persona-edit-open-"+id, "Edit", base+"/edit"),
			dialog("world-persona-copy-open-"+id, "Copy…", base+"/copy"),
			remove("world-persona-delete-"+id, "Delete", "/worlds/"+wk+"/personas/"+pk+"/delete",
				"Delete Persona "+strconv.Quote(page.Name)+"? This cannot be undone."),
		}
	case world.PartLoreEntry:
		data.Note = "Lore entries cannot be edited here yet."
	case world.PartSettings:
	}
	return data
}

type storyScreenData struct {
	Address string
	Head    frameHead
	Story   *storyEditorData
}

// WorldStory draws the story editor of one World under the head of the editor.
func (r *Renderer) WorldStory(v *views.StoryEditor, undo, redo bool) (string, error) {
	key := ident.WorldKey(v.WorldKey)
	return r.run("worlds", worldsData{Story: &storyScreenData{
		Address: StoryAddress(key, ident.ObjectiveKey(v.SelectedObjective)).String(),
		Head:    newFrameHead(key, v.WorldName, ScreenStory, undo, redo),
		Story:   buildStoryEditorData(v),
	}})
}
