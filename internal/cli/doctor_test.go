package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"radiant/rac/backend"
)

var (
	backendBlock  = regexp.MustCompile(`(?s)backend "[a-z]+" \{.*?\}\n`)
	ansibleBlock  = regexp.MustCompile(`(?s)backend "ansible" \{.*?\}\n`)
	unknownBlock  = "\nbackend \"pulumi\" {\n  constraint = \">= 1\"\n  resolved   = \"1\"\n}\n"
	terraformPin  = "\nbackend \"terraform\" {\n  constraint = \">= 1.5, < 2.0\"\n  resolved   = \"1.9.0\"\n}\n"
	tofuRange     = ">= 1.8, < 2.0"
	goodMachine   = fakeDetector{"opentofu": "1.10.6", "ansible": "2.18.3"}
	noAnsible     = fakeDetector{"opentofu": "1.10.6"}
	oldTofu       = fakeDetector{"opentofu": "1.7.0", "ansible": "2.18.3"}
	newerTofu     = fakeDetector{"opentofu": "1.11.0", "ansible": "2.18.3"}
	tooNewTofu    = fakeDetector{"opentofu": "2.1.0", "ansible": "2.18.3"}
	terraformOnly = fakeDetector{"terraform": "1.9.0", "ansible": "2.18.3"}
)

// Doctor exists to say in advance what lock, plan and deploy will say. Each row
// is a lock and a machine; doctor and rcp lock have to give the same answer.
func TestDoctorAgreesWithLock(t *testing.T) {
	for _, tt := range []struct {
		name    string
		edit    func(string) string
		machine fakeDetector
		want    int
		output  string
	}{
		{name: "healthy", machine: goodMachine, want: exitOK},
		{name: "a newer version within the range", machine: newerTofu, want: exitOK, output: "installed 1.11.0 differs from pinned 1.10.6"},
		{name: "pinned backend missing", machine: terraformOnly, want: exitInvalid, output: "Locked backend not available"},
		{name: "above the supported range", machine: tooNewTofu, want: exitInvalid, output: "Backend version outside the lock"},
		{
			name:    "a wide constraint does not excuse an unsupported version",
			edit:    func(s string) string { return strings.ReplaceAll(s, tofuRange, ">= 1.0, < 2.0") },
			machine: oldTofu, want: exitInvalid, output: "Backend version outside the lock",
		},
		{
			name:    "a narrow constraint is not an input",
			edit:    func(s string) string { return strings.ReplaceAll(s, tofuRange, ">= 99") },
			machine: goodMachine, want: exitOK, output: `lock records ">= 99"`,
		},
		{
			name:    "no pins and a phase with nothing installed",
			edit:    func(s string) string { return backendBlock.ReplaceAllString(s, "") },
			machine: noAnsible, want: exitInvalid, output: "No usable backend",
		},
		{
			name:    "no pins and everything installed",
			edit:    func(s string) string { return backendBlock.ReplaceAllString(s, "") },
			machine: goodMachine, want: exitOK, output: "not pinned yet",
		},
		{
			name:    "one phase unpinned with nothing installed",
			edit:    func(s string) string { return ansibleBlock.ReplaceAllString(s, "") },
			machine: noAnsible, want: exitInvalid, output: "No usable backend",
		},
		{
			name:    "unknown backend",
			edit:    func(s string) string { return s + unknownBlock },
			machine: goodMachine, want: exitInvalid,
		},
		{
			name:    "two backends for one phase",
			edit:    func(s string) string { return s + terraformPin },
			machine: fakeDetector{"opentofu": "1.10.6", "terraform": "1.9.0", "ansible": "2.18.3"}, want: exitInvalid,
		},
		{
			name:    "malformed constraint",
			edit:    func(s string) string { return strings.ReplaceAll(s, tofuRange, "banana") },
			machine: goodMachine, want: exitInvalid,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := copyExample(t)
			lockPath := filepath.Join(filepath.Dir(path), "recipe.lock")
			withDetector(t, goodMachine)
			var lockOut, lockErr bytes.Buffer
			if code := Execute([]string{"lock", "--no-color", path}, &lockOut, &lockErr); code != exitOK {
				t.Fatalf("creating the lock: exit %d\n%s", code, lockErr.String())
			}
			src, err := os.ReadFile(lockPath)
			if err != nil {
				t.Fatal(err)
			}
			edited := string(src)
			if tt.edit != nil {
				edited = tt.edit(edited)
			}
			write := func() {
				t.Helper()
				if err := os.WriteFile(lockPath, []byte(edited), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write()

			withDetector(t, tt.machine)
			var doctorOut, doctorErr bytes.Buffer
			doctorCode := Execute([]string{"doctor", path}, &doctorOut, &doctorErr)
			if doctorCode != tt.want {
				t.Errorf("doctor: exit %d, want %d\n%s%s", doctorCode, tt.want, doctorOut.String(), doctorErr.String())
			}
			if !strings.Contains(doctorOut.String()+doctorErr.String(), tt.output) {
				t.Errorf("doctor output lacks %q:\n%s%s", tt.output, doctorOut.String(), doctorErr.String())
			}

			write() // doctor must not have needed this, but rcp lock may rewrite it
			lockOut.Reset()
			lockErr.Reset()
			if code := Execute([]string{"lock", "--no-color", path}, &lockOut, &lockErr); code != doctorCode {
				t.Errorf("rcp lock: exit %d, doctor: exit %d\n%s", code, doctorCode, lockErr.String())
			}
		})
	}
}

func TestDoctorLeavesTheLockAlone(t *testing.T) {
	path := copyExample(t)
	lockPath := filepath.Join(filepath.Dir(path), "recipe.lock")
	withDetector(t, goodMachine)
	var out, errb bytes.Buffer
	if code := Execute([]string{"lock", "--no-color", path}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d\n%s", code, errb.String())
	}
	before, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.ReplaceAll(string(before), tofuRange, ">= 99")
	if err := os.WriteFile(lockPath, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Execute([]string{"doctor", path}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d", code)
	}
	after, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != edited {
		t.Error("doctor changed the lock")
	}
}

func TestDoctorRefusesARecipeThatIsNotThere(t *testing.T) {
	withDetector(t, goodMachine)
	dir := t.TempDir()
	for name, path := range map[string]string{
		"missing":   filepath.Join(dir, "typo.rcp"),
		"directory": dir,
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := Execute([]string{"doctor", path}, &out, &errb); code != exitUsage {
				t.Errorf("exit %d, want %d\n%s", code, exitUsage, out.String())
			}
			if !strings.Contains(errb.String(), "recipe:") {
				t.Errorf("stderr = %q", errb.String())
			}
		})
	}
}

// With no argument, doctor is how someone checks a machine before they have a
// Recipe at all.
func TestDoctorWithNoArgumentChecksTheMachine(t *testing.T) {
	withDetector(t, goodMachine)
	t.Chdir(t.TempDir())
	var out, errb bytes.Buffer
	if code := Execute([]string{"doctor"}, &out, &errb); code != exitOK {
		t.Errorf("exit %d\n%s%s", code, out.String(), errb.String())
	}
}

func TestDoctorTreatsAnUnreadableLockAsUnreadableInput(t *testing.T) {
	withDetector(t, goodMachine)
	path := copyExample(t)
	if err := os.Mkdir(filepath.Join(filepath.Dir(path), "recipe.lock"), 0o750); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := Execute([]string{"doctor", path}, &out, &errb); code != exitUsage {
		t.Errorf("exit %d, want %d\n%s", code, exitUsage, errb.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

// A report nobody received is not a pass, even when the machine is healthy.
func TestDoctorReportsAFailedWrite(t *testing.T) {
	withDetector(t, goodMachine)
	var errb bytes.Buffer
	if code := Execute([]string{"doctor"}, failingWriter{}, &errb); code != exitUsage {
		t.Errorf("exit %d, want %d", code, exitUsage)
	}
	if !strings.Contains(errb.String(), "disk full") {
		t.Errorf("stderr = %q", errb.String())
	}
}

// hostileDetector reports values that would drive a terminal or forge a row.
type hostileDetector struct{}

func (hostileDetector) Detect(_ context.Context, s backend.Spec) backend.Availability {
	return backend.Availability{
		Backend: s.Name,
		Path:    "/tmp/\x1b[2J" + s.Binary + "\tforged\n  forged row\u202e",
		Reason:  "gone\x1b[1A\x1b[2K\nforged line\r",
	}
}

func TestDoctorReportHasNoControlCharacters(t *testing.T) {
	withDetector(t, hostileDetector{})
	t.Chdir(t.TempDir())
	var out, errb bytes.Buffer
	if code := Execute([]string{"doctor"}, &out, &errb); code != exitInvalid {
		t.Fatalf("exit %d\n%s", code, out.String())
	}
	report := out.String()
	for _, bad := range []string{"\x1b", "\r", "\u202e", "\t"} {
		if strings.Contains(report, bad) {
			t.Errorf("report holds %q:\n%q", bad, report)
		}
	}
	for line := range strings.Lines(report) {
		if strings.HasPrefix(strings.TrimSpace(line), "forged") {
			t.Errorf("a value started its own line: %q", line)
		}
	}
}

func TestDoctorRefusesControlCharactersInALock(t *testing.T) {
	path := copyExample(t)
	withDetector(t, goodMachine)
	var out, errb bytes.Buffer
	if code := Execute([]string{"lock", "--no-color", path}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d\n%s", code, errb.String())
	}
	lockPath := filepath.Join(filepath.Dir(path), "recipe.lock")
	src, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	hostile := strings.Replace(string(src), `resolved   = "1.10.6"`, `resolved   = "1.10.6\u001b[2J\n  forged"`, 1)
	if hostile == string(src) {
		t.Fatal("the edit changed nothing")
	}
	if err := os.WriteFile(lockPath, []byte(hostile), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := Execute([]string{"doctor", path}, &out, &errb); code != exitInvalid {
		t.Errorf("exit %d\n%s", code, out.String())
	}
	if !strings.Contains(errb.String(), "Invalid lock value") {
		t.Errorf("stderr = %q", errb.String())
	}
	if strings.Contains(out.String()+errb.String(), "\x1b") {
		t.Errorf("an escape sequence reached the terminal: %q", out.String()+errb.String())
	}
}

func TestErrorsPrintNoControlCharacters(t *testing.T) {
	withDetector(t, goodMachine)
	var out, errb bytes.Buffer
	if code := Execute([]string{"doctor", filepath.Join(t.TempDir(), "a\x1b[31m.rcp")}, &out, &errb); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	if strings.Contains(errb.String(), "\x1b") {
		t.Errorf("stderr = %q", errb.String())
	}
}

type countingDetector struct {
	fakeDetector

	calls *int
}

func (c countingDetector) Detect(ctx context.Context, s backend.Spec) backend.Availability {
	*c.calls++
	return c.fakeDetector.Detect(ctx, s)
}

// Each version command can take seconds, and two rounds could disagree with
// each other.
func TestDoctorAsksEachBackendOnce(t *testing.T) {
	calls := 0
	withDetector(t, countingDetector{fakeDetector: goodMachine, calls: &calls})
	t.Chdir(t.TempDir())
	var out, errb bytes.Buffer
	Execute([]string{"doctor"}, &out, &errb)
	if want := len(backend.All()); calls != want {
		t.Errorf("%d detections, want %d", calls, want)
	}
}
