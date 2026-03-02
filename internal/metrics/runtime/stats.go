package runtime

import (
	"github.com/ilam072/gc-analyzer/internal/gc/service"
	"github.com/ilam072/gc-analyzer/internal/metrics/types"
	"runtime"
	"time"
)

type Stats struct {
	gc *service.Controller
}

func NewStats(gcController *service.Controller) *Stats {
	return &Stats{gc: gcController}
}

func (s Stats) GetMetrics() types.Metrics {
	memStats := new(runtime.MemStats)
	runtime.ReadMemStats(memStats)

	lastPause := time.Duration(0)
	if memStats.NumGC > 0 {
		idx := (memStats.NumGC - 1) % uint32(len(memStats.PauseNs))
		lastPause = time.Duration(memStats.PauseNs[idx])
	}

	return types.Metrics{
		Alloc:       memStats.Alloc,
		TotalAlloc:  memStats.TotalAlloc,
		Sys:         memStats.Sys,
		Mallocs:     memStats.Mallocs,
		Frees:       memStats.Frees,
		HeapAlloc:   memStats.HeapAlloc,
		LastGC:      memStats.LastGC,
		NextGC:      memStats.NextGC,
		LastGCPause: lastPause,
		GCPercent:   s.gc.GetPercent(),
	}
}
