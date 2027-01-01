package world

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

func ValidateTriggerFields(tr Trigger) error {
	if tr.Narration != nil {
		if strings.TrimSpace(tr.Narration.Name) == "" {
			return errtext.New("Event name cannot be empty.")
		}
		if strings.TrimSpace(tr.Narration.Direction) == "" {
			return errtext.New("Event text cannot be empty.")
		}
	}
	if tr.Requirement != nil {
		switch tr.Requirement.Operator {
		case "":
			return errtext.New("A meeting condition needs a comparison.")
		case OperatorEq, OperatorGte, OperatorLte, OperatorLt, OperatorGt:
		default:
			return errtext.Errorf("Unknown comparison '%s' in a meeting condition.", tr.Requirement.Operator)
		}
		if tr.Requirement.Threshold < 0 {
			return errtext.New("The count of meetings must be a whole number of at least 0.")
		}
		if tr.Requirement.Operator == OperatorLt && tr.Requirement.Threshold == 0 {
			return errtext.New("Nobody can be met fewer than 0 times, so the condition can never be true.")
		}
	}
	if tr.Narration != nil && tr.Nudge != "" {
		return errtext.New("It cannot be both an Event and a Nudge.")
	}
	if tr.Nudge != "" && strings.TrimSpace(tr.Nudge) == "" {
		return errtext.New("Nudge text cannot be empty.")
	}
	if tr.Every != nil {
		if tr.Nudge == "" {
			return errtext.New("Only a Nudge comes every few Narrations.")
		}
		if *tr.Every < 1 {
			return errtext.New("The count of Narrations between two showings must be at least 1.")
		}
	}
	return nil
}
