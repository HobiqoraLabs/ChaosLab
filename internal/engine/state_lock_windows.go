//go:build windows

package engine

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	lockFileFailImmediately = 0x1
	lockFileExclusiveLock   = 0x2
	errorLockViolation      = syscall.Errno(33)
)

var (
	lockFileEx   = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	unlockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("UnlockFileEx")
)

func tryLockRunStateFile(file *os.File) (bool, error) {
	var overlapped syscall.Overlapped
	result, _, callErr := lockFileEx.Call(file.Fd(), lockFileExclusiveLock|lockFileFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&overlapped)))
	runtime.KeepAlive(&overlapped)
	if result != 0 {
		return true, nil
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorLockViolation {
		return false, nil
	}
	return false, fmt.Errorf("LockFileEx failed: %w", callErr)
}

func unlockRunStateFile(file *os.File) error {
	var overlapped syscall.Overlapped
	result, _, callErr := unlockFileEx.Call(file.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&overlapped)))
	runtime.KeepAlive(&overlapped)
	if result == 0 {
		return fmt.Errorf("UnlockFileEx failed: %w", callErr)
	}
	return nil
}
