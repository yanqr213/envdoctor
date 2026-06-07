//go:build windows

package checks

import (
	"syscall"
	"unsafe"
)

const gb = uint64(1024 * 1024 * 1024)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var getDiskFreeSpaceEx = kernel32.NewProc("GetDiskFreeSpaceExW")

func FreeBytes(path string) (uint64, error) {
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	var freeBytesAvailable uint64
	ret, _, callErr := getDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(unsafe.Pointer(&freeBytesAvailable)),
		0,
		0,
	)
	if ret == 0 {
		return 0, callErr
	}

	return freeBytesAvailable, nil
}
