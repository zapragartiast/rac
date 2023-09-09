package backend

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"sync"
	"time"
)

// Exec runs a command. Tests substitute a fake.
type Exec interface {
	Run(ctx context.Context, dir string, env []string, name string, args ...string) (stdout, stderr []byte, exitCode int, err error)
}

// SystemExec runs real processes.
type SystemExec struct{}

// StopGrace is how long a backend may take to stop after it is interrupted
// before it is killed. OpenTofu finishes the provider call it is in and saves
// its state, which can take minutes while a server is being created.
var StopGrace = 5 * time.Minute

// running holds the processes SystemExec started that have not exited, so a
// second interrupt can reach them.
var running = struct {
	sync.Mutex
	cmds map[*exec.Cmd]bool
}{cmds: map[*exec.Cmd]bool{}}

// Run implements Exec. A non-zero exit is reported through exitCode, not err.
//
// The process runs in a process group of its own. A Ctrl-C at the terminal
// then reaches rcp alone, and a cancelled ctx sends the group exactly one
// interrupt: OpenTofu stops after the operation it is in and saves its state,
// where two interrupts, one from the terminal and one from rcp, would make it
// quit at once. Only after StopGrace is the process killed.
func (SystemExec) Run(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, []byte, int, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the binary comes from backend detection
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = StopGrace
	ownGroup(cmd)
	if err := cmd.Start(); err != nil {
		return nil, nil, 0, err
	}
	running.Lock()
	running.cmds[cmd] = true
	running.Unlock()
	err := cmd.Wait()
	running.Lock()
	delete(running.cmds, cmd)
	running.Unlock()

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.Bytes(), stderr.Bytes(), exitErr.ExitCode(), nil
	}
	return stdout.Bytes(), stderr.Bytes(), 0, err
}

// InterruptAll interrupts every running backend process again. rcp calls it
// on a second Ctrl-C, which for OpenTofu, as at its own prompt, means stop at
// once.
func InterruptAll() {
	running.Lock()
	defer running.Unlock()
	for cmd := range running.cmds {
		_ = interrupt(cmd)
	}
}
