package sqlite

import (
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type storedMap struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Regions []storedRegion `json:"regions"`
}

type storedRegion struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Rooms            []storedRoom      `json:"rooms"`
	Hidden           bool              `json:"hidden,omitempty"`
	TravelRoom       string            `json:"travel_room,omitempty"`
	TravelDirections map[string]string `json:"travel_directions,omitempty"`
}

type storedRoom struct {
	ID                    string            `json:"id"`
	Name                  string            `json:"name"`
	Description           string            `json:"description"`
	Exits                 map[string]string `json:"exits"`
	NavigationDescription string            `json:"navigation_description"`
	Items                 []string          `json:"items"`
	ImagePath             string            `json:"image_path"`
	RegionID              string            `json:"region_id"`
	Hidden                bool              `json:"hidden,omitempty"`
}

type storedScenario struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	StartingRoomID string   `json:"starting_room_id"`
	Text           string   `json:"text"`
	StartPremise   string   `json:"start_premise,omitempty"`
	Characters     []string `json:"characters"`
	FiredTriggers  []string `json:"fired_triggers"`
	Objectives     []string `json:"objectives"`
}

type storedTrigger struct {
	Key         string             `json:"key"`
	Name        string             `json:"name,omitempty"`
	CharacterID string             `json:"character_id"`
	Requirement *storedTriggerReq  `json:"requirement,omitempty"`
	Narration   *storedTriggerNarr `json:"narration,omitempty"`
	Repeat      bool               `json:"repeat"`
	RoomID      string             `json:"room_id"`
	RegionID    string             `json:"region_id"`
	Loads       storedTriggerLoads `json:"loads"`
	Objective   string             `json:"objective"`
	After       *int               `json:"after,omitempty"`
	Nudge       string             `json:"nudge,omitempty"`
	Every       *int               `json:"every,omitempty"`
}

type storedTriggerReq struct {
	Operator  string `json:"operator"`
	Threshold int    `json:"threshold"`
}

type storedTriggerNarr struct {
	Name      string `json:"name"`
	Direction string `json:"direction"`
}

type storedTriggerLoads struct {
	Characters []string `json:"characters"`
	Lore       []string `json:"lore"`
}

type storedLorebook struct {
	CharacterModes []storedCharLoadRule `json:"character_modes"`
	Entries        []storedLoreEntry    `json:"entries"`
}

type storedCharLoadRule struct {
	CharacterID string   `json:"character_id"`
	Mode        string   `json:"mode"`
	Keys        []string `json:"keys"`
}

type storedLoreEntry struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	Text string   `json:"text"`
	Mode string   `json:"mode"`
	Keys []string `json:"keys"`
}

type storedObjective struct {
	Key       string   `json:"key"`
	Name      string   `json:"name,omitempty"`
	Direction string   `json:"direction"`
	DoneWhen  string   `json:"done_when"`
	DoneBy    string   `json:"done_by"`
	Place     string   `json:"place,omitempty"`
	Shows     []string `json:"shows,omitempty"`
	Needs     []string `json:"needs"`
	Material  []string `json:"material"`
}

type storedRelationship struct {
	With        string `json:"with"`
	WithPersona bool   `json:"with_persona,omitempty"`
	Static      string `json:"static"`
}

type storedAgent struct {
	Name      string `json:"name"`
	AgentType string `json:"agent_type"`
	Enabled   bool   `json:"enabled"`
}

func encodeMap(m world.Map) (string, error) {
	st := storedMap{ID: m.ID, Name: m.Name, Regions: make([]storedRegion, len(m.Regions))}
	for i, r := range m.Regions {
		rooms := make([]storedRoom, len(r.Rooms))
		for j, rm := range r.Rooms {
			rooms[j] = storedRoom{
				ID:                    string(rm.ID),
				Name:                  rm.Name,
				Description:           rm.Description,
				Exits:                 mapToStrings(rm.Exits),
				NavigationDescription: rm.NavigationDescription,
				Items:                 nonNilStrings(rm.Items),
				ImagePath:             rm.ImagePath,
				RegionID:              string(rm.RegionID),
				Hidden:                rm.Hidden,
			}
		}
		st.Regions[i] = storedRegion{
			ID: string(r.ID), Name: r.Name, Rooms: rooms, Hidden: r.Hidden,
			TravelRoom: string(r.TravelRoom), TravelDirections: mapToStrings(r.TravelDirections),
		}
	}
	return encodeJSON(st)
}

func decodeMap(raw string) (world.Map, error) {
	var st storedMap
	if err := decodeJSON(raw, &st); err != nil {
		return world.Map{}, err
	}
	regions := make([]world.Region, len(st.Regions))
	for i, r := range st.Regions {
		rooms := make([]world.Room, len(r.Rooms))
		for j, rm := range r.Rooms {
			rooms[j] = world.Room{
				ID:                    ident.RoomID(rm.ID),
				Name:                  rm.Name,
				Description:           rm.Description,
				Exits:                 mapFromStrings[string, ident.RoomID](rm.Exits),
				NavigationDescription: rm.NavigationDescription,
				Items:                 nonNilStrings(rm.Items),
				ImagePath:             rm.ImagePath,
				RegionID:              ident.RegionID(rm.RegionID),
				Hidden:                rm.Hidden,
			}
		}
		regions[i] = world.Region{
			ID: ident.RegionID(r.ID), Name: r.Name, Rooms: rooms, Hidden: r.Hidden,
			TravelRoom: ident.RoomID(r.TravelRoom), TravelDirections: mapFromStrings[ident.RegionID, string](r.TravelDirections),
		}
	}
	return world.Map{ID: st.ID, Name: st.Name, Regions: regions}, nil
}

func encodeScenarios(in []world.Scenario) (string, error) {
	out := make([]storedScenario, len(in))
	for i, s := range in {
		out[i] = storedScenario{
			ID:             string(s.ID),
			Name:           s.Name,
			Description:    s.Description,
			StartingRoomID: string(s.StartingRoomID),
			Text:           s.Text,
			StartPremise:   s.StartPremise,
			Characters:     toStrings(s.Characters),
			FiredTriggers:  toStrings(s.FiredTriggers),
			Objectives:     toStrings(s.Objectives),
		}
	}
	return encodeJSON(out)
}

func decodeScenarios(raw string) ([]world.Scenario, error) {
	var st []storedScenario
	if err := decodeJSON(raw, &st); err != nil {
		return nil, err
	}
	out := make([]world.Scenario, len(st))
	for i, s := range st {
		out[i] = world.Scenario{
			ID:             ident.ScenarioID(s.ID),
			Name:           s.Name,
			Description:    s.Description,
			StartingRoomID: ident.RoomID(s.StartingRoomID),
			Text:           s.Text,
			StartPremise:   s.StartPremise,
			Characters:     fromStrings[ident.CharacterID](s.Characters),
			FiredTriggers:  fromStrings[ident.TriggerKey](s.FiredTriggers),
			Objectives:     fromStrings[ident.ObjectiveKey](s.Objectives),
		}
	}
	return out, nil
}

func encodeTriggers(in []world.Trigger) (string, error) {
	out := make([]storedTrigger, len(in))
	for i, t := range in {
		st := storedTrigger{
			Key:         string(t.Key),
			Name:        t.Name,
			CharacterID: string(t.CharacterID),
			Repeat:      t.Repeat,
			RoomID:      string(t.RoomID),
			RegionID:    string(t.RegionID),
			Loads: storedTriggerLoads{
				Characters: toStrings(t.Loads.Characters),
				Lore:       toStrings(t.Loads.Lore),
			},
			Objective: string(t.Objective),
			After:     cloneIntPtr(t.After),
			Nudge:     t.Nudge,
			Every:     cloneIntPtr(t.Every),
		}
		if t.Requirement != nil {
			st.Requirement = &storedTriggerReq{Operator: string(t.Requirement.Operator), Threshold: t.Requirement.Threshold}
		}
		if t.Narration != nil {
			st.Narration = &storedTriggerNarr{Name: t.Narration.Name, Direction: t.Narration.Direction}
		}
		out[i] = st
	}
	return encodeJSON(out)
}

func decodeTriggers(raw string) ([]world.Trigger, error) {
	var st []storedTrigger
	if err := decodeJSON(raw, &st); err != nil {
		return nil, err
	}
	out := make([]world.Trigger, len(st))
	for i, t := range st {
		tr := world.Trigger{
			Key:         ident.TriggerKey(t.Key),
			Name:        t.Name,
			CharacterID: ident.CharacterID(t.CharacterID),
			Repeat:      t.Repeat,
			RoomID:      ident.RoomID(t.RoomID),
			RegionID:    ident.RegionID(t.RegionID),
			Loads: world.TriggerLoads{
				Characters: fromStrings[ident.CharacterID](t.Loads.Characters),
				Lore:       fromStrings[ident.LoreKey](t.Loads.Lore),
			},
			Objective: ident.ObjectiveKey(t.Objective),
			After:     cloneIntPtr(t.After),
			Nudge:     t.Nudge,
			Every:     cloneIntPtr(t.Every),
		}
		if t.Requirement != nil {
			tr.Requirement = &world.TriggerRequirement{Operator: world.RequirementOperator(t.Requirement.Operator), Threshold: t.Requirement.Threshold}
		}
		if t.Narration != nil {
			tr.Narration = &world.TriggerNarration{Name: t.Narration.Name, Direction: t.Narration.Direction}
		}
		out[i] = tr
	}
	return out, nil
}

func encodeLorebook(l world.Lorebook) (string, error) {
	modes := make([]storedCharLoadRule, len(l.CharacterModes))
	for i, r := range l.CharacterModes {
		modes[i] = storedCharLoadRule{
			CharacterID: string(r.CharacterID),
			Mode:        string(r.Mode),
			Keys:        nonNilStrings(r.Keys),
		}
	}
	entries := make([]storedLoreEntry, len(l.Entries))
	for i, e := range l.Entries {
		entries[i] = storedLoreEntry{
			Key:  string(e.Key),
			Name: e.Name,
			Text: e.Text,
			Mode: string(e.Mode),
			Keys: nonNilStrings(e.Keys),
		}
	}
	return encodeJSON(storedLorebook{CharacterModes: modes, Entries: entries})
}

func decodeLorebook(raw string) (world.Lorebook, error) {
	var st storedLorebook
	if err := decodeJSON(raw, &st); err != nil {
		return world.Lorebook{}, err
	}
	modes := make([]world.CharacterLoadRule, len(st.CharacterModes))
	for i, r := range st.CharacterModes {
		modes[i] = world.CharacterLoadRule{
			CharacterID: ident.CharacterID(r.CharacterID),
			Mode:        world.LoadingMode(r.Mode),
			Keys:        nonNilStrings(r.Keys),
		}
	}
	entries := make([]world.LoreEntry, len(st.Entries))
	for i, e := range st.Entries {
		entries[i] = world.LoreEntry{
			Key:  ident.LoreKey(e.Key),
			Name: e.Name,
			Text: e.Text,
			Mode: world.LoadingMode(e.Mode),
			Keys: nonNilStrings(e.Keys),
		}
	}
	return world.Lorebook{CharacterModes: modes, Entries: entries}, nil
}

func encodeObjectives(in []world.Objective) (string, error) {
	out := make([]storedObjective, len(in))
	for i, o := range in {
		out[i] = storedObjective{
			Key: string(o.Key), Name: o.Name, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: string(o.DoneBy), Place: o.Place,
			Shows: toStrings(o.Shows), Needs: toStrings(o.Needs), Material: toStrings(o.Material),
		}
	}
	return encodeJSON(out)
}

func decodeObjectives(raw string) ([]world.Objective, error) {
	var st []storedObjective
	if err := decodeJSON(raw, &st); err != nil {
		return nil, err
	}
	out := make([]world.Objective, len(st))
	for i, o := range st {
		out[i] = world.Objective{
			Key: ident.ObjectiveKey(o.Key), Name: o.Name, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: ident.TriggerKey(o.DoneBy), Place: o.Place,
			Shows: fromStrings[ident.RoomID](o.Shows), Needs: fromStrings[ident.ObjectiveKey](o.Needs), Material: fromStrings[ident.LoreKey](o.Material),
		}
	}
	return out, nil
}

func encodeRelationships(in []world.Relationship) (string, error) {
	out := make([]storedRelationship, len(in))
	for i, r := range in {
		out[i] = storedRelationship{With: string(r.With), WithPersona: r.WithPersona, Static: r.Static}
	}
	return encodeJSON(out)
}

func decodeRelationships(raw string) ([]world.Relationship, error) {
	var st []storedRelationship
	if err := decodeJSON(raw, &st); err != nil {
		return nil, err
	}
	out := make([]world.Relationship, len(st))
	for i, r := range st {
		out[i] = world.Relationship{With: ident.CharacterID(r.With), WithPersona: r.WithPersona, Static: r.Static}
	}
	return out, nil
}

func encodeAgents(in []settings.Agent) (string, error) {
	out := make([]storedAgent, len(in))
	for i, a := range in {
		out[i] = storedAgent(a)
	}
	return encodeJSON(out)
}

func decodeAgents(raw string) ([]settings.Agent, error) {
	var st []storedAgent
	if err := decodeJSON(raw, &st); err != nil {
		return nil, err
	}
	out := make([]settings.Agent, len(st))
	for i, a := range st {
		out[i] = settings.Agent(a)
	}
	return out, nil
}
