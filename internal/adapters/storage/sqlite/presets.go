package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const presetCols = "id,name,kind,role,instructions,writing_style,output_format,allowed_modes,option_count,response_length,speaker_markup,parameters"

func scanPreset(sc rowScanner) (preset.Preset, error) {
	var p preset.Preset
	var modesRaw string
	var paramsRaw string
	var oc sql.NullInt64
	if err := sc.Scan(&p.ID, &p.Name, &p.Type, &p.Role, &p.Instructions, &p.WritingStyle, &p.OutputFormat,
		&modesRaw, &oc, &p.ResponseLength, &p.SpeakerMarkup, &paramsRaw); err != nil {
		return p, err
	}
	var modes []string
	if err := decodeJSON(modesRaw, &modes); err != nil {
		return p, err
	}
	p.AllowedModes = fromStrings[world.NarratorMode](modes)
	if oc.Valid {
		v := int(oc.Int64)
		p.OptionCount = &v
	}
	if trimmed := strings.TrimSpace(paramsRaw); trimmed != "" && trimmed != "null" {
		if err := decodeJSON(trimmed, &p.Parameters); err != nil {
			return p, err
		}
		if len(p.Parameters.Custom) == 0 {
			p.Parameters.Custom = nil
		}
	}
	return p, nil
}

func (c *catalogStore) presetQ(ctx context.Context, q queryer, id ident.PresetID) (preset.Preset, error) {
	if p, ok := c.presets[id]; ok {
		return p.Clone(), nil
	}
	p, err := scanPreset(q.QueryRowContext(ctx, "SELECT "+presetCols+" FROM presets WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return preset.Preset{}, &ports.ReadError{Record: failure.RecordPreset, Err: errtext.ErrNotFound}
	}
	if err != nil {
		return preset.Preset{}, &ports.ReadError{Record: failure.RecordPreset, Err: err}
	}
	return p, nil
}

func (c *catalogStore) Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	return view(ctx, c.db, func(q queryer) (preset.Preset, error) { return c.presetQ(ctx, q, id) })
}

func (c *catalogStore) Presets(ctx context.Context) ([]preset.Preset, error) {
	out, err := view(ctx, c.db, func(q queryer) ([]preset.Preset, error) {
		list := make([]preset.Preset, 0, len(c.presets))
		for _, p := range c.presets {
			list = append(list, p.Clone())
		}
		err := eachRow(ctx, q, "SELECT "+presetCols+" FROM presets", nil, func(r *sql.Rows) error {
			p, err := scanPreset(r)
			if err != nil {
				return err
			}
			list = append(list, p)
			return nil
		})
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		return list, err
	})
	return out, wrapRead(failure.RecordPreset, err)
}

func (c *catalogStore) presetLookup(ctx context.Context, q queryer) func(ident.PresetID) (preset.Preset, error) {
	return func(id ident.PresetID) (preset.Preset, error) {
		p, err := c.presetQ(ctx, q, id)
		if err != nil {
			if errors.Is(err, errtext.ErrNotFound) {
				return preset.Preset{}, fmt.Errorf("%w: preset %q", errtext.ErrNotFound, id)
			}
			return preset.Preset{}, err
		}
		return p, nil
	}
}

func (c *catalogStore) checkBundle(ctx context.Context, q queryer, bundle settings.ModePresetBundle, mode world.NarratorMode) error {
	return bundle.Check(mode, c.presetLookup(ctx, q))
}

// ensurePresetNameAvailable scans shipped presets (loaded from the data files, not the presets
// table) and stored presets of p.Type rather than using a UNIQUE index, which cannot see the
// shipped entries.
func (c *catalogStore) ensurePresetNameAvailable(ctx context.Context, q queryer, p preset.Preset) error {
	siblings := make([]preset.Preset, 0, len(c.presets))
	for _, sp := range c.presets {
		if sp.Type == p.Type {
			siblings = append(siblings, sp)
		}
	}
	err := eachRow(ctx, q, "SELECT id,name FROM presets WHERE kind=?", []any{p.Type}, func(r *sql.Rows) error {
		var sp preset.Preset
		if err := r.Scan(&sp.ID, &sp.Name); err != nil {
			return err
		}
		sp.Type = p.Type
		siblings = append(siblings, sp)
		return nil
	})
	if err != nil {
		return err
	}
	return preset.CheckNameAvailable(siblings, p.Type, p.Name, p.ID)
}

func (c *catalogStore) ensurePresetModesInUseAllowed(ctx context.Context, q queryer, p, previous preset.Preset) error {
	checkModes := func(query string) error {
		return eachRow(ctx, q, query, []any{p.ID}, func(r *sql.Rows) error {
			var mode world.NarratorMode
			if err := r.Scan(&mode); err != nil {
				return err
			}
			return p.CheckUsedInMode(mode)
		})
	}
	if err := checkModes("SELECT mode FROM mode_defaults WHERE ? IN (system_preset,quantifier_preset,objective_check_preset,impersonate_preset,options_preset)"); err != nil {
		return err
	}
	if err := eachRow(ctx, q, "SELECT narrator_mode FROM worlds WHERE system_preset=?", []any{p.ID}, func(r *sql.Rows) error {
		var mode world.NarratorMode
		if err := r.Scan(&mode); err != nil {
			return err
		}
		return p.CheckUsedInModeAfterEdit(previous, mode)
	}); err != nil {
		return err
	}
	return checkModes("SELECT DISTINCT narrator_mode FROM games WHERE ? IN (preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options)")
}

func (c *catalogStore) SavePreset(ctx context.Context, p preset.Preset) error {
	_, shipped := c.presets[p.ID]
	if err := p.CheckSavable(shipped); err != nil {
		return err
	}
	modes, err := encodeJSON(toStrings(p.AllowedModes))
	if err != nil {
		return err
	}
	var oc any
	if p.OptionCount != nil {
		oc = *p.OptionCount
	}
	paramsRaw, err := encodeJSON(p.Parameters)
	if err != nil {
		return err
	}
	return c.db.write(ctx, func(q queryer) error {
		var existingType preset.Type
		var existingModesRaw string
		err := q.QueryRowContext(ctx, "SELECT kind, allowed_modes FROM presets WHERE id=?", p.ID).Scan(&existingType, &existingModesRaw)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			if err := p.CheckTypeUnchanged(existingType); err != nil {
				return err
			}
			var existingModes []string
			if err := decodeJSON(existingModesRaw, &existingModes); err != nil {
				return err
			}
			previous := preset.Preset{ID: p.ID, Type: existingType, AllowedModes: fromStrings[world.NarratorMode](existingModes)}
			if err := c.ensurePresetModesInUseAllowed(ctx, q, p, previous); err != nil {
				return err
			}
		}
		if err := c.ensurePresetNameAvailable(ctx, q, p); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, "INSERT OR REPLACE INTO presets("+presetCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			p.ID, p.Name, p.Type, p.Role, p.Instructions, p.WritingStyle, p.OutputFormat, modes, oc, p.ResponseLength, boolInt(p.SpeakerMarkup), paramsRaw)
		return err
	})
}

func (c *catalogStore) insertImportedPreset(ctx context.Context, q queryer, p preset.Preset) error {
	if _, shipped := c.presets[p.ID]; shipped || p.IsDefault {
		return &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(p.ID), Err: errtext.ErrDuplicateName}
	}
	if p.ID == "" {
		return bad("preset id is empty")
	}
	if err := p.Validate(); err != nil {
		return bad("%s", err.Error())
	}
	if dup, err := exists(ctx, q, "SELECT 1 FROM presets WHERE id=?", p.ID); err != nil {
		return err
	} else if dup {
		return &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(p.ID), Err: errtext.ErrDuplicateName}
	}
	if err := c.ensurePresetNameAvailable(ctx, q, p); err != nil {
		if errors.Is(err, errtext.ErrDuplicateName) {
			return &ports.ImportCollisionError{Record: failure.RecordPreset, Key: string(p.ID), Err: errtext.ErrDuplicateName}
		}
		return err
	}
	modes, err := encodeJSON(toStrings(p.AllowedModes))
	if err != nil {
		return err
	}
	var oc any
	if p.OptionCount != nil {
		oc = *p.OptionCount
	}
	paramsRaw, err := encodeJSON(p.Parameters)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, "INSERT INTO presets("+presetCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
		p.ID, p.Name, p.Type, p.Role, p.Instructions, p.WritingStyle, p.OutputFormat, modes, oc, p.ResponseLength, boolInt(p.SpeakerMarkup), paramsRaw)
	return err
}

func (c *catalogStore) DeletePreset(ctx context.Context, id ident.PresetID) error {
	if _, shipped := c.presets[id]; shipped {
		return fmt.Errorf("%w: Cannot delete default presets", errtext.ErrReadOnly)
	}
	return c.db.write(ctx, func(q queryer) error {
		has, err := exists(ctx, q, "SELECT 1 FROM presets WHERE id=?", id)
		if err != nil {
			return err
		}
		if !has {
			return fmt.Errorf("%w: preset %q", errtext.ErrNotFound, id)
		}
		inMode, err := exists(ctx, q,
			"SELECT 1 FROM mode_defaults WHERE ? IN (system_preset,quantifier_preset,objective_check_preset,impersonate_preset,options_preset) LIMIT 1", id)
		if err != nil {
			return err
		}
		if inMode {
			return &ports.PresetInUseError{ModeDefault: true}
		}
		var worldCount int
		if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM worlds WHERE system_preset=?", id).Scan(&worldCount); err != nil {
			return err
		}
		if worldCount > 0 {
			return &ports.PresetInUseError{WorldCount: worldCount}
		}
		var gameCount int
		if err := q.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM games WHERE ? IN (preset_system,preset_quantifier,preset_objective_check,preset_impersonate,preset_options)", id).Scan(&gameCount); err != nil {
			return err
		}
		if gameCount > 0 {
			return &ports.PresetInUseError{GameCount: gameCount}
		}
		_, err = q.ExecContext(ctx, "DELETE FROM presets WHERE id=?", id)
		return err
	})
}
