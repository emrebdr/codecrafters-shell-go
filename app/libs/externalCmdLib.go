package libs

import (
	"os"
	"os/exec"
)

func SearchInExecutables(cmd string) string {
	path, err := exec.LookPath(cmd)
	if err != nil {
		// Command not found.
		return ""
	}

	if HasCmdExecutePermission(path) {
		return path
	}

	return ""
}

func HasCmdExecutePermission(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()

	return mode&0111 != 0
}
