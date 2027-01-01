package render

import (
	"fmt"
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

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
	Events     int
	Nudges     int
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

type objectiveFormData struct {
	views.ObjectiveForm
	SaveURL   string
	DeleteURL string
}

type storyEditorData struct {
	WorldKey  string
	WorldName string
	NewURL    string
	// OverviewAddress opens no Objective, and EditAddress the selected one in the Edit screen.
	OverviewAddress string
	EditAddress     string
	Lines           []views.StoryLine
	Picture         storyPictureData
	Starts          []views.StoryStart
	Form            *objectiveFormData
}

type newObjectiveFormData struct {
	Screen     string
	FormAction string
	WorldName  string
	Reference  string
	Spots      []views.ChoiceOption
}

func newObjectiveURL(worldKey, after string) string {
	path := "/fragment/worlds/" + url.PathEscape(worldKey) + "/objectives/new"
	if after == "" {
		return path
	}
	return path + "?objective=" + url.QueryEscape(after)
}

func objectiveAddress(worldKey, key string) string {
	return StoryAddress(ident.WorldKey(worldKey), ident.ObjectiveKey(key)).String()
}

func buildStoryPictureData(worldKey string, pic views.StoryPicture) storyPictureData {
	x := func(column int) int { return storyEdge + column*(storyBoxWidth+storyGapX)/2 }
	y := func(row int) int { return storyEdge + row*(storyBoxHeight+storyGapY) }
	out := storyPictureData{
		Width:  x(pic.Columns) - storyGapX + storyEdge,
		Height: y(pic.Rows) - storyGapY + storyEdge + storyGapY,
		Boxes:  make([]storyBoxData, 0, len(pic.Boxes)),
		Links:  make([]storyWireData, 0, len(pic.Links)),
	}
	spots := make(map[string]storyBoxData, len(pic.Boxes))
	for _, b := range pic.Boxes {
		box := storyBoxData{
			Key:        b.Key,
			Left:       x(b.Column),
			Top:        y(b.Row),
			Name:       b.Name,
			Place:      b.Place,
			Events:     b.Events,
			Nudges:     b.Nudges,
			Unfinished: b.Unfinished,
			Href:       objectiveAddress(worldKey, b.Key),
			Selected:   b.Selected,
		}
		if box.Selected {
			box.NewURL = newObjectiveURL(worldKey, b.Key) + "&where=" + views.SpotAfter
		}
		spots[b.Key] = box
		out.Boxes = append(out.Boxes, box)
	}
	bend := storyGapY * 3 / 4
	for _, l := range pic.Links {
		from, to := spots[l.From], spots[l.To]
		x1, y1 := from.Left+storyBoxWidth/2, from.Top+storyBoxHeight
		x2, y2 := to.Left+storyBoxWidth/2, to.Top-2
		out.Links = append(out.Links, storyWireData{
			Path: fmt.Sprintf("M%d %dC%d %d %d %d %d %d", x1, y1, x1, y1+bend, x2, y2-bend, x2, y2),
			Near: l.Near,
		})
	}
	return out
}

func buildStoryEditorData(v *views.StoryEditor) *storyEditorData {
	ed := &storyEditorData{
		OverviewAddress: objectiveAddress(v.WorldKey, ""),
		EditAddress:     PartAddress(ident.WorldKey(v.WorldKey), world.PartRef{Kind: world.PartObjective, Key: v.SelectedObjective}).String(),
		WorldKey:        v.WorldKey,
		WorldName:       v.WorldName,
		NewURL:          newObjectiveURL(v.WorldKey, v.SelectedObjective),
		Lines:           v.Lines,
		Picture:         buildStoryPictureData(v.WorldKey, v.Picture),
		Starts:          v.Starts,
	}
	if v.Form != nil {
		base := "/worlds/" + url.PathEscape(v.WorldKey) + "/objectives/" + url.PathEscape(v.Form.Key)
		ed.Form = &objectiveFormData{
			ObjectiveForm: *v.Form,
			SaveURL:       base,
			DeleteURL:     base + "/delete",
		}
	}
	return ed
}

// screen is "edit" for the dialog of the Edit screen, which then opens the page of the Objective.
func (r *Renderer) ObjectiveForm(v views.NewObjectiveForm, screen string) (string, error) {
	return r.run("new-objective-form", newObjectiveFormData{
		Screen:     screen,
		FormAction: "/worlds/" + url.PathEscape(v.WorldKey) + "/objectives",
		WorldName:  v.WorldName,
		Reference:  v.Reference,
		Spots:      v.Spots,
	})
}
