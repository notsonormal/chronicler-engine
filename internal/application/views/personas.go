package views

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type PersonaForm struct {
	IsEdit        bool
	TitleName     string
	WorldName     string
	FormAction    string
	Key           string
	SheetFields   CardSheetFields
	InventoryText string
	PortraitTab   CardPortraitTab
	SubmitLabel   string
}

func BuildPersonaForm(ctx catalogue.PersonaFormContext, pickable []PickableImage) PersonaForm {
	isEdit := ctx.Persona != nil
	var card world.Persona
	if isEdit {
		card = *ctx.Persona
	}
	formAction := "/personas"
	if ctx.WorldKey != "" {
		formAction = "/worlds/" + string(ctx.WorldKey) + "/personas"
	}
	if isEdit {
		formAction += "/" + string(card.Key)
	}
	submitLabel := "Create Free Persona"
	if isEdit {
		submitLabel = "Save"
	} else if ctx.WorldKey != "" {
		submitLabel = "Create World Persona"
	}
	return PersonaForm{
		IsEdit:     isEdit,
		TitleName:  card.Name,
		WorldName:  ctx.WorldName,
		FormAction: formAction,
		Key:        string(card.Key),
		SheetFields: CardSheetFields{
			IDPrefix:     "persona",
			KeyFieldName: "key",
			IsEdit:       isEdit,
			Key:          string(card.Key),
			Sheet:        card.CardSheet,
		},
		InventoryText: strings.Join(card.Inventory, "\n"),
		PortraitTab:   BuildCardPortraitTab(card.CardSheet, pickable),
		SubmitLabel:   submitLabel,
	}
}

func BuildPersonaCopyDialog(ctx catalogue.CopyContext) CopyDialog {
	formAction := "/personas/" + ctx.SourceKey + "/copy"
	if ctx.SourcePlace.IsWorld {
		formAction = "/worlds/" + string(ctx.SourcePlace.WorldKey) + "/personas/" + ctx.SourceKey + "/copy"
	}
	return buildCopyDialog(
		ctx,
		"Persona",
		catalogue.PersonaPlaceLabel(ctx.SourcePlace.WorldName),
		formAction,
		"There is no World to copy "+ctx.SourceName+" to. Create a World first.",
		"Copy Persona",
	)
}
