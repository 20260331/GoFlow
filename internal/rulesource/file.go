package rulesource

import (
	"context"
	"os"
	"time"
)

type FileSource struct{ Path string }

func (s FileSource) Load(_ context.Context) ([]byte, error) { return os.ReadFile(s.Path) }

func (s FileSource) Watch(ctx context.Context, interval time.Duration, onChange func([]byte) error) error {
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	var lastMod time.Time
	var lastSize int64
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			info, err := os.Stat(s.Path)
			if err != nil {
				return err
			}
			if info.ModTime().Equal(lastMod) && info.Size() == lastSize {
				continue
			}
			content, err := os.ReadFile(s.Path)
			if err != nil {
				return err
			}
			if err := onChange(content); err != nil {
				return err
			}
			lastMod, lastSize = info.ModTime(), info.Size()
		}
	}
}
