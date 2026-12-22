package platform

import (
	"syscall"
	"unsafe"
)

// MachineID reads the Windows MachineGuid from the registry.
func MachineID() (string, error) {
	path, err := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\Cryptography`)
	if err != nil {
		return "", err
	}
	name, err := syscall.UTF16PtrFromString("MachineGuid")
	if err != nil {
		return "", err
	}
	var key syscall.Handle
	// KEY_WOW64_64KEY (0x0100) reads the same value from 32-bit and 64-bit builds.
	if err = syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, path, 0, syscall.KEY_READ|0x0100, &key); err != nil {
		return "", err
	}
	defer syscall.RegCloseKey(key)
	var buf [128]uint16
	size := uint32(len(buf) * 2)
	if err = syscall.RegQueryValueEx(key, name, nil, nil, (*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return "", err
	}
	return syscall.UTF16ToString(buf[:]), nil
}
