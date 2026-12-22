//go:build !windows

package platform

import (
	"os/exec"
	"runtime"
)

func OpenFile(path string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	return exec.Command(name, path).Start()
}
