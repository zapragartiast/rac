package backend

import "testing"

func TestParseVersions(t *testing.T) {
	tofu := []byte(`{"terraform_version": "1.10.6", "platform": "linux_amd64"}`)
	if v, err := parseTofuVersion(tofu); err != nil || v != "1.10.6" {
		t.Errorf("tofu: %q, %v", v, err)
	}
	ansible := []byte("ansible-playbook [core 2.18.3]\n  config file = None\n")
	if v, err := parseAnsibleVersion(ansible); err != nil || v != "2.18.3" {
		t.Errorf("ansible: %q, %v", v, err)
	}
	if _, err := parseAnsibleVersion([]byte("ansible 2.9.6\n")); err == nil {
		t.Error("pre-core ansible output should not parse")
	}
	if _, err := parseTofuVersion([]byte(`{}`)); err == nil {
		t.Error("empty version should fail")
	}
}

func TestConstraint(t *testing.T) {
	s, _ := Lookup("opentofu")
	if got := s.Constraint(""); got != ">= 1.8, < 2.0" {
		t.Errorf("Supported = %q", got)
	}
	if got := s.Constraint("1.9"); got != ">= 1.9, < 2.0" {
		t.Errorf("Constraint(1.9) = %q", got)
	}
	if got := s.Constraint("1.6"); got != ">= 1.8, < 2.0" {
		t.Errorf("a lower adapter minimum must not widen the range: %q", got)
	}
	if !Satisfies("1.10.6", ">= 1.8, < 2.0") || Satisfies("2.0.0", ">= 1.8, < 2.0") {
		t.Error("Satisfies is wrong")
	}
}
