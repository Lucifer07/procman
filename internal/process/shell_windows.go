//go:build windows
// +build windows

package process

func getShellCommand() string {
	return "cmd.exe"
}

func getShellArgs() []string {
	return []string{"/c"}
}
