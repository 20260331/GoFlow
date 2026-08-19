package diagnostics

import (
	"runtime"
	"time"
)

type Snapshot struct {
	CapturedAt  time.Time `json:"captured_at"`
	Goroutines  int       `json:"goroutines"`
	HeapBytes   uint64    `json:"heap_bytes"`
	HeapObjects uint64    `json:"heap_objects"`
}

func Capture() Snapshot {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return Snapshot{CapturedAt: time.Now().UTC(), Goroutines: runtime.NumGoroutine(), HeapBytes: stats.HeapAlloc, HeapObjects: stats.HeapObjects}
}
