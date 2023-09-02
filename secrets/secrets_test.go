package secrets

import (
	"strings"
	"testing"
)

func TestEnv(t *testing.T) {
	if got := EnvName("production/app/postgres"); got != "RAC_SECRET_PRODUCTION_APP_POSTGRES" {
		t.Errorf("EnvName = %q", got)
	}
	e := Env{Getenv: func(k string) string {
		if k == "RAC_SECRET_A_B" {
			return "value"
		}
		return ""
	}}
	if v, err := e.Resolve("a/b"); err != nil || v != "value" {
		t.Errorf("Resolve = %q, %v", v, err)
	}
	if _, err := e.Resolve("missing"); err == nil || !strings.Contains(err.Error(), "RAC_SECRET_MISSING") {
		t.Errorf("a missing secret should name its variable, got %v", err)
	}
}
