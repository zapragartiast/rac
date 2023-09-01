package adapter

import "testing"

func TestMatchVersion(t *testing.T) {
	node, _ := Builtin().Get("node-ubuntu")
	for constraint, want := range map[string]string{
		"22":      "22.x",
		">= 20":   "24.x",
		"~> 22.1": "22.x",
		"< 22":    "20.x",
	} {
		got, err := node.Match(Requirement{Capability: Capability{Kind: "runtime", Name: "node"}, Version: constraint})
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", constraint, got, err, want)
		}
	}
	if _, err := node.Match(Requirement{Capability: Capability{Kind: "runtime", Name: "node"}, Version: "18"}); err == nil {
		t.Error("node 18 is not supported and should not match")
	}
}

func TestMatchOptionsAndOS(t *testing.T) {
	docker, _ := Builtin().Get("docker-ubuntu")
	rt := Capability{Kind: "runtime", Name: "container"}
	if _, err := docker.Match(Requirement{Capability: rt, Options: map[string]string{"engine": "podman"}}); err == nil {
		t.Error("podman should be rejected by docker-ubuntu")
	}
	if _, err := docker.Match(Requirement{Capability: rt, OS: &OS{Name: "debian", Version: "12"}}); err == nil {
		t.Error("debian should be rejected")
	}
}

func TestChecksumIsStable(t *testing.T) {
	a, _ := Builtin().Get("postgresql-pgdg")
	b, _ := Builtin().Get("postgresql-pgdg")
	if a.Checksum() != b.Checksum() {
		t.Error("checksum differs between identical manifests")
	}
}
