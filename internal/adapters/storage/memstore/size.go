package memstore

import (
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func strSliceBytes(in []string) int64 {
	n := int64(len(in)) * 16
	for _, s := range in {
		n += int64(len(s))
	}
	return n
}

func identSliceBytes[T ~string](in []T) int64 {
	n := int64(len(in)) * 16
	for _, s := range in {
		n += int64(len(s))
	}
	return n
}

func failureBytes(f *failure.Failure) int64 {
	if f == nil {
		return 0
	}
	return int64(len(f.Line)+len(f.Raw)) + 32
}

func imageBytes(img world.Image) int64 {
	return int64(len(img.Hash)+len(img.MIMEType)+len(img.Data)) + 64
}

func cardSheetBytes(cs world.CardSheet) int64 {
	n := int64(len(cs.Name)+len(cs.Description)+len(cs.Personality)+len(cs.Scenario)+
		len(cs.ExampleDialogue)+len(cs.Secrets)+len(cs.ProfileImage)+len(cs.HeadshotImage)) +
		strSliceBytes(cs.Inventory) + int64(len(cs.Relationships))*32
	for _, rel := range cs.Relationships {
		n += int64(len(rel.With) + len(rel.Static))
	}
	return n
}

func charBytes(c world.Character) int64 {
	return int64(len(c.WorldKey)+len(c.ID)) + cardSheetBytes(c.CardSheet) + 64
}

func personaBytes(p world.Persona) int64 {
	return int64(len(p.Key)+len(p.WorldKey)) + cardSheetBytes(p.CardSheet) + 64
}

func worldMetaBytes(m world.WorldMeta) int64 {
	n := int64(len(m.Key)+len(m.Name)+len(m.Description)+len(m.StoryFrame)+len(m.WritingStyle)+
		len(m.DefaultRoomImage)+len(m.DefaultScenarioID)+len(m.NarratorMode)+len(m.Perspective)+len(m.Tense)) +
		int64(len(m.Map.ID)+len(m.Map.Name)) + 128
	for _, sc := range m.Scenarios {
		n += int64(len(sc.ID)+len(sc.Name)+len(sc.Description)+len(sc.StartingRoomID)+len(sc.Text)+len(sc.StartPremise)) +
			identSliceBytes(sc.Characters) + identSliceBytes(sc.FiredTriggers) + identSliceBytes(sc.Objectives) + 96
	}
	for _, reg := range m.Map.Regions {
		n += int64(len(reg.ID)+len(reg.Name)) + 48
		for _, rm := range reg.Rooms {
			n += int64(len(rm.ID)+len(rm.Name)+len(rm.Description)+len(rm.ImagePath)+len(rm.NavigationDescription)+len(rm.RegionID)) +
				strSliceBytes(rm.Items) + 64
			for dir, to := range rm.Exits {
				n += int64(len(dir)+len(to)) + 32
			}
		}
	}
	return n
}

func worldBytes(w world.World) int64 {
	n := worldMetaBytes(w.WorldMeta)
	for _, tr := range w.Triggers {
		n += int64(len(tr.Key)+len(tr.CharacterID)+len(tr.RoomID)+len(tr.RegionID)+len(tr.Objective)+len(tr.Nudge)) +
			identSliceBytes(tr.Loads.Characters) + identSliceBytes(tr.Loads.Lore) + 96
		if tr.Narration != nil {
			n += int64(len(tr.Narration.Name)+len(tr.Narration.Direction)) + 32
		}
		if tr.Requirement != nil {
			n += int64(len(tr.Requirement.Operator)) + 24
		}
	}
	for _, cm := range w.Lorebook.CharacterModes {
		n += int64(len(cm.CharacterID)+len(cm.Mode)) + strSliceBytes(cm.Keys) + 32
	}
	for _, le := range w.Lorebook.Entries {
		n += int64(len(le.Key)+len(le.Name)+len(le.Text)+len(le.Mode)) + strSliceBytes(le.Keys) + 48
	}
	for _, obj := range w.Objectives {
		n += int64(len(obj.Key)+len(obj.Direction)+len(obj.DoneWhen)+len(obj.DoneBy)+len(obj.Place)) +
			identSliceBytes(obj.Shows) + identSliceBytes(obj.Needs) + identSliceBytes(obj.Material) + 64
	}
	return n
}

func presetBytes(p preset.Preset) int64 {
	return int64(len(p.ID)+len(p.Name)+len(p.Type)+len(p.Role)+len(p.Instructions)+
		len(p.WritingStyle)+len(p.OutputFormat)+len(p.ResponseLength)) +
		identSliceBytes(p.AllowedModes) + 96
}

func settingsBytes(s settings.Settings) int64 {
	n := int64(len(s.Slots.Narration)+len(s.Slots.Quantifier)+len(s.Slots.ObjectiveCheck)+
		len(s.Slots.Impersonate)+len(s.Slots.Options)+len(s.TextCheck.Mode)) +
		strSliceBytes(s.TextCheck.IgnoredWords) + 128
	for _, c := range s.Connections {
		n += int64(len(c.ID)+len(c.Name)+len(c.Provider)+len(c.Model)+len(c.APIKey)+
			len(c.BaseURL)+len(c.ReasoningEffort)) + strSliceBytes(c.ProviderOrder) + 96
	}
	for _, a := range s.Agents {
		n += int64(len(a.Name)+len(a.AgentType)) + 32
	}
	for mode, b := range s.ModeDefaults {
		n += int64(len(mode)+len(b.System)+len(b.Quantifier)+len(b.ObjectiveCheck)+
			len(b.Impersonate)+len(b.Options)) + 48
	}
	return n
}

func swipeStateBytes(st story.SwipeState) int64 {
	n := int64(len(st.CurrentRoomID)) + identSliceBytes(st.CharactersPresent) +
		identSliceBytes(st.FiredTriggers) + int64(len(st.HeldByRepeatingTriggers))*48 + 128
	for _, h := range st.HeldByRepeatingTriggers {
		n += int64(len(h.Kind) + len(h.CharacterID) + len(h.LoreKey))
	}
	for id, ar := range st.AddedRooms {
		n += int64(len(id)+len(ar.Name)+len(ar.Description)+len(ar.RegionID)+len(ar.Joins)+len(ar.Direction)) + 64
	}
	for id := range st.Encounters {
		n += int64(len(id)) + 32
	}
	for k := range st.NudgeFirstShown {
		n += int64(len(k)) + 24
	}
	for id := range st.LoadedEntries.Characters {
		n += int64(len(id)) + 24
	}
	for id := range st.LoadedEntries.Lore {
		n += int64(len(id)) + 24
	}
	for k, prog := range st.Objectives {
		n += int64(len(k)+len(prog.Status)+len(prog.Quote)) + 48
	}
	return n
}

func playerChangesBytes(changes []story.PlayerChange) int64 {
	var n int64
	for _, pc := range changes {
		n += int64(len(pc.TargetKind)+len(pc.TargetID)+len(pc.Field)+
			len(pc.PartnerKind)+len(pc.PartnerID)+len(pc.NewText)+len(pc.WorldText)) + 64
	}
	return n
}

func gameRecBytes(g *gameRec) int64 {
	n := int64(len(g.Game.WorldKey)+len(g.Game.PersonaKey)+len(g.Game.Name)+
		len(g.Game.DisplayName)+len(g.Game.Settings.AuthorsNote)) +
		failureBytes(g.Game.Failure) +
		strSliceBytes(g.Dock.Offered) + failureBytes(g.Dock.Failure) + 256
	for _, m := range g.Messages {
		n += int64(len(m.Kind)) + 64
		for _, sw := range m.Swipes {
			n += int64(len(sw.Text)+len(sw.StartPremise)+len(sw.GuideDirection)+len(sw.ImpersonateDirection)) +
				swipeStateBytes(sw.State) + 96
			if sw.LLMMessageID != nil {
				n += 8
			}
			if sw.EventRecord != nil {
				n += int64(len(sw.EventRecord.TriggerKey)+len(sw.EventRecord.Name)+len(sw.EventRecord.Direction)) + 48
			}
		}
	}
	for _, c := range g.Chats {
		n += 64
		for _, req := range c.Requests {
			n += int64(len(req.Text)) + 48
			for _, d := range req.Drafts {
				n += int64(len(d.Text)) + 48
				if d.LLMMessageID != nil {
					n += 8
				}
			}
		}
	}
	for _, me := range g.Memories {
		n += int64(len(me.StoryTime)+len(me.Place)+len(me.WhatHappened)) +
			strSliceBytes(me.TookPart) + strSliceBytes(me.Others) + 64
	}
	for _, cc := range g.Cards {
		n += int64(len(cc.Origin)+len(cc.TargetKind)+len(cc.TargetID)+len(cc.TargetName)+
			len(cc.Field)+len(cc.PartnerKind)+len(cc.PartnerID)+len(cc.PartnerName)+
			len(cc.ReplacedText)+len(cc.NewText)) + 96
	}
	for _, hc := range g.HistoryCuts {
		n += identSliceBytes(hc.DroppedLoreIDs) + identSliceBytes(hc.DroppedCharacterIDs) + 64
	}
	n += playerChangesBytes(g.PlayerChanges)
	return n
}

func llmMessageBytes(m story.LLMMessage) int64 {
	n := int64(len(m.Role)+len(m.Kind)+len(m.ConnectionName)+len(m.Provider)+len(m.Model)+
		len(m.RawRequest)+len(m.RawResponse)+len(m.ParsedText)+len(m.Error)) +
		strSliceBytes(m.UnpromptedEntries) + 128
	for _, p := range m.PromptParts {
		n += int64(len(p.Kind)+len(p.Item)+len(p.Name)) + 48
	}
	return n
}

func allLLMBytes(msgs []story.LLMMessage) int64 {
	var total int64
	for _, m := range msgs {
		total += llmMessageBytes(m)
	}
	return total
}
