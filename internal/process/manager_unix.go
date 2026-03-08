//go:build !windows
// +build !windows

package process

import (
	"os/exec"
	"syscall"
	"time"
)

func (m *Manager) setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
		Pgid:    0,
	}
}

func (m *Manager) terminateProcess(mp *ManagedProcess) {
	// Send SIGTERM to process group
	if mp.Cmd != nil && mp.Cmd.Process != nil {
		pid := mp.Cmd.Process.Pid
		syscall.Kill(-pid, syscall.SIGTERM)
	}
}

func (m *Manager) killProcessGroup(mp *ManagedProcess) {
	if mp.Cmd != nil && mp.Cmd.Process != nil {
		pid := mp.Cmd.Process.Pid
		syscall.Kill(-pid, syscall.SIGKILL)
	}
}

func (m *Manager) verifyProcessDead(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err != nil
}

func (m *Manager) getGracefulShutdownDelay() time.Duration {
	return 2 * time.Second
}

func (m *Manager) getExitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitError, ok := err.(*exec.ExitError); ok {
		if status, ok := exitError.Sys().(syscall.WaitStatus); ok {
			return status.ExitStatus()
		}
	}
	return -1
}
