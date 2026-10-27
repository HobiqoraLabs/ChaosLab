package engine

import (
	"errors"
	"fmt"
	"os"
	"sync"
)

type runStateLock struct {
	file *os.File
	once sync.Once
	err  error
}

func acquireRunStateLock(path string) (*runStateLock, bool, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false, fmt.Errorf("open run-state lock %s: %w", path, err)
	}
	locked, err := tryLockRunStateFile(file)
	if err != nil {
		return nil, false, errors.Join(fmt.Errorf("lock run state: %w", err), file.Close())
	}
	if !locked {
		if err := file.Close(); err != nil {
			return nil, false, fmt.Errorf("close busy run-state lock: %w", err)
		}
		return nil, false, nil
	}
	return &runStateLock{file: file}, true, nil
}

func (lock *runStateLock) Close() error {
	if lock == nil {
		return nil
	}
	lock.once.Do(func() {
		lock.err = errors.Join(unlockRunStateFile(lock.file), lock.file.Close())
	})
	return lock.err
}
