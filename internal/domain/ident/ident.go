// Package ident holds the typed ids and keys that most packages share. Keep logic out of it: an
// edit here recompiles every dependent.
package ident

import "strconv"

type GameID int64

func (id GameID) String() string { return strconv.FormatInt(int64(id), 10) }

type MessageID int64

type RequestID int64

type DraftID int64

type MemoryEntryID int64

type CardChangeID int64

type PlayerChangeID int64

type HistoryCutID int64

type WorldKey string

type PersonaKey string

type CharacterID string

type RoomID string

type RegionID string

type PresetID string

type ConnectionID string

type TriggerKey string

type LoreKey string

type ObjectiveKey string

type ScenarioID string
