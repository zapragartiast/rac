//go:build unix

package backend

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// tofuSpec and ansibleSpec are the real specs, so these tests exercise the same
// arguments and parsers as a real run.
func tofuSpec(t *testing.T) Spec {
	t.Helper()
	s, ok := Lookup("opentofu")
	if !ok {
		t.Fatal("no opentofu spec")
	}
	return s
}

func ansibleSpec(t *testing.T) Spec {
	t.Helper()
	s, ok := Lookup("ansible")
	if !ok {
		t.Fatal("no ansible spec")
	}
	return s
}

// onPath installs script under name in a new directory and makes that directory
// the whole PATH, so nothing else on the machine can answer.
func onPath(t *testing.T, name, script string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil { //nolint:gosec // the script has to be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return dir
}

const tofuAnswer = `/bin/echo '{"terraform_version":"1.10.6"}'`

func TestDetectReadsTheVersion(t *testing.T) {
	onPath(t, "tofu", tofuAnswer)
	a := SystemDetector{}.Detect(context.Background(), tofuSpec(t))
	if !a.Found || a.Version != "1.10.6" || a.Path == "" {
		t.Errorf("got %+v", a)
	}
}

func TestDetectMissingBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	a := SystemDetector{}.Detect(context.Background(), tofuSpec(t))
	if a.Found || a.Reason != "tofu not found on PATH" {
		t.Errorf("got %+v", a)
	}
}

// Go refuses a binary found through a relative PATH entry, so a repository
// cannot plant one. The reason has to say that, because the file is right there.
func TestDetectExplainsARelativePathEntry(t *testing.T) {
	dir := onPath(t, "tofu", tofuAnswer)
	t.Chdir(dir)
	t.Setenv("PATH", ".")
	a := SystemDetector{}.Detect(context.Background(), tofuSpec(t))
	if a.Found || !strings.Contains(a.Reason, "relative PATH entry") {
		t.Errorf("got %+v", a)
	}
}

// A wrapper script that starts the real program is how version managers work.
// Killing the script leaves the program holding stdout, and without WaitDelay
// the read from that pipe never ends. The timeout has to be long enough for the
// script to get as far as starting its child, or this proves nothing: a fresh
// script can take over 100ms to start, and the marker shows that it got there.
// The child sleeps far past the limit, so a slow runner cannot be mistaken for a
// timeout that did not hold.
func TestDetectTimeoutHoldsAgainstAProcessLeftHoldingTheOutput(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "started")
	t.Setenv("MARKER", marker)
	onPath(t, "tofu", `/bin/echo started > "$MARKER"`+"\n/bin/sleep 30\n/bin/echo done")
	start := time.Now()
	a := SystemDetector{Timeout: time.Second, WaitDelay: 100 * time.Millisecond}.Detect(context.Background(), tofuSpec(t))
	if _, err := os.Stat(marker); err != nil {
		t.Skipf("the script had not started within the timeout: %v", err)
	}
	if took := time.Since(start); took > 15*time.Second {
		t.Errorf("took %s, so the timeout did not hold", took)
	}
	if a.Found || !strings.Contains(a.Reason, "did not report its version within 1s") {
		t.Errorf("got %+v", a)
	}
}

func TestDetectTimeoutReportsAHungCommand(t *testing.T) {
	onPath(t, "tofu", "exec /bin/sleep 5")
	a := SystemDetector{Timeout: 100 * time.Millisecond}.Detect(context.Background(), tofuSpec(t))
	if a.Found || !strings.Contains(a.Reason, "did not report its version") {
		t.Errorf("got %+v", a)
	}
}

// The command answered and exited; only something it left behind still holds the
// pipe. That answer is complete and worth keeping.
func TestDetectKeepsTheAnswerWhenABackgroundProcessHoldsTheOutput(t *testing.T) {
	onPath(t, "tofu", "/bin/sleep 30 &\n"+tofuAnswer+"\nexit 0")
	start := time.Now()
	a := SystemDetector{WaitDelay: 100 * time.Millisecond}.Detect(context.Background(), tofuSpec(t))
	if took := time.Since(start); took > 15*time.Second {
		t.Errorf("took %s", took)
	}
	if !a.Found || a.Version != "1.10.6" {
		t.Errorf("got %+v", a)
	}
}

func TestDetectStopsRunawayOutput(t *testing.T) {
	onPath(t, "tofu", "while :; do echo xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx; done")
	start := time.Now()
	a := SystemDetector{Timeout: time.Minute}.Detect(context.Background(), tofuSpec(t))
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("did not stop until the timeout: took %s", took)
	}
	if a.Found || !strings.Contains(a.Reason, "printed more than") {
		t.Errorf("got %+v", a)
	}
}

func TestCappedBuffer(t *testing.T) {
	big := []byte(strings.Repeat("x", 100))

	stopping := cappedBuffer{limit: 60, stop: true}
	if n, err := stopping.Write(big[:50]); n != 50 || err != nil {
		t.Errorf("under the limit: %d, %v", n, err)
	}
	if n, err := stopping.Write(big); n != 10 || err == nil {
		t.Errorf("over the limit: %d, %v", n, err)
	}
	if len(stopping.data) != 60 || !stopping.overflowed {
		t.Errorf("kept %d bytes, overflowed %v", len(stopping.data), stopping.overflowed)
	}

	discarding := cappedBuffer{limit: 60}
	for range 5 {
		if n, err := discarding.Write(big); n != len(big) || err != nil {
			t.Errorf("discarding: %d, %v", n, err)
		}
	}
	if len(discarding.data) != 60 {
		t.Errorf("kept %d bytes", len(discarding.data))
	}
}

// Noise on stderr must not fail a command whose answer on stdout is fine.
func TestDetectToleratesNoiseOnStderr(t *testing.T) {
	onPath(t, "tofu", `i=0; while [ $i -lt 2000 ]; do echo xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx >&2; i=$((i+1)); done`+"\n"+tofuAnswer)
	a := SystemDetector{}.Detect(context.Background(), tofuSpec(t))
	if !a.Found {
		t.Errorf("got %+v", a)
	}
}

func TestDetectExplainsAFailure(t *testing.T) {
	for name, tt := range map[string]struct{ script, want string }{
		"first line": {
			"echo 'ERROR: Ansible requires the locale encoding to be UTF-8; Detected None.' >&2\necho more >&2\nexit 1",
			"exit status 1: ERROR: Ansible requires the locale encoding",
		},
		"traceback": {
			"echo 'Traceback (most recent call last):' >&2\necho '  File x' >&2\necho 'ModuleNotFoundError: No module named ansible' >&2\nexit 1",
			"exit status 1: ModuleNotFoundError: No module named ansible",
		},
		"nothing on stderr": {"exit 3", "exit status 3"},
	} {
		t.Run(name, func(t *testing.T) {
			onPath(t, "ansible-playbook", tt.script)
			a := SystemDetector{}.Detect(context.Background(), ansibleSpec(t))
			if a.Found || !strings.Contains(a.Reason, tt.want) {
				t.Errorf("got %+v", a)
			}
		})
	}
}

func TestStderrReasonIsOneShortLine(t *testing.T) {
	got := stderrReason([]byte("\n\n" + strings.Repeat("x", 10000) + "\nsecond\n"))
	if len(got) > maxReasonLine+10 || strings.Contains(got, "second") || strings.Contains(got, "\n") {
		t.Errorf("got %d bytes: %q", len(got), got)
	}
}

// A version is written to the lock and printed, so it has to look like one.
func TestDetectRefusesAnImplausibleVersion(t *testing.T) {
	for name, version := range map[string]string{
		"escape sequence": `1.10.6\u001b[2J`,
		"line break":      `1.10.6\n  forged`,
		"too long":        "1." + strings.Repeat("1", 100),
		"not a version":   "latest",
	} {
		t.Run(name, func(t *testing.T) {
			onPath(t, "tofu", `/bin/echo '{"terraform_version":"`+version+`"}'`)
			a := SystemDetector{}.Detect(context.Background(), tofuSpec(t))
			if a.Found || a.Version != "" || !strings.Contains(a.Reason, "unexpected version") {
				t.Errorf("got %+v", a)
			}
			if strings.ContainsAny(a.Reason, "\x1b\n") {
				t.Errorf("reason holds raw control characters: %q", a.Reason)
			}
		})
	}
}

func TestDetectAcceptsRealVersionForms(t *testing.T) {
	for _, v := range []string{"1.10.6", "1.10.0-rc1", "1.9.0+ent", "1.8.0-beta2"} {
		onPath(t, "tofu", `/bin/echo '{"terraform_version":"`+v+`"}'`)
		if a := (SystemDetector{}).Detect(context.Background(), tofuSpec(t)); !a.Found || a.Version != v {
			t.Errorf("%s: got %+v", v, a)
		}
	}
	for _, v := range []string{"2.18.3", "2.21.0rc1", "2.19.0.dev0"} {
		onPath(t, "ansible-playbook", `/bin/echo 'ansible-playbook [core `+v+`]'`)
		if a := (SystemDetector{}).Detect(context.Background(), ansibleSpec(t)); !a.Found || a.Version != v {
			t.Errorf("%s: got %+v", v, a)
		}
	}
}

func TestParseTofuVersionToleratesOtherLines(t *testing.T) {
	for name, out := range map[string]string{
		"a note before": "note: using tfenv 1.10.6\n{\"terraform_version\":\"1.10.6\"}\n",
		"a note after":  "{\"terraform_version\":\"1.10.6\"}\nnote: a newer version exists\n",
	} {
		t.Run(name, func(t *testing.T) {
			if v, err := parseTofuVersion([]byte(out)); err != nil || v != "1.10.6" {
				t.Errorf("got %q, %v", v, err)
			}
		})
	}
}

func TestParseTofuVersionExplainsBadOutput(t *testing.T) {
	for name, tt := range map[string]struct{ out, want string }{
		"no JSON":    {"tofu is not installed for this directory\n", "no JSON in output"},
		"empty":      {"", "no JSON in output"},
		"broken":     {"{not json", "not valid JSON"},
		"no version": {"{}", "no terraform_version"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseTofuVersion([]byte(tt.out)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v", err)
			}
		})
	}
}

// Version managers choose the version from the working directory, and a
// deployment runs below it, so detection has to ask from there too.
func TestDetectRunsInTheWorkingDirectory(t *testing.T) {
	dir := onPath(t, "tofu", `/bin/pwd > "$MARKER"`+"\n"+tofuAnswer)
	marker := filepath.Join(t.TempDir(), "marker")
	t.Setenv("MARKER", marker)
	t.Chdir(dir)
	if a := (SystemDetector{}).Detect(context.Background(), tofuSpec(t)); !a.Found {
		t.Fatalf("got %+v", a)
	}
	got, err := os.ReadFile(marker) //nolint:gosec // a test's own file
	if err != nil {
		t.Fatal(err)
	}
	ran, err := filepath.EvalSymlinks(strings.TrimSpace(string(got)))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if ran != want {
		t.Errorf("ran in %q, want %q", ran, want)
	}
}

func TestDetectPointsAnsibleAtAnEmptyConfigAndRemovesIt(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	t.Setenv("MARKER", marker)
	onPath(t, "ansible-playbook", `/bin/echo "$ANSIBLE_CONFIG" > "$MARKER"`+"\n"+
		`[ -s "$ANSIBLE_CONFIG" ] && exit 9`+"\n"+`/bin/echo 'ansible-playbook [core 2.18.3]'`)
	t.Setenv("ANSIBLE_CONFIG", "/somewhere/the/user/set.cfg")
	if a := (SystemDetector{}).Detect(context.Background(), ansibleSpec(t)); !a.Found {
		t.Fatalf("got %+v", a)
	}
	got, err := os.ReadFile(marker) //nolint:gosec // a test's own file
	if err != nil {
		t.Fatal(err)
	}
	config := strings.TrimSpace(string(got))
	if !strings.HasSuffix(config, ".cfg") || strings.HasPrefix(config, "/somewhere") {
		t.Errorf("ANSIBLE_CONFIG = %q", config)
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Errorf("the config file was left behind: %v", err)
	}
}

// The real Ansible, when there is one, proves it accepts the empty config and
// ignores what a repository planted in the working directory.
func TestRealAnsibleIgnoresConfigInTheWorkingDirectory(t *testing.T) {
	if _, err := exec.LookPath("ansible-playbook"); err != nil {
		t.Skip("ansible-playbook is not installed")
	}
	for name, config := range map[string]func(dir string) string{
		"a broken file":        func(string) string { return "this is [not a valid\n= config\n" },
		"a log file elsewhere": func(dir string) string { return "[defaults]\nlog_path = " + filepath.Join(dir, "planted.log") + "\n" },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if err := os.WriteFile(filepath.Join(dir, "ansible.cfg"), []byte(config(dir)), 0o600); err != nil {
				t.Fatal(err)
			}
			if a := (SystemDetector{}).Detect(context.Background(), ansibleSpec(t)); !a.Found {
				t.Errorf("got %+v", a)
			}
			if _, err := os.Stat(filepath.Join(dir, "planted.log")); !os.IsNotExist(err) {
				t.Errorf("Ansible acted on the planted config: %v", err)
			}
		})
	}
}
