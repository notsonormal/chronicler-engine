package render

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file draws the screen "Story lines" and the dialog of a new Objective.

const (
	storyGapX = 16
	storyGapY = 36
	storyEdge = 16
)

// boxSize is the size of the boxes of one picture. A wide box also shows the Direction of its
// Objective and counts its Events and Nudges. A phone has no room for that.
type boxSize struct{ width, height int }

var (
	narrowBox = boxSize{168, 64}
	wideBox   = boxSize{264, 112}
)

type storyBoxData struct {
	Key        string
	At, Phone  storySpot
	Name       string
	Place      string
	Unfinished string
	Direction  string
	Holds      string
	Href       string
	Selected   bool
	NewURL     string
}

type storySpot struct{ Left, Top int }

type storyWireData struct {
	Path string
	Near bool
}

// storyShape is the size of the picture and the ways in it, for one size of its boxes.
type storyShape struct {
	Width, Height int
	Links         []storyWireData
}

type storyPictureData struct {
	Wide  bool
	Boxes []storyBoxData
	// Shape goes with wide boxes in a wide picture, and with Phone with the narrow ones.
	Shape, Phone storyShape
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

// shape places the boxes of one size and draws the ways between them.
func shape(v worldeditor.StoryLines, size boxSize) (storyShape, map[ident.ObjectiveKey]storySpot) {
	x := func(column int) int { return storyEdge + column*(size.width+storyGapX)/2 }
	y := func(row int) int { return storyEdge + row*(size.height+storyGapY) }
	out := storyShape{
		Width:  x(v.Columns) - storyGapX + storyEdge,
		Height: y(v.Rows) - storyGapY + storyEdge + storyGapY,
	}
	spots := make(map[ident.ObjectiveKey]storySpot, len(v.Boxes))
	for _, b := range v.Boxes {
		spots[b.Objective] = storySpot{x(b.Column), y(b.Row)}
	}
	bend := storyGapY * 3 / 4
	for _, l := range v.Links {
		from, to := spots[l.From], spots[l.To]
		x1, y1 := from.Left+size.width/2, from.Top+size.height
		x2, y2 := to.Left+size.width/2, to.Top-2
		path := fmt.Sprintf("M%d %dC%d %d %d %d %d %d", x1, y1, x1, y1+bend, x2, y2-bend, x2, y2)
		if l.Closing {
			// Back up along the left side of the boxes, where it crosses none of them.
			y1, y2, bow := from.Top+size.height/2, to.Top+size.height/2, min(from.Left, to.Left)-storyEdge+2
			path = fmt.Sprintf("M%d %dC%d %d %d %d %d %d", from.Left, y1, bow, y1, bow, y2, to.Left-2, y2)
		}
		out.Links = append(out.Links, storyWireData{
			Path: path,
			Near: string(l.From) == v.Current || string(l.To) == v.Current,
		})
	}
	return out, spots
}

// holds counts the Events and Nudges of a box in words.
func holds(events, nudges int) string {
	var parts []string
	if events > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", events, pluralWord(events, "Event", "Events")))
	}
	if nudges > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", nudges, pluralWord(nudges, "Nudge", "Nudges")))
	}
	return strings.Join(parts, ", ")
}

func storyPicture(v worldeditor.StoryLines) storyPictureData {
	size := narrowBox
	if v.Wide {
		size = wideBox
	}
	out := storyPictureData{Wide: v.Wide}
	var at, phone map[ident.ObjectiveKey]storySpot
	out.Shape, at = shape(v, size)
	out.Phone, phone = shape(v, narrowBox)
	for _, b := range v.Boxes {
		key := string(b.Objective)
		box := storyBoxData{
			Key: key, At: at[b.Objective], Phone: phone[b.Objective], Name: b.Name, Place: b.Place, Unfinished: b.Unfinished,
			Href: LinesAddress(v.Key, b.Objective).String(), Selected: key == v.Current,
		}
		if v.Wide {
			box.Direction, box.Holds = b.Direction, holds(b.Events, b.Nudges)
		}
		if box.Selected {
			box.NewURL = newObjectiveURL(string(v.Key), key) + "&where=" + worldeditor.SpotAfter
		}
		out.Boxes = append(out.Boxes, box)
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
	// The page of the Objective has the fields that the warnings are about.
	for _, warning := range o.Warnings {
		f.blocks = append(f.blocks, block{Warning: &warningBlock{Text: warning.Text}})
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
		Head:    newFrameHead(v.Key, v.Name, ScreenLines, v.CanUndo, v.CanRedo, v.Tally),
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
	ChoiceURL string
	Follows   []views.ChoiceOption
	// Screen is "edit" for the dialog of the Edit screen, which then opens the page of the Objective.
	Screen     string
	FormAction string
}

func (r *Renderer) NewObjectiveForm(v worldeditor.NewObjective, screen string) (string, error) {
	return r.run("new-objective-form", newObjectiveFormData{
		NewObjective: v, Screen: screen, FormAction: "/worlds/" + url.PathEscape(string(v.Key)) + "/objectives",
		ChoiceURL: newObjectiveURL(string(v.Key), ""), Follows: optionList(v.Choices, v.Reference),
	})
}
