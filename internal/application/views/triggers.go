package views

import (
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// OperatorOption pairs a RequirementOperator with its form wire value and display phrase.
type OperatorOption struct {
	Operator  world.RequirementOperator
	FormValue string
	Phrase    string
}

var operatorWords = []OperatorOption{
	{Operator: world.OperatorEq, FormValue: "Eq", Phrase: "exactly"},
	{Operator: world.OperatorLt, FormValue: "Lt", Phrase: "fewer than"},
	{Operator: world.OperatorGte, FormValue: "Gte", Phrase: "at least"},
}

// OperatorFromFormValue resolves a Trigger form operator value ("Eq", "Lt", "Gte").
func OperatorFromFormValue(value string) (world.RequirementOperator, bool) {
	for _, opt := range operatorWords {
		if opt.FormValue == value {
			return opt.Operator, true
		}
	}
	return "", false
}

// RoomOptionGroup groups Rooms under one named Region for the Trigger Room select.
type RoomOptionGroup struct {
	RegionName string
	Rooms      []ChoiceOption
}

// TriggerForm is the read model of the New Trigger / Edit Trigger dialog.
type TriggerForm struct {
	IsEdit             bool
	WorldName          string
	FormAction         string
	Key                string
	Name               string
	Direction          string
	NoCharactersOption bool
	CharacterOptions   []ChoiceOption
	OperatorOptions    []ChoiceOption
	Threshold          int
	AnyRoomSelected    bool
	MissingRoom        string
	RoomGroups         []RoomOptionGroup
	Repeat             bool
	Flags              []TriggerFlag
}

// BuildTriggerForm prepares the read model for creating or editing a Trigger.
func BuildTriggerForm(formCtx catalogue.TriggerFormContext) TriggerForm {
	w := formCtx.Details.World
	chars := append([]world.Character(nil), formCtx.Details.Characters...)
	world.SortByNameThenKey(chars, func(c world.Character) (string, string) { return c.Name, string(c.ID) })

	tr := formCtx.Trigger
	isEdit := tr != nil

	var selectedChar ident.CharacterID
	if tr != nil && tr.CharacterID != "" {
		selectedChar = tr.CharacterID
	} else if len(chars) > 0 {
		selectedChar = chars[0].ID
	}

	selectedOp := world.OperatorEq
	threshold := 0
	if tr != nil && tr.Requirement != nil {
		selectedOp = tr.Requirement.Operator
		threshold = tr.Requirement.Threshold
	}

	var selectedRoom ident.RoomID
	if tr != nil {
		selectedRoom = tr.RoomID
	}

	var flags []TriggerFlag
	if tr != nil {
		flags = triggerFlags(preparedWorld{world: w, characters: chars}, *tr)
	}

	charOpts := make([]ChoiceOption, 0, len(chars)+1)
	if selectedChar != "" && !hasCharacterID(chars, selectedChar) {
		charOpts = append(charOpts, ChoiceOption{
			Value:    string(selectedChar),
			Label:    string(selectedChar) + " — not in this World",
			Selected: true,
		})
	}
	for _, c := range chars {
		charOpts = append(charOpts, ChoiceOption{
			Value:    string(c.ID),
			Label:    c.Name,
			Selected: c.ID == selectedChar,
		})
	}

	opOpts := make([]ChoiceOption, len(operatorWords))
	for i, op := range operatorWords {
		opOpts[i] = ChoiceOption{
			Value:    op.FormValue,
			Label:    op.Phrase,
			Selected: op.Operator == selectedOp,
		}
	}

	var missingRoom string
	if selectedRoom != "" {
		if _, ok := w.Map.Room(selectedRoom); !ok {
			missingRoom = string(selectedRoom)
		}
	}

	var roomGroups []RoomOptionGroup
	for _, reg := range w.Map.Regions {
		if len(reg.Rooms) == 0 {
			continue
		}
		rooms := make([]ChoiceOption, len(reg.Rooms))
		for i, rm := range reg.Rooms {
			rooms[i] = ChoiceOption{
				Value:    string(rm.ID),
				Label:    rm.Name,
				Selected: selectedRoom == rm.ID,
			}
		}
		roomGroups = append(roomGroups, RoomOptionGroup{
			RegionName: reg.Name,
			Rooms:      rooms,
		})
	}

	formAction := "/worlds/" + string(w.Key) + "/triggers"
	var key, name, direction string
	var repeat bool
	if tr != nil {
		formAction += "/" + string(tr.Key)
		key = string(tr.Key)
		repeat = tr.Repeat
		if tr.Narration != nil {
			name = tr.Narration.Name
			direction = tr.Narration.Direction
		}
	}

	return TriggerForm{
		IsEdit:             isEdit,
		WorldName:          w.Name,
		FormAction:         formAction,
		Key:                key,
		Name:               name,
		Direction:          direction,
		NoCharactersOption: !isEdit && len(chars) == 0,
		CharacterOptions:   charOpts,
		OperatorOptions:    opOpts,
		Threshold:          threshold,
		AnyRoomSelected:    selectedRoom == "",
		MissingRoom:        missingRoom,
		RoomGroups:         roomGroups,
		Repeat:             repeat,
		Flags:              flags,
	}
}

func hasCharacterID(chars []world.Character, id ident.CharacterID) bool {
	for _, c := range chars {
		if c.ID == id {
			return true
		}
	}
	return false
}
