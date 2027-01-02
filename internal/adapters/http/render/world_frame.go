package render

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type frameHead struct {
	Uses               string
	Key                string
	Name               string
	ListHref, PageHref string

	Screens []screenTab
	UndoURL string
	RedoURL string
	CanUndo bool
	CanRedo bool
	// Steps says that the screen offers Undo and Redo. "Try it" has its own way back, in the run.
	Steps bool
	// HasParts says that the screen has a list of parts, which a narrow screen opens with a button.
	HasParts              bool
	VersionsURL           string
	CheckHref, CheckLabel string
	Checking, Stops       bool
}

type screenTab struct {
	Label   string
	Href    string
	Current bool
}

// uses says that the Games of the World get each edit.
func uses(games int) string {
	switch games {
	case 0:
		return ""
	case 1:
		return "1 Game uses this World. Edits reach it at once."
	}
	return strconv.Itoa(games) + " Games use this World. Edits reach them at once."
}

func newFrameHead(head worldeditor.Head, screen WorldScreen) frameHead {
	key, name, undo, redo, tally := head.Key, head.Name, head.CanUndo, head.CanRedo, head.Tally
	base := "/worlds/" + url.PathEscape(string(key))
	return frameHead{
		Uses: uses(head.Games),
		Key:  string(key), Name: name, ListHref: worldHref(ScreenWorlds, ""), PageHref: worldHref(ScreenWorld, key),
		Screens: []screenTab{
			{Label: "Edit", Href: worldHref(ScreenEdit, key), Current: screen == ScreenEdit},
			{Label: "Map", Href: worldHref(ScreenMap, key), Current: screen == ScreenMap},
			{Label: "Story lines", Href: worldHref(ScreenLines, key), Current: screen == ScreenLines},
			{Label: "Try it", Href: worldHref(ScreenTry, key), Current: screen == ScreenTry},
		},
		CheckHref: "#" + CheckAddress(key).String(), CheckLabel: checkLabel(tally), Checking: screen == ScreenCheck, Stops: tally.Stops > 0,
		Steps: screen != ScreenTry, UndoURL: base + "/undo", VersionsURL: "/fragment" + base + "/versions", RedoURL: base + "/redo", CanUndo: undo, CanRedo: redo,
	}
}

type frameData struct {
	Address string
	Head    frameHead

	SettingsHref    string
	SettingsCurrent bool
	Find            string
	Hits            []hitGroup
	Found           int
	Groups          []navGroup

	Settings   []block
	SettingsID string
	Part       *partData
	Links      []linkGroup
	// BringIn is set for a Character that nothing is connected to, with the starting scenarios.
	BringIn []link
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
	Lacks    string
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
	// Focus is the id of the field that takes the focus on the screen of Href.
	Focus string
}

type partData struct {
	worldeditor.PartPage
	Actions []partAction
	Blocks  []block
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
		Head:            newFrameHead(v.Head, ScreenEdit),
		SettingsHref:    worldHref(ScreenEdit, v.Key),
		SettingsCurrent: v.Current.Kind == world.PartSettings,
		Find:            v.Find,
	}
	data.Head.HasParts = true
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
		data.Found += len(group.Hits)
	}
	for _, g := range v.Links {
		group := linkGroup{Title: g.Title}
		for _, l := range g.Links {
			group.Links = append(group.Links, link{Href: href(l.Ref), Name: l.Name, Note: l.Note})
		}
		data.Links = append(data.Links, group)
	}
	if v.Part != nil && v.Part.Ref.Kind == world.PartCharacter && len(v.Links) == 0 {
		for _, g := range v.Groups {
			if g.Kind != world.PartScenario {
				continue
			}
			for _, item := range g.Items {
				data.BringIn = append(data.BringIn, link{Href: href(item.Ref), Name: item.Name})
			}
		}
	}
	if v.Settings != nil {
		data.Settings = settingsBlocks(v.Key, *v.Settings, images)
		data.SettingsID = "world-settings-" + string(v.Key)
	}
	if v.Part != nil {
		data.Part = partView(v.Key, *v.Part, images, ScreenEdit)
	}
	return r.run("worlds", worldsData{Frame: &data})
}

// choiceOptions marks selected. A stored value that the engine does not know, from a file, is shown
// as it is, so that no other value looks chosen.
func choiceOptions[T ~string](values []T, selected T, label func(T) string) []views.ChoiceOption {
	out := make([]views.ChoiceOption, len(values))
	for i, value := range values {
		out[i] = views.ChoiceOption{Value: string(value), Label: label(value), Selected: value == selected}
	}
	if selected != "" && !slices.Contains(values, selected) {
		out = append(out, views.ChoiceOption{Value: string(selected), Label: string(selected) + " (unknown)", Selected: true})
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
			Current: item.Ref == current, Flagged: item.Flagged, Lacks: item.Lacks, Children: navItems(item.Children, current, href),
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
	add := func(id, label, path string) []partAction {
		return []partAction{{ID: id + "-" + k, Label: label, Class: "btn-cyan", Dialog: fragment + "/" + path}}
	}
	switch kind {
	case world.PartScenario:
		return add("world-scenario-new-open", "+ Starting scenario", "scenarios/new")
	case world.PartObjective:
		return add("objective-new-open", "+ Objective", "objectives/new?screen=edit")
	case world.PartTrigger:
		return append(add("world-event-new-open", "+ Event", "events/new"),
			add("world-nudge-new-open", "+ Nudge", "nudges/new")...)
	case world.PartRegion:
		return append(add("world-room-new-open", "+ Room", "rooms/new"), add("world-region-new-open", "+ Region", "regions/new")...)
	case world.PartCharacter:
		return add("character-new-open", "+ Character", "characters/new")
	case world.PartPersona:
		return add("world-persona-new-open", "+ World Persona", "personas/new")
	case world.PartLoreEntry:
		return add("world-lore-new-open", "+ Lore entry", "lore/new")
	case world.PartSettings, world.PartRoom:
	}
	return nil
}

func partView(key ident.WorldKey, page worldeditor.PartPage, images []views.PickableImage, screen WorldScreen) *partData {
	data := &partData{PartPage: page, Blocks: partBlocks(key, page, images, screen)}
	wk, pk := url.PathEscape(string(key)), url.PathEscape(page.Ref.Key)
	id := string(key) + "-" + page.Ref.Key
	fragment := "/fragment/worlds/" + wk
	remove := func(buttonID, path, confirm string) partAction {
		return partAction{ID: buttonID, Label: "Delete", Class: "btn-danger", Post: path, Confirm: confirm}
	}
	switch page.Ref.Kind {
	case world.PartScenario:
		data.Actions = []partAction{remove("world-scenario-delete-"+id, "/worlds/"+wk+"/scenarios/"+pk+"/delete", page.DeleteQuestion)}
	case world.PartObjective:
		data.Actions = []partAction{
			{ID: "world-lines-open-" + id, Label: "Story lines", Class: "btn-cyan", Href: linesHref(key, page.Ref.Key)},
			remove("world-objective-delete-"+id, "/worlds/"+wk+"/objectives/"+pk+"/delete", page.DeleteQuestion),
		}
	case world.PartTrigger:
		base := "/worlds/" + wk + "/events/" + pk
		if page.CanMoveUp || page.CanMoveDown {
			data.Actions = []partAction{
				{ID: "event-up-" + id, Label: "Move up", Class: "btn-cyan", Post: base + "/move", Move: "up", Off: !page.CanMoveUp},
				{ID: "event-down-" + id, Label: "Move down", Class: "btn-cyan", Post: base + "/move", Move: "down", Off: !page.CanMoveDown},
			}
		}
		data.Actions = append(data.Actions, remove("event-delete-"+id, base+"/delete", page.DeleteQuestion))
	case world.PartRegion, world.PartRoom:
		word := partPaths[page.Ref.Kind]
		show := partAction{ID: "world-map-show-" + id, Label: "Show on map", Class: "btn-cyan", Href: "#" + MapAddress(key, page.Ref).String()}
		if screen == ScreenMap {
			show.Label, show.Href = "Open its page", "#"+PartAddress(key, page.Ref).String()
		}
		data.Actions = []partAction{show, remove("world-"+partWords[page.Ref.Kind]+"-delete-"+id, "/worlds/"+wk+"/"+word+"/"+pk+"/delete", page.DeleteQuestion)}
	case world.PartCharacter:
		base := fragment + "/characters/" + pk
		data.Actions = []partAction{
			dialog("character-copy-open-"+id, "Copy to another World…", base+"/copy"),
			{ID: "character-delete-open-" + id, Label: "Delete", Class: "btn-danger", Dialog: base + "/delete"},
		}
	case world.PartPersona:
		base := fragment + "/personas/" + pk
		data.Actions = []partAction{
			dialog("world-persona-copy-open-"+id, "Copy…", base+"/copy"),
			remove("world-persona-delete-"+id, "/worlds/"+wk+"/personas/"+pk+"/delete", page.DeleteQuestion),
		}
	case world.PartLoreEntry:
		data.Actions = []partAction{remove("world-lore-delete-"+id, "/worlds/"+wk+"/lore/"+pk+"/delete", page.DeleteQuestion)}
	case world.PartSettings:
	}
	return data
}
