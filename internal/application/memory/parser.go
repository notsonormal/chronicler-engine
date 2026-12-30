// Package memory implements the Story memory writer Agent: building its prompt,
// reading and validating its scene entries and card changes, and retrying once on failure.
package memory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	memoryEntriesFormat = "memory entries"
	sceneStartsFormat   = "scene starts that are Messages of the call, in story order"
	cardChangesFormat   = "card changes"
)

type Input = prompt.StoryMemoryWriterInput

type Write struct {
	Entries     []story.NewMemoryEntry
	CardChanges []story.NewCardChange
}

// ReadResult carries the parsed Write plus metadata needed for try-2 card-change recovery.
type ReadResult struct {
	Write         Write
	ValidEntries  []story.NewMemoryEntry
	IsCardRefusal bool
}

type answerScene struct {
	from         uint64
	time         string
	place        string
	tookPart     []string
	others       []string
	whatHappened string
}

type parsedCardChange struct {
	card     string
	field    string
	with     *string
	replaces string
	text     string
	message  uint64
}

// Read parses and validates one Story memory writer answer. A cut-off answer is refused whole.
// When scenes are valid but card changes fail validation, ValidEntries and IsCardRefusal are
// populated so try-2 recovery can keep the valid scene entries.
func Read(answer calls.Answer, in Input) (ReadResult, error) {
	if answer.StoppedAtLimit {
		return ReadResult{}, &ports.ModelError{Kind: ports.ErrTooLong, RawResponse: answer.RawResponse}
	}
	obj, err := jsonObjectValue(answer.Text)
	if err != nil {
		return ReadResult{}, refused(answer, memoryEntriesFormat, err.Error())
	}
	scenes, err := parseScenes(obj)
	if err != nil {
		return ReadResult{}, refused(answer, memoryEntriesFormat, err.Error())
	}
	if err := checkStarts(scenes, in.Leaving); err != nil {
		return ReadResult{}, refused(answer, sceneStartsFormat, err.Error())
	}
	entries := withRanges(scenes, in.Leaving)
	cardChanges, err := readCardChanges(obj, in, entries)
	if err != nil {
		return ReadResult{
			ValidEntries:  entries,
			IsCardRefusal: true,
		}, refused(answer, cardChangesFormat, err.Error())
	}
	return ReadResult{
		Write: Write{
			Entries:     entries,
			CardChanges: cardChanges,
		},
		ValidEntries: entries,
	}, nil
}

func refused(answer calls.Answer, format, reason string) error {
	return &ports.ModelError{
		Kind:        ports.ErrParse,
		Detail:      "expected " + format + ": " + reason,
		RawResponse: answer.RawResponse,
	}
}

func jsonObjectValue(text string) (map[string]json.RawMessage, error) {
	body, ok := calls.JSONObjectIn(text)
	if !ok {
		return nil, fmt.Errorf("the answer holds no JSON object")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &obj); err != nil {
		return nil, err
	}
	if obj == nil {
		return nil, fmt.Errorf("the answer holds no JSON object")
	}
	return obj, nil
}

func parseScenes(obj map[string]json.RawMessage) ([]answerScene, error) {
	rawEntries, ok := obj["entries"]
	if !ok {
		return nil, fmt.Errorf("missing field `entries`")
	}
	var rawList []json.RawMessage
	if err := unmarshalStrict(rawEntries, &rawList); err != nil || rawList == nil {
		return nil, fmt.Errorf("invalid field `entries`")
	}
	if len(rawList) == 0 {
		return nil, fmt.Errorf("the answer has no entry")
	}
	scenes := make([]answerScene, len(rawList))
	for i, rawItem := range rawList {
		scene, err := parseOneScene(rawItem)
		if err != nil {
			return nil, err
		}
		scenes[i] = scene
	}
	return scenes, nil
}

func parseOneScene(raw json.RawMessage) (answerScene, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return answerScene{}, fmt.Errorf("scene entry is not an object")
	}
	from, err := requireUint64(fields, "from")
	if err != nil {
		return answerScene{}, err
	}
	storyTime, err := requireString(fields, "time")
	if err != nil {
		return answerScene{}, err
	}
	place, err := requireString(fields, "place")
	if err != nil {
		return answerScene{}, err
	}
	tookPart, err := requireStringSlice(fields, "took_part")
	if err != nil {
		return answerScene{}, err
	}
	others, err := requireStringSlice(fields, "others")
	if err != nil {
		return answerScene{}, err
	}
	whatHappened, err := requireString(fields, "what_happened")
	if err != nil {
		return answerScene{}, err
	}
	return answerScene{
		from:         from,
		time:         storyTime,
		place:        place,
		tookPart:     tookPart,
		others:       others,
		whatHappened: whatHappened,
	}, nil
}

func unmarshalStrict(raw json.RawMessage, dst any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("value is null")
	}
	return json.Unmarshal(trimmed, dst)
}

func requireUint64(obj map[string]json.RawMessage, key string) (uint64, error) {
	raw, ok := obj[key]
	if !ok {
		return 0, fmt.Errorf("missing field `%s`", key)
	}
	return parseStrictUint64(raw, key)
}

func parseStrictUint64(raw json.RawMessage, key string) (uint64, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s[0] == '-' || s[0] == '+' || strings.ContainsAny(s, ".eE\"'") {
		return 0, fmt.Errorf("invalid integer field `%s`", key)
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid integer field `%s`", key)
	}
	return n, nil
}

func requireString(obj map[string]json.RawMessage, key string) (string, error) {
	raw, ok := obj[key]
	if !ok {
		return "", fmt.Errorf("missing field `%s`", key)
	}
	var s string
	if err := unmarshalStrict(raw, &s); err != nil {
		return "", fmt.Errorf("invalid string field `%s`", key)
	}
	return s, nil
}

func requireStringSlice(obj map[string]json.RawMessage, key string) ([]string, error) {
	raw, ok := obj[key]
	if !ok {
		return nil, fmt.Errorf("missing field `%s`", key)
	}
	var items []json.RawMessage
	if err := unmarshalStrict(raw, &items); err != nil || items == nil {
		return nil, fmt.Errorf("invalid list field `%s`", key)
	}
	out := make([]string, len(items))
	for i, item := range items {
		var s string
		if err := unmarshalStrict(item, &s); err != nil {
			return nil, fmt.Errorf("invalid string in `%s`", key)
		}
		out[i] = s
	}
	return out, nil
}

func checkStarts(scenes []answerScene, leaving story.LeavingMessages) error {
	rows := leaving.Rows()
	isMessage := func(id ident.MessageID) bool {
		for _, row := range rows {
			if row.ID == id {
				return true
			}
		}
		return false
	}
	previous := leaving.Oldest()
	for _, scene := range scenes[1:] {
		start := ident.MessageID(scene.from)
		if !isMessage(start) {
			return fmt.Errorf("scene start #%d is no Message of the call", start)
		}
		if start <= previous {
			return fmt.Errorf("scene start #%d does not come after #%d", start, previous)
		}
		previous = start
	}
	return nil
}

func withRanges(scenes []answerScene, leaving story.LeavingMessages) []story.NewMemoryEntry {
	rows := leaving.Rows()
	starts := make([]ident.MessageID, len(scenes))
	for i, scene := range scenes {
		starts[i] = ident.MessageID(scene.from)
	}
	out := make([]story.NewMemoryEntry, len(scenes))
	for i, scene := range scenes {
		from := starts[i]
		if i == 0 {
			from = leaving.Oldest()
		}
		to := leaving.Newest()
		if i+1 < len(starts) {
			next := starts[i+1]
			to = from
			for _, row := range rows {
				if row.ID >= next {
					break
				}
				to = row.ID
			}
		}
		out[i] = story.NewMemoryEntry{
			FirstMessageID: from,
			LastMessageID:  to,
			StoryTime:      scene.time,
			Place:          scene.place,
			TookPart:       scene.tookPart,
			Others:         scene.others,
			WhatHappened:   scene.whatHappened,
			Position:       i,
		}
	}
	return out
}

func readCardChanges(obj map[string]json.RawMessage, in Input, entries []story.NewMemoryEntry) ([]story.NewCardChange, error) {
	rawChanges, ok := obj["card_changes"]
	if !ok {
		return nil, nil
	}
	var items []json.RawMessage
	if err := unmarshalStrict(rawChanges, &items); err != nil || items == nil {
		return nil, fmt.Errorf("the answer has no list of card changes")
	}
	parsed := make([]parsedCardChange, len(items))
	for i, item := range items {
		pc, err := parseChangeItem(i+1, item)
		if err != nil {
			return nil, err
		}
		parsed[i] = pc
	}
	return applyAndValidateChanges(parsed, in, entries)
}

func parseChangeItem(index int, raw json.RawMessage) (parsedCardChange, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return parsedCardChange{}, fmt.Errorf("change %d is not an object", index)
	}
	card, err := requiredChangeStr(obj, index, "card")
	if err != nil {
		return parsedCardChange{}, err
	}
	field, err := requiredChangeStr(obj, index, "field")
	if err != nil {
		return parsedCardChange{}, err
	}
	replaces, err := requiredChangeStr(obj, index, "replaces")
	if err != nil {
		return parsedCardChange{}, err
	}
	text, err := requiredChangeStr(obj, index, "text")
	if err != nil {
		return parsedCardChange{}, err
	}
	rawMsg, ok := obj["message"]
	if !ok {
		return parsedCardChange{}, fmt.Errorf("change %d names no Message number", index)
	}
	message, err := parseStrictUint64(rawMsg, "message")
	if err != nil {
		return parsedCardChange{}, fmt.Errorf("change %d names no Message number", index)
	}
	switch story.CardField(field) {
	case story.FieldRole, story.FieldScenario, story.FieldSecrets, story.FieldRelationship:
	case story.FieldDescription, story.FieldPersonality, story.FieldExampleDialogue:
		return parsedCardChange{}, fmt.Errorf("change %d names the field `%s`, which cannot change", index, field)
	default:
		return parsedCardChange{}, fmt.Errorf("change %d names the field `%s`, which cannot change", index, field)
	}
	var with *string
	if story.CardField(field) == story.FieldRelationship {
		w, err := requiredChangeStr(obj, index, "with")
		if err != nil {
			return parsedCardChange{}, fmt.Errorf("change %d changes a relationship line and names no person", index)
		}
		with = &w
	}
	return parsedCardChange{
		card:     card,
		field:    field,
		with:     with,
		replaces: replaces,
		text:     text,
		message:  message,
	}, nil
}

func requiredChangeStr(obj map[string]json.RawMessage, index int, key string) (string, error) {
	raw, ok := obj[key]
	if !ok {
		return "", fmt.Errorf("change %d has no text `%s`", index, key)
	}
	var s string
	if err := unmarshalStrict(raw, &s); err != nil {
		return "", fmt.Errorf("change %d has no text `%s`", index, key)
	}
	return s, nil
}

func applyAndValidateChanges(parsed []parsedCardChange, in Input, entries []story.NewMemoryEntry) ([]story.NewCardChange, error) {
	pLabel := story.PersonaLabel(in.Persona.Name)
	deck := story.NewCardDeck(in.Characters, in.Persona, pLabel)
	var applied []story.NewCardChange
	for i, item := range parsed {
		candidate, ok, err := buildCandidate(i+1, item, in, pLabel, entries)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		placed, err := deck.ApplyOrPlace(candidate)
		if err != nil {
			return nil, fmt.Errorf("change %d: %s", i+1, err.Error())
		}
		applied = append(applied, placed)
	}
	return applied, nil
}

func buildCandidate(index int, item parsedCardChange, in Input, pLabel string, entries []story.NewMemoryEntry) (story.NewCardChange, bool, error) {
	tKind, tID, tName, ok := resolveTarget(item.card, in.Characters, pLabel)
	if !ok {
		return story.NewCardChange{}, false, fmt.Errorf("change %d names `%s`, who has no card", index, item.card)
	}
	msgID := ident.MessageID(item.message)
	hasMessage := false
	for _, row := range in.Leaving.Rows() {
		if row.ID == msgID {
			hasMessage = true
			break
		}
	}
	if !hasMessage {
		return story.NewCardChange{}, false, fmt.Errorf("change %d names #%d, outside #%d to #%d", index, msgID, in.Leaving.Oldest(), in.Leaving.Newest())
	}
	var scene *story.NewMemoryEntry
	for i := range entries {
		if entries[i].FirstMessageID <= msgID && msgID <= entries[i].LastMessageID {
			scene = &entries[i]
			break
		}
	}
	if scene == nil {
		return story.NewCardChange{}, false, nil
	}
	participated := false
	for _, name := range scene.TookPart {
		if name == item.card {
			participated = true
			break
		}
	}
	if !participated {
		return story.NewCardChange{}, false, nil
	}
	var pKind story.CardTargetKind
	var pID, pName string
	if item.with != nil {
		pk, pid, pn, found := resolveTarget(*item.with, in.Characters, pLabel)
		if found {
			pKind, pID, pName = pk, pid, pn
		} else {
			pKind, pID, pName = story.CardCharacter, *item.with, *item.with
		}
	}
	return story.NewCardChange{
		Origin:          story.OriginMemoryWriter,
		SourceMessageID: msgID,
		TargetKind:      tKind,
		TargetID:        tID,
		TargetName:      tName,
		Field:           story.CardField(item.field),
		PartnerKind:     pKind,
		PartnerID:       pID,
		PartnerName:     pName,
		ReplacedText:    item.replaces,
		NewText:         item.text,
	}, true, nil
}

func resolveTarget(name string, characters []world.Character, pLabel string) (story.CardTargetKind, string, string, bool) {
	if name == pLabel {
		return story.CardPersona, "", pLabel, true
	}
	for _, ch := range characters {
		if ch.Name == name {
			return story.CardCharacter, string(ch.ID), ch.Name, true
		}
	}
	return "", "", "", false
}
