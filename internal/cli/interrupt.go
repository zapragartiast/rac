package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"radiant/rac/backend"
	"radiant/rac/backend/ansible"
)

// exitNow ends the process on a second interrupt; tests replace it.
var exitNow = os.Exit

// exitInterrupted is the exit code of a run stopped by a second interrupt:
// 128 plus SIGINT, as shells report it.
const exitInterrupted = 130

// interruptible returns a context for a run that reaches servers. Without it,
// Ctrl-C, or the SIGTERM a CI system sends to cancel a job, ends rcp at once:
// no deferred cleanup runs, so a playbook's secrets file stays on disk, and
// the backend process is left running with the deployment's lease held.
//
// The first SIGINT or SIGTERM cancels the context. The running backend is
// interrupted, the run fails the way any failed run does, with its secrets
// removed, its receipt written and its lease released. A second signal
// interrupts the backends again, removes every secrets file, and exits.
// stop undoes it all and must be called when the run ends.
func interruptible(parent context.Context, w io.Writer) (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancel(parent)
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case <-done:
			return
		case sig := <-signals:
			_, _ = fmt.Fprintf(w, "\n%s: stopping after the step that is running. Press Ctrl-C again to stop at once.\n", name(sig))
			cancel()
		}
		select {
		case <-done:
			return
		case <-signals:
			backend.InterruptAll()
			ansible.RemoveRunDirs()
			_, _ = fmt.Fprintln(w, "Stopped at once. The deployment's lease expires within an hour, or when the next run finds it stale.")
			exitNow(exitInterrupted)
		}
	}()
	return ctx, func() {
		signal.Stop(signals)
		close(done)
		cancel()
	}
}

func name(sig os.Signal) string {
	if sig == syscall.SIGTERM {
		return "Terminated"
	}
	return "Interrupted"
}
