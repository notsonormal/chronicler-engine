package games

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	GameFileFormatVersion  = 1
	MaxGameFileBytes       = catalogue.MaxWorldFileBytes
	MaxGameUnpackedBytes   = catalogue.MaxWorldUnpackedBytes
	MaxGameZipEntries      = catalogue.MaxWorldZipEntries
	MaxGameJSONEntryBytes  = catalogue.MaxWorldJSONEntryBytes
	MaxGameStoryEntryBytes = 64 * 1024 * 1024
)

var (
	ErrGameFileTooLarge = errors.New("game file too large")
	ErrBusy             = errors.New("game is busy")
)

type GameFile struct {
	FormatVersion int
	World         catalogue.WorldFile
	FreePersona   *world.Persona
	Presets       []preset.Preset
	Game          story.Game
	Dock          story.Dock
	Messages      []ports.ImportedMessage
	PlayerChanges []story.PlayerChange
}

type GameFileCodec interface {
	EncodeGameFile(gf GameFile) ([]byte, error)
	DecodeGameFile(raw []byte) (GameFile, error)
}

type GameExportResult struct {
	Filename string
	Data     []byte
}

type exportSnapshot struct {
	rec         ports.GameFileRecords
	worldFile   catalogue.WorldFile
	freePersona *world.Persona
}

func (s *Service) snapshotForExport(ctx context.Context, id ident.GameID) (exportSnapshot, error) {
	rec, err := s.store.GameFileRecords(ctx, id)
	if err != nil {
		return exportSnapshot{}, err
	}
	wf, err := catalogue.BundleWorldSnapshot(ctx, s.store, s.staticImages, rec.World, rec.Characters, rec.WorldPersonas)
	if err != nil {
		return exportSnapshot{}, err
	}
	var freePersona *world.Persona
	if rec.FreePersona != nil {
		fp := rec.FreePersona.Clone()
		bundleRef := func(ref string) (string, error) {
			return catalogue.BundleExportImageRef(ctx, s.store, s.staticImages, rec.World.Key, ref, wf.Images)
		}
		if err := catalogue.RewriteCardImages(&fp.CardSheet, bundleRef); err != nil {
			return exportSnapshot{}, err
		}
		freePersona = &fp
	}
	return exportSnapshot{
		rec:         rec,
		worldFile:   wf,
		freePersona: freePersona,
	}, nil
}

func (s *Service) Export(ctx context.Context, id ident.GameID) (GameExportResult, error) {
	if s.codec == nil {
		return GameExportResult{}, errors.New("game file codec is not configured")
	}
	var snap exportSnapshot
	readSnap := func() error {
		var err error
		snap, err = s.snapshotForExport(ctx, id)
		return err
	}
	if s.guard != nil {
		busy, err := s.guard.HoldGameExport(id, readSnap)
		if busy {
			return GameExportResult{}, ErrBusy
		}
		if err != nil {
			return GameExportResult{}, err
		}
	} else if err := readSnap(); err != nil {
		return GameExportResult{}, err
	}

	presets := make([]preset.Preset, len(snap.rec.Presets))
	for i, p := range snap.rec.Presets {
		presets[i] = p.Clone()
	}
	messages := buildExportMessages(snap.rec)
	playerChanges := append([]story.PlayerChange(nil), snap.rec.PlayerChanges...)
	raw, err := s.codec.EncodeGameFile(GameFile{
		FormatVersion: GameFileFormatVersion,
		World:         snap.worldFile,
		FreePersona:   snap.freePersona,
		Presets:       presets,
		Game:          snap.rec.Game,
		Dock:          snap.rec.Dock,
		Messages:      messages,
		PlayerChanges: playerChanges,
	})
	if err != nil {
		return GameExportResult{}, err
	}
	return GameExportResult{
		Filename: exportGameFilename(snap.rec.Game),
		Data:     raw,
	}, nil
}

func buildExportMessages(rec ports.GameFileRecords) []ports.ImportedMessage {
	type swipeKey struct {
		msg   ident.MessageID
		swipe int
	}
	chats := make(map[swipeKey][]story.RewriteRequest, len(rec.RewriteChats))
	for _, ch := range rec.RewriteChats {
		chats[swipeKey{ch.MessageID, ch.SwipeIndex}] = ch.Requests
	}
	mems := map[swipeKey][]story.NewMemoryEntry{}
	for _, me := range rec.MemoryEntries {
		k := swipeKey{me.OwningMessageID, me.OwningSwipeIndex}
		mems[k] = append(mems[k], story.NewMemoryEntry{
			FirstMessageID: me.FirstMessageID,
			LastMessageID:  me.LastMessageID,
			StoryTime:      me.StoryTime,
			Place:          me.Place,
			TookPart:       append([]string(nil), me.TookPart...),
			Others:         append([]string(nil), me.Others...),
			WhatHappened:   me.WhatHappened,
			Position:       me.Position,
		})
	}
	swipeCards := map[swipeKey][]ports.ImportedCardChange{}
	for _, cc := range rec.CardChanges {
		if cc.OwningMessageID == nil || cc.OwningSwipeIndex == nil {
			continue
		}
		entry := ports.ImportedCardChange{
			Undone:    cc.Undone,
			CreatedAt: cc.CreatedAt,
			Change: story.NewCardChange{
				Origin:          cc.Origin,
				SourceMessageID: cc.SourceMessageID,
				TargetKind:      cc.TargetKind,
				TargetID:        cc.TargetID,
				TargetName:      cc.TargetName,
				Field:           cc.Field,
				PartnerKind:     cc.PartnerKind,
				PartnerID:       cc.PartnerID,
				PartnerName:     cc.PartnerName,
				ReplacedText:    cc.ReplacedText,
				NewText:         cc.NewText,
			},
		}
		k := swipeKey{*cc.OwningMessageID, *cc.OwningSwipeIndex}
		swipeCards[k] = append(swipeCards[k], entry)
	}
	cuts := map[swipeKey][]ports.ImportedHistoryCut{}
	for _, hc := range rec.HistoryCuts {
		k := swipeKey{hc.OwningMessageID, hc.OwningSwipeIndex}
		cuts[k] = append(cuts[k], ports.ImportedHistoryCut{
			CreatedAt: hc.CreatedAt,
			Cut: story.NewHistoryCutRecord{
				FirstLeftMessageID:  hc.FirstLeftMessageID,
				LastLeftMessageID:   hc.LastLeftMessageID,
				DroppedLoreIDs:      append([]ident.LoreKey(nil), hc.DroppedLoreIDs...),
				DroppedCharacterIDs: append([]ident.CharacterID(nil), hc.DroppedCharacterIDs...),
			},
		})
	}

	messages := make([]ports.ImportedMessage, len(rec.Story))
	for i, m := range rec.Story {
		swipes := make([]ports.ImportedSwipe, len(m.Swipes))
		for j, sw := range m.Swipes {
			k := swipeKey{m.ID, sw.Index}
			swipes[j] = ports.ImportedSwipe{
				Swipe: story.NewSwipe{
					Text:                 sw.Text,
					StartPremise:         sw.StartPremise,
					Authored:             sw.Authored,
					EventRecord:          story.CloneEventRecord(sw.EventRecord),
					GuideDirection:       sw.GuideDirection,
					ImpersonateDirection: sw.ImpersonateDirection,
					State:                story.CloneSwipeState(sw.State),
				},
				Edited:        sw.Edited,
				RewriteChat:   chats[k],
				MemoryEntries: mems[k],
				CardChanges:   swipeCards[k],
				HistoryCuts:   cuts[k],
			}
		}
		messages[i] = ports.ImportedMessage{
			SourceID:         m.ID,
			Kind:             m.Kind,
			Timestamp:        m.Timestamp,
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			Swipes:           swipes,
		}
	}
	return messages
}

func (s *Service) Import(ctx context.Context, raw []byte) (ident.GameID, error) {
	if s.codec == nil {
		return 0, errors.New("game file codec is not configured")
	}
	if len(raw) == 0 {
		return 0, invalidInput("Choose a Game file (.zip) to import")
	}
	if len(raw) > MaxGameFileBytes {
		return 0, fmt.Errorf("%w: The Game file is larger than %d MB", ErrGameFileTooLarge, MaxGameFileBytes/(1024*1024))
	}
	gf, err := s.codec.DecodeGameFile(raw)
	if err != nil {
		return 0, err
	}
	prepared, err := prepareGameFileImport(gf)
	if err != nil {
		return 0, err
	}

	var importedID ident.GameID
	run := func() (jobspec.GameID, error) {
		id, err := s.commitPreparedGameImport(ctx, prepared)
		if err != nil {
			return 0, err
		}
		importedID = id
		return id, nil
	}
	if s.guard != nil {
		if _, err := s.guard.HoldGameCreate(run); err != nil {
			return 0, err
		}
		return importedID, nil
	}
	if _, err := run(); err != nil {
		return 0, err
	}
	return importedID, nil
}

type preparedGameImport struct {
	worldImp      ports.WorldImport
	freePersona   *world.Persona
	presets       []preset.Preset
	game          story.Game
	dock          story.Dock
	messages      []ports.ImportedMessage
	playerChanges []story.PlayerChange
}

func prepareGameFileImport(gf GameFile) (preparedGameImport, error) {
	if gf.FormatVersion != GameFileFormatVersion {
		return preparedGameImport{}, invalidInput(fmt.Sprintf("Unsupported Game file format version %d (this engine supports version %d)", gf.FormatVersion, GameFileFormatVersion))
	}
	worldImp, decodedImages, err := catalogue.PrepareWorldImport(gf.World)
	if err != nil {
		return preparedGameImport{}, err
	}
	usedByHash := make(map[string]world.Image, len(worldImp.Images))
	for _, img := range worldImp.Images {
		usedByHash[img.Hash] = img
	}
	resolveRef := catalogue.ImageRefResolver(decodedImages, usedByHash, "Game file")

	var freePersona *world.Persona
	if gf.FreePersona != nil {
		seenKeys := map[string]bool{}
		seenNames := map[string]bool{}
		sheet, err := catalogue.PrepareImportedCard("Persona", string(gf.FreePersona.Key), gf.FreePersona.CardSheet, seenKeys, seenNames, resolveRef)
		if err != nil {
			return preparedGameImport{}, err
		}
		fp := world.Persona{Key: gf.FreePersona.Key, WorldKey: "", CardSheet: sheet}
		freePersona = &fp
		worldImp.Images = catalogue.SortedUsedImages(usedByHash)
	}

	personaFound := freePersona != nil && freePersona.Key == gf.Game.PersonaKey
	if !personaFound {
		for _, p := range worldImp.Personas {
			if p.Key == gf.Game.PersonaKey {
				personaFound = true
				break
			}
		}
	}
	if !personaFound {
		return preparedGameImport{}, invalidInput(fmt.Sprintf("Game file is missing Persona %q", gf.Game.PersonaKey))
	}

	displayName, ok := story.ParseDisplayName(gf.Game.DisplayName)
	if !ok {
		return preparedGameImport{}, invalidInput("Game display name cannot be empty")
	}
	if _, err := story.ParseNarratorMode(string(gf.Game.Settings.NarratorMode)); err != nil {
		return preparedGameImport{}, invalidInput(err.Error())
	}
	if _, err := story.ParsePerspective(string(gf.Game.Settings.Perspective)); err != nil {
		return preparedGameImport{}, invalidInput(err.Error())
	}
	if _, err := story.ParseTense(string(gf.Game.Settings.Tense)); err != nil {
		return preparedGameImport{}, invalidInput(err.Error())
	}

	presets := make([]preset.Preset, len(gf.Presets))
	for i, pr := range gf.Presets {
		cp := pr.Clone()
		cp.IsDefault = false
		if cp.ID == "" || strings.TrimSpace(cp.Name) == "" {
			return preparedGameImport{}, invalidInput("Imported preset requires id and name")
		}
		if err := cp.Validate(); err != nil {
			return preparedGameImport{}, invalidInput(fmt.Sprintf("Preset %q: %s", cp.ID, err.Error()))
		}
		presets[i] = cp
	}

	gameCopy := gf.Game
	gameCopy.ID = 0
	gameCopy.DisplayName = displayName
	if strings.TrimSpace(gameCopy.Name) == "" {
		gameCopy.Name = "imported_game"
	}

	checkImp := ports.GameImport{
		World:         worldImp,
		FreePersona:   freePersona,
		Presets:       presets,
		Game:          gameCopy,
		Dock:          gf.Dock,
		Messages:      gf.Messages,
		PlayerChanges: gf.PlayerChanges,
	}
	if err := checkImp.Validate(); err != nil {
		return preparedGameImport{}, err
	}

	return preparedGameImport{
		worldImp:      worldImp,
		freePersona:   freePersona,
		presets:       presets,
		game:          gameCopy,
		dock:          gf.Dock,
		messages:      gf.Messages,
		playerChanges: gf.PlayerChanges,
	}, nil
}

type gameImportIndex struct {
	worldTaken           map[string]bool
	worldNames           map[string]bool
	worldByKey           map[ident.WorldKey]world.World
	personaTaken         map[string]bool
	freePersonaNames     map[string]bool
	worldPersonasByWorld map[ident.WorldKey][]world.Persona
	personaByKey         map[ident.PersonaKey]world.Persona
	presetByID           map[ident.PresetID]preset.Preset
	presetsByType        map[preset.Type][]preset.Preset
	gameNamesTaken       map[string]bool
}

func (s *Service) loadImportIndex(ctx context.Context) (gameImportIndex, error) {
	existingWorlds, err := s.store.Worlds(ctx)
	if err != nil {
		return gameImportIndex{}, err
	}
	existingPersonas, err := s.store.Personas(ctx)
	if err != nil {
		return gameImportIndex{}, err
	}
	existingNamesList, err := s.gameNames(ctx)
	if err != nil {
		return gameImportIndex{}, err
	}

	idx := gameImportIndex{
		worldTaken:           make(map[string]bool, len(existingWorlds)),
		worldNames:           make(map[string]bool, len(existingWorlds)),
		worldByKey:           make(map[ident.WorldKey]world.World, len(existingWorlds)),
		personaTaken:         make(map[string]bool, len(existingPersonas)),
		freePersonaNames:     make(map[string]bool),
		worldPersonasByWorld: make(map[ident.WorldKey][]world.Persona),
		personaByKey:         make(map[ident.PersonaKey]world.Persona, len(existingPersonas)),
		gameNamesTaken:       make(map[string]bool, len(existingNamesList)),
	}
	for _, w := range existingWorlds {
		idx.worldTaken[string(w.Key)] = true
		idx.worldByKey[w.Key] = w
		if norm := strings.ToLower(strings.TrimSpace(w.Name)); norm != "" {
			idx.worldNames[norm] = true
		}
	}
	for _, p := range existingPersonas {
		idx.personaTaken[string(p.Key)] = true
		idx.personaByKey[p.Key] = p
		if p.WorldKey == "" {
			if norm := strings.ToLower(strings.TrimSpace(p.Name)); norm != "" {
				idx.freePersonaNames[norm] = true
			}
		} else {
			idx.worldPersonasByWorld[p.WorldKey] = append(idx.worldPersonasByWorld[p.WorldKey], p)
		}
	}
	for wk := range idx.worldPersonasByWorld {
		sort.Slice(idx.worldPersonasByWorld[wk], func(i, j int) bool {
			return idx.worldPersonasByWorld[wk][i].Key < idx.worldPersonasByWorld[wk][j].Key
		})
	}
	for _, n := range existingNamesList {
		idx.gameNamesTaken[n] = true
	}
	if err := s.refreshPresets(ctx, &idx); err != nil {
		return gameImportIndex{}, err
	}
	return idx, nil
}

func (s *Service) refreshPresets(ctx context.Context, idx *gameImportIndex) error {
	existingPresets, err := s.store.Presets(ctx)
	if err != nil {
		return err
	}
	idx.presetByID = make(map[ident.PresetID]preset.Preset, len(existingPresets))
	idx.presetsByType = make(map[preset.Type][]preset.Preset)
	for _, pr := range existingPresets {
		idx.presetByID[pr.ID] = pr
		idx.presetsByType[pr.Type] = append(idx.presetsByType[pr.Type], pr)
	}
	return nil
}

type worldImportPlan struct {
	reuseWorld       bool
	finalWorldKey    ident.WorldKey
	worldImp         ports.WorldImport
	personaKeyMap    map[ident.PersonaKey]ident.PersonaKey
	batchPersonaUsed map[string]bool
}

func (s *Service) resolveImportWorld(
	ctx context.Context,
	prep preparedGameImport,
	idx gameImportIndex,
	worldReserved map[string]bool,
	personaReserved map[string]bool,
) (worldImportPlan, error) {
	plan := worldImportPlan{
		personaKeyMap:    map[ident.PersonaKey]ident.PersonaKey{},
		batchPersonaUsed: map[string]bool{},
	}
	if ew, exists := idx.worldByKey[prep.worldImp.World.Key]; exists && !worldReserved[string(prep.worldImp.World.Key)] {
		existingChars, err := s.store.Characters(ctx, ew.Key)
		if err != nil {
			return worldImportPlan{}, err
		}
		same, err := s.worldsEqual(ew, existingChars, idx.worldPersonasByWorld[ew.Key], prep.worldImp)
		if err != nil {
			return worldImportPlan{}, err
		}
		if same {
			plan.reuseWorld = true
			plan.finalWorldKey = ew.Key
			for _, p := range prep.worldImp.Personas {
				plan.personaKeyMap[p.Key] = p.Key
			}
			return plan, nil
		}
	}

	newKeyStr, err := catalogue.ChooseCopyKey(string(prep.worldImp.World.Key), catalogue.KeepBaseIfFree, func(cand string) (bool, error) {
		return idx.worldTaken[cand] || worldReserved[cand], nil
	})
	if err != nil {
		return worldImportPlan{}, err
	}
	w := prep.worldImp.World.Clone()
	w.Key = ident.WorldKey(newKeyStr)
	if w.Key != prep.worldImp.World.Key {
		w.Name = catalogue.ChooseCopyWorldName(prep.worldImp.World.Name, idx.worldNames)
	}
	plan.finalWorldKey = w.Key

	chars := make([]world.Character, len(prep.worldImp.Characters))
	for i, c := range prep.worldImp.Characters {
		cp := c.Clone()
		cp.WorldKey = w.Key
		chars[i] = cp
	}

	personas := make([]world.Persona, len(prep.worldImp.Personas))
	for i, p := range prep.worldImp.Personas {
		cp := p.Clone()
		cp.WorldKey = w.Key
		pk, err := catalogue.ChooseCopyKey(string(p.Key), catalogue.KeepBaseIfFree, func(cand string) (bool, error) {
			return idx.personaTaken[cand] || personaReserved[cand] || plan.batchPersonaUsed[cand], nil
		})
		if err != nil {
			return worldImportPlan{}, err
		}
		cp.Key = ident.PersonaKey(pk)
		plan.batchPersonaUsed[pk] = true
		plan.personaKeyMap[p.Key] = cp.Key
		personas[i] = cp
	}
	plan.worldImp = ports.WorldImport{
		World:      w,
		Characters: chars,
		Personas:   personas,
		Images:     prep.worldImp.Images,
	}
	return plan, nil
}

func (s *Service) resolveImportFreePersona(
	prep preparedGameImport,
	idx gameImportIndex,
	worldPlan worldImportPlan,
	personaReserved map[string]bool,
) (*world.Persona, ident.PersonaKey, error) {
	if prep.freePersona == nil {
		if mapped, ok := worldPlan.personaKeyMap[prep.game.PersonaKey]; ok {
			return nil, mapped, nil
		}
		return nil, prep.game.PersonaKey, nil
	}
	fp := prep.freePersona.Clone()
	if ep, exists := idx.personaByKey[fp.Key]; exists && ep.WorldKey == "" && !personaReserved[string(fp.Key)] {
		same, err := s.personasEqual(ep, fp)
		if err != nil {
			return nil, "", err
		}
		if same {
			return nil, ep.Key, nil
		}
	}
	pk, err := catalogue.ChooseCopyKey(string(fp.Key), catalogue.KeepBaseIfFree, func(cand string) (bool, error) {
		return idx.personaTaken[cand] || personaReserved[cand] || worldPlan.batchPersonaUsed[cand], nil
	})
	if err != nil {
		return nil, "", err
	}
	worldPlan.batchPersonaUsed[pk] = true
	fp.Key = ident.PersonaKey(pk)
	if fp.Key != prep.freePersona.Key || idx.freePersonaNames[strings.ToLower(strings.TrimSpace(fp.Name))] {
		fp.Name = chooseCopyCardName(fp.Name, idx.freePersonaNames)
	}
	return &fp, fp.Key, nil
}

func filterImagesForPersona(images []world.Image, persona *world.Persona) []world.Image {
	if persona == nil || len(images) == 0 {
		return nil
	}
	needed := map[string]bool{}
	for _, ref := range []string{persona.ProfileImage, persona.HeadshotImage} {
		if hash, ok := strings.CutPrefix(ref, world.UploadedImagePrefix); ok && hash != "" {
			needed[hash] = true
		}
	}
	if len(needed) == 0 {
		return nil
	}
	var out []world.Image
	for _, img := range images {
		if needed[img.Hash] {
			out = append(out, img)
		}
	}
	return out
}

func resolveImportPresets(
	prepPresets []preset.Preset,
	idx gameImportIndex,
	presetTaken map[string]bool,
) ([]preset.Preset, map[ident.PresetID]ident.PresetID) {
	presetIDMap := map[ident.PresetID]ident.PresetID{}
	var presetsToInsert []preset.Preset
	batchPresetsByType := map[preset.Type][]preset.Preset{}
	for _, pr := range prepPresets {
		if ep, exists := idx.presetByID[pr.ID]; exists && !presetTaken[string(pr.ID)] {
			if presetsEqual(ep, pr) {
				presetIDMap[pr.ID] = ep.ID
				continue
			}
		}
		var matchedByName *preset.Preset
		for _, cand := range idx.presetsByType[pr.Type] {
			if strings.EqualFold(strings.TrimSpace(cand.Name), strings.TrimSpace(pr.Name)) && presetsEqual(cand, pr) {
				c := cand
				matchedByName = &c
				break
			}
		}
		if matchedByName != nil && !presetTaken[string(matchedByName.ID)] {
			presetIDMap[pr.ID] = matchedByName.ID
			continue
		}

		cp := pr.Clone()
		cp.IsDefault = false
		if _, exists := idx.presetByID[cp.ID]; exists || presetTaken[string(cp.ID)] {
			newID := chooseCopyPresetID(string(cp.ID), func(cand string) bool {
				if _, taken := idx.presetByID[ident.PresetID(cand)]; taken || presetTaken[cand] {
					return true
				}
				for _, bp := range presetsToInsert {
					if string(bp.ID) == cand {
						return true
					}
				}
				return false
			})
			cp.ID = ident.PresetID(newID)
		}
		siblings := append([]preset.Preset(nil), idx.presetsByType[cp.Type]...)
		siblings = append(siblings, batchPresetsByType[cp.Type]...)
		if !preset.NameAvailable(siblings, cp.Type, cp.Name, "") {
			cp.Name = nextCopyPresetName(siblings, cp)
		}
		batchPresetsByType[cp.Type] = append(batchPresetsByType[cp.Type], cp)
		presetsToInsert = append(presetsToInsert, cp)
		presetIDMap[pr.ID] = cp.ID
	}
	return presetsToInsert, presetIDMap
}

func (s *Service) commitPreparedGameImport(ctx context.Context, prep preparedGameImport) (ident.GameID, error) {
	idx, err := s.loadImportIndex(ctx)
	if err != nil {
		return 0, err
	}
	worldReserved := map[string]bool{}
	personaReserved := map[string]bool{}
	presetTaken := map[string]bool{}

	for {
		worldPlan, err := s.resolveImportWorld(ctx, prep, idx, worldReserved, personaReserved)
		if err != nil {
			return 0, err
		}
		freePersonaToInsert, finalPersonaKey, err := s.resolveImportFreePersona(prep, idx, worldPlan, personaReserved)
		if err != nil {
			return 0, err
		}
		worldImp := worldPlan.worldImp
		if worldPlan.reuseWorld {
			// Static World images would be stored as orphans if passed when reusing a World.
			worldImp = ports.WorldImport{Images: filterImagesForPersona(prep.worldImp.Images, freePersonaToInsert)}
		}
		presetsToInsert, presetIDMap := resolveImportPresets(prep.presets, idx, presetTaken)

		game := prep.game
		game.WorldKey = worldPlan.finalWorldKey
		game.PersonaKey = finalPersonaKey
		game.Settings.Presets = remapPresetBundle(game.Settings.Presets, presetIDMap)
		game.Name = chooseUniqueGameName(game.Name, idx.gameNamesTaken)

		msgs := remapCardChangePersonaIDsInMsgs(prep.messages, prep.game.PersonaKey, finalPersonaKey)

		imp := ports.GameImport{
			ReuseWorld:    worldPlan.reuseWorld,
			World:         worldImp,
			FreePersona:   freePersonaToInsert,
			Presets:       presetsToInsert,
			Game:          game,
			Dock:          prep.dock,
			Messages:      msgs,
			PlayerChanges: prep.playerChanges,
		}
		gid, err := s.store.ImportGame(ctx, imp)
		if err == nil {
			return gid, nil
		}
		var col *ports.ImportCollisionError
		if !errors.As(err, &col) {
			return 0, err
		}
		switch col.Record {
		case failure.RecordWorld:
			if errors.Is(col.Err, errtext.ErrDuplicateName) {
				idx.worldTaken[col.Key] = true
			} else {
				worldReserved[col.Key] = true
			}
		case failure.RecordPersona:
			if errors.Is(col.Err, errtext.ErrDuplicateName) {
				idx.personaTaken[col.Key] = true
			} else {
				personaReserved[col.Key] = true
			}
		case failure.RecordPreset:
			presetTaken[col.Key] = true
			if err := s.refreshPresets(ctx, &idx); err != nil {
				return 0, err
			}
		case failure.RecordGame:
			idx.gameNamesTaken[col.Key] = true
		case failure.RecordCharacter, failure.RecordStory, failure.RecordStartState, failure.RecordSavedState, failure.RecordSettings, failure.RecordDock:
			return 0, err
		default:
			return 0, err
		}
	}
}

func remapPresetBundle(b settings.ModePresetBundle, m map[ident.PresetID]ident.PresetID) settings.ModePresetBundle {
	remap := func(id ident.PresetID) ident.PresetID {
		if next, ok := m[id]; ok {
			return next
		}
		return id
	}
	b.System = remap(b.System)
	b.Quantifier = remap(b.Quantifier)
	b.ObjectiveCheck = remap(b.ObjectiveCheck)
	b.Impersonate = remap(b.Impersonate)
	b.Options = remap(b.Options)
	return b
}

func remapCardChangePersonaIDsInMsgs(msgs []ports.ImportedMessage, oldKey, newKey ident.PersonaKey) []ports.ImportedMessage {
	if oldKey == newKey {
		return msgs
	}
	out := make([]ports.ImportedMessage, len(msgs))
	for i, m := range msgs {
		cpM := m
		cpSwipes := make([]ports.ImportedSwipe, len(m.Swipes))
		for j, sw := range m.Swipes {
			cpSw := sw
			cpSw.CardChanges = remapCardChangePersonaIDs(sw.CardChanges, oldKey, newKey)
			cpSwipes[j] = cpSw
		}
		cpM.Swipes = cpSwipes
		out[i] = cpM
	}
	return out
}

func remapCardChangePersonaIDs(changes []ports.ImportedCardChange, oldKey, newKey ident.PersonaKey) []ports.ImportedCardChange {
	if oldKey == newKey || len(changes) == 0 {
		return changes
	}
	out := make([]ports.ImportedCardChange, len(changes))
	for i, cc := range changes {
		cp := cc
		if cp.Change.TargetKind == story.CardPersona && cp.Change.TargetID == string(oldKey) {
			cp.Change.TargetID = string(newKey)
		}
		if cp.Change.PartnerKind == story.CardPersona && cp.Change.PartnerID == string(oldKey) {
			cp.Change.PartnerID = string(newKey)
		}
		out[i] = cp
	}
	return out
}

func (s *Service) worldsEqual(
	ew world.World,
	eChars []world.Character,
	ePersonas []world.Persona,
	imp ports.WorldImport,
) (bool, error) {
	nw, err := s.normalizeWorldForCompare(ew)
	if err != nil {
		return false, err
	}
	niw, err := s.normalizeWorldForCompare(imp.World)
	if err != nil {
		return false, err
	}
	if !canonicalEqual(nw, niw) {
		return false, nil
	}
	if len(eChars) != len(imp.Characters) || len(ePersonas) != len(imp.Personas) {
		return false, nil
	}
	nc1, err := s.normalizeCharsForCompare(eChars)
	if err != nil {
		return false, err
	}
	nc2, err := s.normalizeCharsForCompare(imp.Characters)
	if err != nil {
		return false, err
	}
	if !canonicalEqual(nc1, nc2) {
		return false, nil
	}
	np1, err := s.normalizePersonasForCompare(ePersonas)
	if err != nil {
		return false, err
	}
	np2, err := s.normalizePersonasForCompare(imp.Personas)
	if err != nil {
		return false, err
	}
	return canonicalEqual(np1, np2), nil
}

func (s *Service) personasEqual(a, b world.Persona) (bool, error) {
	na, err := s.normalizeCardForCompare(a.CardSheet)
	if err != nil {
		return false, err
	}
	nb, err := s.normalizeCardForCompare(b.CardSheet)
	if err != nil {
		return false, err
	}
	return canonicalEqual(na, nb), nil
}

func presetsEqual(a, b preset.Preset) bool {
	ca := a.Clone()
	cb := b.Clone()
	ca.ID, cb.ID = "", ""
	ca.IsDefault, cb.IsDefault = false, false
	ca.Name = strings.TrimSpace(ca.Name)
	cb.Name = strings.TrimSpace(cb.Name)
	return canonicalEqual(ca, cb)
}

func canonicalEqual(a, b any) bool {
	ba, errA := json.Marshal(a)
	bb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return reflect.DeepEqual(a, b)
	}
	return string(ba) == string(bb)
}

func (s *Service) normalizeWorldForCompare(w world.World) (world.World, error) {
	cp := w.Clone()
	cp.Characters = nil
	if cp.Scenarios == nil {
		cp.Scenarios = []world.Scenario{}
	}
	if cp.Map.Regions == nil {
		cp.Map.Regions = []world.Region{}
	}
	if cp.Triggers == nil {
		cp.Triggers = []world.Trigger{}
	}
	for i := range cp.Triggers {
		if cp.Triggers[i].Loads.Characters == nil {
			cp.Triggers[i].Loads.Characters = []ident.CharacterID{}
		}
		if cp.Triggers[i].Loads.Lore == nil {
			cp.Triggers[i].Loads.Lore = []ident.LoreKey{}
		}
	}
	if cp.Lorebook.CharacterModes == nil {
		cp.Lorebook.CharacterModes = []world.CharacterLoadRule{}
	}
	for i := range cp.Lorebook.CharacterModes {
		if cp.Lorebook.CharacterModes[i].Keys == nil {
			cp.Lorebook.CharacterModes[i].Keys = []string{}
		}
	}
	if cp.Lorebook.Entries == nil {
		cp.Lorebook.Entries = []world.LoreEntry{}
	}
	for i := range cp.Lorebook.Entries {
		if cp.Lorebook.Entries[i].Keys == nil {
			cp.Lorebook.Entries[i].Keys = []string{}
		}
	}
	if cp.Objectives == nil {
		cp.Objectives = []world.Objective{}
	}
	for i := range cp.Objectives {
		if cp.Objectives[i].Needs == nil {
			cp.Objectives[i].Needs = []ident.ObjectiveKey{}
		}
		if cp.Objectives[i].Material == nil {
			cp.Objectives[i].Material = []ident.LoreKey{}
		}
		if cp.Objectives[i].Shows == nil {
			cp.Objectives[i].Shows = []ident.RoomID{}
		}
	}
	normRef := func(ref string) (string, error) {
		return catalogue.NormalizeStaticRefForCompare(s.staticImages, ref)
	}
	var err error
	if cp.DefaultRoomImage, err = normRef(cp.DefaultRoomImage); err != nil {
		return world.World{}, err
	}
	if cp.Description, err = world.RewriteMarkdownImages(cp.Description, normRef); err != nil {
		return world.World{}, err
	}
	for ri := range cp.Map.Regions {
		if cp.Map.Regions[ri].Rooms == nil {
			cp.Map.Regions[ri].Rooms = []world.Room{}
		}
		if cp.Map.Regions[ri].TravelDirections == nil {
			cp.Map.Regions[ri].TravelDirections = map[ident.RegionID]string{}
		}
		for rmi := range cp.Map.Regions[ri].Rooms {
			rm := &cp.Map.Regions[ri].Rooms[rmi]
			if rm.Items == nil {
				rm.Items = []string{}
			}
			if rm.Exits == nil {
				rm.Exits = map[string]ident.RoomID{}
			}
			if rm.ImagePath, err = normRef(rm.ImagePath); err != nil {
				return world.World{}, err
			}
		}
	}
	for si := range cp.Scenarios {
		if cp.Scenarios[si].Text, err = world.RewriteMarkdownImages(cp.Scenarios[si].Text, normRef); err != nil {
			return world.World{}, err
		}
		if cp.Scenarios[si].Characters == nil {
			cp.Scenarios[si].Characters = []ident.CharacterID{}
		}
		if cp.Scenarios[si].FiredTriggers == nil {
			cp.Scenarios[si].FiredTriggers = []ident.TriggerKey{}
		}
		if cp.Scenarios[si].Objectives == nil {
			cp.Scenarios[si].Objectives = []ident.ObjectiveKey{}
		}
	}
	return cp, nil
}

func normalizeCardSlice[T any](in []T, norm func(T) (T, error), keyOf func(T) string) ([]T, error) {
	out := make([]T, len(in))
	for i, item := range in {
		cp, err := norm(item)
		if err != nil {
			return nil, err
		}
		out[i] = cp
	}
	slices.SortFunc(out, func(a, b T) int { return strings.Compare(keyOf(a), keyOf(b)) })
	return out, nil
}

func (s *Service) normalizeCharsForCompare(in []world.Character) ([]world.Character, error) {
	return normalizeCardSlice(in, func(c world.Character) (world.Character, error) {
		cp := c.Clone()
		sheet, err := s.normalizeCardForCompare(cp.CardSheet)
		if err != nil {
			return world.Character{}, err
		}
		cp.CardSheet = sheet
		return cp, nil
	}, func(c world.Character) string { return string(c.ID) })
}

func (s *Service) normalizePersonasForCompare(in []world.Persona) ([]world.Persona, error) {
	return normalizeCardSlice(in, func(p world.Persona) (world.Persona, error) {
		cp := p.Clone()
		sheet, err := s.normalizeCardForCompare(cp.CardSheet)
		if err != nil {
			return world.Persona{}, err
		}
		cp.CardSheet = sheet
		return cp, nil
	}, func(p world.Persona) string { return string(p.Key) })
}

func (s *Service) normalizeCardForCompare(cs world.CardSheet) (world.CardSheet, error) {
	cp := cs.Clone()
	if cp.Inventory == nil {
		cp.Inventory = []string{}
	}
	if cp.Relationships == nil {
		cp.Relationships = []world.Relationship{}
	}
	normRef := func(ref string) (string, error) {
		return catalogue.NormalizeStaticRefForCompare(s.staticImages, ref)
	}
	if err := catalogue.RewriteCardImages(&cp, normRef); err != nil {
		return world.CardSheet{}, err
	}
	return cp, nil
}

func chooseCopyCardName(base string, existingNames map[string]bool) string {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		trimmed = "Imported Persona"
	}
	cand := trimmed + " (Copy)"
	if !existingNames[strings.ToLower(cand)] {
		return cand
	}
	for n := 2; ; n++ {
		cand = trimmed + " (Copy " + strconv.Itoa(n) + ")"
		if !existingNames[strings.ToLower(cand)] {
			return cand
		}
	}
}

func chooseCopyPresetID(base string, isTaken func(string) bool) string {
	if !isTaken(base) {
		return base
	}
	for n := 2; ; n++ {
		cand := base + "_" + strconv.Itoa(n)
		if !isTaken(cand) {
			return cand
		}
	}
}

func nextCopyPresetName(siblings []preset.Preset, src preset.Preset) string {
	base := strings.TrimSpace(src.Name) + " (Copy)"
	if preset.NameAvailable(siblings, src.Type, base, "") {
		return base
	}
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s (Copy %d)", strings.TrimSpace(src.Name), n)
		if preset.NameAvailable(siblings, src.Type, cand, "") {
			return cand
		}
	}
}

func chooseUniqueGameName(base string, taken map[string]bool) string {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" {
		trimmed = "imported_game"
	}
	if !taken[trimmed] {
		return trimmed
	}
	for n := 2; ; n++ {
		cand := trimmed + "_" + strconv.Itoa(n)
		if !taken[cand] {
			return cand
		}
	}
}

func exportGameFilename(g story.Game) string {
	src := strings.TrimSpace(g.DisplayName)
	if src == "" {
		src = strings.TrimSpace(g.Name)
	}
	var b strings.Builder
	prevUnderscore := false
	for _, r := range strings.ToLower(src) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevUnderscore = false
		case r == '-' || r == '_':
			b.WriteRune(r)
			prevUnderscore = r == '_'
		case unicode.IsSpace(r) || r == '.':
			if !prevUnderscore && b.Len() > 0 {
				b.WriteByte('_')
				prevUnderscore = true
			}
		}
	}
	slug := strings.Trim(b.String(), "_-")
	if slug == "" {
		slug = "game-" + g.ID.String()
	}
	if len(slug) > 64 {
		slug = strings.Trim(slug[:64], "_-")
		if slug == "" {
			slug = "game-" + g.ID.String()
		}
	}
	return slug + ".zip"
}

func invalidInput(msg string) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, msg)
}
