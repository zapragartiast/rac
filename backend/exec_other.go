//go:build !unix

package backend

import (
	"os"
	"os/exec"
)

func ownGroup(cmd *exec.Cmd) {
	cmd.Cancel = func() error { return interrupt(cmd) }
}

func interrupt(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Signal(os.Interrupt)
}
