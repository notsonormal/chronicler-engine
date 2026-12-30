package views

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type GameCharacterListItem struct {
	TargetKind       story.CardTargetKind
	TargetID         string
	Name             string
	ImageURL         string
	IsPersona        bool
	Present          bool
	HasPlayerChanges bool
	HasStoryChanges  bool
	OpenURL          string
	ControlID        string
}

type GameCharactersDialog struct {
	GameID          ident.GameID
	GameDisplayName string
	WorldName       string
	Items           []GameCharacterListItem
}

type GameCardStoryChange struct {
	ID           ident.CardChangeID
	ReplacedText string
	NewText      string
	Reason       string
	RedoVals     string
}

type GameCardFieldView struct {
	Field               story.CardField
	FieldKey            string
	Label               string
	InputID             string
	InputName           string
	StartingInputName   string
	WorldInputName      string
	Rows                int
	PartnerKind         story.CardTargetKind
	PartnerID           string
	PartnerName         string
	PartnerLabel        string
	IsNewRelationship   bool
	EffectiveText       string
	DraftText           string
	StartingText        string
	WorldText           string
	LastEditor          story.CardFieldEditor
	LastEditorLabel     string
	PriorText           string
	ShowPrior           bool
	WorldChanged        bool
	CanResetToWorld     bool
	ResetVals           string
	LatestAppliedID     ident.CardChangeID
	UndoVals            string
	AppliedStoryChanges []GameCardStoryChange
	UndoneStoryChanges  []GameCardStoryChange
	SkippedStoryChanges []GameCardStoryChange
	HasConflict         bool
	ConflictCurrentText string
	ConflictEditorLabel string
	ConflictWorldText   string
}

type GameCardPartnerOption struct {
	Value string
	Label string
}

type GameRelationshipDraftItem struct {
	PartnerKind       story.CardTargetKind `json:"partner_kind"`
	PartnerID         string               `json:"partner_id"`
	StartingText      string               `json:"starting_text"`
	StartingWorldText *string              `json:"starting_world_text,omitempty"`
	NewText           string               `json:"new_text"`
}

type GameCharacterCard struct {
	GameID            ident.GameID
	GameDisplayName   string
	WorldName         string
	TargetKind        story.CardTargetKind
	TargetID          string
	IsPersona         bool
	Name              string
	ReloadURL         string
	SaveAction        string
	ResetAction       string
	CardChangeAction  string
	BackAction        string
	ErrorBanner       string
	Fields            []GameCardFieldView
	Relationships     []GameCardFieldView
	RelationshipsJSON string
	PartnerOptions    []GameCardPartnerOption
	AllPartnerNames   map[string]string
}

type GameCharacterCardContext struct {
	GameID          ident.GameID
	GameDisplayName string
	WorldName       string
	TargetKind      story.CardTargetKind
	TargetID        string
	PersonaName     string
	OtherCharacters []world.NamedCard
	Meta            story.CardOverlayMetadata
}

type gameCardsContext struct {
	game       story.Game
	world      world.World
	characters []world.Character
	persona    world.Persona
	overlaid   story.OverlaidCards
}

func overlayGameCards(ctx context.Context, r *Reader, gameID ident.GameID) (gameCardsContext, error) {
	game, err := r.store.Game(ctx, gameID)
	if err != nil {
		return gameCardsContext{}, err
	}
	w, err := r.store.World(ctx, game.WorldKey)
	if err != nil {
		return gameCardsContext{}, err
	}
	chars, err := r.store.Characters(ctx, game.WorldKey)
	if err != nil {
		return gameCardsContext{}, err
	}
	persona, err := r.store.Persona(ctx, game.PersonaKey)
	if err != nil {
		return gameCardsContext{}, err
	}
	cardChanges, err := r.store.CardChanges(ctx, gameID)
	if err != nil {
		return gameCardsContext{}, err
	}
	playerChanges, err := r.store.PlayerChanges(ctx, gameID)
	if err != nil {
		return gameCardsContext{}, err
	}
	overlaid := story.OverlayCards(chars, persona, cardChanges, playerChanges, nil)
	return gameCardsContext{
		game:       game,
		world:      w,
		characters: chars,
		persona:    persona,
		overlaid:   overlaid,
	}, nil
}

func metadataChangeSummary(meta story.CardOverlayMetadata) (hasPlayer, hasStory bool) {
	check := func(st story.CardFieldState) {
		if st.PlayerChange != nil && !st.PlayerChange.UseWorld {
			hasPlayer = true
		}
		if len(st.AppliedStoryChanges) > 0 {
			hasStory = true
		}
	}
	for _, st := range meta.Fields {
		check(st)
	}
	for _, st := range meta.Relationships {
		check(st)
	}
	return hasPlayer, hasStory
}

func (r *Reader) GameCharactersDialog(ctx context.Context, gameID ident.GameID) (GameCharactersDialog, error) {
	gc, err := overlayGameCards(ctx, r, gameID)
	if err != nil {
		return GameCharactersDialog{}, err
	}
	var presentIDs []ident.CharacterID
	win, err := r.store.StoryWindow(ctx, gameID, ports.StoryWindowQuery{Limit: 1})
	if err != nil {
		return GameCharactersDialog{}, err
	}
	if len(win.Messages) > 0 {
		presentIDs = activeSwipe(win.Messages[len(win.Messages)-1]).State.CharactersPresent
	}
	pPlayer, pStory := metadataChangeSummary(gc.overlaid.PersonaMeta)
	var pImg string
	if img := gc.persona.PreferredImage(); img != "" {
		pImg = PreviewURLFor(img)
	}
	items := make([]GameCharacterListItem, 0, 1+len(gc.overlaid.CharacterMeta))
	items = append(items, GameCharacterListItem{
		TargetKind:       story.CardPersona,
		Name:             gc.overlaid.PersonaMeta.Name,
		ImageURL:         pImg,
		IsPersona:        true,
		HasPlayerChanges: pPlayer,
		HasStoryChanges:  pStory,
		OpenURL:          "/fragment/game/persona",
		ControlID:        "game-character-open-persona",
	})
	charImages := make(map[string]string, len(gc.characters))
	for _, ch := range gc.characters {
		if img := ch.PreferredImage(); img != "" {
			charImages[string(ch.ID)] = PreviewURLFor(img)
		}
	}
	for _, meta := range gc.overlaid.CharacterMeta {
		cPlayer, cStory := metadataChangeSummary(meta)
		items = append(items, GameCharacterListItem{
			TargetKind:       story.CardCharacter,
			TargetID:         meta.TargetID,
			Name:             meta.Name,
			ImageURL:         charImages[meta.TargetID],
			Present:          slices.Contains(presentIDs, ident.CharacterID(meta.TargetID)),
			HasPlayerChanges: cPlayer,
			HasStoryChanges:  cStory,
			OpenURL:          "/fragment/game/characters/" + meta.TargetID,
			ControlID:        "game-character-open-" + meta.TargetID,
		})
	}
	return GameCharactersDialog{
		GameID:          gameID,
		GameDisplayName: gc.game.DisplayName,
		WorldName:       gc.world.Name,
		Items:           items,
	}, nil
}

func (r *Reader) GameCharacterCard(ctx context.Context, gameID ident.GameID, kind story.CardTargetKind, targetID string) (GameCharacterCard, error) {
	gc, err := overlayGameCards(ctx, r, gameID)
	if err != nil {
		return GameCharacterCard{}, err
	}
	if kind == story.CardPersona {
		targetID = ""
	}
	meta, ok := gc.overlaid.Card(kind, targetID)
	if !ok {
		return GameCharacterCard{}, fmt.Errorf("%w: Character not found in this World", errtext.ErrNotFound)
	}
	others := make([]world.NamedCard, 0, len(gc.characters))
	for _, ch := range gc.characters {
		if kind == story.CardCharacter && string(ch.ID) == targetID {
			continue
		}
		others = append(others, world.NamedCard{Key: string(ch.ID), Name: ch.Name})
	}
	return BuildGameCharacterCard(GameCharacterCardContext{
		GameID:          gameID,
		GameDisplayName: gc.game.DisplayName,
		WorldName:       gc.world.Name,
		TargetKind:      kind,
		TargetID:        targetID,
		PersonaName:     gc.overlaid.PersonaMeta.Name,
		OtherCharacters: others,
		Meta:            meta,
	})
}

func editorDisplayLabel(ed story.CardFieldEditor) string {
	switch ed {
	case story.EditorPlayer:
		return "Changed by you"
	case story.EditorStory:
		return "Changed by the story"
	case story.EditorWorld:
		return ""
	default:
		return ""
	}
}

func marshalVals(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func cardChangeVals(
	targetKind story.CardTargetKind,
	targetID string,
	id ident.CardChangeID,
	undone bool,
	startingText string,
) (string, error) {
	return marshalVals(struct {
		TargetKind   story.CardTargetKind `json:"target_kind"`
		TargetID     string               `json:"target_id"`
		CardChangeID ident.CardChangeID   `json:"card_change_id"`
		Undone       bool                 `json:"undone"`
		StartingText *string              `json:"starting_text"`
	}{
		TargetKind:   targetKind,
		TargetID:     targetID,
		CardChangeID: id,
		Undone:       undone,
		StartingText: &startingText,
	})
}

func populateCardFieldView(
	fv *GameCardFieldView,
	targetKind story.CardTargetKind,
	targetID string,
	st story.CardFieldState,
) error {
	worldCopy := st.WorldText
	resetVals, err := marshalVals(struct {
		TargetKind        story.CardTargetKind `json:"target_kind"`
		TargetID          string               `json:"target_id"`
		Field             story.CardField      `json:"field"`
		PartnerKind       story.CardTargetKind `json:"partner_kind,omitempty"`
		PartnerID         string               `json:"partner_id,omitempty"`
		StartingText      string               `json:"starting_text"`
		StartingWorldText *string              `json:"starting_world_text"`
	}{
		TargetKind:        targetKind,
		TargetID:          targetID,
		Field:             st.Field,
		PartnerKind:       st.PartnerKind,
		PartnerID:         st.PartnerID,
		StartingText:      st.EffectiveText,
		StartingWorldText: &worldCopy,
	})
	if err != nil {
		return err
	}
	var undoVals string
	if st.LatestAppliedID != 0 {
		undoVals, err = cardChangeVals(targetKind, targetID, st.LatestAppliedID, true, st.EffectiveText)
		if err != nil {
			return err
		}
	}
	applied := make([]GameCardStoryChange, 0, len(st.AppliedStoryChanges))
	for _, cc := range st.AppliedStoryChanges {
		applied = append(applied, GameCardStoryChange{
			ID:           cc.ID,
			ReplacedText: cc.ReplacedText,
			NewText:      cc.NewText,
		})
	}
	undone := make([]GameCardStoryChange, 0, len(st.UndoneStoryChanges))
	for _, cc := range st.UndoneStoryChanges {
		redoVals, err := cardChangeVals(targetKind, targetID, cc.ID, false, st.EffectiveText)
		if err != nil {
			return err
		}
		undone = append(undone, GameCardStoryChange{
			ID:           cc.ID,
			ReplacedText: cc.ReplacedText,
			NewText:      cc.NewText,
			RedoVals:     redoVals,
		})
	}
	skipped := make([]GameCardStoryChange, 0, len(st.SkippedStoryChanges))
	for _, sk := range st.SkippedStoryChanges {
		skipped = append(skipped, GameCardStoryChange{
			ID:           sk.Change.ID,
			ReplacedText: sk.Change.ReplacedText,
			NewText:      sk.Change.NewText,
			Reason:       sk.Reason,
		})
	}
	fieldKey := string(st.Field)
	if st.Field == story.FieldRelationship {
		fieldKey = fmt.Sprintf("relationship:%s:%s", st.PartnerKind, st.PartnerID)
	}
	fv.Field = st.Field
	fv.FieldKey = fieldKey
	fv.PartnerKind = st.PartnerKind
	fv.PartnerID = st.PartnerID
	fv.PartnerName = st.PartnerName
	fv.EffectiveText = st.EffectiveText
	fv.DraftText = st.EffectiveText
	fv.StartingText = st.EffectiveText
	fv.WorldText = st.WorldText
	fv.LastEditor = st.LastEditor
	fv.LastEditorLabel = editorDisplayLabel(st.LastEditor)
	fv.PriorText = st.PriorText
	fv.ShowPrior = st.LastEditor != story.EditorWorld
	fv.WorldChanged = st.WorldChanged
	fv.CanResetToWorld = st.LastEditor != story.EditorWorld || len(st.AppliedStoryChanges) > 0
	fv.ResetVals = resetVals
	fv.LatestAppliedID = st.LatestAppliedID
	fv.UndoVals = undoVals
	fv.AppliedStoryChanges = applied
	fv.UndoneStoryChanges = undone
	fv.SkippedStoryChanges = skipped
	return nil
}

func BuildGameCharacterCard(ctx GameCharacterCardContext) (GameCharacterCard, error) {
	isPersona := ctx.TargetKind == story.CardPersona
	reloadURL := "/fragment/game/persona"
	if !isPersona {
		reloadURL = "/fragment/game/characters/" + ctx.TargetID
	}

	scalarField := func(inputName, startName, worldName, inputID, label string, rows int, field story.CardField) (GameCardFieldView, error) {
		st, _ := ctx.Meta.Field(field, "", "")
		fv := GameCardFieldView{
			Label:             label,
			InputID:           inputID,
			InputName:         inputName,
			StartingInputName: startName,
			WorldInputName:    worldName,
			Rows:              rows,
		}
		if err := populateCardFieldView(&fv, ctx.TargetKind, ctx.TargetID, st); err != nil {
			return GameCardFieldView{}, err
		}
		return fv, nil
	}

	fields := make([]GameCardFieldView, 0, 5)
	for _, build := range []func() (GameCardFieldView, error){
		func() (GameCardFieldView, error) {
			return scalarField("description", "starting_description", "starting_world_description", "game-card-description", "Description", 4, story.FieldDescription)
		},
		func() (GameCardFieldView, error) {
			return scalarField("personality", "starting_personality", "starting_world_personality", "game-card-personality", "Personality", 3, story.FieldPersonality)
		},
		func() (GameCardFieldView, error) {
			return scalarField("scenario", "starting_scenario", "starting_world_scenario", "game-card-scenario", "Scenario", 3, story.FieldScenario)
		},
		func() (GameCardFieldView, error) {
			return scalarField("example_dialogue", "starting_example_dialogue", "starting_world_example_dialogue", "game-card-example-dialogue", "Example dialogue", 3, story.FieldExampleDialogue)
		},
		func() (GameCardFieldView, error) {
			return scalarField("secrets", "starting_secrets", "starting_world_secrets", "game-card-secrets", "Secrets", 3, story.FieldSecrets)
		},
	} {
		fv, err := build()
		if err != nil {
			return GameCharacterCard{}, err
		}
		fields = append(fields, fv)
	}

	partnerValue := func(kind story.CardTargetKind, id string) string {
		if kind == story.CardPersona {
			return string(story.CardPersona)
		}
		return string(story.CardCharacter) + ":" + id
	}

	rels := make([]GameCardFieldView, 0, len(ctx.Meta.Relationships))
	draftRels := make([]GameRelationshipDraftItem, 0, len(ctx.Meta.Relationships))
	presentPartners := make(map[string]bool, len(ctx.Meta.Relationships))
	for _, rel := range ctx.Meta.Relationships {
		st, _ := ctx.Meta.Field(story.FieldRelationship, rel.PartnerKind, rel.PartnerID)
		var fv GameCardFieldView
		if err := populateCardFieldView(&fv, ctx.TargetKind, ctx.TargetID, st); err != nil {
			return GameCharacterCard{}, err
		}
		if st.PartnerKind == story.CardPersona {
			fv.PartnerLabel = "Persona"
		} else {
			fv.PartnerLabel = "Character"
		}
		rels = append(rels, fv)
		presentPartners[partnerValue(st.PartnerKind, st.PartnerID)] = true
		worldCopy := st.WorldText
		draftRels = append(draftRels, GameRelationshipDraftItem{
			PartnerKind:       st.PartnerKind,
			PartnerID:         st.PartnerID,
			StartingText:      st.EffectiveText,
			StartingWorldText: &worldCopy,
			NewText:           st.EffectiveText,
		})
	}

	rawRels, err := json.Marshal(draftRels)
	if err != nil {
		return GameCharacterCard{}, err
	}

	partnerOpts := make([]GameCardPartnerOption, 0, len(ctx.OtherCharacters)+1)
	allPartnerNames := make(map[string]string, len(ctx.OtherCharacters)+1)
	if !isPersona {
		pVal := partnerValue(story.CardPersona, "")
		allPartnerNames[pVal] = ctx.PersonaName + " (Persona)"
		if !presentPartners[pVal] {
			partnerOpts = append(partnerOpts, GameCardPartnerOption{
				Value: pVal,
				Label: ctx.PersonaName + " (Persona)",
			})
		}
	}
	for _, other := range ctx.OtherCharacters {
		cVal := partnerValue(story.CardCharacter, other.Key)
		allPartnerNames[cVal] = other.Name
		if !presentPartners[cVal] {
			partnerOpts = append(partnerOpts, GameCardPartnerOption{
				Value: cVal,
				Label: other.Name,
			})
		}
	}

	return GameCharacterCard{
		GameID:            ctx.GameID,
		GameDisplayName:   ctx.GameDisplayName,
		WorldName:         ctx.WorldName,
		TargetKind:        ctx.TargetKind,
		TargetID:          ctx.TargetID,
		IsPersona:         isPersona,
		Name:              ctx.Meta.Name,
		ReloadURL:         reloadURL,
		SaveAction:        "/game/characters/save",
		ResetAction:       "/game/characters/reset",
		CardChangeAction:  "/game/characters/card-change",
		BackAction:        "/fragment/game/characters",
		Fields:            fields,
		Relationships:     rels,
		RelationshipsJSON: string(rawRels),
		PartnerOptions:    partnerOpts,
		AllPartnerNames:   allPartnerNames,
	}, nil
}

// ApplyConflictAndDraft overlays the player's submitted drafts and any concurrent edit
// conflicts onto a freshly read GameCharacterCard so the dialog keeps typed text and shows
// the new current text beside it.
func (c *GameCharacterCard) ApplyConflictAndDraft(
	errorBanner string,
	conflicts []jobspec.CardFieldConflict,
	scalarDrafts map[story.CardField]string,
	relDrafts []GameRelationshipDraftItem,
) error {
	c.ErrorBanner = errorBanner
	bySlot := make(map[string]jobspec.CardFieldConflict, len(conflicts))
	slotKey := func(field story.CardField, partnerKind story.CardTargetKind, partnerID string) string {
		if partnerKind == story.CardPersona {
			partnerID = ""
		}
		return fmt.Sprintf("%s:%s:%s", story.CanonicalCardField(field), partnerKind, partnerID)
	}
	for _, cf := range conflicts {
		bySlot[slotKey(cf.Field, cf.PartnerKind, cf.PartnerID)] = cf
	}
	for i := range c.Fields {
		f := &c.Fields[i]
		if draft, ok := scalarDrafts[f.Field]; ok {
			f.DraftText = draft
		}
		if cf, ok := bySlot[slotKey(f.Field, "", "")]; ok {
			f.HasConflict = true
			f.ConflictCurrentText = cf.CurrentText
			f.ConflictEditorLabel = editorDisplayLabel(cf.LastEditor)
			if f.ConflictEditorLabel == "" {
				f.ConflictEditorLabel = "World"
			}
			f.ConflictWorldText = cf.WorldText
		}
	}

	relByKey := make(map[string]int, len(c.Relationships))
	for i := range c.Relationships {
		r := &c.Relationships[i]
		relByKey[slotKey(story.FieldRelationship, r.PartnerKind, r.PartnerID)] = i
	}
	partnerNameMap := make(map[string]string, len(c.AllPartnerNames)+len(c.PartnerOptions))
	for k, v := range c.AllPartnerNames {
		partnerNameMap[k] = v
	}
	for _, opt := range c.PartnerOptions {
		if _, ok := partnerNameMap[opt.Value]; !ok {
			partnerNameMap[opt.Value] = opt.Label
		}
	}
	for _, d := range relDrafts {
		k := slotKey(story.FieldRelationship, d.PartnerKind, d.PartnerID)
		if idx, ok := relByKey[k]; ok {
			c.Relationships[idx].DraftText = d.NewText
		} else if d.PartnerKind != "" {
			optKey := string(d.PartnerKind)
			if d.PartnerKind == story.CardCharacter {
				optKey += ":" + d.PartnerID
			}
			name := partnerNameMap[optKey]
			if name == "" {
				name = d.PartnerID
			}
			pLabel := "Character"
			if d.PartnerKind == story.CardPersona {
				pLabel = "Persona"
			}
			c.Relationships = append(c.Relationships, GameCardFieldView{
				Field:             story.FieldRelationship,
				FieldKey:          fmt.Sprintf("relationship:%s:%s", d.PartnerKind, d.PartnerID),
				PartnerKind:       d.PartnerKind,
				PartnerID:         d.PartnerID,
				PartnerName:       name,
				PartnerLabel:      pLabel,
				IsNewRelationship: true,
				DraftText:         d.NewText,
				StartingText:      "",
				WorldText:         "",
				LastEditor:        story.EditorWorld,
			})
			relByKey[k] = len(c.Relationships) - 1
		}
	}
	for i := range c.Relationships {
		r := &c.Relationships[i]
		if cf, ok := bySlot[slotKey(story.FieldRelationship, r.PartnerKind, r.PartnerID)]; ok {
			r.HasConflict = true
			r.ConflictCurrentText = cf.CurrentText
			r.ConflictEditorLabel = editorDisplayLabel(cf.LastEditor)
			if r.ConflictEditorLabel == "" {
				r.ConflictEditorLabel = "World"
			}
			r.ConflictWorldText = cf.WorldText
		}
	}

	nextDraftJSON := make([]GameRelationshipDraftItem, 0, len(c.Relationships))
	for _, r := range c.Relationships {
		var worldPtr *string
		if !r.IsNewRelationship {
			w := r.WorldText
			worldPtr = &w
		}
		nextDraftJSON = append(nextDraftJSON, GameRelationshipDraftItem{
			PartnerKind:       r.PartnerKind,
			PartnerID:         r.PartnerID,
			StartingText:      r.StartingText,
			StartingWorldText: worldPtr,
			NewText:           r.DraftText,
		})
	}
	raw, err := json.Marshal(nextDraftJSON)
	if err != nil {
		return err
	}
	c.RelationshipsJSON = string(raw)
	return nil
}
