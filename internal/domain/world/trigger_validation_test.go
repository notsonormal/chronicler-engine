package world_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func validTrigger() world.Trigger {
	return world.Trigger{
		Key:         "bell",
		CharacterID: "aria",
		Requirement: &world.TriggerRequirement{
			Operator:  world.OperatorGte,
			Threshold: 1,
		},
		Narration: &world.TriggerNarration{
			Name:      "Ring",
			Direction: "Ring the bell.",
		},
	}
}

func TestValidateTriggerFieldsAcceptsValidOperatorsAndRejectsInvalid(t *testing.T) {
	t.Parallel()
	for _, op := range []world.RequirementOperator{
		world.OperatorEq,
		world.OperatorGte,
		world.OperatorLte,
		world.OperatorLt,
		world.OperatorGt,
	} {
		tr := validTrigger()
		tr.Requirement.Operator = op
		if err := world.ValidateTriggerFields(tr); err != nil {
			t.Fatalf("operator %q rejected: %v", op, err)
		}
	}

	trEmptyOp := validTrigger()
	trEmptyOp.Requirement.Operator = ""
	if err := world.ValidateTriggerFields(trEmptyOp); err == nil {
		t.Fatal("expected error for empty operator")
	}

	trUnknownOp := validTrigger()
	trUnknownOp.Requirement.Operator = "Neq"
	if err := world.ValidateTriggerFields(trUnknownOp); err == nil {
		t.Fatal("expected error for unknown operator")
	}

	trNegThreshold := validTrigger()
	trNegThreshold.Requirement.Threshold = -1
	if err := world.ValidateTriggerFields(trNegThreshold); err == nil {
		t.Fatal("expected error for negative threshold")
	}

	trLtZero := validTrigger()
	trLtZero.Requirement.Operator = world.OperatorLt
	trLtZero.Requirement.Threshold = 0
	if err := world.ValidateTriggerFields(trLtZero); err == nil {
		t.Fatal("expected error for fewer than 0 times")
	}
}

func TestNudgeTriggerValidationAcceptsAndRefusesFields(t *testing.T) {
	t.Parallel()
	every3 := 3
	base := world.Trigger{
		Key:   "tired",
		Nudge: "Laurie asks about bed.",
		Every: &every3,
	}
	if err := world.ValidateTriggerFields(base); err != nil {
		t.Fatalf("valid nudge rejected: %v", err)
	}
	both := base
	both.Narration = &world.TriggerNarration{Name: "Conflict", Direction: "Event text."}
	if err := world.ValidateTriggerFields(both); err == nil || err.Error() != "It cannot be both an Event and a Nudge." {
		t.Fatalf("both error = %v", err)
	}
	blank := base
	blank.Nudge = "   "
	if err := world.ValidateTriggerFields(blank); err == nil || err.Error() != "Nudge text cannot be empty." {
		t.Fatalf("blank error = %v", err)
	}
	zero := 0
	zeroEvery := base
	zeroEvery.Every = &zero
	if err := world.ValidateTriggerFields(zeroEvery); err == nil || err.Error() != "The count of Narrations between two showings must be at least 1." {
		t.Fatalf("zero every error = %v", err)
	}
	withoutNudge := base
	withoutNudge.Nudge = ""
	if err := world.ValidateTriggerFields(withoutNudge); err == nil || err.Error() != "Only a Nudge comes every few Narrations." {
		t.Fatalf("every without nudge error = %v", err)
	}
}
