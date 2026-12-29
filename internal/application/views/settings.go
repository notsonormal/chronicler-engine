package views

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

// SettingsRoleRow is one Role selector and health cell on the Settings Connections sub-tab.
type SettingsRoleRow struct {
	Role         string
	Label        string
	HealthCellID string
	SavedFlagID  string
	SetRoute     string
	Options      []ChoiceOption
	Health       RoleHealth
}

// ConnectionRow is one saved Connection row in the Settings Connections list.
type ConnectionRow struct {
	ID               ident.ConnectionID
	Name             string
	ProviderLabel    string
	Model            string
	UsedByNarrator   bool
	UsedByQuantifier bool
	LacksAPIKey      bool
	DeleteTitle      string
}

// SettingsPanel is the read model of the `settings` screen part.
type SettingsPanel struct {
	Roles                    []SettingsRoleRow
	Degraded                 bool
	Connections              []ConnectionRow
	TextCheckOptions         []ChoiceOption
	StopStoringPrompts       bool
	StopStoringPromptsForced bool
	MissingAPIKeyWarnings    []appsettings.MissingAPIKeyWarning
}

// ConnectionForm is the read model of the Add/Edit Connection dialog fragment.
type ConnectionForm struct {
	Editing           bool
	Name              string
	Providers         []ChoiceOption
	Model             string
	MaxContextTokens  string
	MaxHistoryTokens  string
	MaxOutputTokens   string
	CallTimeoutSecs   string
	ReasoningEfforts  []ChoiceOption
	APIKey            string
	BaseURL           string
	SingleUserMessage bool
	ProviderOrder     string
	PinProviderOrder  bool
	FormAction        string
}

// Settings builds the read model of the `settings` screen part.
func (r *Reader) Settings(ctx context.Context) (SettingsPanel, error) {
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return SettingsPanel{}, err
	}
	roles, err := r.RoleHealthAll(ctx)
	if err != nil {
		return SettingsPanel{}, err
	}
	warnings := appsettings.MissingAPIKeys(cfg, r.env)
	lacksKey := make(map[ident.ConnectionID]bool, len(warnings))
	for _, w := range warnings {
		lacksKey[w.ConnectionID] = true
	}

	healthByRole := make(map[failure.Role]RoleHealth, len(roles))
	for _, h := range roles {
		healthByRole[h.Role] = h
	}
	roleSpecs := []struct {
		role       failure.Role
		route      string
		selectedID ident.ConnectionID
		emptyLabel string // the choice that empties an optional slot
	}{
		{failure.Narrator, "/connections/set-narrator", cfg.Slots.Narration, ""},
		{failure.Quantifier, "/connections/set-quantifier", cfg.Slots.Quantifier, ""},
		{failure.ObjectiveCheck, "/connections/set-objective-check", cfg.Slots.ObjectiveCheck, "Same as Quantifier"},
	}
	roleRows := make([]SettingsRoleRow, 0, len(roleSpecs))
	for _, spec := range roleSpecs {
		opts := make([]ChoiceOption, 0, len(cfg.Connections)+1)
		if spec.emptyLabel != "" {
			opts = append(opts, ChoiceOption{Label: spec.emptyLabel, Selected: spec.selectedID == ""})
		}
		for _, c := range cfg.Connections {
			opts = append(opts, ChoiceOption{
				Value:    string(c.ID),
				Label:    c.Name,
				Selected: c.ID == spec.selectedID,
			})
		}
		h := healthByRole[spec.role]
		if h.Role == "" {
			h.Role = spec.role
		}
		agent := string(spec.role)
		roleRows = append(roleRows, SettingsRoleRow{
			Role:         agent,
			Label:        spec.role.Label(),
			HealthCellID: "role-health-" + agent,
			SavedFlagID:  "role-saved-" + agent,
			SetRoute:     spec.route,
			Options:      opts,
			Health:       h,
		})
	}

	ordered := cfg.OrderedConnections()
	connRows := make([]ConnectionRow, 0, len(ordered))
	for _, c := range ordered {
		var deleteTitle string
		if refusal := cfg.DeleteRefusal(c.ID); refusal != nil {
			deleteTitle = refusal.Message()
		}
		connRows = append(connRows, ConnectionRow{
			ID:               c.ID,
			Name:             c.Name,
			ProviderLabel:    c.ProviderLabel(),
			Model:            c.Model,
			UsedByNarrator:   c.ID == cfg.Slots.Narration,
			UsedByQuantifier: c.ID == cfg.Slots.Quantifier,
			LacksAPIKey:      lacksKey[c.ID],
			DeleteTitle:      deleteTitle,
		})
	}

	checkOpts := make([]ChoiceOption, 0, len(settings.AllTextCheckModes))
	for _, mode := range settings.AllTextCheckModes {
		checkOpts = append(checkOpts, ChoiceOption{
			Value:    string(mode),
			Label:    mode.Label(),
			Selected: mode == cfg.TextCheck.Mode,
		})
	}

	return SettingsPanel{
		Roles:                    roleRows,
		Degraded:                 slices.ContainsFunc(roleRows, func(r SettingsRoleRow) bool { return r.Health.LastError != "" }),
		Connections:              connRows,
		TextCheckOptions:         checkOpts,
		StopStoringPrompts:       r.forceStopStoringPrompts || cfg.StopStoringPrompts,
		StopStoringPromptsForced: r.forceStopStoringPrompts,
		MissingAPIKeyWarnings:    warnings,
	}, nil
}

// ConnectionForm builds the read model for adding a new Connection (id == nil) or editing
// an existing Connection.
func (r *Reader) ConnectionForm(ctx context.Context, id *ident.ConnectionID) (ConnectionForm, error) {
	if id == nil {
		return buildConnectionForm(nil), nil
	}
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return ConnectionForm{}, err
	}
	conn, ok := cfg.Connection(*id)
	if !ok {
		return ConnectionForm{}, fmt.Errorf("%w: Connection not found", errtext.ErrNotFound)
	}
	return buildConnectionForm(&conn), nil
}

func buildConnectionForm(conn *settings.Connection) ConnectionForm {
	selectedProvider := settings.ProviderOpenRouter
	selectedEffort := ""
	if conn != nil {
		selectedProvider = conn.Provider
		selectedEffort = conn.ReasoningEffort
	}
	providers := make([]ChoiceOption, 0, len(settings.SelectableProviders))
	for _, p := range settings.SelectableProviders {
		providers = append(providers, ChoiceOption{
			Value:    settings.ProviderWireID(p),
			Label:    settings.ProviderLabelOf(p),
			Selected: p == selectedProvider,
		})
	}
	efforts := make([]ChoiceOption, 0, 1+len(settings.AllReasoningEfforts))
	efforts = append(efforts, ChoiceOption{
		Value:    "",
		Label:    "Provider default",
		Selected: selectedEffort == "",
	})
	for _, eff := range settings.AllReasoningEfforts {
		efforts = append(efforts, ChoiceOption{
			Value:    eff,
			Label:    settings.ReasoningEffortLabel(eff),
			Selected: eff == selectedEffort,
		})
	}
	if conn == nil {
		return ConnectionForm{
			Providers:        providers,
			ReasoningEfforts: efforts,
			FormAction:       "/connections/add",
		}
	}
	return ConnectionForm{
		Editing:           true,
		Name:              conn.Name,
		Providers:         providers,
		Model:             conn.Model,
		MaxContextTokens:  formatPositiveInt(conn.MaxContextTokens),
		MaxHistoryTokens:  formatPositiveInt(conn.MaxHistoryTokens),
		MaxOutputTokens:   formatPositiveInt(conn.MaxOutputTokens),
		CallTimeoutSecs:   formatPositiveInt(conn.CallTimeoutSecs),
		ReasoningEfforts:  efforts,
		APIKey:            conn.APIKey,
		BaseURL:           conn.BaseURL,
		SingleUserMessage: conn.SingleUserMessage,
		ProviderOrder:     strings.Join(conn.ProviderOrder, ", "),
		PinProviderOrder:  conn.PinProviderOrder,
		FormAction:        "/connections/" + string(conn.ID) + "/edit",
	}
}

func formatPositiveInt(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}
