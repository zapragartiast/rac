// Package secrets resolves secret("<path>") references. RaC holds references
// only; a value lives in memory for the duration of the phase that needs it.
package secrets

import (
	"fmt"
	"strings"
)

// Provider resolves a secret path to its value.
type Provider interface {
	Resolve(path string) (string, error)
}

// Env reads secrets from environment variables, the adapter for local
// development. Vault, Infisical and SOPS adapters implement the same interface.
type Env struct {
	Getenv func(string) string
}

// EnvName returns the variable that holds a secret path:
// "production/app/postgres" → RAC_SECRET_PRODUCTION_APP_POSTGRES.
func EnvName(path string) string {
	mapped := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		}
		return '_'
	}, path)
	return "RAC_SECRET_" + mapped
}

// Resolve implements Provider.
func (e Env) Resolve(path string) (string, error) {
	name := EnvName(path)
	v := e.Getenv(name)
	if v == "" {
		return "", fmt.Errorf("secret %q is not available: set %s", path, name)
	}
	return v, nil
}
