package calls

import (
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

type Env func(name string) string

type DemoKey struct {
	Policy settings.DemoPolicy
	APIKey func() string
}

func nonBlank(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return s
}

func APIKey(c settings.Connection, env Env) string {
	if key := nonBlank(c.APIKey); key != "" {
		return key
	}
	if env == nil {
		return ""
	}
	if name := c.APIKeyEnvVarAtDefaultAddress(); name != "" {
		return nonBlank(env(name))
	}
	return ""
}

func CheckKey(c settings.Connection, env Env) error {
	envVar := c.APIKeyEnvVar()
	if envVar == "" || APIKey(c, env) != "" {
		return nil
	}
	missing := c.ProviderLabel() + " connection '" + c.Label() + "' has no API key: set one on the connection in Settings"
	atDefault := c.APIKeyEnvVarAtDefaultAddress()
	detail := missing + ". " + envVar + " goes only to the default address " + c.DefaultBaseURL()
	if atDefault != "" {
		detail = missing + ", or export " + envVar
	}
	return &ports.MissingKeyError{Connection: c.Label(), EnvVar: atDefault, Detail: detail}
}

// ResolveKey enforces DemoPolicy and returns the effective API key without letting visitor
// Connections fall back to server environment variables.
func ResolveKey(c settings.Connection, env Env, demo DemoKey) (string, error) {
	if !demo.Policy.Enabled {
		if err := CheckKey(c, env); err != nil {
			return "", err
		}
		return APIKey(c, env), nil
	}
	if demo.Policy.IsLockedConnection(c.ID) {
		if err := demo.Policy.ValidateCallConnection(c); err != nil {
			return "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
		}
		var key string
		if demo.APIKey != nil {
			key = nonBlank(demo.APIKey())
		}
		if key == "" {
			return "", &ports.MissingKeyError{
				Connection: c.Label(),
				Detail:     "Demo API key is not configured on the server",
			}
		}
		return key, nil
	}
	if nonBlank(c.APIKey) == "" {
		probe := c
		probe.APIKey = "present"
		if err := demo.Policy.ValidateCallConnection(probe); err != nil {
			return "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
		}
		return "", &ports.MissingKeyError{
			Connection: c.Label(),
			Detail:     c.ProviderLabel() + " connection '" + c.Label() + "' has no API key: in demo mode, enter your own API key in Settings",
		}
	}
	if err := demo.Policy.ValidateCallConnection(c); err != nil {
		return "", fmt.Errorf("%w: %s", errtext.ErrInvalidInput, err.Error())
	}
	return nonBlank(c.APIKey), nil
}
