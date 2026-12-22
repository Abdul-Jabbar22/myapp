//go:build !windows

package platform

import "errors"

func ProtectSecret([]byte) ([]byte, error) {
	return nil, errors.New("encrypted cloud credential storage is currently supported on Windows only")
}
func UnprotectSecret([]byte) ([]byte, error) {
	return nil, errors.New("encrypted cloud credential storage is currently supported on Windows only")
}
