package render

import (
	"fmt"
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file draws the screen "Story lines" and the dialog of a new Objective.

const (
	storyBoxWidth  = 168
	storyBoxHeight = 64
	storyGapX      = 16
	storyGapY      = 36
	storyEdge      = 16
)

type storyBoxData struct {
	Key        string
	Left       int
	Top        int
	Name       string
	Place      string
	Unfinished string
	Href       string
	Selected   bool
	NewURL     string
}

type storyWireData struct {
	Path string
	Near bool
}

type storyPictureData struct {
	Width  int
	Height int
	Boxes  []storyBoxData
	Links  []storyWireData
}

type storyStartData struct {
	Scenario   string
	Objectives []link
}

type storyDrawer struct {
	ID       string
	Name     string
	PageHref string
	Close    string
	Blocks   []block
}

type storyLinesData struct {
	Address string
	Head    frameHead
	Key     string
	Picture storyPictureData
	// Drawer is the selected Objective. Without one, the side of the screen says what the picture is.
	Drawer *storyDrawer
	NewURL string
	Starts []storyStartData
}

func newObjectiveURL(worldKey, after string) string {
	path := "/fragment/worlds/" + url.PathEscape(worldKey) + "/objectives/new"
	if after == "" {
		return path
	}
	return path + "?objective=" + url.QueryEscape(after)
}

func linesHref(key ident.WorldKey, objective string) string {
	return "#" + LinesAddress(key, ident.ObjectiveKey(objective)).String()
}

func storyPicture(v worldeditor.StoryLines) storyPictureData {
	x := func(column int) int { return storyEdge + column*(storyBoxWidth+storyGapX)/2 }
	y := func(row int) int { return storyEdge + row*(storyBoxHeight+storyGapY) }
	out := storyPictureData{
		Width:  x(v.Columns) - storyGapX + storyEdge,
		Height: y(v.Rows) - storyGapY + storyEdge + storyGapY,
	}
	spots := make(map[string]storyBoxData, len(v.Boxes))
	for _, b := range v.Boxes {
		key := string(b.Objective)
		box := storyBoxData{
			Key: key, Left: x(b.Column), Top: y(b.Row), Name: b.Name, Place: b.Place, Unfinished: b.Unfinished,
			Href: LinesAddress(v.Key, b.Objective).String(), Selected: key == v.Current,
		}
		if box.Selected {
			box.NewURL = newObjectiveURL(string(v.Key), key) + "&where=" + worldeditor.SpotAfter
		}
		spots[key] = box
		out.Boxes = append(out.Boxes, box)
	}
	bend := storyGapY * 3 / 4
	for _, l := range v.Links {
		from, to := spots[string(l.From)], spots[string(l.To)]
		x1, y1 := from.Left+storyBoxWidth/2, from.Top+storyBoxHeight
		x2, y2 := to.Left+storyBoxWidth/2, to.Top-2
		out.Links = append(out.Links, storyWireData{
			Path: fmt.Sprintf("M%d %dC%d %d %d %d %d %d", x1, y1, x1, y1+bend, x2, y2-bend, x2, y2),
			Near: from.Selected || to.Selected,
		})
	}
	return out
}

// newStoryDrawer holds the part of the page of an Objective that says where it stands in the story.
func newStoryDrawer(v worldeditor.StoryLines) *storyDrawer {
	o, key, objective := v.Fields, v.Key, v.Current
	f := &fieldSet{
		part:    string(key) + "-" + objective,
		saveURL: "/worlds/" + url.PathEscape(string(key)) + "/" + partPaths[world.PartObjective] + "/" + url.PathEscape(objective),
		slot:    partWords[world.PartObjective],
	}
	href := func(kind world.PartKind) func(string) string {
		return func(part string) string {
			if kind == world.PartObjective {
				return linesHref(key, part)
			}
			return "#" + PartAddress(key, world.PartRef{Kind: kind, Key: part}).String()
		}
	}
	f.text("name", "Name", "Only you see the name.", o.Name, 0)
	// The drawer shows the Direction to read. The page of the Objective edits it.
	f.blocks = append(f.blocks, block{Excerpt: &excerptBlock{Label: "Direction", Text: o.Direction}})
	objectiveNeeds(f, o, href(world.PartObjective))
	objectiveNeededBy(f, key, objective, o, href(world.PartObjective), "")
	objectiveEvents(f, key, objective, o, href)
	return &storyDrawer{
		ID: objective, Name: o.Name, Blocks: f.blocks,
		PageHref: "#" + PartAddress(key, world.PartRef{Kind: world.PartObjective, Key: objective}).String(),
		Close:    linesHref(key, ""),
	}
}

// StoryLines draws the screen "Story lines" of one World under the head of the editor.
func (r *Renderer) StoryLines(v worldeditor.StoryLines) (string, error) {
	data := &storyLinesData{
		Address: LinesAddress(v.Key, ident.ObjectiveKey(v.Current)).String(),
		Head:    newFrameHead(v.Key, v.Name, ScreenLines, v.CanUndo, v.CanRedo),
		Key:     string(v.Key),
		Picture: storyPicture(v),
		NewURL:  newObjectiveURL(string(v.Key), "") + "?where=" + worldeditor.SpotStart,
	}
	if v.Fields != nil {
		data.Drawer = newStoryDrawer(v)
	}
	for _, s := range v.Starts {
		start := storyStartData{Scenario: s.Scenario}
		for _, o := range s.Objectives {
			start.Objectives = append(start.Objectives, link{Href: linesHref(v.Key, o.Key), Name: o.Name})
		}
		data.Starts = append(data.Starts, start)
	}
	return r.run("worlds", worldsData{Lines: data})
}

type newObjectiveFormData struct {
	worldeditor.NewObjective
	// Screen is "edit" for the dialog of the Edit screen, which then opens the page of the Objective.
	Screen     string
	FormAction string
}

func (r *Renderer) NewObjectiveForm(v worldeditor.NewObjective, screen string) (string, error) {
	return r.run("new-objective-form", newObjectiveFormData{
		NewObjective: v, Screen: screen, FormAction: "/worlds/" + url.PathEscape(string(v.Key)) + "/objectives",
	})
}
