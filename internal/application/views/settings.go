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

type SettingsRoleRow struct {
	Role         string
	Label        string
	HealthCellID string
	SavedFlagID  string
	SetRoute     string
	Options      []ChoiceOption
	Health       RoleHealth
}

type ConnectionRow struct {
	ID               ident.ConnectionID
	Name             string
	ProviderLabel    string
	Model            string
	Locked           bool
	UsedByNarrator   bool
	UsedByQuantifier bool
	LacksAPIKey      bool
	DeleteTitle      string
}

type SettingsPanel struct {
	Roles                    []SettingsRoleRow
	Degraded                 bool
	Connections              []ConnectionRow
	HasConnections           bool
	TextCheckOptions         []ChoiceOption
	StopStoringPrompts       bool
	StopStoringPromptsForced bool
	BrowserStorageMode       bool
	DemoMode                 bool
	DemoProviderLabel        string
	DemoTermsURL             string
	DemoPrivacyURL           string
	LockedConnectionID       ident.ConnectionID
	DemoBudgetExhausted      bool
	MissingAPIKeyWarnings    []appsettings.MissingAPIKeyWarning
}

type ConnectionForm struct {
	Editing            bool
	ID                 string
	Name               string
	Providers          []ChoiceOption
	Model              string
	MaxContextTokens   string
	MaxHistoryTokens   string
	MaxOutputTokens    string
	CallTimeoutSecs    string
	ReasoningEfforts   []ChoiceOption
	HasAPIKey          bool
	BrowserStorageMode bool
	DemoMode           bool
	BaseURL            string
	SingleUserMessage  bool
	ProviderOrder      string
	PinProviderOrder   bool
	StructuredAnswers  bool
	FormAction         string
}

func (r *Reader) Settings(ctx context.Context) (SettingsPanel, error) {
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return SettingsPanel{}, err
	}
	roles, err := r.RoleHealthAll(ctx)
	if err != nil {
		return SettingsPanel{}, err
	}
	warnings := appsettings.MissingAPIKeys(cfg, r.env, r.demo)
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
		emptyLabel string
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
		locked := r.demo.Policy.IsLockedConnection(c.ID)
		var deleteTitle string
		if locked {
			deleteTitle = "The demo connection cannot be deleted"
		} else if refusal := cfg.DeleteRefusal(c.ID); refusal != nil {
			deleteTitle = refusal.Message()
		}
		connRows = append(connRows, ConnectionRow{
			ID:               c.ID,
			Name:             c.Name,
			ProviderLabel:    c.ProviderLabel(),
			Model:            c.Model,
			Locked:           locked,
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

	demoInfo := r.DemoInfo(ctx, nil)

	return SettingsPanel{
		Roles:                    roleRows,
		Degraded:                 slices.ContainsFunc(roleRows, func(r SettingsRoleRow) bool { return r.Health.LastError != "" }),
		Connections:              connRows,
		HasConnections:           len(cfg.Connections) > 0,
		TextCheckOptions:         checkOpts,
		StopStoringPrompts:       r.forceStopStoringPrompts || cfg.StopStoringPrompts,
		StopStoringPromptsForced: r.forceStopStoringPrompts,
		BrowserStorageMode:       r.browserStorageMode,
		DemoMode:                 demoInfo.Enabled,
		DemoProviderLabel:        demoInfo.ProviderLabel,
		DemoTermsURL:             demoInfo.TermsURL,
		DemoPrivacyURL:           demoInfo.PrivacyURL,
		LockedConnectionID:       demoInfo.LockedConnectionID,
		DemoBudgetExhausted:      demoInfo.BudgetExhausted,
		MissingAPIKeyWarnings:    warnings,
	}, nil
}

func (r *Reader) ConnectionForm(ctx context.Context, id *ident.ConnectionID) (ConnectionForm, error) {
	if id == nil {
		form := buildConnectionForm(nil, r.demo.Policy.Enabled)
		form.BrowserStorageMode = r.browserStorageMode
		form.DemoMode = r.demo.Policy.Enabled
		return form, nil
	}
	if r.demo.Policy.IsLockedConnection(*id) {
		return ConnectionForm{}, fmt.Errorf("%w: The demo connection cannot be edited", errtext.ErrInvalidInput)
	}
	cfg, err := r.store.Settings(ctx)
	if err != nil {
		return ConnectionForm{}, err
	}
	conn, ok := cfg.Connection(*id)
	if !ok {
		return ConnectionForm{}, fmt.Errorf("%w: Connection not found", errtext.ErrNotFound)
	}
	form := buildConnectionForm(&conn, r.demo.Policy.Enabled)
	form.BrowserStorageMode = r.browserStorageMode
	form.DemoMode = r.demo.Policy.Enabled
	return form, nil
}

func buildConnectionForm(conn *settings.Connection, demoMode bool) ConnectionForm {
	selectedProvider := settings.ProviderOpenRouter
	selectedEffort := ""
	if conn != nil {
		selectedProvider = conn.Provider
		selectedEffort = conn.ReasoningEffort
	}
	allowed := settings.SelectableProviders
	if demoMode {
		allowed = settings.DemoAllowedProviders
	}
	providers := make([]ChoiceOption, 0, len(allowed))
	for _, p := range allowed {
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
		ID:                string(conn.ID),
		Name:              conn.Name,
		Providers:         providers,
		Model:             conn.Model,
		MaxContextTokens:  formatPositiveInt(conn.MaxContextTokens),
		MaxHistoryTokens:  formatPositiveInt(conn.MaxHistoryTokens),
		MaxOutputTokens:   formatPositiveInt(conn.MaxOutputTokens),
		CallTimeoutSecs:   formatPositiveInt(conn.CallTimeoutSecs),
		ReasoningEfforts:  efforts,
		HasAPIKey:         strings.TrimSpace(conn.APIKey) != "",
		BaseURL:           conn.BaseURL,
		SingleUserMessage: conn.SingleUserMessage,
		ProviderOrder:     strings.Join(conn.ProviderOrder, ", "),
		PinProviderOrder:  conn.PinProviderOrder,
		StructuredAnswers: conn.StructuredAnswers,
		FormAction:        "/connections/" + string(conn.ID) + "/edit",
	}
}

func formatPositiveInt(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}
