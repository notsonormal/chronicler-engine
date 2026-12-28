package calls

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

// Env reads an environment variable. `bootstrap` gives `os.Getenv`; a test gives a map.
type Env func(name string) string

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
