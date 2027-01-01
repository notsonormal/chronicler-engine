package settings

import (
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

var DemoAllowedProviders = []string{
	ProviderOpenRouter,
	ProviderOpenCodeGo,
}

type DemoPolicy struct {
	Enabled          bool
	LockedConnection Connection
	ProviderLabel    string
	TermsURL         string
	PrivacyURL       string
}

// RuntimePolicy holds the instance-wide storage and demo policy resolved at startup.
type RuntimePolicy struct {
	BrowserStorageMode      bool
	ForceStopStoringPrompts bool
	Demo                    DemoPolicy
}

func ResolveRuntimePolicy(browserStorageMode bool, storePrompts *bool, demo DemoPolicy) RuntimePolicy {
	forceStop := storePrompts != nil && !*storePrompts
	if demo.Enabled {
		forceStop = true
	}
	return RuntimePolicy{
		BrowserStorageMode:      browserStorageMode,
		ForceStopStoringPrompts: forceStop,
		Demo:                    demo,
	}
}

func (p DemoPolicy) IsLockedConnection(id ident.ConnectionID) bool {
	return p.Enabled && id != "" && id == p.LockedConnection.ID
}

func (p DemoPolicy) MatchesLockedConnection(c Connection) bool {
	if !p.IsLockedConnection(c.ID) {
		return false
	}
	l := p.LockedConnection
	return strings.TrimSpace(c.Name) == strings.TrimSpace(l.Name) &&
		c.Provider == l.Provider &&
		c.Model == l.Model &&
		c.BaseURLOrDefault() == l.BaseURLOrDefault() &&
		strings.TrimSpace(c.APIKey) == "" &&
		c.SingleUserMessage == l.SingleUserMessage &&
		c.MaxContextTokens == l.MaxContextTokens &&
		c.MaxHistoryTokens == l.MaxHistoryTokens &&
		c.MaxOutputTokens == l.MaxOutputTokens &&
		c.CallTimeoutSecs == l.CallTimeoutSecs &&
		c.ReasoningEffort == l.ReasoningEffort &&
		slices.Equal(c.ProviderOrder, l.ProviderOrder) &&
		c.PinProviderOrder == l.PinProviderOrder &&
		c.StructuredAnswers == l.StructuredAnswers
}

func (p DemoPolicy) ValidateVisitorConnection(c Connection) error {
	if !p.Enabled {
		return nil
	}
	if c.ID != "" && c.ID == p.LockedConnection.ID {
		return errtext.New("The demo connection cannot be modified")
	}
	if strings.EqualFold(strings.TrimSpace(c.Name), strings.TrimSpace(p.LockedConnection.Name)) {
		return errtext.Errorf("A connection named '%s' already exists", strings.TrimSpace(p.LockedConnection.Name))
	}
	if !slices.Contains(DemoAllowedProviders, c.Provider) {
		return errtext.New("Demo mode only allows OpenRouter or OpenCode Go connections")
	}
	if strings.TrimSpace(c.APIKey) == "" {
		return errtext.New("In demo mode, you must enter your own API key")
	}
	base := strings.TrimSpace(c.BaseURL)
	if base != "" && base != c.DefaultBaseURL() {
		return errtext.Errorf("Demo mode only allows the standard %s address (%s)", c.ProviderLabel(), c.DefaultBaseURL())
	}
	return nil
}

func (p DemoPolicy) ValidateCallConnection(c Connection) error {
	if !p.Enabled {
		return nil
	}
	if c.ID == p.LockedConnection.ID {
		if !p.MatchesLockedConnection(c) {
			return errtext.New("The locked demo connection does not match server configuration")
		}
		return nil
	}
	return p.ValidateVisitorConnection(c)
}

func (p DemoPolicy) sanitizedLocked() Connection {
	locked := p.LockedConnection
	locked.Name = strings.TrimSpace(locked.Name)
	locked.APIKey = ""
	if strings.TrimSpace(locked.BaseURL) == locked.DefaultBaseURL() {
		locked.BaseURL = ""
	}
	locked.ProviderOrder = slices.Clone(locked.ProviderOrder)
	return locked
}

func cloneModeDefaults(in map[world.NarratorMode]ModePresetBundle) map[world.NarratorMode]ModePresetBundle {
	if len(in) == 0 {
		return nil
	}
	out := make(map[world.NarratorMode]ModePresetBundle, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (p DemoPolicy) SeedSettings(base Settings) Settings {
	locked := p.sanitizedLocked()
	var agents []Agent
	if len(base.Agents) > 0 {
		agents = make([]Agent, len(base.Agents))
		copy(agents, base.Agents)
	}
	return Settings{
		Connections: []Connection{locked},
		Slots: ConnectionSlots{
			Narration:  locked.ID,
			Quantifier: locked.ID,
		},
		TextCheck: TextCheck{
			Mode: TextCheckDisabled,
		},
		Agents:             agents,
		ModeDefaults:       cloneModeDefaults(base.ModeDefaults),
		StopStoringPrompts: true,
	}
}

func (p DemoPolicy) NormalizeRestoredSettings(in Settings) (Settings, error) {
	if !p.Enabled {
		return in, nil
	}
	locked := p.sanitizedLocked()
	out := in
	out.StopStoringPrompts = true
	out.TextCheck.Mode = TextCheckDisabled
	out.Agents = slices.Clone(in.Agents)
	out.ModeDefaults = cloneModeDefaults(in.ModeDefaults)

	conns := make([]Connection, 0, len(in.Connections)+1)
	conns = append(conns, locked)
	for _, c := range in.Connections {
		if c.ID == locked.ID {
			continue
		}
		if err := p.ValidateVisitorConnection(c); err != nil {
			return Settings{}, fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
		}
		cp := c
		cp.BaseURL = strings.TrimSpace(cp.BaseURL)
		cp.ProviderOrder = slices.Clone(c.ProviderOrder)
		conns = append(conns, cp)
	}
	out.Connections = conns
	if err := out.Check(); err != nil {
		return Settings{}, fmt.Errorf("%w: %w", errtext.ErrInvalidInput, err)
	}
	return out, nil
}
