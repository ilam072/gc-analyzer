package rest

import (
	"fmt"
	"github.com/ilam072/gc-analyzer/internal/metrics/types"
	"net/http"
)

type Metrics interface {
	GetMetrics() types.Metrics
}

type MetricsHandler struct {
	metrics Metrics
}

func NewMetricsHandler(metrics Metrics) *MetricsHandler {
	return &MetricsHandler{metrics: metrics}
}

func (m *MetricsHandler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := m.metrics.GetMetrics()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, "# HELP go_mem_alloc_bytes Текущее количество байт, выделенных и находящихся в использовании\n")
	fmt.Fprintf(w, "# TYPE go_mem_alloc_bytes gauge\n")
	fmt.Fprintf(w, "go_mem_alloc_bytes %d\n", metrics.Alloc)

	fmt.Fprintf(w, "# HELP go_mem_total_alloc_bytes Общее количество выделенных байт с начала работы программы\n")
	fmt.Fprintf(w, "# TYPE go_mem_total_alloc_bytes counter\n")
	fmt.Fprintf(w, "go_mem_total_alloc_bytes %d\n", metrics.TotalAlloc)

	fmt.Fprintf(w, "# HELP go_mem_sys_bytes Объем памяти, запрошенной у ОС\n")
	fmt.Fprintf(w, "# TYPE go_mem_sys_bytes gauge\n")
	fmt.Fprintf(w, "go_mem_sys_bytes %d\n", metrics.Sys)

	fmt.Fprintf(w, "# HELP go_mem_mallocs_total Количество операций malloc\n")
	fmt.Fprintf(w, "# TYPE go_mem_mallocs_total counter\n")
	fmt.Fprintf(w, "go_mem_mallocs_total %d\n", metrics.Mallocs)

	fmt.Fprintf(w, "# HELP go_mem_frees_total Количество операций free\n")
	fmt.Fprintf(w, "# TYPE go_mem_frees_total counter\n")
	fmt.Fprintf(w, "go_mem_frees_total %d\n", metrics.Frees)

	fmt.Fprintf(w, "# HELP go_heap_alloc_bytes Используемая память кучи\n")
	fmt.Fprintf(w, "# TYPE go_heap_alloc_bytes gauge\n")
	fmt.Fprintf(w, "go_heap_alloc_bytes %d\n", metrics.HeapAlloc)

	fmt.Fprintf(w, "# HELP go_gc_last_time_seconds Время последнего GC (unix timestamp)\n")
	fmt.Fprintf(w, "# TYPE go_gc_last_time_seconds gauge\n")
	fmt.Fprintf(w, "go_gc_last_time_seconds %.3f\n", float64(metrics.LastGC)/1e9)

	fmt.Fprintf(w, "# HELP go_gc_next_trigger_bytes Порог в байтах для следующего GC\n")
	fmt.Fprintf(w, "# TYPE go_gc_next_trigger_bytes gauge\n")
	fmt.Fprintf(w, "go_gc_next_trigger_bytes %d\n", metrics.NextGC)

	fmt.Fprintf(w, "# HELP go_gc_percent Current GC percentage (GOGC)\n")
	fmt.Fprintf(w, "# TYPE go_gc_percent gauge\n")
	fmt.Fprintf(w, "go_gc_percent %d\n", metrics.GCPercent)

	fmt.Fprintf(w, "# HELP go_gc_last_pause_seconds Длительность последней паузы GC в секундах\n")
	fmt.Fprintf(w, "# TYPE go_gc_last_pause_seconds gauge\n")
	fmt.Fprintf(w, "go_gc_last_pause_seconds %.6f\n", metrics.LastGCPause.Seconds())

}
