package views

import (
	"path"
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

// FileName is what the slot shows of the stored path.
func (s CardPortraitSlot) FileName() string {
	if s.StoredPath == "" {
		return ""
	}
	return path.Base(s.StoredPath)
}

type CardPortraitTab struct {
	// Hint says where the pictures show.
	Hint           string
	Slots          []CardPortraitSlot
	PickableImages []PickableImage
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

// RoomSlot is the slot of the image of one Room.
func RoomSlot(stored string, pickable []PickableImage) CardPortraitTab {
	tab := RoomImageSlot(stored, pickable)
	tab.Slots[0].FieldName, tab.Slots[0].UploadFieldName = "image_path", "room_image_upload"
	tab.Slots[0].Label, tab.Slots[0].Hint = "Image", "The background of this Room."
	return tab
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
