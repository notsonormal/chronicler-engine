package world

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type mapEnvelope struct {
	Overworld Map `json:"overworld"`
}

// ParseMapJSON decodes the {"overworld": {"id": ..., "name": ..., "regions": [...]}} JSON used
// by World forms and map.json files.
func ParseMapJSON(raw string) (Map, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &top); err != nil || top == nil {
		if err == nil {
			err = fmt.Errorf("expected JSON object")
		}
		return Map{}, errtext.WithCause("Invalid map JSON", err)
	}
	owRaw, ok := top["overworld"]
	if !ok {
		return Map{}, errtext.New("Invalid map JSON: missing field \"overworld\"")
	}
	var owFields map[string]json.RawMessage
	if err := json.Unmarshal(owRaw, &owFields); err != nil || owFields == nil {
		if err == nil {
			err = fmt.Errorf("expected JSON object")
		}
		return Map{}, errtext.WithCause("Invalid map JSON: overworld", err)
	}
	for _, field := range []string{"id", "name", "regions"} {
		if _, has := owFields[field]; !has {
			return Map{}, errtext.Errorf("Invalid map JSON: missing field %q in overworld", field)
		}
	}
	var env mapEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return Map{}, errtext.WithCause("Invalid map JSON", err)
	}
	if env.Overworld.Regions == nil {
		return Map{}, errtext.New("Invalid map JSON: overworld.regions must be an array")
	}
	return env.Overworld, nil
}

// FormatMapJSON encodes m wrapped in {"overworld": ...} with two-space indentation.
func FormatMapJSON(m Map) (string, error) {
	if m.Regions == nil {
		m.Regions = []Region{}
	}
	raw, err := json.MarshalIndent(mapEnvelope{Overworld: m}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ParseScenariosJSON decodes a JSON array of Scenarios, defaulting omitted starting_room_id to "start".
func ParseScenariosJSON(raw string) ([]Scenario, error) {
	trimmed := bytes.TrimSpace([]byte(raw))
	if len(trimmed) == 0 || trimmed[0] != '[' {
		var check []Scenario
		err := json.Unmarshal(trimmed, &check)
		if err == nil {
			err = fmt.Errorf("expected JSON array")
		}
		return nil, errtext.WithCause("Invalid scenarios JSON", err)
	}
	var scenarios []Scenario
	if err := json.Unmarshal(trimmed, &scenarios); err != nil {
		return nil, errtext.WithCause("Invalid scenarios JSON", err)
	}
	for i := range scenarios {
		if scenarios[i].StartingRoomID == "" {
			scenarios[i].StartingRoomID = "start"
		}
		if scenarios[i].Characters == nil {
			scenarios[i].Characters = []ident.CharacterID{}
		}
	}
	return scenarios, nil
}

// FormatScenariosJSON encodes scenarios with two-space indentation, or "[]" when empty.
func FormatScenariosJSON(scenarios []Scenario) (string, error) {
	if len(scenarios) == 0 {
		return "[]", nil
	}
	raw, err := json.MarshalIndent(scenarios, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// CleanGlobalRules splits raw by line, trims whitespace, and drops blank lines.
func CleanGlobalRules(raw string) []string {
	return CleanInventory(raw)
}
