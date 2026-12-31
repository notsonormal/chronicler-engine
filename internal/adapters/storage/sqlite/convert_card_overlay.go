package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type cardOverlayLookup struct {
	charIDs           map[string]map[string]bool
	charNameToID      map[string]map[string][]string
	personaNames      map[string]string
	worldPersonaNames map[string][]string
	games             map[int64]gameRefMeta
	personaGames      map[string][]string
}

type gameRefMeta struct {
	worldKey   string
	personaKey string
}

func convertCardOverlayIDs(ctx context.Context, tx *sql.Tx, shipped ports.Shipped, log *slog.Logger) error {
	lookup, err := buildCardOverlayLookup(ctx, tx, shipped)
	if err != nil {
		return fmt.Errorf("load card overlay lookup: %w", err)
	}
	if err := migrateCardChangesTable(ctx, tx, lookup, log); err != nil {
		return fmt.Errorf("migrate card_changes: %w", err)
	}
	if err := migratePlayerChangesTable(ctx, tx, lookup); err != nil {
		return fmt.Errorf("migrate player_changes: %w", err)
	}
	if err := migrateStoredRelationships(ctx, tx, lookup, log); err != nil {
		return fmt.Errorf("migrate stored relationships: %w", err)
	}
	return nil
}

func buildCardOverlayLookup(ctx context.Context, tx *sql.Tx, shipped ports.Shipped) (cardOverlayLookup, error) {
	l := cardOverlayLookup{
		charIDs:           make(map[string]map[string]bool),
		charNameToID:      make(map[string]map[string][]string),
		personaNames:      make(map[string]string),
		worldPersonaNames: make(map[string][]string),
		games:             make(map[int64]gameRefMeta),
		personaGames:      make(map[string][]string),
	}

	charNames := make(map[string]map[string]string)
	addChar := func(worldKey, id, name string) {
		if l.charIDs[worldKey] == nil {
			l.charIDs[worldKey] = make(map[string]bool)
		}
		l.charIDs[worldKey][id] = true
		if charNames[worldKey] == nil {
			charNames[worldKey] = make(map[string]string)
		}
		charNames[worldKey][id] = name
	}
	for _, ch := range shipped.Characters {
		addChar(string(ch.WorldKey), string(ch.ID), ch.Name)
	}
	if err := eachRow(ctx, tx, "SELECT world_key, id, name FROM characters", nil, func(r *sql.Rows) error {
		var wk, id, name string
		if err := r.Scan(&wk, &id, &name); err != nil {
			return err
		}
		addChar(wk, id, name)
		return nil
	}); err != nil {
		return cardOverlayLookup{}, err
	}
	for wk, byID := range charNames {
		byName := make(map[string][]string, len(byID))
		for id, name := range byID {
			if name != "" {
				byName[name] = append(byName[name], id)
			}
		}
		l.charNameToID[wk] = byName
	}

	personaWorld := make(map[string]string)
	for _, p := range shipped.Personas {
		pk := string(p.Key)
		l.personaNames[pk] = p.Name
		personaWorld[pk] = string(p.WorldKey)
	}
	if err := eachRow(ctx, tx, "SELECT persona_key, world_key, name FROM personas", nil, func(r *sql.Rows) error {
		var pk, wk, name string
		if err := r.Scan(&pk, &wk, &name); err != nil {
			return err
		}
		l.personaNames[pk] = name
		personaWorld[pk] = wk
		return nil
	}); err != nil {
		return cardOverlayLookup{}, err
	}
	for pk, wk := range personaWorld {
		if wk != "" && l.personaNames[pk] != "" {
			l.worldPersonaNames[wk] = append(l.worldPersonaNames[wk], l.personaNames[pk])
		}
	}

	if err := eachRow(ctx, tx, "SELECT id, world_key, persona_key FROM games", nil, func(r *sql.Rows) error {
		var id int64
		var wk, pk string
		if err := r.Scan(&id, &wk, &pk); err != nil {
			return err
		}
		l.games[id] = gameRefMeta{worldKey: wk, personaKey: pk}
		l.personaGames[pk] = append(l.personaGames[pk], wk)
		return nil
	}); err != nil {
		return cardOverlayLookup{}, err
	}
	return l, nil
}

func (l cardOverlayLookup) hasCharID(worldKey, id string) bool {
	return id != "" && l.charIDs[worldKey][id]
}

func (l cardOverlayLookup) resolveUniqueCharName(worldKey, name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	var matched string
	for candidateName, ids := range l.charNameToID[worldKey] {
		if !strings.EqualFold(strings.TrimSpace(candidateName), trimmed) {
			continue
		}
		if len(ids) != 1 {
			return "", false
		}
		if matched != "" && matched != ids[0] {
			return "", false
		}
		matched = ids[0]
	}
	return matched, matched != ""
}

func (l cardOverlayLookup) hasAnyCharName(worldKey, name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	for candidateName, ids := range l.charNameToID[worldKey] {
		if len(ids) > 0 && strings.EqualFold(strings.TrimSpace(candidateName), trimmed) {
			return true
		}
	}
	return false
}

func (l cardOverlayLookup) gamePersonaName(gameID int64) (worldKey, personaName string) {
	g, ok := l.games[gameID]
	if !ok {
		return "", ""
	}
	return g.worldKey, l.personaNames[g.personaKey]
}

type legacyCardChangeRow struct {
	id           int64
	gameID       int64
	owningMsgID  int64
	owningSwipe  int
	origin       string
	sourceMsgID  int64
	targetKind   string
	targetID     string
	targetName   string
	field        string
	partnerKind  string
	partnerID    string
	partnerName  string
	replacedText string
	newText      string
	undone       int
	createdAt    string
}

func migrateCardChangesTable(ctx context.Context, tx *sql.Tx, lookup cardOverlayLookup, log *slog.Logger) error {
	var lastID sql.NullInt64
	err := tx.QueryRowContext(ctx, "SELECT seq FROM sqlite_sequence WHERE name='card_changes_before'").Scan(&lastID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	var rows []legacyCardChangeRow
	if err := eachRow(ctx, tx, `SELECT id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,
field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at FROM card_changes_before ORDER BY id`, nil, func(r *sql.Rows) error {
		var row legacyCardChangeRow
		if err := r.Scan(&row.id, &row.gameID, &row.owningMsgID, &row.owningSwipe, &row.origin, &row.sourceMsgID,
			&row.targetKind, &row.targetID, &row.targetName, &row.field, &row.partnerKind, &row.partnerID, &row.partnerName,
			&row.replacedText, &row.newText, &row.undone, &row.createdAt); err != nil {
			return err
		}
		rows = append(rows, row)
		return nil
	}); err != nil {
		return err
	}

	for _, row := range rows {
		norm, ok := normalizeCardChangeRow(lookup, row)
		if !ok {
			log.WarnContext(ctx, "dropped unrecoverable legacy card_change row during migration", "id", row.id, "game_id", row.gameID)
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,
target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			norm.id, norm.gameID, norm.owningMsgID, norm.owningSwipe, norm.origin, norm.sourceMsgID,
			norm.targetKind, norm.targetID, norm.targetName, norm.field, norm.partnerKind, norm.partnerID, norm.partnerName,
			norm.replacedText, norm.newText, norm.undone, norm.createdAt); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, "DROP TABLE card_changes_before"); err != nil {
		return err
	}
	if !lastID.Valid {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name='card_changes'"); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO sqlite_sequence(name,seq) VALUES('card_changes',?)", lastID.Int64)
	return err
}

func normalizeCardChangeRow(lookup cardOverlayLookup, row legacyCardChangeRow) (legacyCardChangeRow, bool) {
	worldKey, personaName := lookup.gamePersonaName(row.gameID)

	switch row.targetKind {
	case "persona":
		row.targetID = ""
	case "character":
		if !lookup.hasCharID(worldKey, row.targetID) {
			if id, ok := lookup.resolveUniqueCharName(worldKey, row.targetID); ok {
				row.targetID = id
			} else if row.targetID == "" {
				if id, ok := lookup.resolveUniqueCharName(worldKey, row.targetName); ok {
					row.targetID = id
				} else if row.targetName != "" {
					row.targetID = row.targetName
				}
			}
		}
		if row.targetID == "" {
			return legacyCardChangeRow{}, false
		}
	default:
		return legacyCardChangeRow{}, false
	}

	if row.field != "relationship" {
		row.partnerKind = ""
		row.partnerID = ""
		return row, true
	}

	row.partnerKind, row.partnerID = normalizeRelationshipPartner(lookup, worldKey, personaName, row.partnerKind, row.partnerID, row.partnerName)
	if row.partnerKind == "" || (row.partnerKind == "character" && row.partnerID == "") {
		return legacyCardChangeRow{}, false
	}
	if row.partnerKind == row.targetKind && row.partnerID == row.targetID {
		return legacyCardChangeRow{}, false
	}
	return row, true
}

func normalizeRelationshipPartner(
	lookup cardOverlayLookup,
	worldKey, personaName, partnerKind, partnerID, partnerName string,
) (string, string) {
	switch partnerKind {
	case "persona":
		return "persona", ""
	case "character", "":
		if partnerID != "" {
			return inferPartnerFromCandidate(lookup, worldKey, personaName, partnerID)
		}
		return inferPartnerFromCandidate(lookup, worldKey, personaName, partnerName)
	default:
		return "", ""
	}
}

func inferPartnerFromCandidate(lookup cardOverlayLookup, worldKey, personaName, candidate string) (string, string) {
	if candidate == "" {
		return "", ""
	}
	if lookup.hasCharID(worldKey, candidate) {
		return "character", candidate
	}
	if id, ok := lookup.resolveUniqueCharName(worldKey, candidate); ok {
		return "character", id
	}
	if lookup.hasAnyCharName(worldKey, candidate) {
		return "character", candidate
	}
	if personaName != "" && candidate == personaName {
		return "persona", ""
	}
	return "character", candidate
}

type legacyPlayerChangeRow struct {
	id          int64
	gameID      int64
	targetKind  string
	targetID    string
	field       string
	partnerKind string
	partnerID   string
}

type playerChangeSlot struct {
	gameID      int64
	targetKind  string
	targetID    string
	field       string
	partnerKind string
	partnerID   string
}

func migratePlayerChangesTable(ctx context.Context, tx *sql.Tx, lookup cardOverlayLookup) error {
	var rows []legacyPlayerChangeRow
	if err := eachRow(ctx, tx, `SELECT id,game_id,target_kind,target_id,field,partner_kind,partner_id
FROM player_changes ORDER BY created_at DESC, id DESC`, nil, func(r *sql.Rows) error {
		var row legacyPlayerChangeRow
		if err := r.Scan(&row.id, &row.gameID, &row.targetKind, &row.targetID, &row.field, &row.partnerKind, &row.partnerID); err != nil {
			return err
		}
		rows = append(rows, row)
		return nil
	}); err != nil {
		return err
	}

	type playerChangeUpdate struct {
		id          int64
		targetID    string
		partnerKind string
		partnerID   string
	}
	var deleteIDs []int64
	var updates []playerChangeUpdate
	seen := make(map[playerChangeSlot]bool, len(rows))
	for _, row := range rows {
		worldKey, personaName := lookup.gamePersonaName(row.gameID)
		nextTargetID := row.targetID
		if row.targetKind == "character" && !lookup.hasCharID(worldKey, nextTargetID) {
			if id, ok := lookup.resolveUniqueCharName(worldKey, nextTargetID); ok {
				nextTargetID = id
			}
		}
		nextPartnerKind, nextPartnerID := row.partnerKind, row.partnerID
		if row.field == "relationship" && row.partnerKind == "character" && !lookup.hasCharID(worldKey, nextPartnerID) {
			nextPartnerKind, nextPartnerID = normalizeRelationshipPartner(lookup, worldKey, personaName, "character", nextPartnerID, "")
		}

		if row.field == "relationship" && nextPartnerKind == row.targetKind && nextPartnerID == nextTargetID {
			deleteIDs = append(deleteIDs, row.id)
			continue
		}

		slot := playerChangeSlot{
			gameID:      row.gameID,
			targetKind:  row.targetKind,
			targetID:    nextTargetID,
			field:       row.field,
			partnerKind: nextPartnerKind,
			partnerID:   nextPartnerID,
		}
		if seen[slot] {
			deleteIDs = append(deleteIDs, row.id)
			continue
		}
		seen[slot] = true

		if nextTargetID == row.targetID && nextPartnerKind == row.partnerKind && nextPartnerID == row.partnerID {
			continue
		}
		updates = append(updates, playerChangeUpdate{
			id:          row.id,
			targetID:    nextTargetID,
			partnerKind: nextPartnerKind,
			partnerID:   nextPartnerID,
		})
	}

	for _, id := range deleteIDs {
		if _, err := tx.ExecContext(ctx, "DELETE FROM player_changes WHERE id=?", id); err != nil {
			return err
		}
	}
	for _, u := range updates {
		if _, err := tx.ExecContext(ctx, `UPDATE player_changes SET target_id=?, partner_kind=?, partner_id=? WHERE id=?`,
			u.targetID, u.partnerKind, u.partnerID, u.id); err != nil {
			return err
		}
	}
	return nil
}

func migrateStoredRelationships(ctx context.Context, tx *sql.Tx, lookup cardOverlayLookup, log *slog.Logger) error {
	type charRelRow struct {
		worldKey, id, rels string
	}
	var charRows []charRelRow
	if err := eachRow(ctx, tx, "SELECT world_key, id, relationships FROM characters WHERE relationships <> '[]'", nil, func(r *sql.Rows) error {
		var row charRelRow
		if err := r.Scan(&row.worldKey, &row.id, &row.rels); err != nil {
			return err
		}
		charRows = append(charRows, row)
		return nil
	}); err != nil {
		return err
	}
	for _, row := range charRows {
		rels, err := decodeRelationships(row.rels)
		if err != nil {
			log.WarnContext(ctx, "stored Character relationships cannot be read and stay as they are", "world", row.worldKey, "character", row.id, "error", err)
			continue
		}
		changed := false
		for i := range rels {
			if rels[i].WithPersona || lookup.hasCharID(row.worldKey, string(rels[i].With)) {
				continue
			}
			with := string(rels[i].With)
			if id, ok := lookup.resolveUniqueCharName(row.worldKey, with); ok {
				rels[i].With = ident.CharacterID(id)
				changed = true
			} else if !lookup.hasAnyCharName(row.worldKey, with) && isUniqueWorldPersonaName(lookup, row.worldKey, with) {
				rels[i].With = ""
				rels[i].WithPersona = true
				changed = true
			}
		}
		if !changed {
			continue
		}
		encoded, err := encodeRelationships(rels)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE characters SET relationships=? WHERE world_key=? AND id=?", encoded, row.worldKey, row.id); err != nil {
			return err
		}
	}

	type persRelRow struct {
		key, worldKey, rels string
	}
	var persRows []persRelRow
	if err := eachRow(ctx, tx, "SELECT persona_key, world_key, relationships FROM personas WHERE relationships <> '[]'", nil, func(r *sql.Rows) error {
		var row persRelRow
		if err := r.Scan(&row.key, &row.worldKey, &row.rels); err != nil {
			return err
		}
		persRows = append(persRows, row)
		return nil
	}); err != nil {
		return err
	}
	for _, row := range persRows {
		rels, err := decodeRelationships(row.rels)
		if err != nil {
			log.WarnContext(ctx, "stored Persona relationships cannot be read and stay as they are", "persona", row.key, "error", err)
			continue
		}
		worlds := []string{row.worldKey}
		if row.worldKey == "" {
			worlds = lookup.personaGames[row.key]
		}
		changed := false
		for i := range rels {
			if rels[i].WithPersona {
				continue
			}
			with := string(rels[i].With)
			if inAnyWorldCharIDs(lookup, worlds, with) {
				continue
			}
			if id, ok := resolveUniqueCharNameInWorlds(lookup, worlds, with); ok {
				rels[i].With = ident.CharacterID(id)
				changed = true
			}
		}
		if !changed {
			continue
		}
		encoded, err := encodeRelationships(rels)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE personas SET relationships=? WHERE persona_key=?", encoded, row.key); err != nil {
			return err
		}
	}
	return nil
}

func isUniqueWorldPersonaName(lookup cardOverlayLookup, worldKey, name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	matches := 0
	for _, pName := range lookup.worldPersonaNames[worldKey] {
		if strings.EqualFold(strings.TrimSpace(pName), trimmed) {
			matches++
		}
	}
	return matches == 1
}

func inAnyWorldCharIDs(lookup cardOverlayLookup, worlds []string, id string) bool {
	for _, wk := range worlds {
		if lookup.hasCharID(wk, id) {
			return true
		}
	}
	return false
}

func resolveUniqueCharNameInWorlds(lookup cardOverlayLookup, worlds []string, name string) (string, bool) {
	var matched string
	for _, wk := range worlds {
		id, ok := lookup.resolveUniqueCharName(wk, name)
		if !ok {
			continue
		}
		if matched != "" && matched != id {
			return "", false
		}
		matched = id
	}
	return matched, matched != ""
}
