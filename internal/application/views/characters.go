package views

import (
	"encoding/json"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	worldTargetPrefix = "world:"
	freeTargetValue   = "free"
)

type PickableImage struct {
	Path  string
	URL   string
	Label string
}

type CardPortraitSlot struct {
	FieldName       string
	UploadFieldName string
	Label           string
	StoredPath      string
	PreviewURL      string
	// Hint says where this one picture shows.
	Hint string
}

type CardSheetFields struct {
	IDPrefix     string
	KeyFieldName string
	IsEdit       bool
	Key          string
	Sheet        world.CardSheet
}

type CardPortraitTab struct {
	// Hint says where the pictures show.
	Hint           string
	Slots          []CardPortraitSlot
	PickableImages []PickableImage
}

type RelationshipRow struct {
	WithKey     string
	WithPersona bool
	StaticText  string
	Missing     bool
}

type CharacterForm struct {
	IsEdit            bool
	TitleName         string
	WorldName         string
	FormAction        string
	Key               string
	SheetFields       CardSheetFields
	InventoryText     string
	RelationshipsJSON string
	Relationships     []RelationshipRow
	OtherCharacters   []world.NamedCard
	PortraitTab       CardPortraitTab
	Triggers          []string
	SubmitLabel       string
}

type CharacterDeleteConfirm struct {
	WorldName          string
	CharacterKey       string
	CharacterName      string
	GameCount          int
	ScenarioNames      []string
	TriggerNames       []string
	UnloadedNames      []string
	LoadRule           bool
	DeletedNames       []string
	RelationshipOwners []string
	DeleteAction       string
	SubmitLabel        string
}

type CopyTargetOption struct {
	Value string
	Label string
}

type CopyDialog struct {
	KindLabel    string
	SourceName   string
	SourcePlace  string
	SourceKey    string
	FormAction   string
	Targets      []CopyTargetOption
	EmptyMessage string
	ActionLabel  string
}

// RoomImageSlot is the slot of the Default Room Image of a World, which works as a portrait slot does.
func RoomImageSlot(stored string, pickable []PickableImage) CardPortraitTab {
	slot := CardPortraitSlot{
		FieldName: "default_room_image", UploadFieldName: "room_image_upload", Label: "Default Room Image",
		StoredPath: stored, PreviewURL: PreviewURLFor(stored), Hint: "The background of a Room that has no image of its own.",
	}
	return CardPortraitTab{
		Slots:          []CardPortraitSlot{slot},
		PickableImages: pickable,
	}
}

func BuildCardPortraitTab(sheet world.CardSheet, pickable []PickableImage) CardPortraitTab {
	slot := func(fieldName, uploadFieldName, label, stored string) CardPortraitSlot {
		preview := ""
		if stored != "" {
			preview = PreviewURLFor(stored)
		}
		return CardPortraitSlot{
			FieldName:       fieldName,
			UploadFieldName: uploadFieldName,
			Label:           label,
			StoredPath:      stored,
			PreviewURL:      preview,
		}
	}
	return CardPortraitTab{
		Hint: "The play portrait strip shows the headshot if set, otherwise the profile picture.",
		Slots: []CardPortraitSlot{
			slot("headshot_image", "headshot_upload", "Headshot", sheet.HeadshotImage),
			slot("profile_image", "profile_upload", "Profile picture", sheet.ProfileImage),
		},
		PickableImages: pickable,
	}
}

func BuildCharacterForm(ctx catalogue.CharacterFormContext, pickable []PickableImage) (CharacterForm, error) {
	isEdit := ctx.Character != nil
	submitLabel := "Create Character"
	formAction := "/worlds/" + string(ctx.WorldKey) + "/characters"
	var card world.Character
	if isEdit {
		card = *ctx.Character
		submitLabel = "Save"
		formAction += "/" + string(card.ID)
	}
	known := make(map[string]bool, len(ctx.OtherCharacters))
	for _, other := range ctx.OtherCharacters {
		known[other.Key] = true
	}
	rows := make([]RelationshipRow, len(card.Relationships))
	for i, rel := range card.Relationships {
		if rel.WithPersona {
			rows[i] = RelationshipRow{
				WithPersona: true,
				StaticText:  rel.Static,
			}
			continue
		}
		withKey := string(rel.With)
		rows[i] = RelationshipRow{
			WithKey:    withKey,
			StaticText: rel.Static,
			Missing:    !known[withKey],
		}
	}
	rels := card.Relationships
	if rels == nil {
		rels = []world.Relationship{}
	}
	rawRels, err := json.Marshal(rels)
	if err != nil {
		return CharacterForm{}, err
	}
	return CharacterForm{
		IsEdit:     isEdit,
		TitleName:  card.Name,
		WorldName:  ctx.WorldName,
		FormAction: formAction,
		Key:        string(card.ID),
		SheetFields: CardSheetFields{
			IDPrefix:     "character",
			KeyFieldName: "id",
			IsEdit:       isEdit,
			Key:          string(card.ID),
			Sheet:        card.CardSheet,
		},
		InventoryText:     strings.Join(card.Inventory, "\n"),
		RelationshipsJSON: string(rawRels),
		Relationships:     rows,
		OtherCharacters:   ctx.OtherCharacters,
		PortraitTab:       BuildCardPortraitTab(card.CardSheet, pickable),
		Triggers:          ctx.Triggers,
		SubmitLabel:       submitLabel,
	}, nil
}

func BuildCharacterDeleteConfirm(impact catalogue.CharacterDeleteImpact) CharacterDeleteConfirm {
	wk, ck := string(impact.WorldKey), string(impact.CharacterKey)
	return CharacterDeleteConfirm{
		WorldName:          impact.WorldName,
		CharacterKey:       ck,
		CharacterName:      impact.CharacterName,
		GameCount:          impact.GameCount,
		ScenarioNames:      impact.ScenarioNames,
		TriggerNames:       impact.TriggerNames,
		UnloadedNames:      impact.UnloadedNames,
		LoadRule:           impact.LoadRule,
		DeletedNames:       impact.DeletedNames,
		RelationshipOwners: impact.RelationshipOwners,
		DeleteAction:       "/worlds/" + wk + "/characters/" + ck + "/delete",
		SubmitLabel:        "Delete " + impact.CharacterName,
	}
}

func BuildCharacterCopyDialog(ctx catalogue.CopyContext) CopyDialog {
	wk := string(ctx.SourcePlace.WorldKey)
	return buildCopyDialog(
		ctx,
		"Character",
		"Character of "+ctx.SourcePlace.WorldName,
		"/worlds/"+wk+"/characters/"+ctx.SourceKey+"/copy",
		"There is no other World to copy "+ctx.SourceName+" to. Create another World first.",
		"Copy Character",
	)
}

func buildCopyDialog(ctx catalogue.CopyContext, kindLabel, sourcePlace, formAction, emptyMessage, actionLabel string) CopyDialog {
	targets := make([]CopyTargetOption, len(ctx.Targets))
	for i, target := range ctx.Targets {
		val := freeTargetValue
		if target.WorldKey != "" {
			val = worldTargetPrefix + string(target.WorldKey)
		}
		targets[i] = CopyTargetOption{Value: val, Label: target.Label}
	}
	return CopyDialog{
		KindLabel:    kindLabel,
		SourceName:   ctx.SourceName,
		SourcePlace:  sourcePlace,
		SourceKey:    ctx.SourceKey,
		FormAction:   formAction,
		Targets:      targets,
		EmptyMessage: emptyMessage,
		ActionLabel:  actionLabel,
	}
}

func ParseCopyTarget(raw string) (worldKey ident.WorldKey, isFree bool, err error) {
	if raw == freeTargetValue {
		return "", true, nil
	}
	if key, ok := strings.CutPrefix(raw, worldTargetPrefix); ok && key != "" {
		return ident.WorldKey(key), false, nil
	}
	return "", false, errtext.New("Choose where to copy to")
}

func ParseCopyTargetWorldKey(raw string) (ident.WorldKey, error) {
	wk, isFree, err := ParseCopyTarget(raw)
	if err != nil {
		return "", err
	}
	if isFree {
		return "", errtext.New("Choose a World to copy to")
	}
	return wk, nil
}
