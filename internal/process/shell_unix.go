//go:build !windows
// +build !windows

package process

func getShellCommand() string {
	return "/bin/sh"
}

func getShellArgs() []string {
	return []string{"-c"}
}
