package render

import (
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// objectiveBlocks are the fields of the page of an Objective.
func objectiveBlocks(f *fieldSet, key ident.WorldKey, objective string, o *worldeditor.ObjectiveFields, href func(world.PartKind) func(string) string) {
	f.warnings(o.Warnings)
	f.text("name", "Name", "Only you see the name.", o.Name, 0)
	f.text("direction", "Direction", "What happens now, and who wants what. The narrator reads it on every Narration while the "+
		"Objective is current. The player never sees it. {{user}} stands for the name of the player.", o.Direction, 8)

	endings := f.choiceOf("done_by", "End condition", "", optionList(o.Endings, o.DoneBy))
	if o.Unended {
		endings.Prompt = "Choose how it ends"
		for i := range endings.Options {
			endings.Options[i].Selected = false
		}
	}
	f.blocks = append(f.blocks, block{Choice: &endings})
	if o.DoneBy == "" {
		f.text("done_when", "End condition: what has happened",
			"The Objective check reads the story after each Narration and ends the Objective when this has happened. "+
				"For example: “Marta has told the truth about the letter.”", o.DoneWhen, 3)
	}

	// What the player sees of the Objective stands with what ends it.
	if o.HasMap {
		choice := f.choiceOf("place", "Place",
			"The Room or Region where this happens. The player's map shows the way to it.",
			[]views.ChoiceOption{{Value: "", Label: "None", Selected: o.Place == ""}})
		choice.Groups = placeGroups(o.Places, o.Place)
		f.blocks = append(f.blocks, block{Choice: &choice})
	}
	if o.HasHidden {
		f.parts("add_shows", "remove_shows", "Shows hidden Rooms", "The map shows them from the start of this Objective.",
			"+ Hidden Room", o.Shows, o.OtherShows, href(world.PartRoom))
	}
	objectiveEvents(f, key, objective, o, href)
	f.blocks = append(f.blocks, block{Heading: "In the story"})
	try := TryAddress(key, world.PartRef{Kind: world.PartObjective, Key: objective})
	f.blocks = append(f.blocks, block{Events: &eventList{Items: []link{{
		Href: "#" + try.String(), Name: "Try it from here", Note: "Play the rules from this Objective, without the AI",
	}}}})
	objectiveNeeds(f, o, href(world.PartObjective))
	objectiveNeededBy(f, key, objective, o, href(world.PartObjective), "&screen=edit")

	f.parts("add_material", "remove_material", "Lore entries", "The narrator reads them while this Objective is current.",
		"+ Lore entry", o.Lore, o.OtherLore, href(world.PartLoreEntry))
}

// objectiveEvents are the Events and Nudges of an Objective, with the buttons that add one. The
// page of an Objective and the drawer of "Story lines" both show them.
func objectiveEvents(f *fieldSet, key ident.WorldKey, objective string, o *worldeditor.ObjectiveFields, href func(world.PartKind) func(string) string) {
	events := &eventList{Empty: "None yet. The narrator works from the Direction alone."}
	for _, e := range o.Events {
		note := e.Kind + " · " + e.When
		if e.Ends {
			note += " · ends this Objective"
		}
		events.Items = append(events.Items, link{Href: href(world.PartTrigger)(e.Key), Name: e.Name, Note: note})
	}
	fragment := "/fragment/worlds/" + url.PathEscape(string(key))
	query := "?objective=" + url.QueryEscape(objective)
	events.Actions = []partAction{
		dialog("objective-event-new-open-"+objective, "+ Event", fragment+"/events/new"+query),
		dialog("objective-nudge-new-open-"+objective, "+ Nudge", fragment+"/nudges/new"+query),
	}
	f.blocks = append(f.blocks, block{Heading: "Events and Nudges"}, block{Events: events})
	if len(o.Loose) > 0 {
		add := f.choiceOf("add_trigger", "Add an existing one", "Events and Nudges of no Objective.", optionList(o.Loose, ""))
		add.Prompt, add.Adds = "Choose an Event or a Nudge", true
		f.blocks = append(f.blocks, block{Choice: &add})
	}
}

func objectiveNeeds(f *fieldSet, o *worldeditor.ObjectiveFields, href func(string) string) {
	f.parts("add_need", "remove_need", "Needs", "The Objectives that must end before this one starts.", "+ Objective",
		o.Needs, o.OtherNeeds, href)
}

// objectiveNeededBy lists what waits for an Objective. The button after it opens what it adds on
// the screen that screen names, as a parameter of the dialog's address.
func objectiveNeededBy(f *fieldSet, key ident.WorldKey, objective string, o *worldeditor.ObjectiveFields, href func(string) string, screen string) {
	next := &eventList{Label: "Needed by"}
	if len(o.NeededBy) == 0 {
		next.Empty = "No Objective needs this one, so a story line ends here. The player can go on playing."
	}
	for _, other := range o.NeededBy {
		next.Items = append(next.Items, link{Href: href(other.Key), Name: other.Name})
	}
	next.Actions = []partAction{dialog("objective-next-open-"+objective, "+ Objective after this",
		newObjectiveURL(string(key), objective)+"&where="+worldeditor.SpotAfter+screen)}
	f.blocks = append(f.blocks, block{Events: next})
}
