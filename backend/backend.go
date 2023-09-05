// Package backend describes and detects the external executables RaC drives:
// OpenTofu, Terraform and Ansible. A backend does the work; RaC never
// interprets a backend's job itself.
package backend

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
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
	// configEnv names the variable that selects the backend's own config file.
	// Detection points it at an empty file, as a deployment points it at the
	// workspace's: without that, a config file in the working directory, which
	// may belong to a repository just cloned, is read and acted on.
	configEnv string
}

// specs is in default priority order within each family: OpenTofu before
// Terraform.
var specs = []Spec{
	{Name: "opentofu", Family: Infra, Binary: "tofu", MinVersion: "1.8", Below: "2.0",
		versionArgs: []string{"version", "-json"}, parse: parseTofuVersion},
	{Name: "terraform", Family: Infra, Binary: "terraform", MinVersion: "1.5", Below: "2.0",
		versionArgs: []string{"version", "-json"}, parse: parseTofuVersion},
	{Name: "ansible", Family: Host, Binary: "ansible-playbook", MinVersion: "2.16", Below: "3.0",
		versionArgs: []string{"--version"}, parse: parseAnsibleVersion, configEnv: "ANSIBLE_CONFIG"},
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

const (
	defaultVersionTimeout   = 10 * time.Second
	defaultVersionWaitDelay = 2 * time.Second
	// maxVersionOutput is far above anything a version command prints. It stops a
	// broken wrapper from filling memory long before the timeout ends it.
	maxVersionOutput = 64 << 10
	// maxVersionStderr only has to hold the message that explains a failure.
	maxVersionStderr = 16 << 10
	maxReasonLine    = 200
)

// versionShape is what a backend may report as its version. The value is
// written to the lock and printed, so nothing else gets past detection.
var versionShape = regexp.MustCompile(`^[0-9][0-9A-Za-z.+~_-]{0,63}$`)

// errVersionOutputTooLarge stops the copy from the backend's stdout, which
// closes the pipe and ends a command that keeps writing.
var errVersionOutputTooLarge = errors.New("version output too large")

// SystemDetector looks backends up on PATH and asks them for their version.
type SystemDetector struct {
	// Timeout bounds each version command; zero means 10 seconds.
	Timeout time.Duration
	// WaitDelay is how long a process the command left behind may hold its
	// output open once the command has ended or timed out; zero means 2 seconds.
	// Without it the timeout means nothing, because killing a wrapper script does
	// not kill the program it started, and that program still holds the pipe.
	WaitDelay time.Duration
}

// Detect implements Detector. The working directory is left alone on purpose:
// version managers such as asdf and tfenv choose the version from it, and a
// deployment runs below it too.
func (d SystemDetector) Detect(ctx context.Context, s Spec) Availability {
	a := Availability{Backend: s.Name}
	path, err := exec.LookPath(s.Binary)
	switch {
	case errors.Is(err, exec.ErrDot):
		a.Reason = fmt.Sprintf("%s is only on a relative PATH entry (%s), which RaC does not run", s.Binary, path)
		return a
	case err != nil:
		a.Reason = fmt.Sprintf("%s not found on PATH", s.Binary)
		return a
	}
	a.Path = path

	env, cleanup, err := versionEnv(s)
	if err != nil {
		a.Reason = fmt.Sprintf("cannot prepare to ask %s for its version: %s", s.Binary, err)
		return a
	}
	defer cleanup()

	timeout := cmp.Or(d.Timeout, defaultVersionTimeout)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	stdout := cappedBuffer{limit: maxVersionOutput, stop: true}
	stderr := cappedBuffer{limit: maxVersionStderr}
	cmd := exec.CommandContext(ctx, path, s.versionArgs...) //nolint:gosec // fixed binary and arguments
	cmd.Env = env
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = cmp.Or(d.WaitDelay, defaultVersionWaitDelay)
	err = cmd.Run()
	switch {
	case stdout.overflowed:
		a.Reason = fmt.Sprintf("%s printed more than %d bytes when asked for its version", s.Binary, maxVersionOutput)
		return a
	case err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded):
		a.Reason = fmt.Sprintf("%s did not report its version within %s", s.Binary, timeout)
		return a
	case err != nil && !errors.Is(err, exec.ErrWaitDelay):
		// ErrWaitDelay alone means the command succeeded and something it left
		// running kept the pipe open. Its answer is complete.
		a.Reason = fmt.Sprintf("%s failed to report its version: %s%s", s.Binary, err, stderrReason(stderr.data))
		return a
	}

	v, err := s.parse(stdout.data)
	if err == nil && !versionShape.MatchString(v) {
		err = fmt.Errorf("unexpected version %s", excerpt([]byte(v)))
	}
	if err != nil {
		a.Reason = fmt.Sprintf("cannot read the version of %s: %s", s.Binary, err)
		return a
	}
	a.Version = v
	a.Found = true
	return a
}

// versionEnv is the environment for s's version command, and what to clean up
// after it.
func versionEnv(s Spec) (env []string, cleanup func(), err error) {
	if s.configEnv == "" {
		return os.Environ(), func() {}, nil
	}
	f, err := os.CreateTemp("", "rac-detect-*.cfg")
	if err != nil {
		return nil, nil, err
	}
	cleanup = func() { _ = os.Remove(f.Name()) }
	if err := f.Close(); err != nil {
		cleanup()
		return nil, nil, err
	}
	return append(os.Environ(), s.configEnv+"="+f.Name()), cleanup, nil
}

// cappedBuffer keeps the first limit bytes written to it. Past that it either
// fails the write, when stop is set, or discards the rest, so that noise on
// stderr cannot break a command whose answer on stdout is fine.
type cappedBuffer struct {
	data       []byte
	limit      int
	stop       bool
	overflowed bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	room := c.limit - len(c.data)
	if len(p) <= room {
		c.data = append(c.data, p...)
		return len(p), nil
	}
	c.data = append(c.data, p[:room]...)
	c.overflowed = true
	if c.stop {
		return room, errVersionOutputTooLarge
	}
	return len(p), nil
}

// stderrReason picks the line of a failed command's stderr that explains it:
// the first, or the last when the first only opens a Python traceback.
func stderrReason(stderr []byte) string {
	var lines []string
	for line := range strings.Lines(string(stderr)) {
		if t := strings.TrimSpace(line); t != "" {
			lines = append(lines, t)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	line := lines[0]
	if strings.HasPrefix(line, "Traceback") {
		line = lines[len(lines)-1]
	}
	if len(line) > maxReasonLine {
		line = line[:maxReasonLine] + "..."
	}
	return ": " + line
}

// excerpt quotes the start of untrusted output for a message. Quoting escapes
// anything that could drive a terminal.
func excerpt(out []byte) string {
	if len(out) > maxReasonLine {
		return strconv.Quote(string(out[:maxReasonLine])) + "..."
	}
	return strconv.Quote(string(out))
}

// parseTofuVersion reads the JSON object in the output. Wrappers around these
// tools can print a line of their own first, which does not change the answer.
func parseTofuVersion(out []byte) (string, error) {
	start := bytes.IndexByte(out, '{')
	if start < 0 {
		return "", fmt.Errorf("no JSON in output: %s", excerpt(out))
	}
	var v struct {
		Version string `json:"terraform_version"`
	}
	if err := json.NewDecoder(bytes.NewReader(out[start:])).Decode(&v); err != nil {
		return "", fmt.Errorf("output is not valid JSON (%w): %s", err, excerpt(out))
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
