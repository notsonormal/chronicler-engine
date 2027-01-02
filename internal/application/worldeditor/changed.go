package worldeditor

import (
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// EditedNote says what an edit changed besides what it names, and is empty when it changed nothing
// else. w is the World after the edit.
func EditedNote(w world.World, changes world.AlsoChanged) string {
	gone := ""
	for _, tr := range changes.Triggers {
		gone += " “" + tr.DisplayName() + "” is deleted, because it did nothing any more."
	}
	if changes.SystemPreset {
		gone += " System preset is now Mode default, because the chosen preset does not allow this Narrator Mode."
	}
	return strings.TrimSpace(switchedNote(changes.Switched) + endingNote(w, changes.Ending) + exitsNote(w, changes) + gone + NeedsNote(w, changes) + StartsNote(w, changes))
}

// endingNote says how an Objective ends now, because the switch stands on the page of the Event.
func endingNote(w world.World, ending *world.EndingChange) string {
	if ending == nil {
		return ""
	}
	o, _ := w.Objective(ending.Objective)
	note := " “" + o.DisplayName() + "” now ends when "
	switch {
	case ending.After == "" && o.DoneWhen == "":
		return " “" + o.DisplayName() + "” now has no ending."
	case ending.After == "":
		return note + "the AI judges it, and no longer when this Event happens."
	}
	note += "this Event happens"
	if i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == ending.Before }); i >= 0 {
		return note + ", and no longer when “" + w.Triggers[i].DisplayName() + "” happens."
	}
	if o.DoneWhen != "" {
		note += ", and no longer when the AI judges it"
	}
	return note + "."
}

func exitsNote(w world.World, changes world.AlsoChanged) string {
	note := ""
	if len(changes.NewExits) > 0 {
		note += " The way back, " + exitList(w, changes.NewExits) + ", is added."
	}
	if len(changes.GoneExits) > 0 {
		note += " The way back, " + exitList(w, changes.GoneExits) + ", is removed."
	}
	for _, e := range changes.OneWay {
		to, _ := w.Map.Room(e.To)
		note += " There is no way back: “" + to.Name + "” has another exit " + world.OppositeSide(e.Side) + "."
	}
	return note
}

// switchedNote says what an Event or a Nudge became, and what the author should now look at.
func switchedNote(before *world.Trigger) string {
	if before == nil {
		return ""
	}
	note := "“" + before.DisplayName() + "” is now "
	if before.Kind() == world.TriggerEvent {
		note += "a Nudge: a hint that the narrator may use. Read its text again, because it was written as a scene."
	} else {
		note += "an Event: a scene of its own. Read its text again, because it was written as a hint."
	}
	if before.Repeat || before.Every != nil {
		note += " It no longer repeats."
	}
	return note
}

func NeedsNote(w world.World, changes world.AlsoChanged) string {
	note := ""
	for _, key := range changes.Needs {
		o, _ := w.Objective(key)
		if len(o.Needs) == 0 {
			note += " “" + o.DisplayName() + "” now waits for nothing."
		} else {
			note += " “" + o.DisplayName() + "” now waits for " + QuotedNames(w, o.Needs) + "."
		}
	}
	return note
}

func StartsNote(w world.World, changes world.AlsoChanged) string {
	var note strings.Builder
	for _, sc := range w.Scenarios {
		if !slices.Contains(changes.Starts, sc.ID) {
			continue
		}
		var starts []ident.ObjectiveKey
		for _, o := range story.StartingObjectives(w.Objectives, sc.Objectives).Current(w.Objectives) {
			starts = append(starts, o.Key)
		}
		if len(starts) > 0 {
			note.WriteString(" The Scenario “" + sc.Name + "” now starts with " + QuotedNames(w, starts) + ".")
		}
	}
	return note.String()
}

func QuotedNames(w world.World, keys []ident.ObjectiveKey) string {
	names := make([]string, len(keys))
	for i, key := range keys {
		o, _ := w.Objective(key)
		names[i] = "“" + o.DisplayName() + "”"
	}
	return AndList(names)
}

// exitList names exits by their Rooms, as w holds them: "east of “Hall” and north of “Study”".
func exitList(w world.World, exits []world.Exit) string {
	names := make([]string, len(exits))
	for i, e := range exits {
		room, _ := w.Map.Room(e.Room)
		names[i] = e.Side + " of “" + room.Name + "”"
	}
	return AndList(names)
}

func AndList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// DeleteQuestion asks before the delete of a part, and names what else the delete changes. before
// is the World that has the part, and changes what the delete of it would change.
func DeleteQuestion(before world.World, noun, name string, changes world.AlsoChanged) string {
	return "Delete the " + noun + " “" + name + "”?" + deletedAlso(before, changes, true)
}

func DeletedPartNote(before world.World, name string, changes world.AlsoChanged) string {
	return "“" + name + "” is deleted." + deletedAlso(before, changes, false)
}

func deletedAlso(before world.World, changes world.AlsoChanged, future bool) string {
	var note strings.Builder
	say := func(now, later string) {
		if future {
			now = later
		}
		note.WriteString(" " + now)
	}
	for _, tr := range changes.Triggers {
		quoted := "“" + tr.DisplayName() + "”"
		say(quoted+" is deleted too, because it did nothing any more.", quoted+" is deleted too, because it then does nothing.")
	}
	gone := exitList(before, changes.GoneExits)
	if len(changes.GoneExits) == 1 {
		say("The exit "+gone+" is removed.", "The exit "+gone+" is removed.")
	} else if len(changes.GoneExits) > 1 {
		say("The exits "+gone+" are removed.", "The exits "+gone+" are removed.")
	}
	for _, t := range before.Triggers {
		if slices.Contains(changes.Stranded, t.Key) {
			quoted := "“" + t.DisplayName() + "”"
			say(quoted+" now names a place that is gone, and never fires.",
				quoted+" then names a place that is gone, and never fires.")
		}
	}
	var names []string
	for _, r := range before.Map.Regions {
		if slices.Contains(changes.Regions, r.ID) {
			names = append(names, "the travel directions of the Region “"+r.Name+"”")
		}
	}
	for _, s := range before.Scenarios {
		if slices.Contains(changes.Scenarios, s.ID) {
			names = append(names, "the starting scenario “"+s.Name+"”")
		}
	}
	for _, o := range before.Objectives {
		if slices.Contains(changes.Objectives, o.Key) {
			names = append(names, "the Objective “"+o.DisplayName()+"”")
		}
	}
	for _, t := range before.Triggers {
		if slices.Contains(changes.Loads, t.Key) {
			names = append(names, "the "+t.Kind().String()+" “"+t.DisplayName()+"”")
		}
	}
	if len(names) > 0 {
		list := AndList(names)
		list = strings.ToUpper(list[:1]) + list[1:]
		one := len(names) == 1
		verb, later := " no longer name it.", " will no longer name it."
		if one {
			verb = " no longer names it."
		}
		say(list+verb, list+later)
	}
	if changes.DefaultScenario {
		say("The World has no chosen default starting scenario any more.",
			"The World then has no chosen default starting scenario.")
	}
	return note.String()
}

// AddedNote says that an Objective is added and what else changed. w is the World after the edit.
func AddedNote(w world.World, key ident.ObjectiveKey, changes world.AlsoChanged) string {
	note := QuotedNames(w, []ident.ObjectiveKey{key}) + " is added."
	switch len(changes.Needs) {
	case 0:
	case 1:
		note += " " + QuotedNames(w, changes.Needs) + " now waits for it."
	default:
		note += " " + QuotedNames(w, changes.Needs) + " now wait for it."
	}
	return note + StartsNote(w, changes)
}

// DeletedObjectiveNote says what went with an Objective. w is the World after the delete.
func DeletedObjectiveNote(w world.World, gone world.Objective, changes world.AlsoChanged) string {
	note := "“" + gone.DisplayName() + "” is deleted."
	if n := len(changes.Triggers); n > 0 {
		names := make([]string, n)
		for i, t := range changes.Triggers {
			names[i] = "“" + t.DisplayName() + "”"
		}
		verb := "are "
		if n == 1 {
			verb = "is "
		}
		note = "“" + gone.DisplayName() + "” is deleted, and so " + verb + AndList(names) + "."
	}
	return note + NeedsNote(w, changes) + StartsNote(w, changes)
}
