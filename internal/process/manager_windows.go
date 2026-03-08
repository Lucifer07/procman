//go:build windows
// +build windows

package process

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

func (m *Manager) setProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

func (m *Manager) terminateProcess(mp *ManagedProcess) {
	// Windows: Send Ctrl+Break to process
	if mp.Cmd != nil && mp.Cmd.Process != nil {
		mp.Cmd.Process.Signal(syscall.SIGINT)
	}
}

func (m *Manager) killProcessGroup(mp *ManagedProcess) {
	// Windows: Kill process directly
	if mp.Cmd != nil && mp.Cmd.Process != nil {
		mp.Cmd.Process.Kill()
	}
}

func (m *Manager) verifyProcessDead(pid int) bool {
	// Windows: Check if process still exists
	p, err := os.FindProcess(pid)
	if err != nil {
		return true
	}
	defer p.Release()
	err = p.Signal(syscall.Signal(0))
	return err != nil
}

func (m *Manager) getGracefulShutdownDelay() time.Duration {
	return 5 * time.Second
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
