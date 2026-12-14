package service

import (
	"runtime"
	"time"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

type statisticService struct {
	startTime time.Time
}

var _ port.StatisticUseCase = (*statisticService)(nil)

func NewStatisticService() port.StatisticUseCase {

	return &statisticService{
		startTime: time.Now(),
	}
}

func (s *statisticService) GetStatistic() domain.SystemStatistic {

	var mem runtime.MemStats

	runtime.ReadMemStats(&mem)

	const mb = 1024 * 1024

	return domain.SystemStatistic{
		Uptime:     time.Since(s.startTime),
		Goroutines: runtime.NumGoroutine(),
		Memory: domain.MemoryStatistic{
			AllocMB:      mem.Alloc / mb,
			TotalAllocMB: mem.TotalAlloc / mb,
			SysMB:        mem.Sys / mb,
			HeapAllocMB:  mem.HeapAlloc / mb,
			HeapObjects:  mem.HeapObjects,
		},
		GC: domain.GCStatistic{
			NumGC:  mem.NumGC,
			LastGC: time.Unix(0, int64(mem.LastGC)),
		},
	}
}
