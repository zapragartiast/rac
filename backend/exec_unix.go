//go:build unix

package backend

import (
	"os/exec"
	"syscall"
)

// ownGroup starts cmd in a new process group, and makes a cancelled context
// interrupt that group instead of killing the process.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return interrupt(cmd) }
}

// interrupt sends SIGINT to cmd's process group, which reaches what it
// started too, such as the ssh processes of Ansible.
func interrupt(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
}
