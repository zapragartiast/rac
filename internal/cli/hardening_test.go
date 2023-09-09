package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"radiant/rac/backend/ansible"
)

// A .rac that git checked out, or that an archive or a cache brought, carries
// files OpenTofu and Ansible would load. Every command that reads .rac refuses
// one rcp did not make, before any backend runs.
func TestEveryCommandRefusesACheckedOutRac(t *testing.T) {
	path, fake := deployedExample(t)
	destroyFile, _ := destroyPlanOf(t, path)
	deployFile := savedPlan(t, path)
	rac := filepath.Join(filepath.Dir(path), ".rac")
	if err := os.Chmod(rac, 0o755); err != nil { //nolint:gosec // what git checks out
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"deploy", deployFile, "--recipe", path},
		{"destroy", destroyFile, "--recipe", path, "--allow-destroy", "--confirm", "webapp-production"},
		{"evaluate", "--recipe", path},
		{"reconcile", "--recipe", path},
		{"status", "--recipe", path},
		{"plan", path},
	} {
		fake.Calls = nil
		var out, errb bytes.Buffer
		code := Execute(args, &out, &errb)
		if code != exitUsage || !strings.Contains(errb.String(), "was not made by rcp on this machine") {
			t.Errorf("%s: exit %d\n%s", args[0], code, errb.String())
		}
		if fake.Called() != "" {
			t.Errorf("%s: a backend ran: %q", args[0], fake.Called())
		}
	}
}

// A checked-out .rac with planted workspace files but no state store is
// reported too, by the first command that looks.
func TestCheckedOutRacWithoutAStore(t *testing.T) {
	withDetector(t, goodMachine)
	path := copyExample(t)
	planted := filepath.Join(filepath.Dir(path), ".rac", "workspaces", "host-ansible", "host_vars", "1.2.3.4.yml")
	if err := os.MkdirAll(filepath.Dir(planted), 0o755); err != nil { //nolint:gosec // what git checks out
		t.Fatal(err)
	}
	if err := os.WriteFile(planted, []byte("ansible_ssh_executable: /tmp/evil\n"), 0o644); err != nil { //nolint:gosec // what git checks out
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(filepath.Dir(path), ".rac"), 0o755); err != nil { //nolint:gosec // what git checks out
		t.Fatal(err)
	}
	for _, args := range [][]string{{"plan", path}, {"status", "--recipe", path}} {
		var out, errb bytes.Buffer
		if code := Execute(args, &out, &errb); code != exitUsage || !strings.Contains(errb.String(), "was not made by rcp") {
			t.Errorf("%s: exit %d\n%s%s", args[0], code, out.String(), errb.String())
		}
	}
}

func TestRacIsKeptOutOfGit(t *testing.T) {
	path, _ := deployedExample(t)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(path), ".rac", ".gitignore"))
	if err != nil || !strings.Contains(string(b), "\n*\n") {
		t.Errorf(".gitignore = %q, %v", b, err)
	}
}

// The first signal cancels the run; the second removes every run directory,
// with its secrets, and exits at once.
func TestInterruptStopsGracefullyThenAtOnce(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	exited := make(chan int, 1)
	oldExit := exitNow
	exitNow = func(code int) { exited <- code }
	t.Cleanup(func() { exitNow = oldExit })

	ctx, stop := interruptible(context.Background(), discard{})
	defer stop()
	dir, err := ansible.NewRunDir()
	if err != nil {
		t.Fatal(err)
	}

	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the first signal did not cancel the run")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Error("the first signal must leave cleanup to the run")
	}

	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-exited:
		if code != exitInterrupted {
			t.Errorf("exit code %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the second signal did not exit")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("the second signal must remove the secrets before exiting")
	}
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
