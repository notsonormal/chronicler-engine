package datafiles

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// The history of the Worlds is kept compressed: it is many copies of similar texts, and browser
// storage takes the whole state again after each change of it.

// historyBytesRead bounds what a compressed history can grow to.
const historyBytesRead = 128 << 20

type browserStorageHistoryDTO struct {
	WorldKey ident.WorldKey             `json:"world_key"`
	Newest   int                        `json:"newest"`
	EditedAt time.Time                  `json:"edited_at"`
	LastStep int                        `json:"last_step"`
	Older    []browserStorageHistoryRow `json:"versions,omitempty"`
	Undo     []browserStorageHistoryRow `json:"undo,omitempty"`
	Redo     []browserStorageHistoryRow `json:"redo,omitempty"`
}

// browserStorageHistoryRow is a version or a step: ID is its number.
type browserStorageHistoryRow struct {
	ID    int                    `json:"id"`
	At    time.Time              `json:"at"`
	Patch browserStoragePatchDTO `json:"patch"`
}

type browserStoragePatchDTO struct {
	Details    *world.WorldMeta                       `json:"details,omitempty"`
	Map        *world.Map                             `json:"map,omitempty"`
	Scenarios  *[]world.Scenario                      `json:"scenarios,omitempty"`
	Triggers   *[]triggerDTO                          `json:"triggers,omitempty"`
	Lorebook   *lorebookDTO                           `json:"lorebook,omitempty"`
	Objectives *[]objectiveDTO                        `json:"objectives,omitempty"`
	Characters map[ident.CharacterID]*world.CardSheet `json:"characters,omitempty"`
	Personas   map[ident.PersonaKey]*world.CardSheet  `json:"personas,omitempty"`
}

func encodePatchDTO(p world.Patch) browserStoragePatchDTO {
	out := browserStoragePatchDTO{
		Details: p.Details, Map: p.Map, Scenarios: p.Scenarios, Characters: p.Characters, Personas: p.Personas,
	}
	if p.Triggers != nil {
		triggers := encodeTriggerDTOs(*p.Triggers)
		out.Triggers = &triggers
	}
	if p.Lorebook != nil {
		lorebook := encodeLorebookDTO(*p.Lorebook)
		out.Lorebook = &lorebook
	}
	if p.Objectives != nil {
		objectives := encodeObjectiveDTOs(*p.Objectives)
		out.Objectives = &objectives
	}
	return out
}

// patch gives the values in the form in which an edit compares them.
func (d browserStoragePatchDTO) patch() world.Patch {
	var w world.World
	p := world.Patch{Details: d.Details, Characters: d.Characters, Personas: d.Personas}
	if d.Map != nil {
		w.Map = *d.Map
	}
	if d.Scenarios != nil {
		w.Scenarios = *d.Scenarios
	}
	if d.Triggers != nil {
		w.Triggers = triggersFromDTOs(*d.Triggers)
	}
	if d.Lorebook != nil {
		w.Lorebook = lorebookFromDTO(*d.Lorebook)
	}
	if d.Objectives != nil {
		w.Objectives = objectivesFromDTOs(*d.Objectives)
	}
	w = w.Clone()
	if d.Map != nil {
		p.Map = &w.Map
	}
	if d.Scenarios != nil {
		p.Scenarios = &w.Scenarios
	}
	if d.Triggers != nil {
		p.Triggers = &w.Triggers
	}
	if d.Lorebook != nil {
		p.Lorebook = &w.Lorebook
	}
	if d.Objectives != nil {
		p.Objectives = &w.Objectives
	}
	return p
}

// encodeHistories gives nil when no World has a history.
func encodeHistories(histories map[ident.WorldKey]world.History) ([]byte, error) {
	if len(histories) == 0 {
		return nil, nil
	}
	dtos := make([]browserStorageHistoryDTO, 0, len(histories))
	for _, key := range slices.Sorted(maps.Keys(histories)) {
		h := histories[key]
		dto := browserStorageHistoryDTO{WorldKey: key, Newest: h.Newest, EditedAt: h.EditedAt, LastStep: h.LastStep}
		for _, v := range h.Older {
			dto.Older = append(dto.Older, browserStorageHistoryRow{v.Number, v.At, encodePatchDTO(v.Back)})
		}
		for _, s := range h.Undo {
			dto.Undo = append(dto.Undo, browserStorageHistoryRow{s.ID, s.At, encodePatchDTO(s.Back)})
		}
		for _, s := range h.Redo {
			dto.Redo = append(dto.Redo, browserStorageHistoryRow{s.ID, s.At, encodePatchDTO(s.Back)})
		}
		dtos = append(dtos, dto)
	}
	encoded, err := encodeCanonicalJSON(dtos)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(encoded.Data); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// historyObjectBytes is less than what any object of a history takes of the storage limit. A row
// that holds more objects than that allows is refused before it is decoded: an object of a few
// bytes of text takes some hundred bytes of memory.
const historyObjectBytes = 16

// historyReader decodes a history row by row, so that it never holds more than the visitor may keep.
type historyReader struct {
	dec *json.Decoder
	// room is what is left of the storage limit of the visitor.
	room int64
}

var errHistoryTooLarge = errors.New("it is larger than the storage limit")

// decodeHistories refuses a history that takes more than maxBytes of the storage limit; zero or
// less is no limit of the visitor.
func decodeHistories(raw []byte, maxBytes int64) (map[ident.WorldKey]world.History, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, invalidSave("invalid history: %v", err)
	}
	room, read := int64(math.MaxInt64), int64(historyBytesRead)
	if maxBytes > 0 {
		// The text of a history is a few times what its records take.
		room, read = maxBytes, min(read, 8*maxBytes+1<<20)
	}
	r := &historyReader{dec: json.NewDecoder(io.LimitReader(zr, read)), room: room}
	out := map[ident.WorldKey]world.History{}
	err = r.array(func() error {
		key, h, err := r.history()
		if err != nil {
			return err
		}
		if _, dup := out[key]; dup {
			return fmt.Errorf("world %q is there twice", key)
		}
		out[key] = h
		return nil
	})
	if err == nil {
		if _, more := r.dec.Token(); more != io.EOF {
			err = errors.New("text follows it")
		}
	}
	if err != nil {
		return nil, invalidSave("the history is damaged or too large: %v", err)
	}
	return out, nil
}

func (r *historyReader) delim(want json.Delim) error {
	token, err := r.dec.Token()
	if err == nil && token != want {
		err = fmt.Errorf("want %v, have %v", want, token)
	}
	return err
}

func (r *historyReader) array(element func() error) error {
	if err := r.delim('['); err != nil {
		return err
	}
	for r.dec.More() {
		if err := element(); err != nil {
			return err
		}
	}
	return r.delim(']')
}

func (r *historyReader) history() (ident.WorldKey, world.History, error) {
	var key ident.WorldKey
	var h world.History
	if err := r.delim('{'); err != nil {
		return key, h, err
	}
	seen := map[string]bool{}
	for r.dec.More() {
		token, err := r.dec.Token()
		if err != nil {
			return key, h, err
		}
		name, _ := token.(string)
		if seen[name] {
			return key, h, fmt.Errorf("%q is there twice", name)
		}
		seen[name] = true
		switch name {
		case "world_key":
			err = r.dec.Decode(&key)
		case "newest":
			err = r.dec.Decode(&h.Newest)
		case "edited_at":
			err = r.dec.Decode(&h.EditedAt)
		case "last_step":
			err = r.dec.Decode(&h.LastStep)
		case "versions":
			err = r.array(func() error {
				row, back, err := r.row()
				if err != nil {
					return err
				}
				if row.ID <= 0 || len(h.Older) > 0 && row.ID <= h.Older[len(h.Older)-1].Number {
					return fmt.Errorf("version %d is out of order", row.ID)
				}
				h.Older = append(h.Older, world.Version{Number: row.ID, At: row.At, Back: back})
				return nil
			})
		case "undo":
			h.Undo, err = r.steps()
		case "redo":
			h.Redo, err = r.steps()
		default:
			err = fmt.Errorf("unknown field %q", name)
		}
		if err != nil {
			return key, h, err
		}
	}
	if err := r.delim('}'); err != nil {
		return key, h, err
	}
	if h.Newest < 1 || len(h.Older) > 0 && h.Older[len(h.Older)-1].Number >= h.Newest {
		return key, h, fmt.Errorf("world %q has versions out of order", key)
	}
	for _, step := range append(slices.Clone(h.Undo), h.Redo...) {
		if step.ID > h.LastStep {
			return key, h, fmt.Errorf("world %q has a step that was never made", key)
		}
	}
	return key, h, nil
}

func (r *historyReader) steps() ([]world.Step, error) {
	var steps []world.Step
	err := r.array(func() error {
		if len(steps) == world.UndoStepsKept {
			return errors.New("it has too many steps")
		}
		row, back, err := r.row()
		steps = append(steps, world.Step{ID: row.ID, At: row.At, Back: back})
		return err
	})
	return steps, err
}

func (r *historyReader) row() (browserStorageHistoryRow, world.Patch, error) {
	var row browserStorageHistoryRow
	var raw json.RawMessage
	if err := r.dec.Decode(&raw); err != nil {
		return row, world.Patch{}, err
	}
	if objects(raw) > r.room/historyObjectBytes {
		return row, world.Patch{}, errHistoryTooLarge
	}
	if err := decodeStrictJSON(raw, &row); err != nil {
		return row, world.Patch{}, err
	}
	back := row.Patch.patch()
	if r.room -= world.RowBytes(back); r.room < 0 {
		return row, world.Patch{}, errHistoryTooLarge
	}
	return row, back, nil
}

// objects counts the objects of a JSON text, and the nulls that stand for one in a list.
func objects(raw []byte) int64 {
	var n int64
	var inString, escaped bool
	var last byte
	for _, c := range raw {
		switch {
		case escaped:
			escaped = false
		case inString:
			escaped = c == '\\'
			inString = c != '"'
		case c == '"':
			inString, last = true, c
		case c == '{' || c == 'n' && (last == '[' || last == ','):
			n, last = n+1, c
		case c != ' ' && c != '\t' && c != '\r' && c != '\n':
			last = c
		}
	}
	return n
}
