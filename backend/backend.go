// Package backend describes and detects the external executables RaC drives:
// OpenTofu, Terraform and Ansible. A backend does the work; RaC never
// interprets a backend's job itself.
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"time"

	"github.com/hashicorp/go-version"
)

// Family groups interchangeable backends. One Recipe uses exactly one backend
// per family, so a deployment is never touched by both OpenTofu and Terraform.
type Family string

// Backend families.
const (
	// Infra provisions infrastructure: servers, DNS records.
	Infra Family = "infra"
	// Host configures hosts over SSH.
	Host Family = "host"
)

// Families returns the backend families in the order deployment phases use
// them: infrastructure first, then hosts.
func Families() []Family { return []Family{Infra, Host} }

// Spec describes one backend RaC can drive.
type Spec struct {
	Name   string
	Family Family
	Binary string
	// MinVersion and Below bound the versions this release of RaC is built
	// against: MinVersion <= v < Below.
	MinVersion  string
	Below       string
	versionArgs []string
	parse       func([]byte) (string, error)
}

// specs is in default priority order within each family: OpenTofu before
// Terraform.
var specs = []Spec{
	{Name: "opentofu", Family: Infra, Binary: "tofu", MinVersion: "1.8", Below: "2.0",
		versionArgs: []string{"version", "-json"}, parse: parseTofuVersion},
	{Name: "terraform", Family: Infra, Binary: "terraform", MinVersion: "1.5", Below: "2.0",
		versionArgs: []string{"version", "-json"}, parse: parseTofuVersion},
	{Name: "ansible", Family: Host, Binary: "ansible-playbook", MinVersion: "2.16", Below: "3.0",
		versionArgs: []string{"--version"}, parse: parseAnsibleVersion},
}

// Supported is the version constraint this release of RaC accepts.
func (s Spec) Supported() string { return s.Constraint("") }

// Constraint narrows Supported to at least minVersion, when that is higher.
func (s Spec) Constraint(minVersion string) string {
	low := s.MinVersion
	if minVersion != "" {
		a, errA := version.NewVersion(minVersion)
		b, errB := version.NewVersion(low)
		if errA == nil && errB == nil && a.GreaterThan(b) {
			low = minVersion
		}
	}
	return ">= " + low + ", < " + s.Below
}

// Satisfies reports whether v is within constraint.
func Satisfies(v, constraint string) bool {
	ver, err := version.NewVersion(v)
	if err != nil {
		return false
	}
	c, err := version.NewConstraint(constraint)
	return err == nil && c.Check(ver)
}

// All returns every known backend in priority order.
func All() []Spec { return append([]Spec(nil), specs...) }

// Lookup returns the backend with the given name.
func Lookup(name string) (Spec, bool) {
	for _, s := range specs {
		if s.Name == name {
			return s, true
		}
	}
	return Spec{}, false
}

// InFamily returns the backends of f in priority order.
func InFamily(f Family) []Spec {
	var out []Spec
	for _, s := range specs {
		if s.Family == f {
			out = append(out, s)
		}
	}
	return out
}

// Availability is the result of detecting one backend on this machine.
type Availability struct {
	Backend string
	Path    string
	Version string
	// Found is true when the binary exists and reported a version.
	Found bool
	// Reason explains why Found is false.
	Reason string
}

// Detector finds backends on the machine. Tests substitute a fake.
type Detector interface {
	Detect(ctx context.Context, s Spec) Availability
}

// SystemDetector looks backends up on PATH and asks them for their version.
type SystemDetector struct {
	// Timeout bounds each version command; zero means 10 seconds.
	Timeout time.Duration
}

// Detect implements Detector.
func (d SystemDetector) Detect(ctx context.Context, s Spec) Availability {
	a := Availability{Backend: s.Name}
	path, err := exec.LookPath(s.Binary)
	if err != nil {
		a.Reason = fmt.Sprintf("%s not found on PATH", s.Binary)
		return a
	}
	a.Path = path

	timeout := d.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout bytes.Buffer
	cmd := exec.CommandContext(ctx, path, s.versionArgs...) //nolint:gosec // fixed binary and arguments
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		a.Reason = fmt.Sprintf("%s failed to report its version: %s", s.Binary, err)
		return a
	}
	v, err := s.parse(stdout.Bytes())
	if err != nil {
		a.Reason = fmt.Sprintf("cannot read the version of %s: %s", s.Binary, err)
		return a
	}
	a.Version = v
	a.Found = true
	return a
}

func parseTofuVersion(out []byte) (string, error) {
	var v struct {
		Version string `json:"terraform_version"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return "", err
	}
	if v.Version == "" {
		return "", errors.New("no terraform_version in output")
	}
	return v.Version, nil
}

var ansibleCoreRe = regexp.MustCompile(`\[core ([0-9][^\]\s]*)\]`)

func parseAnsibleVersion(out []byte) (string, error) {
	m := ansibleCoreRe.FindSubmatch(out)
	if m == nil {
		return "", errors.New("no ansible-core version in output")
	}
	return string(m[1]), nil
}
