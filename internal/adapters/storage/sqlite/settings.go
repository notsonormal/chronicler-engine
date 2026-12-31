package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const sealedAPIKeyPrefix = "enc:v1:"

func sealAPIKey(apiKey string, sealer SecretSealer) (string, error) {
	if apiKey == "" || sealer == nil {
		return apiKey, nil
	}
	return sealer.SealString(apiKey)
}

func unsealAPIKey(connName, apiKey string, sealer SecretSealer, skipAPIKeys bool) (string, error) {
	if skipAPIKeys {
		return "", nil
	}
	if !strings.HasPrefix(apiKey, sealedAPIKeyPrefix) {
		return apiKey, nil
	}
	if sealer == nil {
		return "", fmt.Errorf("connection %q has an encrypted API key, but no encryption key is configured", connName)
	}
	plain, err := sealer.OpenString(apiKey)
	if err != nil {
		return "", fmt.Errorf("connection %q API key could not be decrypted with the configured encryption key", connName)
	}
	return plain, nil
}

func verifyStoredAPIKeys(ctx context.Context, q queryer, sealer SecretSealer) error {
	return eachRow(ctx, q, "SELECT name, api_key FROM connections ORDER BY position", nil, func(r *sql.Rows) error {
		var name, apiKey string
		if err := r.Scan(&name, &apiKey); err != nil {
			return err
		}
		_, err := unsealAPIKey(name, apiKey, sealer, false)
		return err
	})
}

func putSettings(ctx context.Context, q queryer, s settings.Settings, sealer SecretSealer) error {
	words, err := encodeJSON(nonNilStrings(s.TextCheck.IgnoredWords))
	if err != nil {
		return err
	}
	agents, err := encodeAgents(s.Agents)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO settings(id,slot_narration,slot_quantifier,slot_objective_check,slot_impersonate,slot_options,text_check_mode,ignored_words,agents,stop_storing_prompts)
VALUES(1,?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET slot_narration=excluded.slot_narration, slot_quantifier=excluded.slot_quantifier,
 slot_objective_check=excluded.slot_objective_check, slot_impersonate=excluded.slot_impersonate, slot_options=excluded.slot_options, text_check_mode=excluded.text_check_mode,
 ignored_words=excluded.ignored_words, agents=excluded.agents, stop_storing_prompts=excluded.stop_storing_prompts`,
		s.Slots.Narration, s.Slots.Quantifier, s.Slots.ObjectiveCheck, s.Slots.Impersonate, s.Slots.Options,
		s.TextCheck.Mode, words, agents, boolInt(s.StopStoringPrompts))
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM connections"); err != nil {
		return err
	}
	for i, cn := range s.Connections {
		name := strings.TrimSpace(cn.Name)
		apiKey, err := sealAPIKey(cn.APIKey, sealer)
		if err != nil {
			return err
		}
		order, err := encodeJSON(nonNilStrings(cn.ProviderOrder))
		if err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `INSERT INTO connections(id,position,name,name_key,provider,model,api_key,base_url,single_user_message,
max_context_tokens,max_history_tokens,max_output_tokens,call_timeout_secs,reasoning_effort,provider_order,pin_provider_order,structured_answers)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			cn.ID, i, name, strings.ToLower(name), cn.Provider, cn.Model, apiKey, cn.BaseURL, boolInt(cn.SingleUserMessage),
			cn.MaxContextTokens, cn.MaxHistoryTokens, cn.MaxOutputTokens, cn.CallTimeoutSecs, cn.ReasoningEffort,
			order, boolInt(cn.PinProviderOrder), boolInt(cn.StructuredAnswers))
		if err != nil {
			return err
		}
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM mode_defaults"); err != nil {
		return err
	}
	for mode, b := range s.ModeDefaults {
		if _, err := q.ExecContext(ctx, "INSERT INTO mode_defaults(mode,system_preset,quantifier_preset,objective_check_preset,impersonate_preset,options_preset) VALUES(?,?,?,?,?,?)",
			mode, b.System, b.Quantifier, b.ObjectiveCheck, b.Impersonate, b.Options); err != nil {
			return err
		}
	}
	return nil
}

func loadSettings(ctx context.Context, q queryer, sealer SecretSealer, skipAPIKeys bool) (settings.Settings, error) {
	fail := func(err error) (settings.Settings, error) {
		return settings.Settings{}, &ports.ReadError{Record: failure.RecordSettings, Err: err}
	}
	var s settings.Settings
	var mode, wordsRaw, agentsRaw string
	err := q.QueryRowContext(ctx, `SELECT slot_narration,slot_quantifier,slot_objective_check,slot_impersonate,slot_options,text_check_mode,ignored_words,agents,stop_storing_prompts
FROM settings WHERE id=1`).
		Scan(&s.Slots.Narration, &s.Slots.Quantifier, &s.Slots.ObjectiveCheck, &s.Slots.Impersonate, &s.Slots.Options,
			&mode, &wordsRaw, &agentsRaw, &s.StopStoringPrompts)
	if errors.Is(err, sql.ErrNoRows) {
		return fail(ports.ErrMissingSettings)
	}
	if err != nil {
		return fail(err)
	}
	s.TextCheck.Mode = settings.TextCheckMode(mode)
	var words []string
	if err := decodeJSON(wordsRaw, &words); err != nil {
		return fail(err)
	}
	s.TextCheck.IgnoredWords = nonNilStrings(words)
	s.Agents, err = decodeAgents(agentsRaw)
	if err != nil {
		return fail(err)
	}
	s.Connections = []settings.Connection{}
	err = eachRow(ctx, q, `SELECT id,name,provider,model,api_key,base_url,single_user_message,max_context_tokens,max_history_tokens,
max_output_tokens,call_timeout_secs,reasoning_effort,provider_order,pin_provider_order,structured_answers FROM connections ORDER BY position`, nil,
		func(r *sql.Rows) error {
			var cn settings.Connection
			var orderRaw string
			if err := r.Scan(&cn.ID, &cn.Name, &cn.Provider, &cn.Model, &cn.APIKey, &cn.BaseURL, &cn.SingleUserMessage,
				&cn.MaxContextTokens, &cn.MaxHistoryTokens, &cn.MaxOutputTokens, &cn.CallTimeoutSecs, &cn.ReasoningEffort,
				&orderRaw, &cn.PinProviderOrder, &cn.StructuredAnswers); err != nil {
				return err
			}
			var err error
			if cn.APIKey, err = unsealAPIKey(cn.Name, cn.APIKey, sealer, skipAPIKeys); err != nil {
				return err
			}
			var order []string
			if err := decodeJSON(orderRaw, &order); err != nil {
				return err
			}
			cn.ProviderOrder = nonNilStrings(order)
			s.Connections = append(s.Connections, cn)
			return nil
		})
	if err != nil {
		return fail(err)
	}
	s.ModeDefaults = map[world.NarratorMode]settings.ModePresetBundle{}
	err = eachRow(ctx, q, "SELECT mode,system_preset,quantifier_preset,objective_check_preset,impersonate_preset,options_preset FROM mode_defaults", nil,
		func(r *sql.Rows) error {
			var m world.NarratorMode
			var b settings.ModePresetBundle
			if err := r.Scan(&m, &b.System, &b.Quantifier, &b.ObjectiveCheck, &b.Impersonate, &b.Options); err != nil {
				return err
			}
			s.ModeDefaults[m] = b
			return nil
		})
	if err != nil {
		return fail(err)
	}
	return s, nil
}

func (c *catalogStore) Settings(ctx context.Context) (settings.Settings, error) {
	return view(ctx, c.db, func(q queryer) (settings.Settings, error) {
		return loadSettings(ctx, q, c.db.sealer, c.db.skipAPIKeys)
	})
}

func (c *catalogStore) SaveSettings(ctx context.Context, s settings.Settings) error {
	if err := s.Check(); err != nil {
		return bad("%v", err)
	}
	return c.db.write(ctx, func(q queryer) error {
		for mode, bundle := range s.ModeDefaults {
			if err := c.checkBundle(ctx, q, bundle, mode); err != nil {
				return err
			}
		}
		return putSettings(ctx, q, s, c.db.sealer)
	})
}

func (c *catalogStore) DeleteConnection(ctx context.Context, id ident.ConnectionID) error {
	return c.db.write(ctx, func(q queryer) error {
		s, err := loadSettings(ctx, q, c.db.sealer, c.db.skipAPIKeys)
		if err != nil {
			return err
		}
		found := false
		for _, cn := range s.Connections {
			if cn.ID == id {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("%w: connection %q", errtext.ErrNotFound, id)
		}
		if len(s.Connections) == 1 {
			return fmt.Errorf("%w: last connection", errtext.ErrInUse)
		}
		if s.Slots.Narration == id || s.Slots.Quantifier == id {
			return fmt.Errorf("%w: connection %q is a required slot", errtext.ErrInUse, id)
		}
		for _, slot := range []string{"slot_objective_check", "slot_impersonate", "slot_options"} {
			if _, err := q.ExecContext(ctx, "UPDATE settings SET "+slot+"='' WHERE id=1 AND "+slot+"=?", id); err != nil {
				return err
			}
		}
		_, err = q.ExecContext(ctx, "DELETE FROM connections WHERE id=?", id)
		return err
	})
}

var presetColumn = map[preset.Type]string{
	preset.System:         "system_preset",
	preset.Quantifier:     "quantifier_preset",
	preset.ObjectiveCheck: "objective_check_preset",
	preset.Impersonate:    "impersonate_preset",
	preset.Options:        "options_preset",
}

func (c *catalogStore) SetModeDefault(ctx context.Context, mode world.NarratorMode, presetID ident.PresetID) error {
	return c.db.write(ctx, func(q queryer) error {
		has, err := exists(ctx, q, "SELECT 1 FROM settings WHERE id=1")
		if err != nil {
			return err
		}
		if !has {
			return &ports.ReadError{Record: failure.RecordSettings, Err: ports.ErrMissingSettings}
		}
		if !mode.Valid() {
			return bad("unknown narrator mode %q", mode)
		}
		p, err := c.presetQ(ctx, q, presetID)
		if err != nil {
			return err
		}
		if !p.Allows(mode) {
			return fmt.Errorf("%w: preset %q, mode %q", errtext.ErrPresetModeNotAllowed, presetID, mode)
		}
		col, ok := presetColumn[p.Type]
		if !ok {
			return bad("preset %q has unknown kind %q", presetID, p.Type)
		}
		if _, err := q.ExecContext(ctx, "INSERT INTO mode_defaults(mode) VALUES(?) ON CONFLICT(mode) DO NOTHING", mode); err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, "UPDATE mode_defaults SET "+col+"=? WHERE mode=?", presetID, mode)
		return err
	})
}
