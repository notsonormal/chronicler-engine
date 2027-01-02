package world

// The fixed cost of a record is at least 16 bytes for the record and for each of its fields and
// lists. Who reads a saved history bounds it by this, before it builds any record: a new field
// raises the cost of its record.
const (
	scenarioBytes     = 208
	regionBytes       = 144
	roomBytes         = 192
	mapEntryBytes     = 32
	triggerBytes      = 288
	triggerPartBytes  = 32
	loadRuleBytes     = 80
	loreEntryBytes    = 112
	objectiveBytes    = 208
	cardBytes         = 192
	relationshipBytes = 64
)

func stringsBytes[T ~string](in []T) int64 {
	n := int64(len(in)) * 16
	for _, s := range in {
		n += int64(len(s))
	}
	return n
}

func metaBytes(m WorldMeta) int64 {
	n := int64(len(m.Key)+len(m.Name)+len(m.Description)+len(m.StoryFrame)+len(m.WritingStyle)+
		len(m.SystemPreset)+len(m.DefaultRoomImage)+len(m.DefaultScenarioID)+len(m.NarratorMode)+len(m.Perspective)+len(m.Tense)) +
		int64(len(m.Map.ID)+len(m.Map.Name)) + 128
	for _, sc := range m.Scenarios {
		n += int64(len(sc.ID)+len(sc.Name)+len(sc.Description)+len(sc.StartingRoomID)+len(sc.Text)+len(sc.StartPremise)) +
			stringsBytes(sc.Characters) + stringsBytes(sc.FiredTriggers) + stringsBytes(sc.Objectives) + scenarioBytes
	}
	for _, reg := range m.Map.Regions {
		n += int64(len(reg.ID)+len(reg.Name)+len(reg.TravelRoom)) + regionBytes
		for to, side := range reg.TravelDirections {
			n += int64(len(to)+len(side)) + mapEntryBytes
		}
		for _, rm := range reg.Rooms {
			n += int64(len(rm.ID)+len(rm.Name)+len(rm.Description)+len(rm.ImagePath)+len(rm.NavigationDescription)+len(rm.RegionID)) +
				stringsBytes(rm.Items) + roomBytes
			for dir, to := range rm.Exits {
				n += int64(len(dir)+len(to)) + mapEntryBytes
			}
		}
	}
	return n
}

// Bytes says about how much memory the World takes, without its Characters.
func (w World) Bytes() int64 {
	n := metaBytes(w.WorldMeta)
	for _, tr := range w.Triggers {
		n += int64(len(tr.Key)+len(tr.Name)+len(tr.CharacterID)+len(tr.RoomID)+len(tr.RegionID)+len(tr.Objective)+len(tr.Nudge)) +
			stringsBytes(tr.Loads.Characters) + stringsBytes(tr.Loads.Lore) + triggerBytes
		if tr.Narration != nil {
			n += int64(len(tr.Narration.Name)+len(tr.Narration.Direction)) + triggerPartBytes
		}
		if tr.Requirement != nil {
			n += int64(len(tr.Requirement.Operator)) + triggerPartBytes
		}
	}
	for _, cm := range w.Lorebook.CharacterModes {
		n += int64(len(cm.CharacterID)+len(cm.Mode)) + stringsBytes(cm.Keys) + loadRuleBytes
	}
	for _, le := range w.Lorebook.Entries {
		n += int64(len(le.Key)+len(le.Name)+len(le.Text)+len(le.Mode)) + stringsBytes(le.Keys) + loreEntryBytes
	}
	for _, obj := range w.Objectives {
		n += int64(len(obj.Key)+len(obj.Name)+len(obj.Direction)+len(obj.DoneWhen)+len(obj.DoneBy)+len(obj.Place)) +
			stringsBytes(obj.Shows) + stringsBytes(obj.Needs) + stringsBytes(obj.Material) + objectiveBytes
	}
	return n
}

// Bytes says about how much memory the card takes.
func (s CardSheet) Bytes() int64 {
	n := int64(len(s.Name)+len(s.Description)+len(s.Personality)+len(s.Scenario)+
		len(s.ExampleDialogue)+len(s.Secrets)+len(s.ProfileImage)+len(s.HeadshotImage)+len(s.Colour)) +
		cardBytes + stringsBytes(s.Inventory) + int64(len(s.Relationships))*relationshipBytes
	for _, rel := range s.Relationships {
		n += int64(len(rel.With) + len(rel.Static))
	}
	return n
}
