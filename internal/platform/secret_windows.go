//go:build windows

package platform

import (
	"fmt"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	Size uint32
	Data *byte
}

var crypt32 = syscall.NewLazyDLL("crypt32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var procProtect = crypt32.NewProc("CryptProtectData")
var procUnprotect = crypt32.NewProc("CryptUnprotectData")
var procLocalFree = kernel32.NewProc("LocalFree")

const cryptProtectUIForbidden = 0x1

func ProtectSecret(input []byte) ([]byte, error)   { return dpapi(input, true) }
func UnprotectSecret(input []byte) ([]byte, error) { return dpapi(input, false) }
func dpapi(input []byte, protect bool) ([]byte, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("empty secret")
	}
	in := dataBlob{Size: uint32(len(input)), Data: &input[0]}
	var out dataBlob
	proc := procProtect
	if !protect {
		proc = procUnprotect
	}
	r, _, e := proc.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, cryptProtectUIForbidden, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, fmt.Errorf("Windows DPAPI failed: %v", e)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}
