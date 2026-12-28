package world

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

// ValidateTriggerFields checks the editable fields and invariants of a Trigger before persistence.
func ValidateTriggerFields(tr Trigger) error {
	if tr.Narration != nil {
		if strings.TrimSpace(tr.Narration.Name) == "" {
			return errtext.New("Trigger name cannot be empty.")
		}
		if strings.TrimSpace(tr.Narration.Direction) == "" {
			return errtext.New("Trigger direction cannot be empty.")
		}
	}
	if tr.Requirement != nil {
		switch tr.Requirement.Operator {
		case "":
			return errtext.New("Trigger comparison operator is required.")
		case OperatorEq, OperatorGte, OperatorLte, OperatorLt, OperatorGt:
		default:
			return errtext.Errorf("Unknown Trigger comparison operator '%s'.", tr.Requirement.Operator)
		}
		if tr.Requirement.Threshold < 0 {
			return errtext.New("Trigger meeting count must be a whole number of at least 0.")
		}
		if tr.Requirement.Operator == OperatorLt && tr.Requirement.Threshold == 0 {
			return errtext.New("Trigger condition 'fewer than 0 times' can never be true.")
		}
	}
	if tr.Narration != nil && tr.Nudge != "" {
		return errtext.New("Trigger cannot have both a narration and a nudge.")
	}
	if tr.Nudge != "" && strings.TrimSpace(tr.Nudge) == "" {
		return errtext.New("Trigger nudge cannot be empty.")
	}
	if tr.Every != nil {
		if tr.Nudge == "" {
			return errtext.New("Trigger 'every' needs a nudge.")
		}
		if *tr.Every < 1 {
			return errtext.New("Trigger 'every' must be at least 1.")
		}
	}
	if tr.After != nil && tr.Objective == "" {
		return errtext.New("Trigger 'after' needs an Objective.")
	}
	return nil
}
