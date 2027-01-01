package views

import (
	"context"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type GameCharacterPreview struct {
	Name        string
	ImageURL    string
	Description string
	Personality string
	Inventory   string
}

type GameCardStoryChange struct {
	ID           ident.CardChangeID
	ReplacedText string
	NewText      string
	Reason       string
}

type GameCardFieldView struct {
	Field               story.CardField
	PartnerKind         story.CardTargetKind
	PartnerID           ident.CharacterID
	PartnerName         string
	IsNewRelationship   bool
	EffectiveText       string
	UnsavedText         string
	StartingText        string
	WorldText           string
	LastEditor          story.CardFieldEditor
	PriorText           string
	ShowPrior           bool
	WorldChanged        bool
	CanResetToWorld     bool
	LatestAppliedID     ident.CardChangeID
	AppliedStoryChanges []GameCardStoryChange
	UndoneStoryChanges  []GameCardStoryChange
	SkippedStoryChanges []GameCardStoryChange
	HasConflict         bool
	ConflictCurrentText string
	ConflictLastEditor  story.CardFieldEditor
	ConflictWorldText   string
}

type GameCardPartnerOption struct {
	Kind story.CardTargetKind
	ID   ident.CharacterID
	Name string
}

type GameRelationshipUnsavedItem struct {
	PartnerKind       story.CardTargetKind `json:"partner_kind"`
	PartnerID         ident.CharacterID    `json:"partner_id"`
	StartingText      string               `json:"starting_text"`
	StartingWorldText *string              `json:"starting_world_text,omitempty"`
	NewText           string               `json:"new_text"`
}

type partnerKey struct {
	kind story.CardTargetKind
	id   ident.CharacterID
}

type GameCharacterCard struct {
	GameID          ident.GameID
	GameDisplayName string
	WorldName       string
	TargetKind      story.CardTargetKind
	TargetID        ident.CharacterID
	IsPersona       bool
	Name            string
	ErrorBanner     string
	Fields          []GameCardFieldView
	Relationships   []GameCardFieldView
	PartnerOptions  []GameCardPartnerOption
	allPartnerNames map[partnerKey]string
}

type GameCharacterCardContext struct {
	GameID          ident.GameID
	GameDisplayName string
	WorldName       string
	TargetKind      story.CardTargetKind
	TargetID        ident.CharacterID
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

func (r *Reader) GameCharacterPreview(ctx context.Context, gameID ident.GameID, charID ident.CharacterID) (GameCharacterPreview, error) {
	gc, err := overlayGameCards(ctx, r, gameID)
	if err != nil {
		return GameCharacterPreview{}, err
	}
	var found *world.Character
	for i := range gc.overlaid.Characters {
		if gc.overlaid.Characters[i].ID == charID {
			found = &gc.overlaid.Characters[i]
			break
		}
	}
	if found == nil {
		return GameCharacterPreview{}, fmt.Errorf("%w: Character not found in this World", errtext.ErrNotFound)
	}
	imgPath := found.ProfileImage
	if imgPath == "" {
		imgPath = found.HeadshotImage
	}
	personaLabel := story.PersonaLabel(gc.persona.Name)
	expand := func(s string) string {
		return strings.TrimSpace(preset.ReplaceUserPlaceholder(s, personaLabel))
	}
	return GameCharacterPreview{
		Name:        found.Name,
		ImageURL:    PreviewURLFor(imgPath),
		Description: expand(found.Description),
		Personality: expand(found.Personality),
		Inventory:   expand(strings.Join(found.Inventory, "\n")),
	}, nil
}

func (r *Reader) GameCharacterCard(ctx context.Context, gameID ident.GameID, kind story.CardTargetKind, targetID ident.CharacterID) (GameCharacterCard, error) {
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
		if kind == story.CardCharacter && ch.ID == targetID {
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
	}), nil
}

func buildCardFieldView(st story.CardFieldState) GameCardFieldView {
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
		undone = append(undone, GameCardStoryChange{
			ID:           cc.ID,
			ReplacedText: cc.ReplacedText,
			NewText:      cc.NewText,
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
	return GameCardFieldView{
		Field:               st.Field,
		PartnerKind:         st.PartnerKind,
		PartnerID:           st.PartnerID,
		PartnerName:         st.PartnerName,
		EffectiveText:       st.EffectiveText,
		UnsavedText:         st.EffectiveText,
		StartingText:        st.EffectiveText,
		WorldText:           st.WorldText,
		LastEditor:          st.LastEditor,
		PriorText:           st.PriorText,
		ShowPrior:           st.LastEditor != story.EditorWorld,
		WorldChanged:        st.WorldChanged,
		CanResetToWorld:     st.LastEditor != story.EditorWorld || len(st.AppliedStoryChanges) > 0,
		LatestAppliedID:     st.LatestAppliedID,
		AppliedStoryChanges: applied,
		UndoneStoryChanges:  undone,
		SkippedStoryChanges: skipped,
	}
}

func BuildGameCharacterCard(ctx GameCharacterCardContext) GameCharacterCard {
	isPersona := ctx.TargetKind == story.CardPersona
	fields := make([]GameCardFieldView, 0, len(story.PlayerEditableFields)-1)
	for _, field := range story.PlayerEditableFields {
		if field == story.FieldRelationship {
			continue
		}
		st, _ := ctx.Meta.Field(field, "", "")
		fields = append(fields, buildCardFieldView(st))
	}

	rels := make([]GameCardFieldView, 0, len(ctx.Meta.Relationships))
	presentPartners := make(map[partnerKey]bool, len(ctx.Meta.Relationships))
	for _, rel := range ctx.Meta.Relationships {
		st, _ := ctx.Meta.Field(story.FieldRelationship, rel.PartnerKind, rel.PartnerID)
		rels = append(rels, buildCardFieldView(st))
		presentPartners[partnerKey{kind: st.PartnerKind, id: st.PartnerID}] = true
	}

	partnerOpts := make([]GameCardPartnerOption, 0, len(ctx.OtherCharacters)+1)
	allPartnerNames := make(map[partnerKey]string, len(ctx.OtherCharacters)+1)
	if !isPersona {
		pk := partnerKey{kind: story.CardPersona}
		allPartnerNames[pk] = ctx.PersonaName
		if !presentPartners[pk] {
			partnerOpts = append(partnerOpts, GameCardPartnerOption{
				Kind: story.CardPersona,
				Name: ctx.PersonaName,
			})
		}
	}
	for _, other := range ctx.OtherCharacters {
		pk := partnerKey{kind: story.CardCharacter, id: ident.CharacterID(other.Key)}
		allPartnerNames[pk] = other.Name
		if !presentPartners[pk] {
			partnerOpts = append(partnerOpts, GameCardPartnerOption{
				Kind: story.CardCharacter,
				ID:   pk.id,
				Name: other.Name,
			})
		}
	}

	return GameCharacterCard{
		GameID:          ctx.GameID,
		GameDisplayName: ctx.GameDisplayName,
		WorldName:       ctx.WorldName,
		TargetKind:      ctx.TargetKind,
		TargetID:        ctx.TargetID,
		IsPersona:       isPersona,
		Name:            ctx.Meta.Name,
		Fields:          fields,
		Relationships:   rels,
		PartnerOptions:  partnerOpts,
		allPartnerNames: allPartnerNames,
	}
}

func (c *GameCharacterCard) ApplyConflictAndUnsaved(
	errorBanner string,
	conflicts []jobspec.CardFieldConflict,
	scalarUnsaved map[story.CardField]string,
	relUnsaved []GameRelationshipUnsavedItem,
) {
	c.ErrorBanner = errorBanner
	bySlot := make(map[string]jobspec.CardFieldConflict, len(conflicts))
	slotKey := func(field story.CardField, partnerKind story.CardTargetKind, partnerID ident.CharacterID) string {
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
		if unsaved, ok := scalarUnsaved[f.Field]; ok {
			f.UnsavedText = unsaved
		}
		if cf, ok := bySlot[slotKey(f.Field, "", "")]; ok {
			f.HasConflict = true
			f.ConflictCurrentText = cf.CurrentText
			f.ConflictLastEditor = cf.LastEditor
			f.ConflictWorldText = cf.WorldText
		}
	}

	relByKey := make(map[string]int, len(c.Relationships))
	for i := range c.Relationships {
		r := &c.Relationships[i]
		relByKey[slotKey(story.FieldRelationship, r.PartnerKind, r.PartnerID)] = i
	}
	partnerNameMap := make(map[partnerKey]string, len(c.allPartnerNames)+len(c.PartnerOptions))
	for k, v := range c.allPartnerNames {
		partnerNameMap[k] = v
	}
	for _, opt := range c.PartnerOptions {
		pk := partnerKey{kind: opt.Kind, id: opt.ID}
		if _, ok := partnerNameMap[pk]; !ok {
			partnerNameMap[pk] = opt.Name
		}
	}
	for _, d := range relUnsaved {
		k := slotKey(story.FieldRelationship, d.PartnerKind, d.PartnerID)
		if idx, ok := relByKey[k]; ok {
			c.Relationships[idx].UnsavedText = d.NewText
		} else if d.PartnerKind != "" {
			pk := partnerKey{kind: d.PartnerKind, id: d.PartnerID}
			if d.PartnerKind == story.CardPersona {
				pk.id = ""
			}
			name := partnerNameMap[pk]
			if name == "" {
				name = string(d.PartnerID)
			}
			c.Relationships = append(c.Relationships, GameCardFieldView{
				Field:             story.FieldRelationship,
				PartnerKind:       d.PartnerKind,
				PartnerID:         d.PartnerID,
				PartnerName:       name,
				IsNewRelationship: true,
				UnsavedText:       d.NewText,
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
			r.ConflictLastEditor = cf.LastEditor
			r.ConflictWorldText = cf.WorldText
		}
	}
}
