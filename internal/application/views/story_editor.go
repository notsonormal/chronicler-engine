package views

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/storylines"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// StoryEditor is the screen that edits the Objectives of one World.
type StoryEditor struct {
	WorldKey       string
	WorldName      string
	WorldSelection string
	StorySelection string
	NewURL         string
	UndoURL        string
	CanUndo        bool
	Lines          []StoryLine
	Picture        StoryPicture
	Starts         []StoryStart
	Form           *ObjectiveForm
}

type StoryLink struct {
	Name      string
	Selection string
}

type StoryLine struct {
	// Title is empty when the World has one story line.
	Title string
	Steps []StoryStep
}

type StoryStep struct {
	Objective *StoryObjective
	Heading   string
	Branches  []StoryBranch
}

type StoryBranch struct {
	Steps []StoryStep
	Long  bool
}

type StoryObjective struct {
	Key        string
	Name       string
	Facts      string
	Unfinished string
	Selection  string
	Selected   bool
	// FindText is what the find box searches, in lower case.
	FindText string
}

type StoryPicture struct {
	Width, Height int
	Boxes         []StoryBox
	Links         []StoryWire
}

type StoryBox struct {
	Key        string
	Left, Top  int
	Name       string
	Place      string
	Events     int
	Nudges     int
	Unfinished string
	Selection  string
	Selected   bool
	// NewURL opens the New Objective dialog. Only the selected box has it.
	NewURL string
}

type StoryWire struct {
	Path string
	Near bool
}

type StoryStart struct {
	Scenario   string
	Objectives []StoryLink
}

type ObjectiveForm struct {
	Key             string
	Name            string
	SaveURL         string
	DeleteURL       string
	Direction       string
	Endings         []ChoiceOption
	EndsByStory     bool
	DoneWhen        string
	HasMap          bool
	Places          []PlaceOptionGroup
	NoPlace         bool
	Needs           []ChoiceOption
	NeedOptions     []ChoiceOption
	WaitedForBy     []StoryLink
	Material        []ChoiceOption
	MaterialOptions []ChoiceOption
	Triggers        []StoryTrigger
	// TriggersSelection opens the World's Triggers in the tree.
	TriggersSelection string
}

type PlaceOptionGroup struct {
	Label   string
	Options []ChoiceOption
}

type StoryTrigger struct {
	Key  ident.TriggerKey
	Name string
	Kind string
	When string
	Ends bool
	// Text is what the narrator reads.
	Text string
}

// NewObjectiveForm is the dialog that names a new Objective and puts it into the story.
type NewObjectiveForm struct {
	FormAction string
	WorldName  string
	// Reference is the Objective that the new one goes after or beside.
	Reference string
	Spots     []ChoiceOption
}

// The values of a new Objective's place in the story.
const (
	SpotAfter  = "after"
	SpotBeside = "beside"
	SpotStart  = "start"
)

const (
	storyBoxWidth  = 168
	storyBoxHeight = 64
	storyGapX      = 16
	storyGapY      = 36
	storyEdge      = 16
)

func objectiveSelection(worldKey ident.WorldKey, key ident.ObjectiveKey) string {
	return (WorldsSelection{Kind: SelectObjective, WorldKey: worldKey, Objective: key}).Encode()
}

func newObjectiveURL(worldKey ident.WorldKey, after ident.ObjectiveKey) string {
	path := "/fragment/worlds/" + encodeSelSegment(string(worldKey)) + "/objectives/new"
	if after == "" {
		return path
	}
	return path + "?objective=" + encodeSelSegment(string(after))
}

func buildStoryEditor(entry preparedWorld, selected ident.ObjectiveKey) *StoryEditor {
	w := entry.world
	editor := &StoryEditor{
		WorldKey:       string(w.Key),
		WorldName:      w.Name,
		WorldSelection: (WorldsSelection{Kind: SelectWorld, WorldKey: w.Key}).Encode(),
		StorySelection: (WorldsSelection{Kind: SelectStory, WorldKey: w.Key}).Encode(),
		NewURL:         newObjectiveURL(w.Key, selected),
		UndoURL:        "/worlds/" + encodeSelSegment(string(w.Key)) + "/undo",
		Lines:          storyLines(w, selected),
		Picture:        storyPicture(w, selected),
	}
	if o, ok := w.Objective(selected); ok {
		editor.Form = objectiveForm(entry, o)
	}
	for _, sc := range w.Scenarios {
		start := StoryStart{Scenario: sc.Name}
		for _, o := range startingObjectives(w, sc) {
			start.Objectives = append(start.Objectives, StoryLink{Name: o.DisplayName(), Selection: objectiveSelection(w.Key, o.Key)})
		}
		editor.Starts = append(editor.Starts, start)
	}
	return editor
}

func startingObjectives(w world.World, sc world.Scenario) []world.Objective {
	return story.StartingObjectives(w.Objectives, sc.Objectives).Current(w.Objectives)
}

func storyLines(w world.World, selected ident.ObjectiveKey) []StoryLine {
	lines := storylines.Lines(w.Objectives)
	unneeded := storylines.Unneeded(w.Objectives)
	var steps func(in []storylines.Step, first bool) []StoryStep
	steps = func(in []storylines.Step, first bool) []StoryStep {
		out := make([]StoryStep, len(in))
		for i, step := range in {
			if step.Fork == nil {
				o, _ := w.Objective(step.Objective)
				out[i].Objective = storyObjective(w, o, o.Key == selected, unneeded[o.Key])
				if len(step.After) > 0 {
					out[i].Heading = "Once " + quotedNames(w, step.After) + " are over"
				}
				continue
			}
			out[i].Heading = "Then, in any order"
			if first && i == 0 {
				out[i].Heading = "These wait for nothing"
			}
			for _, branch := range step.Fork {
				out[i].Branches = append(out[i].Branches, StoryBranch{Steps: steps(branch, false), Long: len(branch) > 1})
			}
		}
		return out
	}
	var out, single []StoryLine
	for _, line := range lines {
		one := StoryLine{Steps: steps(line.Steps, true)}
		if line.Single {
			single = append(single, one)
			continue
		}
		if len(lines) > 1 {
			first, _ := w.Objective(line.First)
			last, _ := w.Objective(line.Last)
			one.Title = first.DisplayName() + " to " + last.DisplayName()
		}
		out = append(out, one)
	}
	if len(single) > 0 {
		alone := StoryLine{}
		if len(out) > 0 {
			alone.Title = "On their own"
			if len(single) == 1 {
				alone.Title = "On its own"
			}
		}
		for _, line := range single {
			alone.Steps = append(alone.Steps, line.Steps...)
		}
		out = append(out, alone)
	}
	return out
}

func storyObjective(w world.World, o world.Objective, selected, unneeded bool) *StoryObjective {
	var facts []string
	if place := w.PlaceName(o.Place); place != "" {
		facts = append(facts, place)
	}
	events, nudges := countTriggers(w, o.Key)
	if events > 0 {
		facts = append(facts, pluralCount(events, "Event", "Events"))
	}
	if nudges > 0 {
		facts = append(facts, pluralCount(nudges, "Nudge", "Nudges"))
	}
	if unneeded {
		facts = append(facts, "nothing waits for it")
	}
	find := []string{o.DisplayName(), o.Direction, w.PlaceName(o.Place)}
	if endingTrigger(w, o) == "" {
		find = append(find, o.DoneWhen)
	}
	for _, tr := range w.Triggers {
		if tr.Objective == o.Key {
			find = append(find, triggerName(tr), triggerText(tr), w.PlaceName(string(tr.RoomID)), w.PlaceName(string(tr.RegionID)))
		}
	}
	for _, key := range o.Material {
		if lore, ok := w.Lorebook.Entry(key); ok {
			find = append(find, lore.Name, lore.Text)
		}
	}
	return &StoryObjective{
		Key: string(o.Key), Name: o.DisplayName(), Facts: strings.Join(facts, " · "), Unfinished: unfinished(w, o),
		Selection: objectiveSelection(w.Key, o.Key), Selected: selected,
		FindText: strings.ToLower(strings.Join(find, "\n")),
	}
}

// unfinished says what an Objective still lacks before a Game can play it.
func unfinished(w world.World, o world.Objective) string {
	noEnding := o.DoneWhen == "" && endingTrigger(w, o) == ""
	switch {
	case o.Direction == "" && noEnding:
		return "needs its text and its ending"
	case o.Direction == "":
		return "needs its text"
	case noEnding:
		return "needs its ending"
	default:
		return ""
	}
}

// endingTrigger is the Trigger that ends o, or "" when the World does not have it.
func endingTrigger(w world.World, o world.Objective) ident.TriggerKey {
	if slices.ContainsFunc(w.Triggers, func(tr world.Trigger) bool { return tr.Key == o.DoneBy }) {
		return o.DoneBy
	}
	return ""
}

func countTriggers(w world.World, key ident.ObjectiveKey) (events, nudges int) {
	for _, tr := range w.Triggers {
		switch {
		case tr.Objective != key:
		case tr.Nudge != "":
			nudges++
		default:
			events++
		}
	}
	return events, nudges
}

func storyPicture(w world.World, selected ident.ObjectiveKey) StoryPicture {
	drawn := storylines.Draw(w.Objectives)
	x := func(column int) int { return storyEdge + column*(storyBoxWidth+storyGapX)/2 }
	y := func(row int) int { return storyEdge + row*(storyBoxHeight+storyGapY) }
	p := StoryPicture{
		Width:  x(drawn.Columns) - storyGapX + storyEdge,
		Height: y(drawn.Rows) - storyGapY + storyEdge + storyGapY,
	}
	spots := map[ident.ObjectiveKey]StoryBox{}
	for _, box := range drawn.Boxes {
		o, _ := w.Objective(box.Objective)
		events, nudges := countTriggers(w, o.Key)
		out := StoryBox{
			Key: string(o.Key), Left: x(box.Column), Top: y(box.Row),
			Name: o.DisplayName(), Place: w.PlaceName(o.Place), Events: events, Nudges: nudges, Unfinished: unfinished(w, o),
			Selection: objectiveSelection(w.Key, o.Key), Selected: o.Key == selected,
		}
		if out.Selected {
			out.NewURL = newObjectiveURL(w.Key, o.Key) + "&where=" + SpotAfter
		}
		spots[o.Key] = out
		p.Boxes = append(p.Boxes, out)
	}
	for _, link := range drawn.Links {
		from, to := spots[link.From], spots[link.To]
		x1, y1 := from.Left+storyBoxWidth/2, from.Top+storyBoxHeight
		x2, y2 := to.Left+storyBoxWidth/2, to.Top-2
		bend := storyGapY * 3 / 4
		p.Links = append(p.Links, StoryWire{
			Path: fmt.Sprintf("M%d %dC%d %d %d %d %d %d", x1, y1, x1, y1+bend, x2, y2-bend, x2, y2),
			Near: from.Selected || to.Selected,
		})
	}
	return p
}

func objectiveForm(entry preparedWorld, o world.Objective) *ObjectiveForm {
	w := entry.world
	base := "/worlds/" + encodeSelSegment(string(w.Key)) + "/objectives/" + encodeSelSegment(string(o.Key))
	doneBy := endingTrigger(w, o)
	form := &ObjectiveForm{
		Key: string(o.Key), Name: o.DisplayName(), SaveURL: base, DeleteURL: base + "/delete",
		Direction: o.Direction, EndsByStory: doneBy == "", DoneWhen: o.DoneWhen,
		HasMap: len(w.Map.Rooms()) > 0, NoPlace: o.Place == "",
		TriggersSelection: groupSelectionsFor(w.Key).Triggers,
	}
	form.Endings = []ChoiceOption{{Label: "When something has happened", Selected: doneBy == ""}}
	for _, tr := range w.Triggers {
		if tr.Nudge != "" || (tr.Objective != o.Key && tr.Key != o.DoneBy) {
			continue
		}
		form.Endings = append(form.Endings, ChoiceOption{
			Value: string(tr.Key), Label: "With the Event “" + triggerName(tr) + "”", Selected: tr.Key == o.DoneBy,
		})
	}
	for _, region := range w.Map.Regions {
		group := PlaceOptionGroup{Label: region.Name}
		group.Options = append(group.Options, ChoiceOption{
			Value: string(region.ID), Label: "Anywhere in " + region.Name, Selected: o.Place == string(region.ID),
		})
		for _, room := range region.Rooms {
			group.Options = append(group.Options, ChoiceOption{Value: string(room.ID), Label: room.Name, Selected: o.Place == string(room.ID)})
		}
		form.Places = append(form.Places, group)
	}
	for _, other := range w.Objectives {
		choice := ChoiceOption{Value: string(other.Key), Label: other.DisplayName()}
		switch {
		case slices.Contains(o.Needs, other.Key):
			form.Needs = append(form.Needs, choice)
		case other.Key != o.Key && !world.ObjectiveNeeds(w.Objectives, other.Key)[o.Key]:
			form.NeedOptions = append(form.NeedOptions, choice)
		}
		if slices.Contains(other.Needs, o.Key) {
			form.WaitedForBy = append(form.WaitedForBy, StoryLink{Name: other.DisplayName(), Selection: objectiveSelection(w.Key, other.Key)})
		}
	}
	for _, lore := range w.Lorebook.Entries {
		choice := ChoiceOption{Value: string(lore.Key), Label: lore.Name}
		if choice.Label == "" {
			choice.Label = world.KeyWords(string(lore.Key))
		}
		if slices.Contains(o.Material, lore.Key) {
			form.Material = append(form.Material, choice)
		} else {
			form.MaterialOptions = append(form.MaterialOptions, choice)
		}
	}
	for _, tr := range w.Triggers {
		if tr.Objective != o.Key {
			continue
		}
		kind := "Event"
		if tr.Nudge != "" {
			kind = "Nudge"
		}
		form.Triggers = append(form.Triggers, StoryTrigger{
			Key: tr.Key, Name: triggerName(tr), Kind: kind, When: triggerWhen(entry, tr), Ends: tr.Key == o.DoneBy, Text: triggerText(tr),
		})
	}
	return form
}

func triggerName(tr world.Trigger) string {
	if tr.Narration != nil && tr.Narration.Name != "" {
		return tr.Narration.Name
	}
	return world.KeyWords(string(tr.Key))
}

func triggerText(tr world.Trigger) string {
	if tr.Nudge != "" || tr.Narration == nil {
		return tr.Nudge
	}
	return tr.Narration.Direction
}

// triggerWhen says when a Trigger of a current Objective comes.
func triggerWhen(entry preparedWorld, tr world.Trigger) string {
	var parts []string
	if tr.After != nil && *tr.After > 0 {
		parts = append(parts, "after "+pluralCount(*tr.After, "Narration", "Narrations"))
	}
	if place := entry.world.PlaceName(string(tr.RoomID) + string(tr.RegionID)); place != "" {
		parts = append(parts, "in "+place)
	}
	if sentence := buildTriggerSentence(entry, tr); sentence.Condition != nil {
		parts = append(parts, "when the player has met "+sentence.Condition.CharacterLabel+" "+sentence.Condition.ComparisonText)
	}
	if len(parts) == 0 {
		parts = append(parts, "at once")
	}
	if tr.Every != nil && *tr.Every > 0 {
		parts = append(parts, "then every "+pluralCount(*tr.Every, "Narration", "Narrations"))
	}
	text := strings.Join(parts, ", ")
	return strings.ToUpper(text[:1]) + text[1:]
}

// BuildNewObjectiveForm offers the places next to reference, or next to the end of the story when
// reference is no Objective of the World. It selects only spot, because each place changes what waits.
func BuildNewObjectiveForm(w world.World, reference ident.ObjectiveKey, spot string) NewObjectiveForm {
	form := NewObjectiveForm{
		FormAction: "/worlds/" + encodeSelSegment(string(w.Key)) + "/objectives",
		WorldName:  w.Name,
	}
	start := ChoiceOption{Value: SpotStart, Label: "Open from the start", Description: "It waits for nothing."}
	o, ok := w.Objective(reference)
	if !ok {
		lines := storylines.Lines(w.Objectives)
		if len(lines) == 0 {
			start.Selected = true
			form.Spots = []ChoiceOption{start}
			return form
		}
		o, _ = w.Objective(lines[0].Last)
	}
	form.Reference = string(o.Key)
	var next []ident.ObjectiveKey
	for _, other := range w.Objectives {
		if slices.Contains(other.Needs, o.Key) {
			next = append(next, other.Key)
		}
	}
	after := "It opens when “" + o.DisplayName() + "” is over."
	if len(next) > 0 {
		after += " " + quotedNames(w, next) + verb(len(next), " then waits for it.", " then wait for it.")
	}
	form.Spots = []ChoiceOption{
		{Value: SpotAfter, Label: "After “" + o.DisplayName() + "”", Description: after, Selected: spot == SpotAfter},
		{Value: SpotBeside, Label: "Alongside “" + o.DisplayName() + "”", Description: "Both open at the same time. Nothing waits for the new one."},
		start,
	}
	return form
}

// AddedNote, EditedNote and DeletedNote say what an edit of the story also changed. w is the World
// after the edit.
func AddedNote(w world.World, key ident.ObjectiveKey, changes world.StoryChanges) string {
	note := quotedNames(w, []ident.ObjectiveKey{key}) + " is added."
	if len(changes.Needs) > 0 {
		note += " " + quotedNames(w, changes.Needs) + verb(len(changes.Needs), " now waits for it.", " now wait for it.")
	}
	return note + startsNote(w, changes)
}

func EditedNote(w world.World, changes world.StoryChanges) string {
	return strings.TrimSpace(needsNote(w, changes) + startsNote(w, changes))
}

// UndoneNote says which Objectives an Undo changed.
func UndoneNote(edited, restored world.World) string {
	var back, gone, changed []string
	for _, o := range restored.Objectives {
		name := "“" + o.DisplayName() + "”"
		if was, ok := edited.Objective(o.Key); !ok {
			back = append(back, name)
		} else if !reflect.DeepEqual(was, o) {
			changed = append(changed, name)
		}
	}
	for _, o := range edited.Objectives {
		if _, ok := restored.Objective(o.Key); !ok {
			gone = append(gone, "“"+o.DisplayName()+"”")
		}
	}
	switch {
	case len(back) > 0:
		return "Undone: " + andList(back) + verb(len(back), " is back.", " are back.")
	case len(gone) > 0:
		return "Undone: " + andList(gone) + verb(len(gone), " is gone again.", " are gone again.")
	case len(changed) > 0:
		return "Undone: " + andList(changed) + verb(len(changed), " is as it was.", " are as they were.")
	default:
		return "Undone: the last change outside the Objectives."
	}
}

func DeletedNote(w world.World, gone world.Objective, changes world.StoryChanges) string {
	note := "“" + gone.DisplayName() + "” is deleted."
	if n := len(changes.Triggers); n > 0 {
		names := make([]string, n)
		for i, tr := range changes.Triggers {
			names[i] = "“" + triggerName(tr) + "”"
		}
		note = "“" + gone.DisplayName() + "” is deleted, and so " + verb(n, "is ", "are ") + andList(names) + "."
	}
	return note + needsNote(w, changes) + startsNote(w, changes)
}

func needsNote(w world.World, changes world.StoryChanges) string {
	note := ""
	for _, key := range changes.Needs {
		o, _ := w.Objective(key)
		if len(o.Needs) == 0 {
			note += " “" + o.DisplayName() + "” now waits for nothing."
		} else {
			note += " “" + o.DisplayName() + "” now waits for " + quotedNames(w, o.Needs) + "."
		}
	}
	return note
}

func startsNote(w world.World, changes world.StoryChanges) string {
	var note strings.Builder
	for _, sc := range w.Scenarios {
		if !slices.Contains(changes.Scenarios, sc.ID) {
			continue
		}
		var starts []ident.ObjectiveKey
		for _, o := range startingObjectives(w, sc) {
			starts = append(starts, o.Key)
		}
		if len(starts) > 0 {
			note.WriteString(" The Scenario “" + sc.Name + "” now starts with " + quotedNames(w, starts) + ".")
		}
	}
	return note.String()
}

func verb(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func quotedNames(w world.World, keys []ident.ObjectiveKey) string {
	names := make([]string, len(keys))
	for i, key := range keys {
		o, _ := w.Objective(key)
		names[i] = "“" + o.DisplayName() + "”"
	}
	return andList(names)
}

func andList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
