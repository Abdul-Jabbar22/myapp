//go:build !windows

package platform

import "os"

// MachineID uses the system machine id, or the host name where there is none.
func MachineID() (string, error) {
	if raw, err := os.ReadFile("/etc/machine-id"); err == nil {
		return string(raw), nil
	}
	return os.Hostname()
}
