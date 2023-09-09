package backend

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A cancelled context interrupts the process group once and waits for it to
// stop, rather than killing the process: OpenTofu needs that to save its
// state. What the process started is interrupted too.
func TestCancelInterruptsTheProcessGroup(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "backend.sh")
	// The child runs in the foreground: a non-interactive shell starts its
	// background jobs with SIGINT ignored, as no backend does.
	body := "#!/bin/sh\n" +
		"trap 'touch " + filepath.Join(dir, "parent-interrupted") + "; exit 3' INT\n" +
		"touch " + filepath.Join(dir, "started") + "\n" +
		"sh -c \"trap 'touch " + filepath.Join(dir, "child-interrupted") + "; exit 0' INT; while :; do sleep 0.1; done\"\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil { //nolint:gosec // a test script
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for range 100 {
			if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	_, _, code, _ := SystemExec{}.Run(ctx, dir, os.Environ(), script)
	if time.Since(start) > 10*time.Second {
		t.Errorf("took %v; the process should stop on the interrupt", time.Since(start))
	}
	if code != 3 {
		t.Errorf("exit code %d, want 3 from the interrupt handler", code)
	}
	for _, mark := range []string{"parent-interrupted", "child-interrupted"} {
		if _, err := os.Stat(filepath.Join(dir, mark)); err != nil {
			t.Errorf("%s: %v", mark, err)
		}
	}
}

// A process that ignores the interrupt is killed once StopGrace has passed,
// so a stuck backend cannot hold rcp forever.
func TestStuckProcessIsKilledAfterTheGrace(t *testing.T) {
	old := StopGrace
	StopGrace = 300 * time.Millisecond
	t.Cleanup(func() { StopGrace = old })
	dir := t.TempDir()
	script := filepath.Join(dir, "stuck.sh")
	body := "#!/bin/sh\ntrap '' INT\ntouch " + filepath.Join(dir, "started") + "\nwhile :; do sleep 0.1; done\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil { //nolint:gosec // a test script
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for range 100 {
			if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		cancel()
	}()
	start := time.Now()
	_, _, _, _ = SystemExec{}.Run(ctx, dir, os.Environ(), script)
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("took %v; the process should be killed after the grace", d)
	}
}
