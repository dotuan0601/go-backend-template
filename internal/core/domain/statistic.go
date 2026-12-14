package domain

import "time"

// SystemStatistic is a snapshot of the running process.
type SystemStatistic struct {
	Uptime     time.Duration
	Goroutines int
	Memory     MemoryStatistic
	GC         GCStatistic
}

type MemoryStatistic struct {
	AllocMB      uint64
	TotalAllocMB uint64
	SysMB        uint64
	HeapAllocMB  uint64
	HeapObjects  uint64
}

type GCStatistic struct {
	NumGC  uint32
	LastGC time.Time
}
