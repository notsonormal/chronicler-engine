package world

import (
	"encoding/json"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

type mapEnvelope struct {
	Overworld Map `json:"overworld"`
}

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
