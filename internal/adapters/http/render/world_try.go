package render

import (
	"encoding/json"
	"net/url"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TryAddress is the screen "Try it". A starting scenario or an Objective as part is where it starts.
func TryAddress(key ident.WorldKey, start world.PartRef) WorldAddress {
	address := WorldAddress{Screen: ScreenTry, World: key}
	if start.Kind == world.PartScenario || start.Kind == world.PartObjective {
		address.Part = []string{partWords[start.Kind], start.Key}
	}
	return address
}

type worldTryData struct {
	Address string
	Head    frameHead
	Body    tryBody
}

type tryChoice struct {
	Value, Label string
	Selected     bool
}

type tryChoiceGroup struct {
	Label   string
	Choices []tryChoice
}

type tryHappened struct {
	worldeditor.TryHappened
	Href, Kind string
}

type tryTurn struct {
	Text    string
	MovedTo *link
	Cards   []tryHappened
	Ended   []link
	Started []link
	Loaded  []link
	Stuck   bool
}

type tryWaiting struct {
	tryHappened
	Ready   bool
	Reasons []worldeditor.TryReason
}

// tryStart is the part that the address of a run names: its start, when one was asked.
func tryStart(way worldeditor.TryWay) world.PartRef {
	switch {
	case way.Objective != "":
		return world.PartRef{Kind: world.PartObjective, Key: string(way.Objective)}
	case way.Scenario != "":
		return world.PartRef{Kind: world.PartScenario, Key: string(way.Scenario)}
	}
	return world.PartRef{}
}

// tryBody is all of the screen below its head. A step of the run draws it anew.
type tryBody struct {
	Key, URL, Way string
	// Played says that the run has a step.
	Played, Fresh            bool
	Reason, Opening, Stopped string
	Full, AllEnded           bool
	// FromObjective is a run that starts at an Objective, which knows nothing of what came before.
	FromObjective bool
	Starts                   []tryChoiceGroup
	Started                  []link
	Turns                    []tryTurn
	Rooms                    []tryChoiceGroup
	Characters, Ends         []tryChoice
	Room                     link
	Objectives               []link
	Loaded                   []link
	Waiting                  []tryWaiting
	Later                    int
	Happened                 []tryHappened
}

// WorldTry draws the screen "Try it".
func (r *Renderer) WorldTry(v worldeditor.TryPage) (string, error) {
	return r.run("worlds", worldsData{Try: &worldTryData{
		Address: TryAddress(v.Key, tryStart(v.Way)).String(),
		Head:    newFrameHead(v.Key, v.Name, ScreenTry, v.CanUndo, v.CanRedo, v.Tally),
		Body:    screenTryBody(v),
	}})
}

// screenTryBody is the body as the screen opens it, before a step was sent.
func screenTryBody(v worldeditor.TryPage) tryBody {
	body := newTryBody(v)
	body.Fresh = len(v.Way.Steps) == 0 && v.Way.Scenario == "" && v.Way.Objective == ""
	return body
}

// WorldTryBody draws what a step of the run changes.
func (r *Renderer) WorldTryBody(v worldeditor.TryPage) (string, error) {
	return r.run("world-try-body", newTryBody(v))
}

func newTryBody(v worldeditor.TryPage) tryBody {
	part := func(p world.PartRef, name string) link {
		return link{Href: "#" + PartAddress(v.Key, p).String(), Name: name}
	}
	parts := func(named []worldeditor.TryNamed) []link {
		var out []link
		for _, n := range named {
			out = append(out, part(n.Part, n.Name))
		}
		return out
	}
	happened := func(h worldeditor.TryHappened) tryHappened {
		kind := "Event"
		if h.Nudge {
			kind = "Nudge"
		}
		return tryHappened{TryHappened: h, Href: "#" + PartAddress(v.Key, h.Part).String(), Kind: kind}
	}
	way, _ := json.Marshal(v.Way)
	body := tryBody{
		Key: string(v.Key), URL: "/worlds/" + url.PathEscape(string(v.Key)) + "/try", Way: string(way),
		Played: len(v.Way.Steps) > 0,
		Reason: v.Reason, Opening: v.Opening, Stopped: v.Stopped, Full: v.Full, AllEnded: v.Now.AllEnded,
		FromObjective: v.Way.Objective != "",
		Starts: tryStarts(v), Started: parts(v.Started), Later: v.Now.Later,
	}
	for _, t := range v.Turns {
		turn := tryTurn{Text: t.Text, Ended: parts(t.Ended), Started: parts(t.Started), Loaded: parts(t.Loaded), Stuck: t.Stuck}
		if t.MovedTo != nil {
			to := part(t.MovedTo.Part, t.MovedTo.Name)
			turn.MovedTo = &to
		}
		for _, n := range t.Nudges {
			turn.Cards = append(turn.Cards, happened(n))
		}
		if t.Event != nil {
			turn.Cards = append(turn.Cards, happened(*t.Event))
		}
		body.Turns = append(body.Turns, turn)
	}
	if v.Reason != "" {
		return body
	}
	now := v.Now
	body.Room = part(now.Room.Part, now.Room.Name)
	body.Loaded = parts(now.Loaded)
	for _, o := range now.Objectives {
		l := part(o.Part, o.Name)
		l.Note = "just started"
		if o.Narrations > 0 {
			l.Note = "for " + worldeditor.Narrations(o.Narrations)
		}
		body.Objectives = append(body.Objectives, l)
	}
	for _, o := range now.Ends {
		body.Ends = append(body.Ends, tryChoice{Value: o.Part.Key, Label: o.Name + ": " + o.DoneWhen})
	}
	for _, c := range v.Characters {
		body.Characters = append(body.Characters, tryChoice{Value: string(c.ID), Label: c.Name, Selected: slices.Contains(now.Present, c.ID)})
	}
	body.Rooms = tryRooms(v)
	for _, w := range now.Waiting {
		body.Waiting = append(body.Waiting, tryWaiting{tryHappened: happened(w.TryHappened), Ready: w.Ready, Reasons: w.Reasons})
	}
	for _, h := range now.Happened {
		body.Happened = append(body.Happened, happened(h))
	}
	return body
}

func tryStarts(v worldeditor.TryPage) []tryChoiceGroup {
	chosen := "s:" + string(v.Way.Scenario)
	if v.Way.Objective != "" {
		chosen = "o:" + string(v.Way.Objective)
	}
	var scenarios, objectives tryChoiceGroup
	scenarios.Label, objectives.Label = "Starting scenarios", "At an Objective"
	for _, s := range v.Scenarios {
		scenarios.Choices = append(scenarios.Choices, tryChoice{Value: "s:" + string(s.ID), Label: s.Name, Selected: chosen == "s:"+string(s.ID)})
	}
	for _, o := range v.Objectives {
		objectives.Choices = append(objectives.Choices, tryChoice{Value: "o:" + string(o.Key), Label: o.DisplayName(), Selected: chosen == "o:"+string(o.Key)})
	}
	var out []tryChoiceGroup
	for _, g := range []tryChoiceGroup{scenarios, objectives} {
		if len(g.Choices) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// tryRooms are the places to choose: the Room where the player is, its exits, and every Room.
func tryRooms(v worldeditor.TryPage) []tryChoiceGroup {
	here := tryChoiceGroup{Label: "From here", Choices: []tryChoice{{Value: v.Now.Room.Part.Key, Label: "Stay in " + v.Now.Room.Name, Selected: true}}}
	names := map[ident.RoomID]string{}
	var all []tryChoiceGroup
	for _, region := range v.Rooms {
		group := tryChoiceGroup{Label: region.Name}
		for _, room := range region.Rooms {
			names[room.ID] = room.Name
			group.Choices = append(group.Choices, tryChoice{Value: string(room.ID), Label: room.Name})
		}
		if len(group.Choices) > 0 {
			all = append(all, group)
		}
	}
	for _, side := range world.ExitSides {
		if to := v.Exits[side]; names[to] != "" {
			here.Choices = append(here.Choices, tryChoice{Value: string(to), Label: "Go " + side + " to " + names[to]})
		}
	}
	return append([]tryChoiceGroup{here}, all...)
}
