//go:build !unix && !windows

package engine

import (
	"fmt"
	"os"
	"runtime"
)

func tryLockRunStateFile(*os.File) (bool, error) {
	return false, fmt.Errorf("active-run locking is unsupported on %s", runtime.GOOS)
}

func unlockRunStateFile(*os.File) error { return nil }
