package render

import (
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file makes the blocks of the page of an Event or a Nudge.

func eventBlocks(f *fieldSet, page worldeditor.PartPage, href func(world.PartKind) func(string) string) {
	e := page.Event
	if !e.LoreOnly {
		f.choice("kind", "Event or Nudge", "", []views.ChoiceOption{
			{Value: kindEvent, Label: world.TriggerEvent.String(), Selected: e.Kind == world.TriggerEvent},
			{Value: kindNudge, Label: world.TriggerNudge.String(), Selected: e.Kind == world.TriggerNudge},
		})
	}
	if e.LoreOnly {
		f.sentence("It brings in lore and says nothing itself.")
	} else {
		hint := "The player sees it at the head of the scene."
		if e.Kind == world.TriggerNudge {
			hint = "Only you see it."
		}
		f.name(hint, e.Name, e.KeyName)
		if e.Kind == world.TriggerNudge {
			f.text("text", "Nudge", "The narrator reads it and may use it.", e.Text, 4)
		} else {
			f.text("text", "Event", "The narrator reads it and writes it as a scene of its own.", e.Text, 6)
		}
	}
	f.choice("objective", "Current Objective", "It can come only while this Objective is current.",
		append([]views.ChoiceOption{{Label: "Any", Selected: e.Objective == ""}}, optionList(e.Objectives, e.Objective)...))
	f.ending(e)

	f.blocks = append(f.blocks, block{Heading: "Conditions"})
	timing := slices.Clone(e.Timing)
	if len(timing) > 0 {
		timing[0] = "Comes: " + timing[0]
	}
	// One paragraph, and the two buttons before the long count: a new Event then shows all three
	// conditions without scrolling.
	f.sentence(strings.Join(timing, " "))
	f.blocks = append(f.blocks, block{Hint: "The engine cannot see what the player did. To wait for that, let it end " +
		"an Objective, and let this come after."})
	f.place(e)
	f.meeting(e)
	f.number("after", "After Narrations", "Counted from the start of "+e.CountedFrom+". Leave empty for no count. "+
		"One Narration is one reply of the narrator, usually one for each thing the player does; "+
		"a written opening and the scene of an Event do not count.",
		"Narrations", e.After)

	repeats := e.Repeat
	if e.Kind == world.TriggerNudge {
		repeats = e.Every > 0
	}
	f.blocks = append(f.blocks, block{Check: &checkBlock{blockForm: f.form("repeat"), Name: "repeat", Label: "Repeat", On: repeats}})
	if e.Kind == world.TriggerNudge && repeats {
		f.number("every", "Every", "", "Narrations", e.Every)
	}
	f.blocks = append(f.blocks, block{Heading: "Brings in"})
	f.parts("add_lore", "remove_lore", "Lore entries", "", "+ Lore entry", e.Lore, e.OtherLore, href(world.PartLoreEntry))
	f.parts("add_character", "remove_character", "Characters", "", "+ Character",
		e.Loaded, e.OtherLoaded, href(world.PartCharacter))

	if e.Kind == world.TriggerEvent && !e.LoreOnly && len(e.Together) > 0 {
		f.sentence("After one Narration only one Event gets its scene: the one that stands first in the World. " +
			"Another waits, for as long as its conditions stay met. Their order: " + quoted(e.Together) + ".")
		if e.Blocker != "" {
			f.warnings([]worldeditor.Warning{{Text: "“" + e.Blocker + "” repeats and stands before this Event, so this one " +
				"waits for as long as the conditions of that one stay met."}})
		}
	}
}

// ending is the switch that makes the Event end its Objective. It stands high on the page, because
// an author who writes the last scene of an Objective looks for it there.
func (f *fieldSet) ending(e *worldeditor.EventFields) {
	switch {
	case e.Kind != world.TriggerEvent || e.LoreOnly:
	case e.CanEnd:
		f.blocks = append(f.blocks, block{Check: &checkBlock{
			blockForm: f.form("ends"), Name: "ends", Label: "Ends the Objective “" + e.EndsName + "”", On: e.Ends,
		}})
	default:
		f.sentence("To make it the ending of an Objective, choose its current Objective first.")
	}
}

// The values of the switch between an Event and a Nudge.
const (
	kindEvent = "event"
	kindNudge = "nudge"
)

// TriggerKindOf reads the switch between an Event and a Nudge, and 0 for a value that it does not post.
func TriggerKindOf(value string) world.TriggerKind {
	switch value {
	case kindEvent:
		return world.TriggerEvent
	case kindNudge:
		return world.TriggerNudge
	}
	return 0
}

func quoted(names []string) string {
	var out string
	for i, name := range names {
		if i > 0 {
			out += ", "
		}
		out += "“" + name + "”"
	}
	return out
}

func (f *fieldSet) sentence(text string) {
	f.blocks = append(f.blocks, block{Sentences: []string{text}})
}

// number is a field for a count, which is empty for 0.
func (f *fieldSet) number(name, label, hint, suffix string, value int) {
	field := &fieldBlock{blockForm: f.form(name), Name: name, Input: f.input(name), Label: label, Hint: hint, Number: true, Suffix: suffix}
	if value != 0 {
		field.Value = strconv.Itoa(value)
	}
	f.blocks = append(f.blocks, block{Field: field})
}

// place is the Room or the Region of the condition. Without one, a button offers the choice, and
// nothing is saved before a place is chosen.
func (f *fieldSet) place(e *worldeditor.EventFields) {
	choice := f.choiceOf("place", "Place", "", nil)
	choice.Prompt = "Choose a place"
	choice.Groups = placeGroups(e.Places, e.Place)
	if e.Place == "" {
		f.blocks = append(f.blocks, block{Offer: &offerBlock{ID: choice.ID + "-add", Label: "+ Place condition", Choice: &choice}})
		return
	}
	choice.Prompt = ""
	choice.Options = []views.ChoiceOption{{Value: "", Label: "No place condition"}}
	f.blocks = append(f.blocks, block{Choice: &choice})
}

// meeting is the condition on a Character: whether the player has met them, and who.
func (f *fieldSet) meeting(e *worldeditor.EventFields) {
	if e.OtherMeeting != "" {
		f.blocks = append(f.blocks, block{Chips: &chipsBlock{
			blockForm: f.form("meeting"), Input: f.input("meeting"), Label: "Meeting condition",
			Hint:  "This page cannot make this condition. It is kept until you remove it.",
			Items: []chip{{Name: e.OtherMeeting, Remove: removeVals("character", "")}},
		}})
		return
	}
	meets := f.choiceOf("meets", "The player", "", []views.ChoiceOption{
		{Value: worldeditor.MeetsBefore, Label: "has met before", Selected: e.Meets == worldeditor.MeetsBefore},
		{Value: worldeditor.MeetsNotYet, Label: "has not met yet", Selected: e.Meets == worldeditor.MeetsNotYet},
	})
	who := f.choiceOf("character", "Character", "", optionList(e.Characters, e.Character))
	who.Prompt = "Choose a Character"
	if e.Character == "" {
		offer := who
		offer.Label = "The player has met"
		if len(e.Characters) > 0 {
			f.blocks = append(f.blocks, block{Offer: &offerBlock{ID: who.ID + "-add", Label: "+ Meeting condition", Choice: &offer}})
		}
		return
	}
	who.Prompt = ""
	who.Options = slices.Concat([]views.ChoiceOption{{Value: "", Label: "No meeting condition"}}, who.Options)
	f.blocks = append(f.blocks, block{Row: []choiceBlock{meets, who}})
}

// placeGroups are the Regions and their Rooms, as the options of a place.
func placeGroups(places []worldeditor.PlaceGroup, selected string) []optionGroup {
	var out []optionGroup
	for _, group := range places {
		var options []worldeditor.Option
		if group.Region.Key != "" {
			options = append(options, group.Region)
		}
		out = append(out, optionGroup{Label: group.Name, Options: optionList(append(options, group.Rooms...), selected)})
	}
	return out
}
