package storage

import (
	"errors"
	"os"
	"sync"
)

var ErrLockHeld = errors.New("storage lock is held")

type Lock struct {
	mu   sync.Mutex
	path string
	held bool
}

func NewLock(path string) *Lock { return &Lock{path: path} }
func (l *Lock) Acquire() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held {
		return ErrLockHeld
	}
	if _, err := os.Stat(l.path); err == nil {
		return ErrLockHeld
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.WriteFile(l.path, []byte("locked"), 0o600); err != nil {
		return err
	}
	l.held = true
	return nil
}
func (l *Lock) Release() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.held {
		return nil
	}
	l.held = false
	return os.Remove(l.path)
}
