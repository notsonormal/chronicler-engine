package datafiles

import (
	"bytes"
	"compress/gzip"
	"io"
	"maps"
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

func decodeHistories(raw []byte) (map[ident.WorldKey]world.History, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, invalidSave("invalid history: %v", err)
	}
	data, err := io.ReadAll(io.LimitReader(zr, historyBytesRead+1))
	if err != nil || len(data) > historyBytesRead {
		return nil, invalidSave("the history is damaged or too large")
	}
	var dtos []browserStorageHistoryDTO
	if err := decodeStrictJSON(data, &dtos); err != nil {
		return nil, invalidSave("invalid history: %v", err)
	}
	out := make(map[ident.WorldKey]world.History, len(dtos))
	for _, dto := range dtos {
		if _, dup := out[dto.WorldKey]; dup || dto.Newest < 1 ||
			len(dto.Undo) > world.UndoStepsKept || len(dto.Redo) > world.UndoStepsKept {
			return nil, invalidSave("invalid history of world %q", dto.WorldKey)
		}
		h := world.History{Newest: dto.Newest, EditedAt: dto.EditedAt, LastStep: dto.LastStep}
		last := 0
		for _, row := range dto.Older {
			if row.ID <= last || row.ID >= dto.Newest {
				return nil, invalidSave("world %q has version %d out of order", dto.WorldKey, row.ID)
			}
			last = row.ID
			h.Older = append(h.Older, world.Version{Number: row.ID, At: row.At, Back: row.Patch.patch()})
		}
		steps := func(rows []browserStorageHistoryRow) (steps []world.Step, ok bool) {
			for _, row := range rows {
				if row.ID > dto.LastStep {
					return nil, false
				}
				steps = append(steps, world.Step{ID: row.ID, At: row.At, Back: row.Patch.patch()})
			}
			return steps, true
		}
		var undoOK, redoOK bool
		h.Undo, undoOK = steps(dto.Undo)
		h.Redo, redoOK = steps(dto.Redo)
		if !undoOK || !redoOK {
			return nil, invalidSave("world %q has a step that was never made", dto.WorldKey)
		}
		out[dto.WorldKey] = h
	}
	return out, nil
}
